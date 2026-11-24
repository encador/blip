package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Instance is the on-disk record written by `blip instance up`
// ($XDG_STATE_HOME/blip/instance.json).
type Instance struct {
	URL         string    `json:"url"`
	ContainerID string    `json:"container_id"`
	Backend     string    `json:"backend"`
	Version     string    `json:"version"`
	StartedAt   time.Time `json:"started_at"`
}

// Load reads the instance record from path. Any unreadable, malformed or
// incomplete file is an error; callers decide what to do with it.
func Load(path string) (Instance, error) {
	var inst Instance
	data, err := os.ReadFile(path)
	if err != nil {
		return Instance{}, fmt.Errorf("state: read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &inst); err != nil {
		return Instance{}, fmt.Errorf("state: parse %s: %w", path, err)
	}
	if inst.URL == "" {
		return Instance{}, fmt.Errorf("state: %s records no url", path)
	}
	return inst, nil
}

// DefaultPath returns the instance record path:
// $XDG_STATE_HOME/blip/instance.json, falling back to
// ~/.local/state/blip/instance.json when XDG_STATE_HOME is unset.
func DefaultPath() (string, error) {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return filepath.Join(dir, "blip", "instance.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("state: locate home directory: %w", err)
	}
	return filepath.Join(home, ".local", "state", "blip", "instance.json"), nil
}
