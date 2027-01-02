package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	manager := NewManager(path)

	want := State{Window: Window{X: 40, Y: 60, Width: 1200, Height: 800, Maximised: true}}
	if err := manager.Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := manager.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != want {
		t.Fatalf("Load = %+v, want %+v", got, want)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("mode = %o, want 600", perm)
	}
}

func TestLoadMissingFileReturnsZeroState(t *testing.T) {
	manager := NewManager(filepath.Join(t.TempDir(), "state.json"))
	got, err := manager.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != (State{}) {
		t.Fatalf("Load = %+v, want zero state", got)
	}
}

func TestLoadCorruptFileReturnsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := NewManager(path).Load()
	if err == nil {
		t.Fatal("Load: want error for corrupt file")
	}
	if got != (State{}) {
		t.Fatalf("Load = %+v, want zero state with error", got)
	}
}

func TestSaveLeavesNoTempFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	manager := NewManager(path)
	if err := manager.Save(State{Window: Window{Width: 900, Height: 600}}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := manager.Save(State{Window: Window{Width: 1000, Height: 700, Maximised: true}}); err != nil {
		t.Fatalf("second Save: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "state.json" {
		var names []string
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		t.Fatalf("dir entries = %v, want only state.json", names)
	}

	got, err := manager.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.Window.Width != 1000 || !got.Window.Maximised {
		t.Fatalf("Load = %+v, want the second save", got)
	}
}
