// Package state manages the local JSON file for volatile runtime state.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Window is the window geometry restored at startup. X, Y, Width and Height
// are the last normal (not maximised, not fullscreen) bounds.
type Window struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Maximised bool `json:"maximised"`
}

// State is the persisted runtime state.
type State struct {
	Window Window `json:"window"`
}

// Manager loads and stores a State at a fixed path.
type Manager struct {
	path string
}

// NewManager returns a Manager for the state file at path.
func NewManager(path string) *Manager {
	return &Manager{path: path}
}

// Path returns the state file path.
func (m *Manager) Path() string {
	return m.path
}

// Load reads the state file. A missing file returns the zero state without an
// error.
func (m *Manager) Load() (State, error) {
	data, err := os.ReadFile(m.path)
	if errors.Is(err, os.ErrNotExist) {
		return State{}, nil
	}
	if err != nil {
		return State{}, fmt.Errorf("state: read %s: %w", m.path, err)
	}

	var st State
	if err := json.Unmarshal(data, &st); err != nil {
		return State{}, fmt.Errorf("state: parse %s: %w", m.path, err)
	}
	return st, nil
}

// Save writes the state atomically.
func (m *Manager) Save(st State) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("state: encode: %w", err)
	}

	dir := filepath.Dir(m.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("state: create dir: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".state-*.json")
	if err != nil {
		return fmt.Errorf("state: create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return fmt.Errorf("state: write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("state: close: %w", err)
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		return fmt.Errorf("state: chmod: %w", err)
	}
	if err := os.Rename(tmpName, m.path); err != nil {
		return fmt.Errorf("state: replace: %w", err)
	}
	return nil
}
