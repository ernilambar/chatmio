package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/ernilambar/chatmio/pkg/config"
	"github.com/ernilambar/chatmio/pkg/db"
	"github.com/ernilambar/chatmio/pkg/state"
)

func TestTestConnectionReportsModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			t.Errorf("path = %q, want /models", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sk-test" {
			t.Errorf("authorization = %q", got)
		}
		fmt.Fprint(w, `{"data":[{"id":"model-a"},{"id":"model-b"}]}`)
	}))
	defer server.Close()

	app := &App{}
	got, err := app.TestConnection(server.URL, "sk-test", "model-a")
	if err != nil {
		t.Fatalf("TestConnection: %v", err)
	}
	if !strings.Contains(got, "model-a is available") {
		t.Fatalf("message = %q, want model-a available", got)
	}

	got, err = app.TestConnection(server.URL, "sk-test", "model-z")
	if err != nil {
		t.Fatalf("TestConnection unknown model: %v", err)
	}
	if !strings.Contains(got, "does not list model-z") {
		t.Fatalf("message = %q, want unknown model note", got)
	}
}

func TestOpenCodeSessionHeaders(t *testing.T) {
	const session = "123e4567-e89b-12d3-a456-426614174000"
	for _, baseURL := range []string{
		"https://opencode.ai/inference/go/v1",
		"https://opencode.ai/zen/go/v1",
		"https://opencode.ai/zen/v1",
		"https://console.opencode.ai/v1",
	} {
		if got := openCodeSessionHeaders(baseURL, session)["x-opencode-session"]; got != session {
			t.Errorf("%s: session = %q, want %q", baseURL, got, session)
		}
	}
	for _, baseURL := range []string{
		"https://api.openai.com/v1",
		"https://notopencode.ai/v1",
		"https://opencode.ai.evil.test/v1",
		"",
	} {
		if got := openCodeSessionHeaders(baseURL, session); got != nil {
			t.Errorf("%s: headers = %v, want nil", baseURL, got)
		}
	}
	if got := openCodeSessionHeaders("https://opencode.ai/inference/go/v1", ""); got != nil {
		t.Errorf("headers = %v, want nil for empty session", got)
	}
}

func TestTestConnectionReportsProviderError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"error":{"message":"Incorrect API key provided"}}`)
	}))
	defer server.Close()

	_, err := (&App{}).TestConnection(server.URL, "bad", "model-a")
	if err == nil || !strings.Contains(err.Error(), "Incorrect API key provided") {
		t.Fatalf("err = %v, want provider message", err)
	}
}

func TestTestConnectionFallsBackToCompletion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/models":
			http.NotFound(w, r)
		case "/chat/completions":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request: %v", err)
			}
			if body["model"] != "model-a" {
				t.Errorf("model = %v, want model-a", body["model"])
			}
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\ndata: [DONE]\n\n")
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	got, err := (&App{}).TestConnection(server.URL+"/", "key", "model-a")
	if err != nil {
		t.Fatalf("TestConnection: %v", err)
	}
	if got != "Connected." {
		t.Fatalf("message = %q, want Connected.", got)
	}
}

func TestListModelsClassifiesFailures(t *testing.T) {
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status != http.StatusOK {
			w.WriteHeader(status)
			fmt.Fprint(w, `{"error":{"message":"Incorrect API key provided"}}`)
			return
		}
		fmt.Fprint(w, `{"data":[{"id":"model-a"}]}`)
	}))
	defer server.Close()
	app := &App{}

	got, err := app.ListModels(server.URL, "key")
	if err != nil || !got.Listed || len(got.Models) != 1 {
		t.Fatalf("ListModels = %+v, %v; want one listed model", got, err)
	}

	status = http.StatusNotFound
	got, err = app.ListModels(server.URL, "key")
	if err != nil || got.Listed || got.Models == nil {
		t.Fatalf("ListModels on 404 = %+v, %v; want unlisted, no error", got, err)
	}

	status = http.StatusUnauthorized
	_, err = app.ListModels(server.URL, "bad")
	if err == nil || !strings.HasPrefix(err.Error(), "API key rejected: Incorrect API key provided") {
		t.Fatalf("err = %v, want API key rejection", err)
	}

	server.Close()
	host := strings.TrimPrefix(server.URL, "http://")
	_, err = app.ListModels(server.URL, "key")
	if err == nil || err.Error() != host+" refused the connection. Is the server running?" {
		t.Fatalf("err = %v, want refused connection", err)
	}

	// The default client does not trust the test server's certificate.
	tlsServer := httptest.NewTLSServer(http.NotFoundHandler())
	defer tlsServer.Close()
	tlsHost := strings.TrimPrefix(tlsServer.URL, "https://")
	_, err = app.ListModels(tlsServer.URL, "key")
	if err == nil || err.Error() != "Secure connection to "+tlsHost+" failed." {
		t.Fatalf("err = %v, want TLS failure", err)
	}
}

// newSeededApp returns an App wired to a temporary config file and stores, so
// thread creation can be exercised without touching the user's data.
func newSeededApp(t *testing.T, cfg config.Config) *App {
	t.Helper()
	dir := t.TempDir()
	manager := config.NewManager(filepath.Join(dir, "config.json"))
	if err := manager.Save(cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}
	store, err := db.Open(filepath.Join(dir, "chats.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	tempStore, err := db.OpenMemory()
	if err != nil {
		store.Close()
		t.Fatalf("open temporary database: %v", err)
	}
	t.Cleanup(func() {
		store.Close()
		tempStore.Close()
	})
	return &App{
		dataDir:   dir,
		config:    manager,
		store:     store,
		tempStore: tempStore,
		tempIDs:   make(map[string]bool),
	}
}

func TestCreateThreadSeedsWebTools(t *testing.T) {
	cases := []struct {
		name string
		cfg  config.Config
		want bool
	}{
		{
			name: "default config leaves web tools off",
			cfg:  config.Default(),
			want: false,
		},
		{
			name: "enabled with parallel needs no key",
			cfg:  config.Config{WebToolsEnabled: true, SearchProvider: "parallel"},
			want: true,
		},
		{
			name: "enabled with brave key",
			cfg:  config.Config{WebToolsEnabled: true, SearchProvider: "brave", BraveAPIKey: "k"},
			want: true,
		},
		{
			name: "enabled with brave but no key",
			cfg:  config.Config{WebToolsEnabled: true, SearchProvider: "brave"},
			want: false,
		},
		{
			name: "enabled with ollama key",
			cfg:  config.Config{WebToolsEnabled: true, SearchProvider: "ollama", OllamaAPIKey: "k"},
			want: true,
		},
		{
			name: "enabled with ollama but no key",
			cfg:  config.Config{WebToolsEnabled: true, SearchProvider: "ollama"},
			want: false,
		},
		{
			name: "disabled overrides a present key",
			cfg:  config.Config{WebToolsEnabled: false, SearchProvider: "brave", BraveAPIKey: "k"},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := newSeededApp(t, tc.cfg)
			thread, err := app.CreateThread()
			if err != nil {
				t.Fatalf("CreateThread: %v", err)
			}
			if thread.WebTools != tc.want {
				t.Fatalf("returned WebTools = %v, want %v", thread.WebTools, tc.want)
			}

			threads, err := app.ListThreads()
			if err != nil {
				t.Fatalf("ListThreads: %v", err)
			}
			if len(threads) != 1 {
				t.Fatalf("len(threads) = %d, want 1", len(threads))
			}
			if threads[0].WebTools != tc.want {
				t.Fatalf("stored WebTools = %v, want %v", threads[0].WebTools, tc.want)
			}
		})
	}
}

func TestCreateTemporaryThreadSeedsWebTools(t *testing.T) {
	app := newSeededApp(t, config.Config{WebToolsEnabled: true, SearchProvider: "parallel"})
	thread, err := app.CreateTemporaryThread()
	if err != nil {
		t.Fatalf("CreateTemporaryThread: %v", err)
	}
	if !thread.WebTools {
		t.Fatal("WebTools = false, want true for an enabled parallel config")
	}
}

func TestCreateThreadKeepsExistingThreadsUnchanged(t *testing.T) {
	app := newSeededApp(t, config.Default())
	first, err := app.CreateThread()
	if err != nil {
		t.Fatalf("CreateThread: %v", err)
	}
	if first.WebTools {
		t.Fatal("WebTools = true, want false with web tools disabled")
	}

	cfg, err := app.GetConfig()
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	cfg.WebToolsEnabled = true
	cfg.SearchProvider = "parallel"
	if err := app.SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	second, err := app.CreateThread()
	if err != nil {
		t.Fatalf("CreateThread after enabling: %v", err)
	}
	if !second.WebTools {
		t.Fatal("new thread WebTools = false, want true after enabling web tools")
	}

	threads, err := app.ListThreads()
	if err != nil {
		t.Fatalf("ListThreads: %v", err)
	}
	for _, thread := range threads {
		if thread.ID == first.ID && thread.WebTools {
			t.Fatal("existing thread was retroactively enabled, want it left off")
		}
	}
}

func TestNextWindow(t *testing.T) {
	prev := state.Window{X: 10, Y: 20, Width: 1000, Height: 700}
	cases := []struct {
		name       string
		prev       state.Window
		fullscreen bool
		maximised  bool
		want       state.Window
	}{
		{
			name: "normal stores live bounds",
			prev: prev,
			want: state.Window{X: 40, Y: 60, Width: 1200, Height: 800},
		},
		{
			name:      "maximised sets flag and keeps bounds",
			prev:      prev,
			maximised: true,
			want:      state.Window{X: 10, Y: 20, Width: 1000, Height: 700, Maximised: true},
		},
		{
			name:       "fullscreen changes nothing",
			prev:       prev,
			fullscreen: true,
			maximised:  true,
			want:       prev,
		},
		{
			name: "un-maximising clears flag",
			prev: state.Window{X: 10, Y: 20, Width: 1000, Height: 700, Maximised: true},
			want: state.Window{X: 40, Y: 60, Width: 1200, Height: 800},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := nextWindow(tc.prev, tc.fullscreen, tc.maximised, 40, 60, 1200, 800)
			if got != tc.want {
				t.Fatalf("nextWindow = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestWindowVisible(t *testing.T) {
	primary := application.Rect{X: 0, Y: 0, Width: 1440, Height: 900}
	external := application.Rect{X: 1440, Y: 0, Width: 1920, Height: 1080}

	cases := []struct {
		name string
		win  application.Rect
		want bool
	}{
		{
			name: "inside primary work area",
			win:  application.Rect{X: 40, Y: 60, Width: 1200, Height: 800},
			want: true,
		},
		{
			name: "partially overlapping external display",
			win:  application.Rect{X: 1400, Y: 100, Width: 1200, Height: 800},
			want: true,
		},
		{
			name: "disconnected external display",
			win:  application.Rect{X: 4000, Y: 100, Width: 1200, Height: 800},
			want: false,
		},
		{
			name: "negative coordinates off screen",
			win:  application.Rect{X: -4000, Y: -3000, Width: 1200, Height: 800},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := windowVisible(tc.win, []application.Rect{primary, external}); got != tc.want {
				t.Fatalf("windowVisible = %v, want %v", got, tc.want)
			}
		})
	}

	if !windowVisible(application.Rect{X: -4000, Y: -3000, Width: 1200, Height: 800}, nil) {
		t.Fatal("windowVisible with no screens = false, want true before the screen list is ready")
	}
}

func TestWindowOptionsRestore(t *testing.T) {
	fresh := windowOptions("Chatmio", state.Window{})
	if fresh.Width != 1200 || fresh.Height != 800 || fresh.StartState != application.WindowStateMaximised {
		t.Fatalf("fresh options = %+v, want 1200x800 maximised", fresh)
	}
	if fresh.InitialPosition != application.WindowCentered {
		t.Fatalf("fresh InitialPosition = %v, want centered", fresh.InitialPosition)
	}

	saved := windowOptions("Chatmio", state.Window{X: 40, Y: 60, Width: 500, Height: 400, Maximised: true})
	if saved.Width != 900 || saved.Height != 600 {
		t.Fatalf("saved size = %dx%d, want clamped to 900x600", saved.Width, saved.Height)
	}
	if saved.InitialPosition != application.WindowXY || saved.X != 40 || saved.Y != 60 {
		t.Fatalf("saved position = %v (%d,%d), want XY (40,60)", saved.InitialPosition, saved.X, saved.Y)
	}
	if saved.StartState != application.WindowStateNormal {
		t.Fatalf("saved StartState = %v, want normal", saved.StartState)
	}
}

func TestSaveConfigRejectsNonHTTPBaseURL(t *testing.T) {
	app := &App{}
	for _, raw := range []string{"file:///etc/passwd", "ftp://example.com", "example.com/v1", "http://"} {
		if err := app.SaveConfig(config.Config{BaseURL: raw}); err == nil {
			t.Errorf("SaveConfig(%q): want error", raw)
		}
	}
}

// plistValues extracts the top-level string values of an XML plist.
func plistValues(t *testing.T, path string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	values := map[string]string{}
	inDict := false
	key := ""
	for {
		token, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		switch value := token.(type) {
		case xml.StartElement:
			switch value.Name.Local {
			case "dict":
				inDict = true
			case "key":
				var name string
				if err := dec.DecodeElement(&name, &value); err != nil {
					t.Fatalf("parse %s: %v", path, err)
				}
				key = name
			case "string":
				var text string
				if err := dec.DecodeElement(&text, &value); err != nil {
					t.Fatalf("parse %s: %v", path, err)
				}
				if inDict && key != "" {
					values[key] = text
					key = ""
				}
			}
		case xml.EndElement:
			if value.Name.Local == "dict" {
				inDict = false
			}
		}
	}
	return values
}

// TestAppDetailsMatchBundleMetadata keeps build/config.yml and the committed
// Info.plist files in sync, so the in-app About dialog and the bundle report the
// same identity.
func TestAppDetailsMatchBundleMetadata(t *testing.T) {
	details := readAppDetails()
	if details.Slug != "chatmio" {
		t.Fatalf("Slug = %q, want chatmio to keep the existing data directory", details.Slug)
	}
	if details.Name == "" || details.Version == "" || details.Version == "dev" {
		t.Fatalf("details = %+v, want name and version from build/config.yml", details)
	}

	for _, tc := range []struct {
		file       string
		identifier string
	}{
		{file: "Info.plist", identifier: "net.nilambar.chatmio"},
		{file: "Info.dev.plist", identifier: "net.nilambar.chatmio.dev"},
	} {
		values := plistValues(t, filepath.Join("build", "darwin", tc.file))
		if got := values["CFBundleName"]; got != details.Name {
			t.Errorf("%s CFBundleName = %q, want %q", tc.file, got, details.Name)
		}
		if got := values["CFBundleExecutable"]; got != details.Slug {
			t.Errorf("%s CFBundleExecutable = %q, want %q", tc.file, got, details.Slug)
		}
		if got := values["CFBundleIdentifier"]; got != tc.identifier {
			t.Errorf("%s CFBundleIdentifier = %q, want %q", tc.file, got, tc.identifier)
		}
		for _, key := range []string{"CFBundleVersion", "CFBundleShortVersionString"} {
			if got := values[key]; got != details.Version {
				t.Errorf("%s %s = %q, want %q", tc.file, key, got, details.Version)
			}
		}
		if got := values["LSMinimumSystemVersion"]; got != "15.0" {
			t.Errorf("%s LSMinimumSystemVersion = %q, want 15.0", tc.file, got)
		}
	}
}
