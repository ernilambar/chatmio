package main

import (
	_ "embed"
	"encoding/base64"
	"log"
	"strings"

	"gopkg.in/yaml.v3"
)

// aboutEvent tells the frontend to open the About dialog.
const aboutEvent = "app:about"

// docsURL and issuesURL back the About dialog and the Help menu.
const (
	docsURL   = "https://github.com/ernilambar/chatmio#readme"
	issuesURL = "https://github.com/ernilambar/chatmio/issues"
)

//go:embed build/config.yml
var wailsConfig []byte

//go:embed build/appicon.svg
var appIconSVG []byte

// AboutInfo is the content of the About dialog. Values come from
// build/config.yml, the same file the bundle metadata mirrors (see
// build/darwin/Info.plist), so the version shown in the app always matches the
// bundle.
type AboutInfo struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Copyright   string `json:"copyright"`
	Icon        string `json:"icon"`
	DocsURL     string `json:"docsUrl"`
	IssuesURL   string `json:"issuesUrl"`
}

type appDetails struct {
	Slug        string // bundle identifier suffix: data directory name
	Name        string
	Version     string
	Description string
	Copyright   string
}

func readAppDetails() appDetails {
	var cfg struct {
		Info struct {
			ProductName       string `yaml:"productName"`
			ProductIdentifier string `yaml:"productIdentifier"`
			Version           string `yaml:"version"`
			Description       string `yaml:"description"`
			Comments          string `yaml:"comments"`
			Copyright         string `yaml:"copyright"`
		} `yaml:"info"`
	}
	_ = yaml.Unmarshal(wailsConfig, &cfg)

	details := appDetails{
		Slug:        identifierSlug(cfg.Info.ProductIdentifier),
		Name:        strings.TrimSpace(cfg.Info.ProductName),
		Version:     strings.TrimSpace(cfg.Info.Version),
		Description: strings.TrimSpace(cfg.Info.Description),
		Copyright:   strings.TrimSpace(cfg.Info.Copyright),
	}
	if details.Description == "" {
		details.Description = strings.TrimSpace(cfg.Info.Comments)
	}
	if details.Name == "" {
		details.Name = details.Slug
	}
	if details.Slug == "" {
		details.Slug = strings.ToLower(details.Name)
	}
	if details.Version == "" {
		details.Version = "dev"
	}
	return details
}

// identifierSlug returns the final segment of a reverse-DNS bundle identifier
// (net.nilambar.chatmio -> chatmio), keeping the existing data directory.
func identifierSlug(identifier string) string {
	identifier = strings.TrimSpace(identifier)
	if idx := strings.LastIndex(identifier, "."); idx >= 0 {
		return identifier[idx+1:]
	}
	return identifier
}

// GetAboutInfo returns the About dialog content for the frontend.
func (a *App) GetAboutInfo() AboutInfo {
	details := readAppDetails()
	return AboutInfo{
		Title:       details.Name,
		Version:     details.Version,
		Description: details.Description,
		Copyright:   details.Copyright,
		Icon:        "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(appIconSVG),
		DocsURL:     docsURL,
		IssuesURL:   issuesURL,
	}
}

// openAbout asks the frontend to show the About dialog.
func (a *App) openAbout() {
	a.emit(aboutEvent)
}

// openURL opens a documentation or support link in the system browser.
func (a *App) openURL(url string) {
	if a.wails == nil {
		return
	}
	if err := a.wails.Browser.OpenURL(url); err != nil {
		log.Printf("app: open url: %v", err)
	}
}
