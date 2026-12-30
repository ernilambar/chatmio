package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	details := readAppDetails()
	app := NewApp()

	wailsApp := application.New(application.Options{
		Name:        details.Name,
		Description: details.Description,
		Services: []application.Service{
			application.NewService(app),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	app.wails = wailsApp

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            details.Name,
		Width:            1200,
		Height:           800,
		MinWidth:         900,
		MinHeight:        600,
		StartState:       application.WindowStateMaximised,
		BackgroundColour: application.NewRGBA(15, 17, 21, 255),
		URL:              "/",
	})
	wailsApp.Menu.SetApplicationMenu(applicationMenu(app))

	if err := wailsApp.Run(); err != nil {
		log.Fatal("wails: ", err)
	}
}
