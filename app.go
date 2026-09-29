package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/jorgenosberg/agentctl/internal/agentcfg"
	"github.com/jorgenosberg/agentctl/internal/agentsbx"
	"github.com/jorgenosberg/agentctl/internal/sbx"
	"github.com/jorgenosberg/agentctl/internal/term"
)

// agentSession is the tmux session holding a sandbox's main agent. Closing its tab only detaches.
const agentSession = "agent"

// App holds the methods bound to the frontend.
type App struct {
	ctx      context.Context
	sbx      *sbx.Client
	agentsbx *agentsbx.Client
	agentcfg *agentcfg.Client
	terms    *term.Manager

	mu        sync.Mutex
	terminals map[string]attached // terminal ID -> what it's attached to
}

type attached struct {
	sandbox string
	session string // tmux session to kill on close; empty for the main agent and create terminals
}

type Terminal struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.terminals = map[string]attached{}
}

func (a *App) shutdown(context.Context) {
	a.mu.Lock()
	all := a.terminals
	a.terminals = map[string]attached{}
	a.mu.Unlock()
	for _, t := range all {
		if t.session != "" {
			a.killSession(t)
		}
	}
	a.terms.Shutdown()
}

func (a *App) ListWorkspaces() ([]agentsbx.Workspace, error) {
	return a.agentsbx.List(a.ctx)
}

// StopWorkspace closes the sandbox's terminals and stops its VM. Agent and
// shell sessions end with it; the next open starts a fresh agent.
func (a *App) StopWorkspace(name string) error {
	a.detach(name)
	return a.sbx.Stop(a.ctx, name)
}

// ArchiveWorkspace asks for confirmation, then removes the sandbox, its clone,
// and its GitHub secret. It returns false if the user cancelled.
func (a *App) ArchiveWorkspace(name string) (bool, error) {
	choice, err := runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
		Type:          runtime.WarningDialog,
		Title:         "Archive " + name + "?",
		Message:       "This deletes the sandbox, its clone of the repo, and its GitHub secret. Commits that aren't pushed are lost.",
		Buttons:       []string{"Archive", "Cancel"},
		DefaultButton: "Cancel",
		CancelButton:  "Cancel",
	})
	if err != nil {
		return false, err
	}
	if choice != "Archive" {
		return false, nil
	}
	a.detach(name)
	if err := a.agentsbx.Remove(a.ctx, name); err != nil {
		return false, fmt.Errorf("archive %s: %w", name, err)
	}
	return true, nil
}

// detach closes the sandbox's terminals without killing tmux sessions, since
// that would go through sbx exec and start a stopped sandbox again.
func (a *App) detach(name string) {
	a.mu.Lock()
	var ids []string
	for id, t := range a.terminals {
		if t.sandbox == name {
			ids = append(ids, id)
			delete(a.terminals, id)
		}
	}
	a.mu.Unlock()
	for _, id := range ids {
		a.terms.Close(id)
	}
}

type WorkspaceOptions struct {
	Profiles []string `json:"profiles"`
	Agents   []string `json:"agents"`
}

func (a *App) WorkspaceOptions() (WorkspaceOptions, error) {
	profiles, err := a.agentsbx.Profiles()
	if err != nil {
		return WorkspaceOptions{}, err
	}
	return WorkspaceOptions{Profiles: profiles, Agents: agentsbx.Agents}, nil
}

type Creation struct {
	Sandbox  string   `json:"sandbox"`
	Terminal Terminal `json:"terminal"`
}

// CreateWorkspace runs agentsbx in a terminal so its progress and any prompts
// are visible. The UI opens the agent once the terminal exits with code 0.
func (a *App) CreateWorkspace(spec agentsbx.Spec) (Creation, error) {
	name, err := a.agentsbx.Name(a.ctx, spec)
	if err != nil {
		return Creation{}, err
	}
	t, err := a.open(attached{sandbox: name}, a.agentsbx.CreateArgs(spec))
	if err != nil {
		return Creation{}, err
	}
	return Creation{Sandbox: name, Terminal: t}, nil
}

// SyncSkills copies the skills agentcfg enables for agent into the sandbox,
// replacing the previous sync. It starts the sandbox if it's stopped.
func (a *App) SyncSkills(name, agent string) (int, error) {
	skills, err := a.agentcfg.Skills(a.ctx, agent)
	if err != nil {
		return 0, err
	}
	if err := a.sbx.InstallSkills(a.ctx, name, skills.Dir, skills.Names(), skills.WriteTar); err != nil {
		return 0, err
	}
	return len(skills.Skills), nil
}

// OpenAgent attaches to the sandbox's agent, starting it if it isn't running.
// OpenAgent attaches to the main agent session, or with fresh set starts
// another agent in its own session that ends when the tab closes.
func (a *App) OpenAgent(name string, fresh bool) (Terminal, error) {
	cmd, err := a.sbx.AgentCommand(a.ctx, name)
	if err != nil {
		return Terminal{}, err
	}
	if !fresh {
		return a.open(attached{sandbox: name}, a.sbx.TmuxArgs(name, agentSession, cmd...))
	}
	session := "agent-" + randomHex(4)
	return a.open(attached{sandbox: name, session: session}, a.sbx.TmuxArgs(name, session, cmd...))
}

func (a *App) OpenShell(name string) (Terminal, error) {
	session := "shell-" + randomHex(4)
	return a.open(attached{sandbox: name, session: session}, a.sbx.TmuxArgs(name, session, "bash"))
}

func (a *App) CloseTerminal(id string) error {
	a.mu.Lock()
	t, ok := a.terminals[id]
	delete(a.terminals, id)
	a.mu.Unlock()
	err := a.terms.Close(id)
	if ok && t.session != "" {
		go a.killSession(t)
	}
	return err
}

func (a *App) killSession(t attached) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a.sbx.KillTmuxSession(ctx, t.sandbox, t.session)
}

func (a *App) open(t attached, argv []string) (Terminal, error) {
	s, err := a.terms.Open(argv)
	if err != nil {
		return Terminal{}, err
	}
	a.mu.Lock()
	a.terminals[s.ID] = t
	a.mu.Unlock()
	return Terminal{ID: s.ID, URL: a.terms.URL(s.ID)}, nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
