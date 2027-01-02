package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/ernilambar/chatmio/pkg/state"
)

//go:embed all:frontend/dist
var assets embed.FS

// windowOptions builds the window options, restoring saved geometry when there
// is any. Saved bounds always start normal: pairing WindowXY with
// WindowStateMaximised maximises first and then shifts the zoomed frame off
// its origin.
func windowOptions(title string, saved state.Window) application.WebviewWindowOptions {
	opts := application.WebviewWindowOptions{
		Title:            title,
		Width:            defaultWindowWidth,
		Height:           defaultWindowHeight,
		MinWidth:         minWindowWidth,
		MinHeight:        minWindowHeight,
		StartState:       application.WindowStateMaximised,
		BackgroundColour: application.NewRGBA(15, 17, 21, 255),
		URL:              "/",
	}
	if saved.Width > 0 && saved.Height > 0 {
		opts.Width = max(saved.Width, minWindowWidth)
		opts.Height = max(saved.Height, minWindowHeight)
		opts.InitialPosition = application.WindowXY
		opts.X = saved.X
		opts.Y = saved.Y
		opts.StartState = application.WindowStateNormal
	}
	return opts
}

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

	saved := app.savedWindow()
	win := wailsApp.Window.NewWithOptions(windowOptions(details.Name, saved))
	app.win = win

	// Wails maps both zoom directions to the same maximise event on macOS, so
	// every event only resets the debounce timer and the live window state
	// decides what to store when it fires.
	schedule := func(*application.WindowEvent) { app.scheduleWindowCapture() }
	win.OnWindowEvent(events.Common.WindowDidMove, schedule)
	win.OnWindowEvent(events.Common.WindowDidResize, schedule)
	win.OnWindowEvent(events.Common.WindowMaximise, schedule)
	win.OnWindowEvent(events.Common.WindowUnMaximise, schedule)
	win.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		app.flushWindowState()
	})

	if saved.Width > 0 && saved.Height > 0 {
		wailsApp.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
			app.restoreWindow()
		})
	}

	wailsApp.Menu.SetApplicationMenu(applicationMenu(app))

	if err := wailsApp.Run(); err != nil {
		log.Fatal("wails: ", err)
	}
}
