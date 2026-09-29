// Package sbx wraps the Docker Sandboxes CLI.
package sbx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

type Client struct {
	Bin string
}

func New() *Client {
	return &Client{Bin: "sbx"}
}

// Stop shuts the sandbox VM down, ending its tmux sessions. sbx exec starts it again.
func (c *Client) Stop(ctx context.Context, name string) error {
	_, err := c.output(ctx, "stop", name)
	return err
}

func (c *Client) output(ctx context.Context, args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, c.Bin, args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("sbx %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// AgentCommand returns the command the sandbox's agent kit runs, e.g.
// [claude --dangerously-skip-permissions].
func (c *Client) AgentCommand(ctx context.Context, name string) ([]string, error) {
	out, err := c.output(ctx, "inspect", "--json", name)
	if err != nil {
		return nil, err
	}
	var sb struct {
		Agent string   `json:"agent"`
		Kits  []string `json:"kits"`
	}
	if err := json.Unmarshal(out, &sb); err != nil {
		return nil, fmt.Errorf("sbx inspect: parse json: %w", err)
	}
	ref, err := agentKit(sb.Agent, sb.Kits)
	if err != nil {
		return nil, fmt.Errorf("sandbox %s: %w", name, err)
	}
	out, err = c.output(ctx, "kit", "inspect", "--json", ref)
	if err != nil {
		return nil, err
	}
	return kitCommand(out)
}

func agentKit(agent string, kits []string) (string, error) {
	for _, k := range kits {
		if agent != "" && strings.Contains(k, agent) {
			return k, nil
		}
	}
	if len(kits) == 0 {
		return "", fmt.Errorf("no kits")
	}
	return kits[0], nil
}

func kitCommand(data []byte) ([]string, error) {
	var kit struct {
		Sandbox struct {
			Entrypoint []string `json:"entrypoint"`
			Command    struct {
				Default []string `json:"default"`
			} `json:"command"`
		} `json:"sandbox"`
	}
	if err := json.Unmarshal(data, &kit); err != nil {
		return nil, fmt.Errorf("sbx kit inspect: parse json: %w", err)
	}
	if len(kit.Sandbox.Entrypoint) == 0 {
		return nil, fmt.Errorf("kit has no entrypoint")
	}
	return append(kit.Sandbox.Entrypoint, kit.Sandbox.Command.Default...), nil
}

// tmuxConf applies when the agentctl tmux server starts. escape-time 0 so Esc
// reaches the agent immediately; mouse on so the wheel scrolls tmux history.
// set-clipboard sends copies (tmux's and the agent's) to the app as OSC 52.
// A drag copies but keeps the selection visible; a click leaves copy mode.
const tmuxConf = `set -g status off
set -s escape-time 0
set -g mouse on
set -g history-limit 50000
set -g default-terminal tmux-256color
set -as terminal-features ',xterm-256color:RGB'
set -as terminal-features ',xterm-256color:clipboard'
set -g set-clipboard on
bind -T copy-mode MouseDragEnd1Pane send -X copy-selection-no-clear
bind -T copy-mode-vi MouseDragEnd1Pane send -X copy-selection-no-clear
bind -T copy-mode MouseDown1Pane select-pane \; send -X cancel
bind -T copy-mode-vi MouseDown1Pane select-pane \; send -X cancel
`

// Attaches to tmux session $2, creating it with the remaining args as its command.
// sbx exec sets no locale, so tmux would replace non-ASCII with "_" without LANG and -u.
const tmuxScript = `export LANG=C.UTF-8
conf=/tmp/agentctl.tmux.conf
printf '%s' "$1" > "$conf"
s=$2
shift 2
tmux -L agentctl -f "$conf" has-session -t "=$s" 2>/dev/null ||
  tmux -L agentctl -f "$conf" new-session -d -s "$s" -- "$@"
exec tmux -u -L agentctl attach -t "=$s"
`

// TmuxArgs returns the argv that attaches to a tmux session inside the
// sandbox, starting it with command if it doesn't exist. The session survives
// the sbx client exiting.
func (c *Client) TmuxArgs(name, session string, command ...string) []string {
	return append([]string{c.Bin, "exec", "-it", name, "sh", "-c", tmuxScript, "sh", tmuxConf, session}, command...)
}

func (c *Client) KillTmuxSession(ctx context.Context, name, session string) error {
	_, err := c.output(ctx, "exec", name, "tmux", "-L", "agentctl", "kill-session", "-t", "="+session)
	return err
}

// RunArgs returns the argv that starts the sandbox's agent. Each call starts a
// new agent process; use TmuxArgs to reattach.
func (c *Client) RunArgs(name string, agentArgs ...string) []string {
	argv := []string{c.Bin, "run", "--name", name}
	if len(agentArgs) > 0 {
		argv = append(append(argv, "--"), agentArgs...)
	}
	return argv
}

// Replaces skills in $HOME/$1 with the tar on stdin. The manifest lists the
// last sync, so skills disabled since then are removed too.
const skillsScript = `set -e
dst=$HOME/$1
shift
m=$dst/.agentctl-skills
mkdir -p "$dst"
{ [ -f "$m" ] && cat "$m"; printf '%s\n' "$@"; } | while IFS= read -r n; do
  case $n in ""|.|..|*/*) continue ;; esac
  rm -rf "$dst/$n"
done
tar -xf - -C "$dst"
printf '%s\n' "$@" > "$m"
`

// InstallSkills runs `sbx exec` with the tar that write produces on stdin, so
// the files belong to the sandbox user. sbx cp would leave them owned by the
// host uid, which the agent can't replace. dir is relative to the sandbox $HOME.
func (c *Client) InstallSkills(ctx context.Context, name, dir string, names []string, write func(io.Writer) error) error {
	pr, pw := io.Pipe()
	werr := make(chan error, 1)
	go func() {
		err := write(pw)
		pw.CloseWithError(err)
		werr <- err
	}()
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, c.Bin, append([]string{"exec", "-i", name, "sh", "-c", skillsScript, "sh", dir}, names...)...)
	cmd.Stdin, cmd.Stderr = pr, &stderr
	err := cmd.Run()
	pr.Close()
	if err := <-werr; err != nil && !errors.Is(err, io.ErrClosedPipe) {
		return fmt.Errorf("install skills in %s: %w", name, err)
	}
	if err != nil {
		return fmt.Errorf("install skills in %s: %w: %s", name, err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// ExecArgs returns the argv for an interactive command inside the sandbox.
func (c *Client) ExecArgs(name string, command ...string) []string {
	return append([]string{c.Bin, "exec", "-it", name}, command...)
}
