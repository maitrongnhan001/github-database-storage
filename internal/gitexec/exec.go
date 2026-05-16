package gitexec

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type CommandError struct {
	Name   string
	Args   []string
	Stderr string
	Cause  error
}

func (e *CommandError) Error() string {
	return fmt.Sprintf("command failed: %s %s: %v: %s", e.Name, strings.Join(e.Args, " "), e.Cause, strings.TrimSpace(e.Stderr))
}

func (e *CommandError) Unwrap() error {
	return e.Cause
}

func Run(dir string, timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", &CommandError{
			Name:   name,
			Args:   args,
			Stderr: stderr.String(),
			Cause:  err,
		}
	}

	return strings.TrimSpace(stdout.String()), nil
}
