package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/jorgenosberg/agentctl/internal/agentcfg"
	"github.com/jorgenosberg/agentctl/internal/agentsbx"
	"github.com/jorgenosberg/agentctl/internal/sbx"
	"github.com/jorgenosberg/agentctl/internal/shellenv"
	"github.com/jorgenosberg/agentctl/internal/state"
	"github.com/jorgenosberg/agentctl/internal/term"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := shellenv.Apply(); err != nil {
		log.Printf("shellenv: %v (keeping inherited PATH)", err)
	}
	terms, err := term.Listen()
	if err != nil {
		log.Fatalf("terminal server: %v", err)
	}
	path, err := state.Path()
	if err != nil {
		log.Fatal(err)
	}
	store, err := state.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	svc := &App{sbx: sbx.New(), agentsbx: agentsbx.New(), agentcfg: agentcfg.New(), terms: terms, state: store}

	app := application.New(application.Options{
		Name:     "agentctl",
		Services: []application.Service{application.NewService(svc)},
		Assets:   application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:      application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		// Quitting on macOS exits the process without returning from Run, so a defer wouldn't run.
		PostShutdown: func() { store.Close() },
	})

	// Without an Edit menu the macOS webview gets no Cmd+C/V/A.
	menu := app.NewMenu()
	menu.AddRole(application.AppMenu)
	menu.AddRole(application.EditMenu)
	app.Menu.SetApplicationMenu(menu)

	// Wails shows the window once the page has loaded, so launch doesn't flash the wrong colors.
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "agentctl",
		Width:            1280,
		Height:           820,
		BackgroundColour: application.NewRGB(0xf2, 0xe5, 0xbc), // Gruvbox Light Soft, from themes.ts
		Mac:              application.MacWindow{TitleBar: application.MacTitleBarHidden},
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
