package githubstore

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Logger is intentionally minimal so host apps can adapt existing loggers.
type Logger interface {
	Info(msg string)
	Error(msg string, err error)
}

type Config struct {
	RemoteURL      string
	GitUsername    string
	GitToken       string
	WorkDir        string
	DefaultBranch  string
	BranchPrefix   string
	CommandTimeout time.Duration
}

func (c Config) normalized() Config {
	if c.DefaultBranch == "" {
		c.DefaultBranch = "master"
	}
	if c.BranchPrefix == "" {
		c.BranchPrefix = "gold-price-"
	}
	if c.CommandTimeout <= 0 {
		c.CommandTimeout = 30 * time.Second
	}
	return c
}

func (c Config) validate() error {
	if strings.TrimSpace(c.RemoteURL) == "" {
		return errors.New("remote url is required")
	}
	if c.GitUsername != "" && c.GitToken == "" {
		return errors.New("git token is required when git username is set")
	}
	if c.GitUsername == "" && c.GitToken != "" {
		return errors.New("git username is required when git token is set")
	}
	return nil
}

func withAuthURL(remoteURL, username, token string) string {
	if username == "" || token == "" {
		return remoteURL
	}
	if strings.HasPrefix(remoteURL, "https://") {
		return strings.Replace(remoteURL, "https://", fmt.Sprintf("https://%s:%s@", username, token), 1)
	}
	return remoteURL
}
