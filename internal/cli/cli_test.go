package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/encador/blip/internal/cli"
)

func runCLI(t *testing.T, stdout, stderr io.Writer, args ...string) int {
	t.Helper()
	return cli.Run(context.Background(), args, stdout, stderr)
}

// decodeErr parses a single-line JSON error object as emitted on stderr in
// JSON mode: {"error":{"code":"…","message":"…"}}.
func decodeErr(t *testing.T, line string) (code, message string) {
	t.Helper()
	var e struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(line), &e); err != nil {
		t.Fatalf("stderr is not a JSON error object: %q: %v", line, err)
	}
	return e.Error.Code, e.Error.Message
}

func TestVersionPrintsBuildInfo(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--version")
	if code != 0 {
		t.Fatalf("--version: exit code %d, want 0", code)
	}
	want := "blip dev\ncommit dev\ndate dev\n"
	if out.String() != want {
		t.Fatalf("--version output %q, want %q", out.String(), want)
	}
	if errb.Len() != 0 {
		t.Fatalf("--version wrote to stderr: %q", errb.String())
	}
}

func TestHelpIsAlwaysTextWhenPiped(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--help")
	if code != 0 {
		t.Fatalf("--help: exit code %d, want 0", code)
	}
	text := out.String()
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		t.Fatalf("--help emitted JSON when piped; it is always text: %q", text)
	}
	for _, cmd := range []string{"search", "read", "doctor", "instance up", "instance down"} {
		if !strings.Contains(text, cmd) {
			t.Fatalf("--help does not mention %q: %q", cmd, text)
		}
	}
	if errb.Len() != 0 {
		t.Fatalf("--help wrote to stderr: %q", errb.String())
	}
}

func TestUnknownCommandExits2JSONError(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "frobnicate")
	if code != 2 {
		t.Fatalf("unknown command: exit code %d, want 2", code)
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("JSON-mode stderr must be single-line: %q", errb.String())
	}
	code2, message := decodeErr(t, line)
	if code2 != "unknown_command" {
		t.Fatalf("error code %q, want %q", code2, "unknown_command")
	}
	if !strings.Contains(message, "frobnicate") {
		t.Fatalf("error message %q does not name the command", message)
	}
}

func TestUnknownFlagExits2(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--bogus")
	if code != 2 {
		t.Fatalf("unknown flag: exit code %d, want 2", code)
	}
	if strings.TrimSpace(errb.String()) == "" {
		t.Fatal("unknown flag: no message on stderr")
	}
}

// Pinned by job 0032: the output encoding no longer depends on stdout.
// A character device gets the same single-line JSON error object as a
// pipe; there is no human mode.
func TestCharDeviceErrorIsJSON(t *testing.T) {
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("open %s: %v", os.DevNull, err)
	}
	defer devnull.Close()
	var errb bytes.Buffer
	code := runCLI(t, devnull, &errb, "frobnicate")
	if code != 2 {
		t.Fatalf("unknown command (char-device stdout): exit code %d, want 2", code)
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("stderr must be single-line: %q", errb.String())
	}
	errCode, _ := decodeErr(t, line)
	if errCode != "unknown_command" {
		t.Fatalf("char-device stdout: error code %q, want the JSON object with unknown_command", errCode)
	}
}

func TestJSONModeForRegularFile(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatalf("create temp stdout: %v", err)
	}
	defer f.Close()
	var errb bytes.Buffer
	code := runCLI(t, f, &errb, "frobnicate")
	if code != 2 {
		t.Fatalf("unknown command (regular-file stdout): exit code %d, want 2", code)
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("JSON-mode stderr must be single-line: %q", errb.String())
	}
	errCode, _ := decodeErr(t, line)
	if errCode != "unknown_command" {
		t.Fatalf("error code %q, want %q", errCode, "unknown_command")
	}
}

// Cases pinned by review 0003 for the task 1 diff.

func TestHelpWinsOverVersion(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--help", "--version")
	if code != 0 {
		t.Fatalf("--help --version: exit code %d, want 0", code)
	}
	text := out.String()
	if !strings.Contains(text, "search") {
		t.Fatalf("--help --version did not print usage: %q", text)
	}
	if strings.Contains(text, "commit dev") {
		t.Fatalf("--version output won over --help: %q", text)
	}
	if errb.Len() != 0 {
		t.Fatalf("--help --version wrote to stderr: %q", errb.String())
	}
}

func TestFlagWithoutValueExits2(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url")
	if code != 2 {
		t.Fatalf("--url without value: exit code %d, want 2", code)
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("JSON-mode stderr must be single-line: %q", errb.String())
	}
	errCode, _ := decodeErr(t, line)
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}

func TestUnknownFlagErrorShape(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--bogus")
	if code != 2 {
		t.Fatalf("unknown flag: exit code %d, want 2", code)
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("JSON-mode stderr must be single-line: %q", errb.String())
	}
	errCode, _ := decodeErr(t, line)
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want %q", errCode, "invalid_flag")
	}
}

func TestGlobalFlagBeforeCommandAndBareInstance(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=http://x", "instance")
	if code != 2 {
		t.Fatalf("bare instance: exit code %d, want 2", code)
	}
	line := strings.TrimSpace(errb.String())
	errCode, message := decodeErr(t, line)
	if errCode != "unknown_command" {
		t.Fatalf("error code %q, want %q", errCode, "unknown_command")
	}
	if !strings.Contains(message, "instance") {
		t.Fatalf("error message %q does not name the command", message)
	}
}
