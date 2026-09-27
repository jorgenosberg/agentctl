// Package agentsbx wraps the agentsbx CLI, which owns the kits, profiles,
// and token commands used to create sandboxes.
package agentsbx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Agents are the agents agentsbx has a workload for.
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

// Profiles lists the profiles agentsbx knows.
func (c *Client) Profiles() ([]string, error) {
	out, err := exec.Command(c.Bin, "profiles").Output()
	if err != nil {
		return nil, fmt.Errorf("%s profiles: %w", c.Bin, err)
	}
	return strings.Fields(string(out)), nil
}

// Name returns the sandbox name agentsbx uses for s.
func (c *Client) Name(ctx context.Context, s Spec) (string, error) {
	out, err := c.output(ctx, c.args(s, "-p")...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Workspace is one sandbox from `agentsbx ls --json`. For sandboxes agentsbx
// has no record of (Managed false), Repo is the rest of the name after profile
// and agent, and Profile is empty if the name doesn't follow its scheme.
type Workspace struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Profile    string `json:"profile"`
	Agent      string `json:"agent"`
	Repo       string `json:"repo"`
	Workspace  string `json:"workspace"`
	Branch     string `json:"branch"`
	Managed    bool   `json:"managed"`
	CPUs       int    `json:"cpus"`
	Memory     string `json:"memory"`
	CreatedAt  string `json:"created_at"`
	LastUsedAt string `json:"last_used_at"`
}

func (c *Client) List(ctx context.Context) ([]Workspace, error) {
	out, err := c.output(ctx, "ls", "--json")
	if err != nil {
		return nil, err
	}
	var resp struct {
		Sandboxes []Workspace `json:"sandboxes"`
	}
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("%s ls: parse json: %w", c.Bin, err)
	}
	return resp.Sandboxes, nil
}

// Remove deletes the sandbox, its scoped secret, and its agentsbx record, without prompting.
func (c *Client) Remove(ctx context.Context, name string) error {
	_, err := c.output(ctx, "rm", "--force", name)
	return err
}

func (c *Client) output(ctx context.Context, args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, c.Bin, args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("%s: %w", msg, err)
		}
		return nil, fmt.Errorf("%s %s: %w", c.Bin, args[0], err)
	}
	return out, nil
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
