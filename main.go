package main

import (
	"context"
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/runtime"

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
	defer store.Close()
	app := &App{sbx: sbx.New(), agentsbx: agentsbx.New(), agentcfg: agentcfg.New(), terms: terms, state: store}

	// Without an Edit menu the macOS webview gets no Cmd+C/V/A.
	appMenu := menu.NewMenu()
	appMenu.Append(menu.AppMenu())
	appMenu.Append(menu.EditMenu())

	err = wails.Run(&options.App{
		Title:            "agentctl",
		Width:            1280,
		Height:           820,
		AssetServer:      &assetserver.Options{Assets: assets},
		Menu:             appMenu,
		BackgroundColour: &options.RGBA{R: 0xf2, G: 0xe5, B: 0xbc, A: 255}, // Gruvbox Light Soft, from themes.ts
		Mac:              &mac.Options{TitleBar: mac.TitleBarHidden()},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []any{app},
		// Shown once the frontend has applied the saved theme, so launch doesn't flash the wrong colors.
		StartHidden: true,
		OnDomReady:  func(ctx context.Context) { runtime.WindowShow(ctx) },
	})
	if err != nil {
		log.Fatal(err)
	}
}
