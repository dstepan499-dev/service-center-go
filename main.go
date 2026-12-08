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
	if os.Getenv("WAILS_DEV_ALLOWED_HOSTS") == "" {
		os.Setenv("WAILS_DEV_ALLOWED_HOSTS", "wails.localhost")
	}
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "ИС Сервисный центр",
		Width:     1280,
		Height:    820,
		MinWidth:  900,
		MinHeight: 640,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 250, G: 251, B: 248, A: 255},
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
