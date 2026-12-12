package state_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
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

// DefaultPath is the fixed account-home location for the current UID. The
// environment variables that used to select it are decoys here: HOME and every
// XDG/TMP variable name a different directory, and the account-home seam is the
// only source.
func TestDefaultPathUsesAccountHome(t *testing.T) {
	home := t.TempDir()
	other := t.TempDir()
	for _, name := range []string{"HOME", "XDG_STATE_HOME", "XDG_RUNTIME_DIR", "TMPDIR"} {
		t.Setenv(name, other)
	}
	old := state.LookupAccountHome
	state.LookupAccountHome = func(uid string) (string, error) {
		if uid != strconv.Itoa(os.Getuid()) {
			t.Fatalf("account lookup uid %q, want %q", uid, strconv.Itoa(os.Getuid()))
		}
		return home, nil
	}
	t.Cleanup(func() { state.LookupAccountHome = old })

	path, err := state.DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath: %v", err)
	}
	want := filepath.Join(home, ".local", "state", "blip", "instance.json")
	if path != want {
		t.Fatalf("DefaultPath %q, want %q", path, want)
	}
	if strings.Contains(path, other) {
		t.Fatalf("DefaultPath %q selected an environment directory", path)
	}
}

// An account lookup failure is an error; there is no environment fallback and
// no guessed home.
func TestDefaultPathAccountLookupFailure(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	old := state.LookupAccountHome
	state.LookupAccountHome = func(string) (string, error) {
		return "", errors.New("account lookup failed")
	}
	t.Cleanup(func() { state.LookupAccountHome = old })

	path, err := state.DefaultPath()
	if err == nil {
		t.Fatalf("DefaultPath returned %q with nil error, want an account-lookup error", path)
	}
	if !strings.Contains(err.Error(), "account lookup failed") {
		t.Fatalf("DefaultPath error %q does not carry the lookup failure", err)
	}
	if path != "" {
		t.Fatalf("DefaultPath returned environment path %q after a lookup failure", path)
	}
}

// The Task 2 proxy source fields are part of the record contract: only the
// selected file path (absolute, lexically cleaned) or the single validated
// URL is recorded, and a Save/Load round trip preserves it. The test reads the
// serialized object as raw JSON so it does not depend on the Go field shape.
func TestSavePreservesProxySource(t *testing.T) {
	cases := []struct {
		name  string
		field string
		value string
	}{
		{name: "proxy file", field: "proxy_file", value: "/var/tmp/blip/pool.txt"},
		{name: "proxy url", field: "proxy_url", value: "socks5://127.0.0.1:1080"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			valueJSON, err := json.Marshal(tc.value)
			if err != nil {
				t.Fatal(err)
			}
			body := `{"url":"http://127.0.0.1:41053","container_id":"fake-1","backend":"fake","version":"ref","started_at":"2026-11-26T09:30:00Z",` +
				`"` + tc.field + `":` + string(valueJSON) + `}`
			path := filepath.Join(t.TempDir(), "instance.json")
			if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			inst, err := state.Load(path)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			saved := filepath.Join(t.TempDir(), "saved.json")
			if err := state.Save(saved, inst); err != nil {
				t.Fatalf("Save: %v", err)
			}
			data, err := os.ReadFile(saved)
			if err != nil {
				t.Fatal(err)
			}
			var raw map[string]json.RawMessage
			if err := json.Unmarshal(data, &raw); err != nil {
				t.Fatalf("saved record is not JSON: %q: %v", data, err)
			}
			got, present := raw[tc.field]
			if !present {
				t.Fatalf("saved record omits %s: %s", tc.field, data)
			}
			if string(got) != string(valueJSON) {
				t.Fatalf("saved %s = %s, want %s", tc.field, got, valueJSON)
			}
			for _, other := range []string{"proxy_file", "proxy_url"} {
				if other == tc.field {
					continue
				}
				if _, present := raw[other]; present {
					t.Fatalf("saved record carries both proxy sources, including %s: %s", other, data)
				}
			}
		})
	}
}

func TestSaveNoProxyOmitsSourceFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "instance.json")
	if err := state.Save(path, saveRecord()); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("saved record is not JSON: %q: %v", data, err)
	}
	for _, field := range []string{"proxy_file", "proxy_url"} {
		if _, present := raw[field]; present {
			t.Fatalf("no-proxy record carries %s: %s", field, data)
		}
	}
}
