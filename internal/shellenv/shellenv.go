// Package shellenv copies PATH from the user's login shell. Apps launched from
// Finder get a minimal PATH without Homebrew and other user-installed tools.
package shellenv

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"time"
)

const marker = "__AGENTCTL_PATH__"

func Apply() error {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Markers skip anything rc files print.
	out, err := exec.CommandContext(ctx, shell, "-ilc", `printf '`+marker+`%s`+marker+`' "$PATH"`).Output()
	if err != nil {
		return err
	}
	parts := bytes.Split(out, []byte(marker))
	if len(parts) < 3 || len(parts[1]) == 0 {
		return errors.New("shellenv: PATH not found in shell output")
	}
	return os.Setenv("PATH", string(parts[1]))
}
