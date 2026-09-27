package agentsbx

import (
	"slices"
	"testing"
)

func TestCreateArgs(t *testing.T) {
	c := New()
	got := c.CreateArgs(Spec{Profile: "personal", Agent: "claude", Repo: "o/r", Branch: "feat/x"})
	want := []string{"agentsbx", "-b", "feat/x", "-c", "personal", "claude", "o/r"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	got = c.CreateArgs(Spec{Profile: "example-corp", Agent: "codex", Repo: "o/r", Workspace: "two"})
	want = []string{"agentsbx", "-w", "two", "-c", "example-corp", "codex", "o/r"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
