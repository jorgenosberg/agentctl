package sbx

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
)

// Runs against a real sandbox: AGENTCTL_TEST_SANDBOX=<name> go test ./internal/sbx -run Tmux
func TestTmuxSessionSurvivesClient(t *testing.T) {
	name := os.Getenv("AGENTCTL_TEST_SANDBOX")
	if name == "" {
		t.Skip("AGENTCTL_TEST_SANDBOX not set")
	}
	c := New()
	session := "agentctl-test"
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	defer c.KillTmuxSession(context.Background(), name, session)

	agent, err := c.AgentCommand(ctx, name)
	if err != nil || len(agent) == 0 {
		t.Fatalf("AgentCommand: %v, %v", agent, err)
	}
	t.Logf("agent command: %v", agent)

	argv := c.TmuxArgs(name, session, "sh", "-c", `echo "TERM=$TERM æøå ❯ ⎿"; sleep 120`)
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	f, err := pty.Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	buf := make([]byte, 4096)
	for !strings.Contains(out.String(), "TERM=tmux-256color æøå ❯ ⎿") {
		n, err := f.Read(buf)
		if err != nil {
			t.Fatalf("read: %v (got %q)", err, out.String())
		}
		out.Write(buf[:n])
	}
	cmd.Process.Kill()
	cmd.Wait()
	f.Close()

	if _, err := c.output(ctx, "exec", name, "tmux", "-L", "agentctl", "has-session", "-t", "="+session); err != nil {
		t.Fatalf("session gone after client was killed: %v", err)
	}
	if err := c.KillTmuxSession(ctx, name, session); err != nil {
		t.Fatal(err)
	}
	if _, err := c.output(ctx, "exec", name, "tmux", "-L", "agentctl", "has-session", "-t", "="+session); err == nil {
		t.Fatal("session still exists after kill")
	}
}
