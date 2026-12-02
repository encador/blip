package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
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

// The help-content fact pins, frozen by job 0295 (task 2 of
// work/0287-agent-help.architect/job.md): one row per fact named in that
// task's lists. Every row runs a real spelling through the CLI and asserts
// the fact's own markers in the measured help output — flag names, code
// numbers, the stdin form, the error-object shape, `$BLIP_SEARXNG_URL` — so a
// row reddens exactly when the text does not carry its fact. Wording is the
// writer's.

// helpFactCase is one pinned fact. args is the spelling that must print the
// text carrying it; header restricts the assertion to the complete document's
// header (the bytes before the first section). want markers must all appear in
// the text's whitespace-normalised body (help prose wraps lines, so matching is
// per fact, not per line); each wantAny group must contribute one marker; each
// regexp must match; absent markers must not appear; codes must be named in
// the text's "Exit codes:" block, one per line when codesOnOwnLine is set (the
// header's table).
type helpFactCase struct {
	name           string
	args           []string
	header         bool
	want           []string
	wantAny        [][]string
	regexps        []string
	absent         []string
	codes          []string
	codesOnOwnLine bool
}

// runHelpFactCases runs one help row per fact through the real CLI.
func runHelpFactCases(t *testing.T, cases []helpFactCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text := runHelp(t, tc.args...)
			scope := text
			if tc.header {
				scope = helpHeaderText(t)
			}
			flat := strings.ToLower(strings.Join(strings.Fields(scope), " "))
			// regexps see a case-preserving flattening: a fact can pin
			// case (the `SEARXNG_URL` alias is not `searxng_url`), while
			// want/wantAny/absent stay case-insensitive contains.
			flatCase := strings.Join(strings.Fields(scope), " ")
			for _, want := range tc.want {
				if !strings.Contains(flat, strings.ToLower(want)) {
					t.Fatalf("%s: the help text does not carry the %q marker its fact requires; measured text:\n%s", tc.name, want, scope)
				}
			}
			for _, group := range tc.wantAny {
				matched := false
				for _, want := range group {
					if strings.Contains(flat, strings.ToLower(want)) {
						matched = true
						break
					}
				}
				if !matched {
					t.Fatalf("%s: the help text carries none of %q, one of which its fact requires; measured text:\n%s", tc.name, group, scope)
				}
			}
			for _, pattern := range tc.regexps {
				if !regexp.MustCompile(pattern).MatchString(flatCase) {
					t.Fatalf("%s: the help text does not match %q; measured text:\n%s", tc.name, pattern, scope)
				}
			}
			for _, bad := range tc.absent {
				if strings.Contains(flat, strings.ToLower(bad)) {
					t.Fatalf("%s: the help text carries %q, which its fact forbids; measured text:\n%s", tc.name, bad, scope)
				}
			}
			if len(tc.codes) > 0 {
				wantHelpExitCodes(t, tc.name, scope, tc.codes, tc.codesOnOwnLine)
			}
		})
	}
}

// helpHeaderText returns the complete document's header: the bytes before the
// first section (search's usage block, measured from its own --help spelling)
// begins. The header fact pins must hold in the header itself, not anywhere in
// the document.
func helpHeaderText(t *testing.T) string {
	t.Helper()
	doc := runHelp(t, "--help")
	block := wantSectionUsage(t, "search", runHelp(t, "search", "--help"), "search")
	at := strings.Index(doc, block)
	if at <= 0 {
		t.Fatalf("the complete document does not carry the search section after a header; the header cannot be delimited: %q", doc)
	}
	return doc[:at]
}

// helpExitCodeBlock returns a help text's "Exit codes:" block: the heading line
// and the non-blank lines beneath it up to the next blank line. The heading is
// a line beginning "Exit code" (doctor's idiom), so a prose mention of one code
// elsewhere does not pass for the block.
func helpExitCodeBlock(t *testing.T, name, text string) string {
	t.Helper()
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "exit code") {
			block := []string{line}
			for _, rest := range lines[i+1:] {
				if strings.TrimSpace(rest) == "" {
					break
				}
				block = append(block, rest)
			}
			return strings.Join(block, "\n")
		}
	}
	t.Fatalf("%s: the help text carries no \"Exit codes:\" block; measured text:\n%s", name, text)
	return ""
}

// wantHelpExitCodes asserts the text's exit-codes block names every code. A
// code is a decimal token: with codesOnOwnLine it must begin a line (the
// header's one-line-per-code table), otherwise any block line carrying it as a
// standalone number counts.
func wantHelpExitCodes(t *testing.T, name, text string, codes []string, ownLine bool) {
	t.Helper()
	block := helpExitCodeBlock(t, name, text)
	for _, code := range codes {
		found := false
		token := regexp.MustCompile(`(^|[^0-9])` + regexp.QuoteMeta(code) + `([^0-9]|$)`)
		for _, line := range strings.Split(block, "\n") {
			fields := strings.Fields(line)
			if len(fields) == 0 {
				continue
			}
			if ownLine {
				if strings.TrimSuffix(fields[0], ":") == code {
					found = true
					break
				}
				continue
			}
			if token.MatchString(line) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s: the Exit codes block does not name code %s; block:\n%s", name, code, block)
		}
	}
}

// flagListings counts the lines of text that list flag as a flag: the line's
// first token is the flag itself (`--url string ...`, `--version ...`), or the
// first token is a short form ending in a comma and the second is the flag
// (`-n, --limit ...`). Prose mentions and a `blip <command> --help` pointer are
// not flag listings.
func flagListings(text, flag string) int {
	n := 0
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if fields[0] == flag {
			n++
			continue
		}
		if strings.HasSuffix(fields[0], ",") && len(fields) > 1 && fields[1] == flag {
			n++
		}
	}
	return n
}

// TestHelpHeaderContent pins the header's facts from task 2's list: what blip
// is, the bounding rule, the stream rule, the exit-code table, configuration,
// and the pointer to per-command help. `blip --help` prints the header first,
// so every row asserts against the header alone.
// Measured at this base: the header is the usage line, the command index and
// the global-flag list — none of these facts; every row reddens, and the
// exit-table row reddens on the missing "Exit codes:" block.
func TestHelpHeaderContent(t *testing.T) {
	isolate(t)
	args := []string{"--help"}
	runHelpFactCases(t, []helpFactCase{
		{
			// Tightened by job 0298 from review 0297: the old wantAny
			// {"instance up"} was satisfied by the Commands index line, so the
			// prose fact (an instance configured by URL or started with
			// instance up) could be deleted without reddening. The regexp ties
			// the marker to "configured" in the prose, which the command
			// index line cannot satisfy.
			name:   "what blip is",
			args:   args,
			header: true,
			want:   []string{"SearXNG", "markdown", "stdout", "JSON"},
			wantAny: [][]string{
				{"agent", "agents"},
				{"short-lived", "one process", "per call"},
			},
			regexps: []string{
				`(?i)configured[^.]{0,240}instance up`,
			},
		},
		{
			name:   "bounding rule",
			args:   args,
			header: true,
			want:   []string{"envelope", "pipeline", "--limit", "--urls", "--max-chars"},
			regexps: []string{
				`(?i)\bhead\b`,
				`(?i)\bwc\b`,
			},
			wantAny: [][]string{
				{"last stage", "last command", "final stage", "last process"},
			},
		},
		{
			name:   "stream rule",
			args:   args,
			header: true,
			want:   []string{"stdout", "stderr"},
			wantAny: [][]string{
				{"warning", "warnings"},
				{`{"error":{"code"`, `{"error": {"code`, `"error":{"code"`},
				{"single-line", "single line", "one line"},
			},
		},
		{
			name:           "exit-code table",
			args:           args,
			header:         true,
			codes:          []string{"0", "2", "3", "4", "5", "7"},
			codesOnOwnLine: true,
		},
		{
			name:   "configuration",
			args:   args,
			header: true,
			want:   []string{"--url", "$BLIP_SEARXNG_URL", "instance.json"},
			regexps: []string{
				`(^|[^_])SEARXNG_URL`,
				`--url[^.]{0,240}\$BLIP_SEARXNG_URL[^.]{0,240}instance\.json`,
				`(?i)((exit 4|exit code 4)[^.]{0,240}(instance up|--url)|(instance up|--url)[^.]{0,240}(exit 4|exit code 4))`,
			},
			wantAny: [][]string{
				{"exit 4", "exit code 4"},
			},
		},
		{
			name:   "pointer",
			args:   args,
			header: true,
			want:   []string{"--help"},
			wantAny: [][]string{
				{"blip <command> --help", "<command> --help", "per-command --help", "per-command help", "each command's --help", "every command's --help"},
			},
		},
	})
}

// TestHelpCompositionKeepsGlobalFlagsInTheHeader pins the composition rule at
// text level once: `--url` and `--help` are listed exactly once in the whole
// document, in the header; `--version` is top-level only; a section lists no
// global flag; and no help text answers a usage question by pointing at a
// document outside blip (no `AGENTS.md`, no docs URL).
// Measured at this base: the header lists each global flag once and --version
// once, but every section repeats `--url` and `--help` (search, doctor,
// instance) — so the section rows redden; the outside-document row is green.
func TestHelpCompositionKeepsGlobalFlagsInTheHeader(t *testing.T) {
	isolate(t)
	doc := runHelp(t, "--help")
	header := helpHeaderText(t)

	for _, flag := range []string{"--url", "--help"} {
		if n := flagListings(header, flag); n != 1 {
			t.Fatalf("the header lists %s %d times, want exactly once: global flags are the header's: %q", flag, n, header)
		}
	}
	if n := flagListings(doc, "--version"); n != 1 {
		t.Fatalf("the document lists --version %d times, want exactly once, in the header (top-level only): %q", n, doc)
	}

	sections := []struct {
		name string
		args []string
	}{
		{name: "search", args: []string{"search", "--help"}},
		{name: "read", args: []string{"read", "--help"}},
		{name: "doctor", args: []string{"doctor", "--help"}},
		{name: "instance", args: []string{"instance", "--help"}},
	}
	all := []string{doc}
	for _, section := range sections {
		text := runHelp(t, section.args...)
		all = append(all, text)
		for _, flag := range []string{"--url", "--help"} {
			if n := flagListings(text, flag); n != 0 {
				t.Fatalf("the %s section lists the global flag %s %d times; a section lists only its own flags: %q", section.name, flag, n, text)
			}
		}
		if n := flagListings(text, "--version"); n != 0 {
			t.Fatalf("the %s section lists --version %d times; it is top-level only: %q", section.name, n, text)
		}
	}

	for _, text := range all {
		for _, bad := range []string{"AGENTS.md"} {
			if strings.Contains(text, bad) {
				t.Fatalf("a help text points at %q, a document outside blip: %q", bad, text)
			}
		}
		for _, line := range strings.Split(text, "\n") {
			lowered := strings.ToLower(line)
			if strings.Contains(line, "://") && (strings.Contains(lowered, "doc") || strings.Contains(lowered, "readme")) {
				t.Fatalf("a help text points at an outside document: %q", line)
			}
		}
	}
}
