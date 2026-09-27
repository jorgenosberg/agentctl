package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/jorgenosberg/agentctl/internal/agentsbx"
	"github.com/jorgenosberg/agentctl/internal/sbx"
	"github.com/jorgenosberg/agentctl/internal/term"
)

// agentSession is the tmux session holding a sandbox's agent. Closing its tab only detaches.
const agentSession = "agent"

// App holds the methods bound to the frontend.
type App struct {
	ctx      context.Context
	sbx      *sbx.Client
	agentsbx *agentsbx.Client
	terms    *term.Manager

	mu     sync.Mutex
	shells map[string]shell // terminal ID -> tmux session to kill on close
}

type shell struct {
	sandbox string
	session string
}

type Terminal struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.shells = map[string]shell{}
}

func (a *App) shutdown(context.Context) {
	a.mu.Lock()
	shells := a.shells
	a.shells = map[string]shell{}
	a.mu.Unlock()
	for _, s := range shells {
		a.killShell(s)
	}
	a.terms.Shutdown()
}

func (a *App) ListSandboxes() ([]sbx.Sandbox, error) {
	return a.sbx.List(a.ctx)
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
	t, err := a.open(a.agentsbx.CreateArgs(spec))
	if err != nil {
		return Creation{}, err
	}
	return Creation{Sandbox: name, Terminal: t}, nil
}

// OpenAgent attaches to the sandbox's agent, starting it if it isn't running.
func (a *App) OpenAgent(name string) (Terminal, error) {
	cmd, err := a.sbx.AgentCommand(a.ctx, name)
	if err != nil {
		return Terminal{}, err
	}
	return a.open(a.sbx.TmuxArgs(name, agentSession, cmd...))
}

func (a *App) OpenShell(name string) (Terminal, error) {
	session := "shell-" + randomHex(4)
	t, err := a.open(a.sbx.TmuxArgs(name, session, "bash"))
	if err != nil {
		return Terminal{}, err
	}
	a.mu.Lock()
	a.shells[t.ID] = shell{sandbox: name, session: session}
	a.mu.Unlock()
	return t, nil
}

func (a *App) CloseTerminal(id string) error {
	a.mu.Lock()
	s, isShell := a.shells[id]
	delete(a.shells, id)
	a.mu.Unlock()
	err := a.terms.Close(id)
	if isShell {
		go a.killShell(s)
	}
	return err
}

func (a *App) killShell(s shell) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a.sbx.KillTmuxSession(ctx, s.sandbox, s.session)
}

func (a *App) open(argv []string) (Terminal, error) {
	s, err := a.terms.Open(argv)
	if err != nil {
		return Terminal{}, err
	}
	return Terminal{ID: s.ID, URL: a.terms.URL(s.ID)}, nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
