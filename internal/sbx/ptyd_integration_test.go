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

// Runs against a real sandbox: AGENTCTL_TEST_SANDBOX=<name> go test ./internal/sbx -run Ptyd
func TestPtydSessionSurvivesClient(t *testing.T) {
	name := os.Getenv("AGENTCTL_TEST_SANDBOX")
	if name == "" {
		t.Skip("AGENTCTL_TEST_SANDBOX not set")
	}
	c := New()
	session := "agentctl-test"
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := c.EnsurePtyd(ctx, name); err != nil {
		t.Fatal(err)
	}
	defer c.KillPtydSession(context.Background(), name, session)

	want := "TERM=xterm-256color COLORTERM=truecolor æøå ❯ ⎿"
	attach := func() {
		t.Helper()
		argv := c.PtydArgs(name, session, "sh", "-c", `echo "TERM=$TERM COLORTERM=$COLORTERM æøå ❯ ⎿"; sleep 120`)
		cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
		f, err := pty.Start(cmd)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		var out strings.Builder
		buf := make([]byte, 4096)
		for !strings.Contains(out.String(), want) {
			n, err := f.Read(buf)
			if err != nil {
				t.Fatalf("read: %v (got %q)", err, out.String())
			}
			out.Write(buf[:n])
		}
		cmd.Process.Kill()
		cmd.Wait()
	}
	attach()
	// The second attach only sees the line if the session survived and replayed it.
	attach()

	if err := c.KillPtydSession(ctx, name, session); err != nil {
		t.Fatal(err)
	}
	if err := c.KillPtydSession(ctx, name, session); err == nil {
		t.Fatal("session still exists after kill")
	}
}
