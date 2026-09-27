// Package sbx wraps the Docker Sandboxes CLI.
package sbx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type Sandbox struct {
	Name       string `json:"name"`
	ID         string `json:"id"`
	Agent      string `json:"agent"`
	Status     string `json:"status"`
	CPUs       int    `json:"cpus"`
	Memory     string `json:"memory"`
	LastUsedAt string `json:"last_used_at"`
	CreatedAt  string `json:"created_at"`
}

type Client struct {
	Bin string
}

func New() *Client {
	return &Client{Bin: "sbx"}
}

func (c *Client) List(ctx context.Context) ([]Sandbox, error) {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, c.Bin, "ls", "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("sbx ls: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	// sbx may print "Starting sandboxd daemon..." before the JSON.
	if i := bytes.IndexByte(out, '{'); i > 0 {
		out = out[i:]
	}
	var resp struct {
		Sandboxes []Sandbox `json:"sandboxes"`
	}
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("sbx ls: parse json: %w", err)
	}
	return resp.Sandboxes, nil
}

// RunArgs returns the argv that starts or reattaches the sandbox's agent.
func (c *Client) RunArgs(name string, agentArgs ...string) []string {
	argv := []string{c.Bin, "run", "--name", name}
	if len(agentArgs) > 0 {
		argv = append(append(argv, "--"), agentArgs...)
	}
	return argv
}

// ExecArgs returns the argv for an interactive command inside the sandbox.
func (c *Client) ExecArgs(name string, command ...string) []string {
	return append([]string{c.Bin, "exec", "-it", name}, command...)
}
