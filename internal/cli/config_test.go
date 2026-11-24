package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isolateConfigEnv clears the instance-URL environment variables and points
// XDG_STATE_HOME at a per-test directory with no instance.json.
func isolateConfigEnv(t *testing.T) string {
	t.Helper()
	t.Setenv("BLIP_SEARXNG_URL", "")
	t.Setenv("SEARXNG_URL", "")
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	return dir
}

// TestSearchWithoutURLExits4WithHint pins the durable M1 wiring: a command
// that needs an instance, run with nothing configured, exits 4 with the
// hint naming both fixes, as a single-line JSON error.
func TestSearchWithoutURLExits4WithHint(t *testing.T) {
	isolateConfigEnv(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "x")
	if code != 4 {
		t.Fatalf("search without URL: exit code %d, want 4", code)
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("JSON-mode stderr must be single-line: %q", errb.String())
	}
	errCode, message := decodeErr(t, line)
	if errCode != "no_url" {
		t.Fatalf("error code %q, want %q", errCode, "no_url")
	}
	if !strings.Contains(message, "BLIP_SEARXNG_URL") {
		t.Fatalf("hint does not name BLIP_SEARXNG_URL: %q", message)
	}
	if !strings.Contains(message, "blip instance up") {
		t.Fatalf("hint does not name 'blip instance up': %q", message)
	}
}

// A state file that exists but is malformed must not turn the no-URL hint
// into a different error: resolution ignores it and stays exit 4.
func TestSearchWithMalformedStateExits4WithHint(t *testing.T) {
	dir := isolateConfigEnv(t)
	if err := os.MkdirAll(filepath.Join(dir, "blip"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "blip", "instance.json"), []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "x")
	if code != 4 {
		t.Fatalf("search with malformed state: exit code %d, want 4", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "no_url" {
		t.Fatalf("error code %q, want %q", errCode, "no_url")
	}
}
