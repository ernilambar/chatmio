package main

import "github.com/wailsapp/wails/v3/pkg/application"

// applicationMenu builds the macOS menu bar. The app menu carries About,
// which opens the in-app dialog instead of the system alert, plus the standard
// Hide and Quit shortcuts.
func applicationMenu(app *App) *application.Menu {
	name := readAppDetails().Name

	appMenu := application.NewMenu()
	appMenu.Add("About " + name).OnClick(func(*application.Context) { app.openAbout() })
	appMenu.AddSeparator()
	appMenu.Add("Hide " + name).SetAccelerator("CmdOrCtrl+h").OnClick(func(*application.Context) { app.hide() })
	appMenu.AddSeparator()
	appMenu.Add("Quit " + name).SetAccelerator("CmdOrCtrl+q").OnClick(func(*application.Context) { app.quit() })

	// The Help menu carries the documentation and issue tracker links so they
	// stay reachable when the About dialog or the README is not at hand.
	helpMenu := application.NewMenu()
	helpMenu.Add("Documentation").OnClick(func(*application.Context) { app.openURL(docsURL) })
	helpMenu.Add("Report an Issue").OnClick(func(*application.Context) { app.openURL(issuesURL) })

	return application.NewMenuFromItems(
		application.NewSubmenu(name, appMenu),
		application.NewEditMenu(),
		application.NewWindowMenu(),
		application.NewSubmenu("Help", helpMenu),
	)
}
