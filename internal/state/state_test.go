package state_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/encador/blip/internal/state"
)

func TestLoadValid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "instance.json")
	body := `{"url":"http://127.0.0.1:41053","container_id":"abc123","backend":"docker","version":"2026.11.17","started_at":"2026-11-23T19:04:05Z"}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	inst, err := state.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if inst.URL != "http://127.0.0.1:41053" {
		t.Fatalf("URL %q", inst.URL)
	}
	if inst.ContainerID != "abc123" {
		t.Fatalf("ContainerID %q", inst.ContainerID)
	}
	if inst.Backend != "docker" {
		t.Fatalf("Backend %q", inst.Backend)
	}
	if inst.Version != "2026.11.17" {
		t.Fatalf("Version %q", inst.Version)
	}
	want := time.Date(2026, 11, 23, 19, 4, 5, 0, time.UTC)
	if !inst.StartedAt.Equal(want) {
		t.Fatalf("StartedAt %v, want %v", inst.StartedAt, want)
	}
}

func TestLoadMalformed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "instance.json")
	if err := os.WriteFile(path, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := state.Load(path); err == nil {
		t.Fatal("malformed file must be an error")
	}
}

func TestLoadMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "instance.json")
	if _, err := state.Load(path); err == nil {
		t.Fatal("missing file must be an error")
	}
}

func TestLoadEmptyURL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "instance.json")
	if err := os.WriteFile(path, []byte(`{"url":""}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := state.Load(path); err == nil {
		t.Fatal("empty URL must be an error")
	}
}
