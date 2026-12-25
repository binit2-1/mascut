// Command mascut-gui is Mascut's desktop editor: projects, a live preview
// with Mascut's own renderer, captions, export and app settings.
package main

import (
	"embed"
	"github.com/wrenlyte/mascut/internal/envfile"
	"github.com/wrenlyte/mascut/internal/run"
	"log"
	"net/http"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

func main() {
	envfile.LoadDefaults() // API keys from ./.env and ~/.config/mascut/.env
	run.Scratch()
	app := NewApp()
	r, g, b := app.svc.Background()
	err := wails.Run(&options.App{
		Title:       "Mascut",
		Width:       1100,
		Height:      720,
		MinWidth:    860,
		MinHeight:   560,
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
		AssetServer: &assetserver.Options{
			Assets: assets,
			// /studio/... is the editor's preview bundle, served by Go before
			// the frontend assets (or the Vite dev server) see the request.
			Middleware: func(next http.Handler) http.Handler {
				studio := app.svc.Handler()
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if strings.HasPrefix(r.URL.Path, "/studio/") {
						studio.ServeHTTP(w, r)
						return
					}
					next.ServeHTTP(w, r)
				})
			},
		},
		BackgroundColour: &options.RGBA{R: r, G: g, B: b, A: 255}, // saved app theme
		Linux:            &linux.Options{Icon: icon},              // the window on X11; elsewhere it comes from the desktop file
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
