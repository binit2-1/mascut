// Command mascut-gui is the small desktop companion to the mascut CLI: theme
// and caption pickers and the lessons review screen. Preview and timeline
// editing stay in HyperFrames Studio.
package main

import (
	"embed"
	"github.com/wrenlyte/mascut/internal/envfile"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	envfile.LoadDefaults() // API keys from ./.env and ~/.config/mascut/.env
	app := NewApp()
	r, g, b := app.svc.Background()
	err := wails.Run(&options.App{
		Title:            "Mascut",
		Width:            1100,
		Height:           720,
		MinWidth:         860,
		MinHeight:        560,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: r, G: g, B: b, A: 255}, // saved app theme
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
