package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Wails Windows WebView uses this local hostname in development.
	// Trust only that exact hostname; never disable the dev-server host guard.
	if os.Getenv("WAILS_DEV_ALLOWED_HOSTS") == "" {
		os.Setenv("WAILS_DEV_ALLOWED_HOSTS", "wails.localhost")
	}
	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title:     "fixflow — ИС Сервисный центр",
		Width:     1280,
		Height:    820,
		MinWidth:  900,
		MinHeight: 640,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
