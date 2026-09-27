package main

import (
	"context"

	"github.com/jorgenosberg/agentctl/internal/sbx"
	"github.com/jorgenosberg/agentctl/internal/term"
)

// App holds the methods bound to the frontend.
type App struct {
	ctx   context.Context
	sbx   *sbx.Client
	terms *term.Manager
}

type Terminal struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(context.Context) {
	a.terms.Shutdown()
}

func (a *App) ListSandboxes() ([]sbx.Sandbox, error) {
	return a.sbx.List(a.ctx)
}

// OpenAgent starts or reattaches the sandbox's agent in a new terminal.
func (a *App) OpenAgent(name string) (Terminal, error) {
	return a.open(a.sbx.RunArgs(name))
}

func (a *App) OpenShell(name string) (Terminal, error) {
	return a.open(a.sbx.ExecArgs(name, "bash"))
}

func (a *App) CloseTerminal(id string) error {
	return a.terms.Close(id)
}

func (a *App) open(argv []string) (Terminal, error) {
	s, err := a.terms.Open(argv)
	if err != nil {
		return Terminal{}, err
	}
	return Terminal{ID: s.ID, URL: a.terms.URL(s.ID)}, nil
}
