package sbx

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// ptydbin holds agentctl-ptyd built for the sandbox by `make ptyd`. The
// directory is embedded rather than the file so builds work before it exists.
//
//go:embed all:ptydbin
var ptydbin embed.FS

const ptydFile = "ptydbin/agentctl-ptyd-linux-arm64"

// Runs agentctl-ptyd from the sandbox user's ~/.local/bin, which has no fixed path on the host side.
const ptydScript = `exec "$HOME/.local/bin/agentctl-ptyd" "$@"`

// Installs the binary on stdin. The rename leaves a running server on its old file.
const ptydInstallScript = `set -e
f=$HOME/.local/bin/agentctl-ptyd
mkdir -p "${f%/*}"
cat > "$f.tmp"
chmod +x "$f.tmp"
mv "$f.tmp" "$f"
`

var ptydInstalled sync.Map // sandbox name -> hash installed this run

// EnsurePtyd installs agentctl-ptyd in the sandbox if it's missing or differs
// from the embedded build. A running server keeps its old binary until it exits.
func (c *Client) EnsurePtyd(ctx context.Context, name string) error {
	if err := CheckName(name); err != nil {
		return err
	}
	bin, err := fs.ReadFile(ptydbin, ptydFile)
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New("agentctl-ptyd isn't built into this binary; run `make ptyd` and rebuild")
	}
	if err != nil {
		return err
	}
	sum := sha256.Sum256(bin)
	want := hex.EncodeToString(sum[:])
	if h, ok := ptydInstalled.Load(name); ok && h == want {
		return nil
	}
	out, _ := c.output(ctx, "exec", name, "sh", "-c", `sha256sum "$HOME/.local/bin/agentctl-ptyd" 2>/dev/null || true`)
	if have, _, _ := strings.Cut(string(out), " "); have != want {
		var stderr bytes.Buffer
		cmd := exec.CommandContext(ctx, c.Bin, "exec", "-i", name, "sh", "-c", ptydInstallScript)
		cmd.Stdin, cmd.Stderr = bytes.NewReader(bin), &stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("install agentctl-ptyd in %s: %w: %s", name, err, strings.TrimSpace(stderr.String()))
		}
	}
	ptydInstalled.Store(name, want)
	return nil
}

// ForgetPtyd drops the install record for a removed sandbox, since a new
// sandbox with the same name needs its own install.
func (c *Client) ForgetPtyd(name string) {
	ptydInstalled.Delete(name)
}

// PtydArgs returns the argv that attaches to a ptyd session inside the
// sandbox, starting it with command if it doesn't exist or has exited.
func (c *Client) PtydArgs(name, session string, command ...string) []string {
	return append([]string{c.Bin, "exec", "-it", name, "sh", "-c", ptydScript, "sh", "attach", session, "--"}, command...)
}

// Resumes the conversation once Claude has written its transcript; before
// that, --resume fails with "No conversation found", so start it with the ID.
const claudeScript = `id=$1; shift
for f in "$HOME"/.claude/projects/*/"$id".jsonl; do
	[ -f "$f" ] && exec "$@" --resume "$id"
done
exec "$@" --session-id "$id"
`

// WithConversation wraps an agent command so it starts or resumes the given
// conversation. Only Claude takes an ID; other agents start fresh.
func WithConversation(command []string, id string) []string {
	if id == "" || len(command) == 0 || filepath.Base(command[0]) != "claude" {
		return command
	}
	return append([]string{"sh", "-c", claudeScript, "sh", id}, command...)
}

func (c *Client) KillPtydSession(ctx context.Context, name, session string) error {
	if err := errors.Join(CheckName(name), CheckName(session)); err != nil {
		return err
	}
	_, err := c.output(ctx, "exec", name, "sh", "-c", ptydScript, "sh", "kill", session)
	return err
}
