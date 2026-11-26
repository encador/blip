package state_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

// Save's contract (architect job 0123 task 3): the five-key record written
// atomically — a temp file in the same directory plus a rename — at 0600,
// with the parent directory created.

// saveRecord is the five-key record the Save cases round-trip.
func saveRecord() state.Instance {
	return state.Instance{
		URL:         "http://127.0.0.1:41053",
		ContainerID: "fake-1",
		Backend:     "fake",
		Version:     "docker.io/searxng/searxng:2026.11.23-a7163d091",
		StartedAt:   time.Date(2026, 11, 26, 9, 30, 0, 0, time.UTC),
	}
}

func TestSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "instance.json")
	want := saveRecord()
	if err := state.Save(path, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := state.Load(path)
	if err != nil {
		t.Fatalf("Load after Save: %v", err)
	}
	if got.URL != want.URL {
		t.Fatalf("URL %q, want %q", got.URL, want.URL)
	}
	if got.ContainerID != want.ContainerID {
		t.Fatalf("ContainerID %q, want %q", got.ContainerID, want.ContainerID)
	}
	if got.Backend != want.Backend {
		t.Fatalf("Backend %q, want %q", got.Backend, want.Backend)
	}
	if got.Version != want.Version {
		t.Fatalf("Version %q, want %q", got.Version, want.Version)
	}
	if !got.StartedAt.Equal(want.StartedAt) {
		t.Fatalf("StartedAt %v, want %v", got.StartedAt, want.StartedAt)
	}
}

func TestSaveMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "instance.json")
	if err := state.Save(path, saveRecord()); err != nil {
		t.Fatalf("Save: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("mode %o, want 0600", got)
	}
}

func TestSaveAtomicOverwrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "instance.json")
	old := `{"url":"http://127.0.0.1:1","container_id":"an-old-container-id-that-is-longer","backend":"docker","version":"old","started_at":"2026-11-20T00:00:00Z"}`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	want := saveRecord()
	if err := state.Save(path, want); err != nil {
		t.Fatalf("Save over an existing file: %v", err)
	}

	// The content is the new record, not a mixture: it decodes to the new
	// five keys and carries no fragment of the old body.
	got, err := state.Load(path)
	if err != nil {
		t.Fatalf("Load after overwrite: %v", err)
	}
	if got.ContainerID != want.ContainerID || got.URL != want.URL || got.Version != want.Version {
		t.Fatalf("overwritten record %+v, want %+v", got, want)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "an-old-container-id-that-is-longer") {
		t.Fatalf("old bytes survived the overwrite: %q", body)
	}
	var decoded state.Instance
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatalf("the file is not one JSON record: %q: %v", body, err)
	}
	if _, err := state.Load(path); err != nil {
		t.Fatalf("Load of the overwritten file: %v", err)
	}

	// Atomic in practice: the temp file is renamed away, so the directory
	// holds the target alone.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if len(names) != 1 || names[0] != "instance.json" {
		t.Fatalf("directory entries %v, want [instance.json]", names)
	}
}

func TestSaveCreatesParentDirectories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "blip", "instance.json")
	if err := state.Save(path, saveRecord()); err != nil {
		t.Fatalf("Save into a missing directory: %v", err)
	}
	if _, err := state.Load(path); err != nil {
		t.Fatalf("Load after Save: %v", err)
	}
}
