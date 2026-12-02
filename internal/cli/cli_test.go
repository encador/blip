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

// The composed help surface, frozen by job 0289 (cases 1-11 of the task
// section of work/0287-agent-help.architect/job.md). The surface does not
// exist yet at this base: `blip --help` prints the old global block alone,
// each command prints its own stub text, and the header/sections are not
// composed. Every case below asserts the intended behaviour.

// runHelp runs one help spelling through the real CLI and returns its stdout
// text. Every help surface is exit 0, text (never the JSON payload) and writes
// nothing to stderr.
func runHelp(t *testing.T, args ...string) string {
	t.Helper()
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, args...)
	if code != 0 {
		t.Fatalf("%v: exit code %d, want 0; stderr %q", args, code, errb.String())
	}
	text := out.String()
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		t.Fatalf("%v must be text, never JSON: %q", args, text)
	}
	if errb.Len() != 0 {
		t.Fatalf("%v wrote to stderr: %q", args, errb.String())
	}
	return text
}

// usageBlock returns a help text's opening usage block: its first line up to
// the line before the first blank line. The contract's "Usage: blip <command>"
// marker is this block — the measured layouts keep "Usage:" on its own line
// and indent the command forms beneath it, so the marker is compared as a
// block, never as the joined literal "Usage: blip <command>" (which no
// spelling of the surface contains).
func usageBlock(t *testing.T, name, text string) string {
	t.Helper()
	trimmed := strings.TrimLeft(text, "\n")
	if !strings.HasPrefix(trimmed, "Usage:") {
		t.Fatalf("%s: help does not begin with a Usage: block: %q", name, text)
	}
	block, _, _ := strings.Cut(trimmed, "\n\n")
	return block
}

// wantSectionUsage asserts a help text begins with its own usage block naming
// "blip <command>", and is not the top-level global stub block — the read and
// bare-instance regression of case 4.
func wantSectionUsage(t *testing.T, name, text, command string) string {
	t.Helper()
	block := usageBlock(t, name, text)
	if !strings.Contains(block, "blip "+command) {
		t.Fatalf("%s: opening usage block %q does not name %q", name, block, "blip "+command)
	}
	if strings.Contains(block, "blip [global flags]") {
		t.Fatalf("%s: opening usage block is the top-level global block, not the section's own: %q", name, block)
	}
	return block
}

// Case 4 — every section begins with its own `Usage: blip <command>` line.
// Measured at this base: read --help and bare `instance --help` print the
// top-level global block instead, so both fail here for the intended reason.
func TestEveryHelpSectionBeginsWithItsOwnUsage(t *testing.T) {
	isolate(t)

	cases := []struct {
		name    string
		args    []string
		command string
	}{
		{name: "search", args: []string{"search", "--help"}, command: "search"},
		{name: "read", args: []string{"read", "--help"}, command: "read"},
		{name: "doctor", args: []string{"doctor", "--help"}, command: "doctor"},
		// instance is one merged section covering up and down.
		{name: "instance", args: []string{"instance", "--help"}, command: "instance up"},
		{name: "instance up", args: []string{"instance", "up", "--help"}, command: "instance up"},
		{name: "instance down", args: []string{"instance", "down", "--help"}, command: "instance up"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantSectionUsage(t, tc.name, runHelp(t, tc.args...), tc.command)
		})
	}
}

// Case 1 — `blip --help` prints the complete document: exit 0, plain text, the
// header (top-level usage line, the Commands: index, `--version` marked
// top-level) and then every section's usage block in command-list order;
// stderr empty.
// Measured at this base: `blip --help` prints the old global block alone (430
// bytes): no read, doctor or instance usage block appears in it at all, and
// its --version line does not mark the flag top-level.
func TestTopLevelHelpPrintsTheCompleteDocument(t *testing.T) {
	isolate(t)
	doc := runHelp(t, "--help")

	// The document opens with the header's top-level usage line.
	header := usageBlock(t, "--help", doc)
	if !strings.Contains(header, "blip [global flags]") {
		t.Fatalf("--help does not open with the top-level usage line: %q", header)
	}

	// Every section appears, in command-list order, after the header's
	// Commands: index — which the per-section usage markers pin.
	sections := []struct {
		name    string
		args    []string
		command string
	}{
		{name: "search", args: []string{"search", "--help"}, command: "search"},
		{name: "read", args: []string{"read", "--help"}, command: "read"},
		{name: "doctor", args: []string{"doctor", "--help"}, command: "doctor"},
		{name: "instance", args: []string{"instance", "--help"}, command: "instance up"},
	}
	positions := make([]int, len(sections))
	for i, section := range sections {
		block := wantSectionUsage(t, section.name, runHelp(t, section.args...), section.command)
		at := strings.Index(doc, block)
		if at < 0 {
			t.Fatalf("--help lacks the %s section; its usage block %q does not appear in the document: %q", section.name, block, doc)
		}
		positions[i] = at
	}
	firstSection := positions[0]
	for i := range positions {
		if i > 0 && positions[i] <= positions[i-1] {
			t.Fatalf("the %s section appears out of command-list order at byte %d (previous section at %d)", sections[i].name, positions[i], positions[i-1])
		}
		if positions[i] < firstSection {
			firstSection = positions[i]
		}
	}

	// The Commands: index is the header's, and precedes every section.
	indexAt := strings.Index(doc, "Commands:")
	if indexAt < 0 {
		t.Fatalf("--help carries no Commands: index: %q", doc)
	}
	if indexAt > firstSection {
		t.Fatalf("the Commands: index at byte %d does not precede the first section at byte %d", indexAt, firstSection)
	}

	// `--version` is top-level only, and the header marks it so: no section
	// carries a --version line (they are the header's alone), and the header's
	// one names the flag's top-level scope.
	versionAt, marked := -1, false
	lineStart := 0
	for _, line := range strings.Split(doc, "\n") {
		if strings.Contains(line, "--version") {
			versionAt = lineStart
			if strings.Contains(strings.ToLower(line), "top") {
				marked = true
			}
		}
		lineStart += len(line) + 1
	}
	if versionAt < 0 {
		t.Fatalf("the document never names --version: %q", doc)
	}
	if versionAt > firstSection {
		t.Fatalf("--version is named at byte %d, after the first section at byte %d; it is top-level only", versionAt, firstSection)
	}
	if !marked {
		t.Fatalf("no header --version line marks the flag top-level-only: %q", doc)
	}
}

// Case 3 — composition: each section's exact bytes, as measured from its own
// --help spelling, appear within the complete document. The bytes are taken
// from the same pipeline at run time, so the case pins "assembled from the
// sections" and not any particular wording.
// Measured at this base: no section's text appears in `blip --help` except
// nothing at all — the document is the global block alone.
func TestCompleteHelpCarriesEachSectionVerbatim(t *testing.T) {
	isolate(t)
	doc := runHelp(t, "--help")

	cases := []struct {
		name string
		args []string
	}{
		{name: "search", args: []string{"search", "--help"}},
		{name: "read", args: []string{"read", "--help"}},
		{name: "doctor", args: []string{"doctor", "--help"}},
		{name: "instance", args: []string{"instance", "--help"}},
		{name: "instance up", args: []string{"instance", "up", "--help"}},
		{name: "instance down", args: []string{"instance", "down", "--help"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			section := runHelp(t, tc.args...)
			if section == "" {
				t.Fatalf("%v printed no section text", tc.args)
			}
			if !strings.Contains(doc, section) {
				t.Fatalf("the complete document does not carry the %s section byte-for-byte:\n--- section ---\n%s\n--- document ---\n%s", tc.name, section, doc)
			}
		})
	}
}

// Case 5 — `blip --help` with nothing configured (no env, no alias, an empty
// XDG_STATE_HOME with no state file): exit 0, the document printed. Help dials
// nothing and needs no configuration.
func TestHelpNeedsNothingConfigured(t *testing.T) {
	isolate(t)

	if text := runHelp(t, "--help"); text == "" {
		t.Fatal("blip --help printed nothing with nothing configured")
	}
}

// Case 6 — `blip --url garbage --help` and `blip read --url garbage --help`:
// exit 0, the document/section printed, stderr empty (help wins over --url
// validation at every level).
// Measured at this base: both exit 0, so only the routing marker in the read
// branch fails (read prints the global block).
func TestHelpWinsOverBadURLAtEveryLevel(t *testing.T) {
	isolate(t)

	cases := []struct {
		name    string
		args    []string
		want    string
		command string
	}{
		{name: "top level", args: []string{"--url", "garbage", "--help"}, want: "Commands:"},
		{name: "read", args: []string{"read", "--url", "garbage", "--help"}, want: "Read flags", command: "read"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text := runHelp(t, tc.args...)
			if !strings.Contains(text, tc.want) {
				t.Fatalf("%v did not print the %s help text: %q", tc.args, tc.name, text)
			}
			if tc.command != "" {
				wantSectionUsage(t, tc.name, text, tc.command)
			}
		})
	}
}

// Case 7 — `blip` alone: exit 2, stdout empty, stderr the single-line JSON
// error object with the bare-blip code (`usage`), its message naming
// `blip --help`.
// Measured at this base: exit 2, code "usage", stdout empty, but the message
// splices the whole old usage block in and never names `blip --help`.
func TestBareBlipUsageErrorNamesTopLevelHelp(t *testing.T) {
	isolate(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb)
	if code != 2 {
		t.Fatalf("bare blip: exit code %d, want 2", code)
	}
	if out.Len() != 0 {
		t.Fatalf("bare blip wrote to stdout: %q", out.String())
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("bare blip stderr must be a single-line JSON object: %q", errb.String())
	}
	errCode, message := decodeErr(t, line)
	if errCode != "usage" {
		t.Fatalf("bare blip: error code %q, want %q", errCode, "usage")
	}
	if !strings.Contains(message, "blip --help") {
		t.Fatalf("bare blip message %q does not name 'blip --help'", message)
	}
}

// Case 8 — `blip help` and `blip frobnicate`: exit 2 `unknown_command`, the
// message naming the word and containing `blip --help` (the uniform shape for
// every unknown word); stdout empty.
// Measured at this base: exit 2 and `unknown_command` already hold, but the
// message carries no suggestion, so both fail on the `blip --help` marker.
func TestUnknownWordNamesTheWordAndSuggestsHelp(t *testing.T) {
	isolate(t)

	cases := []struct {
		name string
		word string
	}{
		{name: "help subcommand", word: "help"},
		{name: "frobnicate", word: "frobnicate"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, tc.word)
			if code != 2 {
				t.Fatalf("%q: exit code %d, want 2", tc.word, code)
			}
			if out.Len() != 0 {
				t.Fatalf("%q wrote to stdout: %q", tc.word, out.String())
			}
			line := strings.TrimSpace(errb.String())
			if strings.Count(line, "\n") != 0 {
				t.Fatalf("%q stderr must be a single-line JSON object: %q", tc.word, errb.String())
			}
			errCode, message := decodeErr(t, line)
			if errCode != "unknown_command" {
				t.Fatalf("%q: error code %q, want %q", tc.word, errCode, "unknown_command")
			}
			if !strings.Contains(message, tc.word) {
				t.Fatalf("%q: message %q does not name the word", tc.word, message)
			}
			if !strings.Contains(message, "blip --help") {
				t.Fatalf("%q: message %q does not contain 'blip --help'", tc.word, message)
			}
		})
	}
}

// Case 9 — no help surface emits ANSI escapes or control bytes beyond newline.
// Measured at this base: all seven spellings carry no control byte at all
// (no ESC, no CR, no DEL) and no tab, so the predicate refuses every byte
// below 0x20 except '\n' and also 0x7f — no tab exemption is needed.
func TestHelpSurfaceHasNoANSIOrControlBytes(t *testing.T) {
	isolate(t)

	spellings := [][]string{
		{"--help"},
		{"search", "--help"},
		{"read", "--help"},
		{"doctor", "--help"},
		{"instance", "--help"},
		{"instance", "up", "--help"},
		{"instance", "down", "--help"},
	}
	for _, args := range spellings {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			text := runHelp(t, args...)
			for i := 0; i < len(text); i++ {
				b := text[i]
				switch {
				case b == '\n':
				case b == 0x1b:
					t.Fatalf("%v: help carries an ANSI escape at byte %d: %q", args, i, text)
				case b < 0x20 || b == 0x7f:
					t.Fatalf("%v: help carries control byte %#x at byte %d: %q", args, i, b, text)
				}
			}
		})
	}
}

// Case 10 — `--version` is removed from every subcommand flagset: each of the
// five is exit 2 `invalid_flag` with stdout empty. `blip --version` and
// `blip --url garbage --version` stay unchanged (exit 0, the three text
// lines); the top-level pin is TestVersionPrintsBuildInfo.
// Measured at this base: all five spellings exit 0 and print the three version
// lines, so every case fails on the exit code.
func TestSubcommandVersionIsInvalidFlag(t *testing.T) {
	isolate(t)

	spellings := [][]string{
		{"search", "--version"},
		{"read", "--version"},
		{"doctor", "--version"},
		{"instance", "up", "--version"},
		{"instance", "down", "--version"},
	}
	for _, args := range spellings {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, args...)
			if code != 2 {
				t.Fatalf("%v: exit code %d, want 2; stdout %q", args, code, out.String())
			}
			if out.Len() != 0 {
				t.Fatalf("%v wrote to stdout: %q", args, out.String())
			}
			line := strings.TrimSpace(errb.String())
			if strings.Count(line, "\n") != 0 {
				t.Fatalf("%v stderr must be a single-line JSON object: %q", args, errb.String())
			}
			errCode, _ := decodeErr(t, line)
			if errCode != "invalid_flag" {
				t.Fatalf("%v: error code %q, want %q", args, errCode, "invalid_flag")
			}
		})
	}
}

// TestSubcommandVersionIsInvalidFlag's top-level half: `--version` at top
// level still wins over a bad --url (help and version are checked before
// validation, M1's order), unchanged by the composed surface.
func TestTopLevelVersionWinsOverBadURL(t *testing.T) {
	isolate(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url", "garbage", "--version")
	if code != 0 {
		t.Fatalf("--url garbage --version: exit code %d, want 0; stderr %q", code, errb.String())
	}
	want := "blip dev\ncommit dev\ndate dev\n"
	if out.String() != want {
		t.Fatalf("--url garbage --version output %q, want %q", out.String(), want)
	}
	if errb.Len() != 0 {
		t.Fatalf("--url garbage --version wrote to stderr: %q", errb.String())
	}
}

// Case 11 — regression sweep: every help spelling still wins over a bad --url
// and stays text, at every level. The individual pins keep their own cases
// (TestHelpIsAlwaysTextWhenPiped, TestHelpWinsOverURLValidation,
// TestReadHelpStaysText, TestDoctorHelp, TestSearchHelp,
// TestInstanceUpHelp, TestReadHelpWinsOverExclusion); this sweep is the
// cross-product the composed surface must not break, and the top-level
// --version/--help pins are untouched.
// Measured at this base: green (all seven exit 0 with text), so it guards
// rather than reddens.
func TestHelpSurfaceWinsOverBadURLSweep(t *testing.T) {
	isolate(t)

	spellings := [][]string{
		{"--help"},
		{"search", "--help"},
		{"read", "--help"},
		{"doctor", "--help"},
		{"instance", "--help"},
		{"instance", "up", "--help"},
		{"instance", "down", "--help"},
	}
	for _, args := range spellings {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			swept := append([]string{"--url", "garbage"}, args...)
			if text := runHelp(t, swept...); text == "" {
				t.Fatalf("%v printed no help text", swept)
			}
		})
	}
}
