// Package agentcfg wraps the agentcfg CLI, which owns the skill source tree
// and which skills each target enables.
package agentcfg

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Client struct {
	Bin string
}

func New() *Client {
	return &Client{Bin: "agentcfg"}
}

type Skill struct {
	Name string
	Path string // skill directory in the agentcfg source tree
}

// Skills are the skills one target enables. Dir is where the target installs
// them, relative to $HOME, e.g. .claude/skills.
type Skills struct {
	Dir    string
	Skills []Skill
}

type item struct {
	Target string `json:"target"`
	Kind   string `json:"kind"`
	Item   string `json:"item"`
	Status string `json:"status"`
	Path   string `json:"path"`
	Dest   string `json:"dest"`
}

// Skills returns the skills enabled for the agentcfg target named target.
func (c *Client) Skills(ctx context.Context, target string) (Skills, error) {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, c.Bin, "status", "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return Skills{}, fmt.Errorf("%s status: %w: %s", c.Bin, err, strings.TrimSpace(stderr.String()))
	}
	var items []item
	if err := json.Unmarshal(out, &items); err != nil {
		return Skills{}, fmt.Errorf("%s status: parse json: %w", c.Bin, err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Skills{}, err
	}
	return skillsFor(items, target, home)
}

func skillsFor(items []item, target, home string) (Skills, error) {
	var s Skills
	for _, it := range items {
		if it.Target != target || it.Kind != "skill" {
			continue
		}
		dir, err := filepath.Rel(home, filepath.Dir(it.Dest))
		if err != nil || strings.HasPrefix(dir, "..") {
			return Skills{}, fmt.Errorf("agentcfg target %s installs skills outside $HOME: %s", target, it.Dest)
		}
		if s.Dir != "" && s.Dir != dir {
			return Skills{}, fmt.Errorf("agentcfg target %s installs skills in both %s and %s", target, s.Dir, dir)
		}
		s.Dir = dir
		if it.Status != "disabled" {
			s.Skills = append(s.Skills, Skill{Name: it.Item, Path: it.Path})
		}
	}
	if s.Dir == "" {
		return Skills{}, fmt.Errorf("agentcfg has no skills for a target named %s", target)
	}
	return s, nil
}

func (s Skills) Names() []string {
	names := make([]string, len(s.Skills))
	for i, sk := range s.Skills {
		names[i] = sk.Name
	}
	return names
}

// WriteTar writes the skills as a tar of <name>/..., following symlinks since
// agentcfg's link strategy can leave them anywhere in the source tree.
func (s Skills) WriteTar(w io.Writer) error {
	tw := tar.NewWriter(w)
	for _, sk := range s.Skills {
		root, err := filepath.EvalSymlinks(sk.Path)
		if err != nil {
			return err
		}
		err = filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			fi, err := os.Stat(path)
			if err != nil {
				return err
			}
			if !fi.IsDir() && !fi.Mode().IsRegular() {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			h, err := tar.FileInfoHeader(fi, "")
			if err != nil {
				return err
			}
			h.Name = filepath.ToSlash(filepath.Join(sk.Name, rel))
			h.Uid, h.Gid, h.Uname, h.Gname = 0, 0, "", ""
			if fi.IsDir() {
				h.Name += "/"
				return tw.WriteHeader(h)
			}
			if err := tw.WriteHeader(h); err != nil {
				return err
			}
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(tw, f)
			return err
		})
		if err != nil {
			return fmt.Errorf("skill %s: %w", sk.Name, err)
		}
	}
	return tw.Close()
}
