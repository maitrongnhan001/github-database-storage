package githubstore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"trade-github-store/internal/branching"
	"trade-github-store/internal/gitexec"
	"trade-github-store/model"
)

type Client struct {
	cfg    Config
	logger Logger
}

func NewClient(cfg Config, logger Logger) (*Client, error) {
	cfg = cfg.normalized()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &Client{cfg: cfg, logger: logger}, nil
}

func (c *Client) StoreData(index string, payload []byte) error {
	workDir, cleanup, err := c.prepareWorkspace()
	if err != nil {
		return err
	}
	defer cleanup()

	branchName := branching.Name(c.cfg.BranchPrefix, time.Now())
	if err := c.checkoutOrCreateBranch(workDir, branchName); err != nil {
		return err
	}

	fileName := fmt.Sprintf("%s-%s.json", index, time.Now().Format(time.RFC3339Nano))
	if err := os.WriteFile(filepath.Join(workDir, fileName), payload, 0o644); err != nil {
		return fmt.Errorf("write payload file: %w", err)
	}

	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "add", "-A"); err != nil {
		return err
	}

	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "commit", "-m", "Added data"); err != nil {
		// If there is nothing to commit, treat as success.
		if !strings.Contains(err.Error(), "nothing to commit") {
			return err
		}
	}

	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "push", "-u", "origin", branchName); err != nil {
		return err
	}

	return nil
}

// StoreEntity marshals e to JSON and stores it like StoreData.
func (c *Client) StoreEntity(index string, e model.Entity) error {
	payload, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("marshal entity: %w", err)
	}
	return c.StoreData(index, payload)
}

func (c *Client) QueryData(index string, date string) ([]model.Entity, error) {
	workDir, cleanup, err := c.prepareWorkspace()
	if err != nil {
		return nil, err
	}
	defer cleanup()

	branchName := c.cfg.BranchPrefix + date
	if err := c.checkoutOrCreateBranch(workDir, branchName); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(workDir)
	if err != nil {
		return nil, fmt.Errorf("read repo dir: %w", err)
	}

	var matched []string
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == ".git" || entry.Name() == ".readme" {
			continue
		}
		if !strings.Contains(entry.Name(), index) {
			continue
		}
		matched = append(matched, entry.Name())
	}
	sort.Strings(matched)

	var rows []model.Entity
	for _, name := range matched {
		data, err := os.ReadFile(filepath.Join(workDir, name))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}

		var e model.Entity
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, fmt.Errorf("unmarshal %s: %w", name, err)
		}
		rows = append(rows, e)
	}

	return rows, nil
}

func (c *Client) prepareWorkspace() (string, func(), error) {
	base := c.cfg.WorkDir
	if base == "" {
		base = os.TempDir()
	}
	tempDir, err := os.MkdirTemp(base, "github-data-storage-*")
	if err != nil {
		return "", nil, fmt.Errorf("create temp dir: %w", err)
	}

	cleanup := func() {
		_ = os.RemoveAll(tempDir)
	}

	remote := withAuthURL(c.cfg.RemoteURL, c.cfg.GitUsername, c.cfg.GitToken)
	if _, err := gitexec.Run(tempDir, c.cfg.CommandTimeout, "git", "clone", remote, "repo"); err != nil {
		cleanup()
		return "", nil, err
	}

	workDir := filepath.Join(tempDir, "repo")
	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "config", "user.email", "data-bot@stoage.local"); err != nil {
		cleanup()
		return "", nil, err
	}
	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "config", "user.name", "data bot"); err != nil {
		cleanup()
		return "", nil, err
	}

	return workDir, cleanup, nil
}

func (c *Client) checkoutOrCreateBranch(workDir, branchName string) error {
	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "fetch", "origin"); err != nil {
		return err
	}
	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "checkout", branchName); err == nil {
		_, _ = gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "pull", "origin", branchName)
		return nil
	}

	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "checkout", "-b", branchName, "origin/"+branchName); err == nil {
		return nil
	}

	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "checkout", c.cfg.DefaultBranch); err != nil {
		return err
	}
	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "pull", "origin", c.cfg.DefaultBranch); err != nil {
		return err
	}
	if _, err := gitexec.Run(workDir, c.cfg.CommandTimeout, "git", "checkout", "-b", branchName); err != nil {
		return err
	}
	return nil
}
