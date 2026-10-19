package sbx

import (
	"slices"
	"testing"
)

func TestAgentKit(t *testing.T) {
	kits := []string{"/kits/example-corp", "docker.io/docker/sbx-kit-claude:2.1.278", "/kits/repo"}
	got, err := agentKit("sbx-kit-claude", kits)
	if err != nil || got != kits[1] {
		t.Fatalf("got %q, %v", got, err)
	}
	if got, _ := agentKit("unknown", kits); got != kits[0] {
		t.Fatalf("fallback: got %q", got)
	}
	if _, err := agentKit("x", nil); err == nil {
		t.Fatal("want error for no kits")
	}
}

func TestKitCommand(t *testing.T) {
	data := []byte(`{"name":"sbx-kit-claude","sandbox":{"entrypoint":["claude"],"command":{"default":["--dangerously-skip-permissions"]}}}`)
	got, err := kitCommand(data)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"claude", "--dangerously-skip-permissions"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if _, err := kitCommand([]byte(`{"sandbox":{}}`)); err == nil {
		t.Fatal("want error for missing entrypoint")
	}
}

func TestCheckName(t *testing.T) {
	for name, ok := range map[string]bool{
		"personal-claude-repo": true, "agent-1a2b": true, "a.b_c": true,
		"": false, "-rf": false, "../x": false, "a/b": false, "a b": false,
	} {
		if err := CheckName(name); (err == nil) != ok {
			t.Errorf("CheckName(%q) = %v", name, err)
		}
	}
}
