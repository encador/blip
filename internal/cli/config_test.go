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

// Cases pinned by review 0005 for the task 2 diff. The --url validation
// cases pin the decided contract: a flag that was passed, even empty or
// host-less, is a bad value -> exit 2 invalid_flag; it never falls through
// to env or state.

func TestURLFlagWithoutHostIsInvalidFlag(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=http://", "search", "x")
	if code != 2 {
		t.Fatalf("--url=http://: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}

func TestEmptyURLFlagIsInvalidFlag(t *testing.T) {
	t.Setenv("BLIP_SEARXNG_URL", "http://env.example")
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=", "search", "x")
	if code != 2 {
		t.Fatalf("--url=: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}

func TestBadURLFlagBeatsEnv(t *testing.T) {
	t.Setenv("BLIP_SEARXNG_URL", "http://env.example")
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=garbage", "search", "x")
	if code != 2 {
		t.Fatalf("--url=garbage: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}

func TestDoctorWithoutURLExits4WithHint(t *testing.T) {
	isolateConfigEnv(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "doctor")
	if code != 4 {
		t.Fatalf("doctor without URL: exit code %d, want 4", code)
	}
	errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "no_url" {
		t.Fatalf("error code %q, want %q", errCode, "no_url")
	}
	if !strings.Contains(message, "BLIP_SEARXNG_URL") || !strings.Contains(message, "blip instance up") {
		t.Fatalf("hint does not name both fixes: %q", message)
	}
}

func TestDirectoryStateExits4WithHint(t *testing.T) {
	dir := isolateConfigEnv(t)
	if err := os.MkdirAll(filepath.Join(dir, "blip", "instance.json"), 0o755); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "x")
	if code != 4 {
		t.Fatalf("search with directory state: exit code %d, want 4", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "no_url" {
		t.Fatalf("error code %q, want %q", errCode, "no_url")
	}
}

// Cases pinned by review 0007 for the fix-forward diff.

func TestPortOnlyURLFlagIsInvalidFlag(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=http://:8080", "search", "x")
	if code != 2 {
		t.Fatalf("--url=http://:8080: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}

func TestPathOnlyHTTPSURLFlagIsInvalidFlag(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=https:///q", "search", "x")
	if code != 2 {
		t.Fatalf("--url=https:///q: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}

func TestVersionWinsOverBadURLFlag(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=garbage", "--version")
	if code != 0 {
		t.Fatalf("--url=garbage --version: exit code %d, want 0", code)
	}
	if !strings.Contains(out.String(), "blip dev") {
		t.Fatalf("no version output: %q", out.String())
	}
	if errb.Len() != 0 {
		t.Fatalf("--version wrote to stderr: %q", errb.String())
	}
}

func TestBadURLFlagInvalidAlsoForRead(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=garbage", "read", "http://x")
	if code != 2 {
		t.Fatalf("--url=garbage read: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}

func TestMalformedBracketHostURLFlagIsInvalidFlag(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=http://[::1", "search", "x")
	if code != 2 {
		t.Fatalf("--url=http://[::1: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}

// Cases pinned by review 0009 for the port-only fix.

func TestEmptyBracketedHostURLFlagIsInvalidFlag(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=http://[]:8080", "search", "x")
	if code != 2 {
		t.Fatalf("--url=http://[]:8080: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}

func TestUserinfoOnlyURLFlagIsInvalidFlag(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=http://user@:8080", "search", "x")
	if code != 2 {
		t.Fatalf("--url=http://user@:8080: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}
