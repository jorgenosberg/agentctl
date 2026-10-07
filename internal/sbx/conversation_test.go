package sbx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWithConversation(t *testing.T) {
	if got := WithConversation([]string{"codex"}, "id"); len(got) != 1 {
		t.Fatalf("codex got wrapped: %q", got)
	}
	home := t.TempDir()
	run := func() string {
		t.Helper()
		// echo stands in for claude so the script's final argv is printed.
		argv := WithConversation([]string{"claude", "--dangerously-skip-permissions"}, "abc")
		argv[len(argv)-2] = "echo"
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Env = append(os.Environ(), "HOME="+home)
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	if got := run(); got != "--dangerously-skip-permissions --session-id abc" {
		t.Fatalf("new conversation: %q", got)
	}
	dir := filepath.Join(home, ".claude", "projects", "-home-agent-workspace")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "abc.jsonl"), nil, 0o644)
	if got := run(); got != "--dangerously-skip-permissions --resume abc" {
		t.Fatalf("existing conversation: %q", got)
	}
}
