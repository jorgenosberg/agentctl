package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/jorgenosberg/agentctl/internal/agentcfg"
	"github.com/jorgenosberg/agentctl/internal/agentsbx"
	"github.com/jorgenosberg/agentctl/internal/sbx"
	"github.com/jorgenosberg/agentctl/internal/state"
	"github.com/jorgenosberg/agentctl/internal/term"
)

// agentSession is the ptyd session holding a sandbox's main agent. Closing its tab only detaches.
const agentSession = "agent"

// App holds the methods bound to the frontend.
type App struct {
	ctx      context.Context
	sbx      *sbx.Client
	agentsbx *agentsbx.Client
	agentcfg *agentcfg.Client
	terms    *term.Manager
	state    *state.Store

	mu        sync.Mutex
	terminals map[string]attached // terminal ID -> what it's attached to
}

type attached struct {
	sandbox string
	session string // ptyd session to kill on close; empty for the main agent and create terminals
}

type Terminal struct {
	ID      string `json:"id"`
	URL     string `json:"url"`
	Session string `json:"session"` // ptyd session; empty for create terminals
}

func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	// Wails cancels ctx on quit, which would kill a running archive or skill copy halfway.
	a.ctx = context.WithoutCancel(ctx)
	a.terminals = map[string]attached{}
	return nil
}

// ServiceShutdown only detaches, so ptyd sessions keep running for the next launch.
func (a *App) ServiceShutdown() error {
	a.terms.Shutdown()
	return nil
}

func (a *App) LoadLayout() (state.Layout, error) {
	return a.state.Layout()
}

func (a *App) SaveLayout(l state.Layout) error {
	return a.state.SaveLayout(l)
}

func (a *App) ListWorkspaces() ([]agentsbx.Workspace, error) {
	return a.agentsbx.List(a.ctx)
}

// StopWorkspace closes the sandbox's terminals and stops its VM. Sessions end
// with it; the next open resumes the agents' conversations and starts fresh shells.
func (a *App) StopWorkspace(name string) error {
	a.detach(name)
	return a.sbx.Stop(a.ctx, name)
}

// ArchiveWorkspace asks for confirmation, then removes the sandbox, its clone,
// and its GitHub secret. It returns false if the user cancelled.
func (a *App) ArchiveWorkspace(name string) (bool, error) {
	if !confirmArchive(name) {
		return false, nil
	}
	a.detach(name)
	if err := a.agentsbx.Remove(a.ctx, name); err != nil {
		return false, fmt.Errorf("archive %s: %w", name, err)
	}
	a.sbx.ForgetPtyd(name)
	if err := a.state.ForgetSandbox(name); err != nil {
		return true, err
	}
	return true, nil
}

func confirmArchive(name string) bool {
	// Buffered, since the click can arrive before Show returns.
	confirmed := make(chan bool, 1)
	dialog := application.Get().Dialog.Warning().
		SetTitle("Archive " + name + "?").
		SetMessage("This deletes the sandbox, its clone of the repo, and its GitHub secret. Commits that aren't pushed are lost.")
	// macOS puts the last button on the right.
	dialog.AddButton("Cancel").SetAsDefault().SetAsCancel().OnClick(func() { confirmed <- false })
	dialog.AddButton("Archive").OnClick(func() { confirmed <- true })
	dialog.Show()
	return <-confirmed
}

// detach closes the sandbox's terminals without killing ptyd sessions, since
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
	profiles, err := a.agentsbx.Profiles(a.ctx)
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

// OpenAgent attaches to the main agent session, or with fresh set starts
// another agent in its own session that ends when the tab closes.
func (a *App) OpenAgent(name string, fresh bool) (Terminal, error) {
	session := agentSession
	if fresh {
		session = "agent-" + randomHex(4)
	}
	return a.attach(name, session, "agent")
}

func (a *App) OpenShell(name string) (Terminal, error) {
	return a.attach(name, "shell-"+randomHex(4), "shell")
}

// ReopenTab attaches a restored tab to its session. A session that ended,
// say with its VM, starts again: agents resume their conversation, shells start fresh.
func (a *App) ReopenTab(t state.Tab) (Terminal, error) {
	return a.attach(t.Sandbox, t.Session, t.Kind)
}

func (a *App) attach(name, session, kind string) (Terminal, error) {
	if err := errors.Join(sbx.CheckName(name), sbx.CheckName(session)); err != nil {
		return Terminal{}, err
	}
	cmd := []string{"bash"}
	if kind == "agent" {
		agent, err := a.sbx.AgentCommand(a.ctx, name)
		if err != nil {
			return Terminal{}, err
		}
		conv, err := a.state.Conversation(name, session)
		if err != nil {
			return Terminal{}, err
		}
		cmd = sbx.WithConversation(agent, conv)
	}
	if err := a.sbx.EnsurePtyd(a.ctx, name); err != nil {
		return Terminal{}, err
	}
	t := attached{sandbox: name}
	if session != agentSession {
		t.session = session
	}
	term, err := a.open(t, a.sbx.PtydArgs(name, session, cmd...))
	term.Session = session
	return term, err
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

// ForgetSession drops the conversation of a tab closed while detached.
func (a *App) ForgetSession(sandbox, session string) error {
	return a.state.ForgetSession(sandbox, session)
}

func (a *App) killSession(t attached) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a.sbx.KillPtydSession(ctx, t.sandbox, t.session)
	a.state.ForgetSession(t.sandbox, t.session)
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
