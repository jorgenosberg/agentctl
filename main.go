package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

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
		BackgroundColour: &options.RGBA{R: 40, G: 42, B: 54, A: 255}, // Dracula until the frontend applies the theme
		Mac:              &mac.Options{TitleBar: mac.TitleBarHiddenInset()},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []any{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
