package agentcfg

import (
	"archive/tar"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSkillsFor(t *testing.T) {
	items := []item{
		{Target: "claude", Kind: "skill", Item: "commit", Status: "linked", Path: "/src/skills/commit", Dest: "/h/.claude/skills/commit"},
		{Target: "claude", Kind: "skill", Item: "aws", Status: "disabled", Path: "/src/skills/aws", Dest: "/h/.claude/skills/aws"},
		{Target: "claude", Kind: "hook", Item: "x.sh", Status: "linked", Dest: "/h/.claude/hooks/x.sh"},
		{Target: "codex", Kind: "skill", Item: "handoff", Status: "linked", Path: "/src/skills/handoff", Dest: "/h/.codex/skills/handoff"},
	}
	got, err := skillsFor(items, "claude", "/h")
	if err != nil {
		t.Fatal(err)
	}
	if got.Dir != ".claude/skills" || !slices.Equal(got.Names(), []string{"commit"}) {
		t.Fatalf("got %+v", got)
	}
	if _, err := skillsFor(items, "copilot", "/h"); err == nil {
		t.Fatal("want error for unknown target")
	}
	if _, err := skillsFor(items, "claude", "/other"); err == nil {
		t.Fatal("want error for dest outside home")
	}
}

func TestWriteTarFollowsSymlinks(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "commit", "ref"), 0o755)
	os.WriteFile(filepath.Join(src, "commit", "SKILL.md"), []byte("hi"), 0o644)
	os.WriteFile(filepath.Join(src, "commit", "ref", "a.md"), []byte("a"), 0o644)
	link := filepath.Join(t.TempDir(), "commit")
	if err := os.Symlink(filepath.Join(src, "commit"), link); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := (Skills{Skills: []Skill{{Name: "commit", Path: link}}}).WriteTar(&buf); err != nil {
		t.Fatal(err)
	}
	var names []string
	tr := tar.NewReader(&buf)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, h.Name)
	}
	want := []string{"commit/", "commit/SKILL.md", "commit/ref/", "commit/ref/a.md"}
	if !slices.Equal(names, want) {
		t.Fatalf("got %v, want %v", names, want)
	}
}
