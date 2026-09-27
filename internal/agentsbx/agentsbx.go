// Package agentsbx wraps the agentsbx script, which owns the kits, profiles,
// and token commands used to create sandboxes.
package agentsbx

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Agents are the agents bin/agentsbx has a workload for.
var Agents = []string{"claude", "codex"}

type Spec struct {
	Profile   string `json:"profile"`
	Agent     string `json:"agent"`
	Repo      string `json:"repo"`
	Workspace string `json:"workspace"`
	Branch    string `json:"branch"`
}

type Client struct {
	Bin string
}

func New() *Client {
	return &Client{Bin: "agentsbx"}
}

// Profiles lists profiles/*.env next to the resolved script.
func (c *Client) Profiles() ([]string, error) {
	bin, err := exec.LookPath(c.Bin)
	if err != nil {
		return nil, err
	}
	bin, err = filepath.EvalSymlinks(bin)
	if err != nil {
		return nil, err
	}
	files, err := filepath.Glob(filepath.Join(filepath.Dir(bin), "..", "profiles", "*.env"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, f := range files {
		names = append(names, strings.TrimSuffix(filepath.Base(f), ".env"))
	}
	slices.Sort(names)
	return names, nil
}

// Name returns the sandbox name agentsbx uses for s.
func (c *Client) Name(ctx context.Context, s Spec) (string, error) {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, c.Bin, c.args(s, "-p")...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w", strings.TrimSpace(stderr.String()), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// CreateArgs returns the argv that creates the sandbox without attaching.
// It exits 0 without changes if the sandbox already exists.
func (c *Client) CreateArgs(s Spec) []string {
	return append([]string{c.Bin}, c.args(s, "-c")...)
}

func (c *Client) args(s Spec, mode string) []string {
	var args []string
	if s.Workspace != "" {
		args = append(args, "-w", s.Workspace)
	}
	if s.Branch != "" {
		args = append(args, "-b", s.Branch)
	}
	return append(args, mode, s.Profile, s.Agent, s.Repo)
}
