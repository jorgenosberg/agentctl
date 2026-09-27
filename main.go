package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/jorgenosberg/agentctl/internal/agentsbx"
	"github.com/jorgenosberg/agentctl/internal/sbx"
	"github.com/jorgenosberg/agentctl/internal/shellenv"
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
	app := &App{sbx: sbx.New(), agentsbx: agentsbx.New(), terms: terms}

	err = wails.Run(&options.App{
		Title:            "agentctl",
		Width:            1280,
		Height:           820,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 24, G: 24, B: 27, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []any{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
