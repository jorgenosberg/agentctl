package sbx

import (
	"archive/tar"
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func skillTar(files map[string]string) func(io.Writer) error {
	return func(w io.Writer) error {
		tw := tar.NewWriter(w)
		for name, body := range files {
			if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}); err != nil {
				return err
			}
			if _, err := io.WriteString(tw, body); err != nil {
				return err
			}
		}
		return tw.Close()
	}
}

// Runs against a real sandbox: AGENTCTL_TEST_SANDBOX=<name> go test ./internal/sbx -run InstallSkills
func TestInstallSkillsReplacesLastSync(t *testing.T) {
	name := os.Getenv("AGENTCTL_TEST_SANDBOX")
	if name == "" {
		t.Skip("AGENTCTL_TEST_SANDBOX not set")
	}
	c := New()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	dir := ".agentctl-test/skills"
	defer c.output(context.Background(), "exec", name, "sh", "-c", `rm -rf "$HOME/.agentctl-test"`)

	err := c.InstallSkills(ctx, name, dir, []string{"a", "b"}, skillTar(map[string]string{
		"a/SKILL.md": "a1", "a/old.md": "stale", "b/SKILL.md": "b1",
	}))
	if err != nil {
		t.Fatal(err)
	}
	err = c.InstallSkills(ctx, name, dir, []string{"a"}, skillTar(map[string]string{"a/SKILL.md": "a2"}))
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.output(ctx, "exec", name, "sh", "-c", `cd "$HOME/.agentctl-test/skills" && find . -type f | sort && cat a/SKILL.md && echo && stat -c %U a/SKILL.md`)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Fields(string(out)), []string{"./.agentctl-skills", "./a/SKILL.md", "a2", "agent"}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v", got, want)
	}
}
