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
	t.Setenv("BLIP_READ_PROXIES", "")
	t.Setenv("BLIP_READ_PROXY", "")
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

// Case 5 — `blip --help` with nothing configured (no env, no alias, a
// disposable account-home fixture with no managed state): exit 0, the document
// printed. Help dials nothing and needs no configuration.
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

// The post-word version contract, frozen by job 0328 from architect 0326 task
// 1: a --version parsed after a command word is an unknown flag — including an
// assignment such as --version=false — and no fallback reconsiders it; a
// literal token after `--` is never a flag; the leaf commands keep rejecting
// it; the top level still prints build info; help still wins over a bad --url,
// while the one help/version pairing that succeeds keeps both flags at the top
// level; and a last-wins --url still decides URL validation versus the unknown
// command. Rows 9-13 re-freeze the five leaf controls beside the rest of the
// table; their standalone controls (TestSubcommandVersionIsInvalidFlag,
// TestVersionPrintsBuildInfo, TestTopLevelVersionWinsOverBadURL) stay as they
// are.
//
// Every error is exit 2 with empty stdout and precisely one newline-terminated
// JSON error line on stderr whose diagnostic identifies what failed; help rows
// compare byte-for-byte with the canonical spelling's output.
//
// Baseline: the original 21-row freeze measured its first eight rows red at
// its original base — the first seven exited 0 (six with build info, row 7
// with the instance section) and row 8 exited 2 `unknown_command` — and every
// later row was green. The three review-edge guards appended after acceptance
// are green on today's candidate: they pin behaviour that already holds.
func TestVersionAfterCommandWordIsAnUnknownFlag(t *testing.T) {
	isolate(t)

	canonicalHelp := runHelp(t, "--help")
	canonicalInstanceSection := runHelp(t, "instance", "--help")
	const buildInfo = "blip dev\ncommit dev\ndate dev\n"

	type want int
	const (
		wantBuildInfo want = iota
		wantJSONError
		wantHelp
	)

	cases := []struct {
		args  []string
		want  want
		code  string   // wantJSONError: the error code
		names []string // wantJSONError: markers the diagnostic must carry
		help  string   // wantHelp: the canonical bytes stdout must equal
	}{
		// Red at the original freeze's base: the parser between `instance` and
		// its subcommand, the instance fallback and the unknown-command parser
		// still registered --version then.
		{args: []string{"instance", "--version"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"instance", "--version", "up"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"instance", "--version", "down"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"instance", "typo", "--version"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"typo", "--version"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"typo", "--url=garbage", "--version"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"instance", "--help", "--version", "up"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"typo", "--version=false"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},

		// Green: the five leaf controls.
		{args: []string{"search", "--version"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"read", "--version"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"doctor", "--version"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"instance", "up", "--version"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"instance", "down", "--version"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},

		// Green: a literal token after `--` is not a flag; the unknown word
		// names the whole two-word command and points at `blip --help`.
		{args: []string{"typo", "--", "--version"}, want: wantJSONError, code: "unknown_command", names: []string{"typo --version", "blip --help"}},

		// Green: the top level still prints its three build-info lines, with
		// and without a bad --url in the same parse.
		{args: []string{"--version"}, want: wantBuildInfo},
		{args: []string{"--url=garbage", "--version"}, want: wantBuildInfo},

		// Green: help wins over a bad --url wherever it appears and over a
		// top-level --version; the bytes are the canonical spelling's. A
		// post-word --version is the invalid flag even with --help before it
		// (the `instance --help --version up` row above).
		{args: []string{"--help", "--version"}, want: wantHelp, help: canonicalHelp},
		{args: []string{"instance", "--url=garbage", "--help", "up"}, want: wantHelp, help: canonicalInstanceSection},
		{args: []string{"instance", "typo", "--url=garbage", "--help"}, want: wantHelp, help: canonicalHelp},

		// Green: a last-wins --url still decides which stage rejects: the
		// unknown command survives a bad pre-word URL once a good one follows
		// it, and a bad post-word URL is the flag error the instance branch
		// names.
		{args: []string{"--url=garbage", "typo", "--url=http://ok.example"}, want: wantJSONError, code: "unknown_command", names: []string{"typo"}},
		{args: []string{"--url=http://ok.example", "instance", "--url=garbage", "up"}, want: wantJSONError, code: "invalid_flag", names: []string{"--url", "garbage"}},

		// Green review edges, added after acceptance: a help flag ahead of a
		// post-word --version does not rescue it; a literal --version after
		// `--` names the whole two-word command and points at `blip --help`;
		// and parent help returns before dispatch, so arguments after it are
		// never parsed and the canonical instance section is printed.
		{args: []string{"typo", "--help", "--version"}, want: wantJSONError, code: "invalid_flag", names: []string{"--version"}},
		{args: []string{"instance", "--", "--version"}, want: wantJSONError, code: "unknown_command", names: []string{"instance --version", "blip --help"}},
		{args: []string{"instance", "--help", "up", "--version"}, want: wantHelp, help: canonicalInstanceSection},
	}

	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, tc.args...)
			switch tc.want {
			case wantBuildInfo:
				if code != 0 {
					t.Fatalf("%v: exit code %d, want 0; stdout %q; stderr %q", tc.args, code, out.String(), errb.String())
				}
				if out.String() != buildInfo {
					t.Fatalf("%v: stdout %q, want the three build-info lines %q", tc.args, out.String(), buildInfo)
				}
				if errb.Len() != 0 {
					t.Fatalf("%v wrote to stderr: %q", tc.args, errb.String())
				}
			case wantHelp:
				if code != 0 {
					t.Fatalf("%v: exit code %d, want 0; stderr %q", tc.args, code, errb.String())
				}
				if errb.Len() != 0 {
					t.Fatalf("%v wrote to stderr: %q", tc.args, errb.String())
				}
				if out.String() != tc.help {
					t.Fatalf("%v: stdout is not byte-identical to the canonical help (%d bytes, got %d):\n--- got ---\n%s\n--- want ---\n%s",
						tc.args, len(tc.help), out.Len(), out.String(), tc.help)
				}
			case wantJSONError:
				if code != 2 {
					t.Fatalf("%v: exit code %d, want 2; stdout %q; stderr %q", tc.args, code, out.String(), errb.String())
				}
				if out.Len() != 0 {
					t.Fatalf("%v wrote to stdout: %q", tc.args, out.String())
				}
				raw := errb.String()
				line, terminated := strings.CutSuffix(raw, "\n")
				if !terminated || line == "" || strings.Contains(line, "\n") {
					t.Fatalf("%v stderr must be precisely one newline-terminated JSON error line: %q", tc.args, raw)
				}
				errCode, message := decodeErr(t, line)
				if errCode != tc.code {
					t.Fatalf("%v: error code %q, want %q (message %q)", tc.args, errCode, tc.code, message)
				}
				for _, name := range tc.names {
					if !strings.Contains(message, name) {
						t.Fatalf("%v: diagnostic %q does not identify %q", tc.args, message, name)
					}
				}
			}
		})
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

// The help-text truth pins, frozen by job 0301 from job 0299's contract: the
// false or missing statements in the five help texts (search's exit-5 causes,
// the `!!` refusal, read's exit-5 causes and the header's 5-row, the instance
// section's per-subcommand exit codes and its unscoped --image line, and the
// query-syntax example that teaches a pruned engine) are pinned as failing
// cases before the writer touches internal/cli/help.go, together with a
// byte-for-byte guard that nothing else in the help surface changes.
//
// The helpers below are shared by the four test files: they delimit the exact
// lines and paragraphs each case scopes to, so a case asserts its own fact and
// not a whole section's wording.

// helpExitEntry returns the exit-code entry for code: the block's text from the
// standalone code token to the end of the block, flattened to single spaces. A
// rewritten entry may wrap — these texts run to 200 characters — so a per-cause
// pin scopes to the entry and not to one physical line.
func helpExitEntry(t *testing.T, name, text, code string) string {
	t.Helper()
	block := helpExitCodeBlock(t, name, text)
	token := regexp.MustCompile(`(^|[^0-9])` + regexp.QuoteMeta(code) + `([^0-9]|$)`)
	loc := token.FindStringIndex(block)
	if loc == nil {
		t.Fatalf("%s: the Exit codes block carries no entry naming code %s; block:\n%s", name, code, block)
	}
	// The header's table gives each code its own line; a section's block is one
	// summary line, or a wrapped run of them. A token that opens its line ends
	// the entry there.
	lineStart := strings.LastIndex(block[:loc[0]], "\n") + 1
	lineEnd := strings.Index(block[loc[0]:], "\n")
	if lineEnd < 0 {
		lineEnd = len(block)
	} else {
		lineEnd += loc[0]
	}
	if strings.TrimSpace(block[lineStart:loc[0]]) == "" {
		return strings.Join(strings.Fields(block[lineStart:lineEnd]), " ")
	}
	// A section's summary runs on: 0 · 2 · 3 · 4 · 5 · 7. The entry ends where
	// the next code's separator begins, so the code after this one (read's 7)
	// cannot fill a marker this entry must carry itself.
	entry := block[loc[0]:]
	if next := regexp.MustCompile(`\s·\s[0-9]`).FindStringIndex(entry); next != nil {
		entry = entry[:next[0]]
	}
	return strings.Join(strings.Fields(entry), " ")
}

// containsAnyFold reports whether text carries one of markers, compared
// case-insensitively.
func containsAnyFold(text string, markers []string) bool {
	for _, marker := range markers {
		if strings.Contains(strings.ToLower(text), strings.ToLower(marker)) {
			return true
		}
	}
	return false
}

// helpBangProse returns the stretch of a help text that carries the external
// bang rule: from the matched-bang sentence — frozen prose the fix may not
// touch (job 0299's exit-line fix changes only the `!!` sentence after it) —
// through the end of its paragraph. Anchoring on the frozen sentence and not on
// the `!!` spelling keeps the scope stable however the writer reflows the claim
// it replaces.
func helpBangProse(t *testing.T, name, text string) string {
	t.Helper()
	const anchor = "A matched bang is stripped"
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if !strings.Contains(line, anchor) {
			continue
		}
		end := i
		for end < len(lines) && strings.TrimSpace(lines[end]) != "" {
			end++
		}
		return strings.Join(lines[i:end], "\n")
	}
	t.Fatalf("%s: the help text carries no %q sentence; the bang prose cannot be delimited: %q", name, anchor, text)
	return ""
}

// Case 3's header half — `blip --help`'s 5-row of the exit-code table names
// "unsupported media type": read emits `unsupported_type` (5) for every PDF
// and other non-media type (DESIGN §7, DECISIONS 2026-11-27), and the table
// row is the one place the header names code 5's causes.
// Measured before the fix: the row reads "5  upstream or policy error: refused
// format, too large, blocked redirect" — no media-type cause — so this case
// fails today for that reason.
func TestHelpHeaderFiveRowNamesUnsupportedMediaType(t *testing.T) {
	isolate(t)
	header := helpHeaderText(t)
	entry := helpExitEntry(t, "header", header, "5")
	t.Logf("measured header code-5 entry: %q", entry)
	if !strings.Contains(strings.ToLower(entry), "unsupported media type") {
		t.Fatalf("the header's 5-row entry %q does not name \"unsupported media type\", read's emitted unsupported_type cause", entry)
	}
}

// The two query-syntax example lines job 0299 says stand: `!gh` (github is
// kept) and `!images` (the images engines are kept). The fix may replace the
// one example line that teaches a pruned engine, not these.
const (
	helpStandingExampleGitHub = "    !gh nerdctl           search GitHub"
	helpStandingExampleImages = "    !images red panda     search the images category"
)

// The freeze below is built from stretches anchored on text the fix must leave
// alone, never on line numbers: the writer rewraps the `!!` sentence and the
// `--image` note, so a line-indexed cut would redden on a legitimate reflow.
// Each helper removes one stretch job 0299 allows to change; the remainder is
// everything else, byte-for-byte.

// helpWithoutExitBlock drops the lines under an "Exit codes:" heading, up to
// the blank line that ends the block, keeping the heading and the blank line.
// It covers the whole block, not one line, because the instance section's
// per-subcommand codes may span several lines after the fix.
func helpWithoutExitBlock(t *testing.T, name, text string) string {
	t.Helper()
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	dropping, found := false, false
	for _, line := range lines {
		if dropping {
			if strings.TrimSpace(line) == "" {
				dropping = false
				out = append(out, line)
			}
			continue
		}
		out = append(out, line)
		if strings.TrimSpace(line) == "Exit codes:" {
			dropping, found = true, true
		}
	}
	if !found {
		t.Fatalf("%s: the help text carries no %q heading: %q", name, "Exit codes:", text)
	}
	return strings.Join(out, "\n")
}

// helpWithoutBangSentence drops the prose after the matched-bang sentence —
// from the stable marker "listed in unknown_bangs." to the end of the
// paragraph — which is exactly the `!!` claim the fix rewrites, however it
// reflows. The sentence before it stays frozen.
func helpWithoutBangSentence(t *testing.T, name, text string) string {
	t.Helper()
	const anchor = "listed in unknown_bangs."
	at := strings.Index(text, anchor)
	if at < 0 {
		t.Fatalf("%s: the help text carries no %q marker; the bang prose cannot be delimited: %q", name, anchor, text)
	}
	rest := text[at+len(anchor):]
	end := strings.Index(rest, "\n\n")
	if end < 0 {
		t.Fatalf("%s: the bang prose does not end in a blank line: %q", name, text)
	}
	return text[:at+len(anchor)] + rest[end:]
}

// helpWithoutFlagsBlock drops the lines under a "Flags:" heading, up to the
// blank line that ends the block. It is used for the instance section only,
// whose flags block is the one --image line the fix scopes to up; search's and
// read's flag listings stay frozen. The whole block is dropped because a
// scoped note may wrap onto a second line.
func helpWithoutFlagsBlock(t *testing.T, name, text string) string {
	t.Helper()
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	dropping, found := false, false
	for _, line := range lines {
		if dropping {
			if strings.TrimSpace(line) == "" {
				dropping = false
				out = append(out, line)
			}
			continue
		}
		out = append(out, line)
		if strings.TrimSpace(line) == "Flags:" {
			dropping, found = true, true
		}
	}
	if !found {
		t.Fatalf("%s: the help text carries no %q heading: %q", name, "Flags:", text)
	}
	return strings.Join(out, "\n")
}

// helpWithoutMutableExamples drops the query-syntax example lines other than
// the two that stand. An example line is a line opening with a bang or a
// language prefix, so the surviving pair is pinned byte-for-byte and a
// replacement is free to keep or drop the language prefix.
func helpWithoutMutableExamples(name, text string) string {
	out := make([]string, 0, len(text))
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if (strings.HasPrefix(trimmed, "!") || strings.HasPrefix(trimmed, ":")) &&
			line != helpStandingExampleGitHub && line != helpStandingExampleImages {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// helpFrozenRemainder applies the surface's allowed stretches and returns the
// bytes that must not change.
func helpFrozenRemainder(t *testing.T, name, text string) string {
	t.Helper()
	frozen := helpWithoutExitBlock(t, name, text)
	if name == "search" {
		frozen = helpWithoutBangSentence(t, name, frozen)
		frozen = helpWithoutMutableExamples(name, frozen)
	}
	if name == "instance" || name == "instance up" || name == "instance down" {
		frozen = helpWithoutFlagsBlock(t, name, frozen)
		// M22 adds one proxy paragraph. Its contents are pinned separately
		// by TestInstanceProxyHelp; the rest of the golden stays unchanged.
		if start := strings.Index(frozen, "\nProxy input for up ("); start >= 0 {
			end := strings.Index(frozen[start:], "\n\n")
			if end < 0 {
				t.Fatalf("%s: missing end of the proxy help paragraph", name)
			}
			frozen = frozen[:start] + frozen[start+end+1:]
		}
	}
	return frozen
}

// Case 6 — the byte-for-byte "nothing else changes" guard: outside the lines
// job 0299 (help.go:19, :97, :105-107, :150, :193, :198-200) allows to change —
// the header's 5-row, search's exit-code line, the `!!` sentence, read's
// exit-code line, the --image line, the one query-syntax example line and the
// instance section's exit-code line — every help text stays exactly as it is
// today. Each golden is that surface's measured text with only its allowed
// stretches dropped; a byte changed anywhere else reddens the case.
// M21 updates only the golden prose for the managed-URL boundary; the
// rest of the byte-for-byte guard still applies.
func TestHelpUntouchedRegionsStayByteForByte(t *testing.T) {
	isolate(t)
	cases := []struct {
		name   string
		args   []string
		golden string
	}{
		{name: "header", args: []string{"--help"}, golden: helpGoldenHeader},
		{name: "search", args: []string{"search", "--help"}, golden: helpGoldenSearch},
		{name: "read", args: []string{"read", "--help"}, golden: helpGoldenRead},
		{name: "doctor", args: []string{"doctor", "--help"}, golden: helpGoldenDoctor},
		{name: "instance", args: []string{"instance", "--help"}, golden: helpGoldenInstance},
		{name: "instance up", args: []string{"instance", "up", "--help"}, golden: helpGoldenInstance},
		{name: "instance down", args: []string{"instance", "down", "--help"}, golden: helpGoldenInstance},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text := runHelp(t, tc.args...)
			if tc.name == "header" {
				text = helpHeaderText(t)
			}
			got := helpFrozenRemainder(t, tc.name, text)
			if got != tc.golden {
				t.Fatalf("%v: the help text changed outside the tracked mutable regions; measured frozen remainder (%d bytes):\n%s\n--- want (%d bytes) ---\n%s",
					tc.args, len(got), got, len(tc.golden), tc.golden)
			}
		})
	}
}

const helpGoldenHeader = `Usage:
  blip [global flags] <command> [args]

Commands:
  search          search the instance
  read            read a document or artifact
  doctor          diagnose the local setup
  instance up     start the local instance
  instance down   stop the local instance

blip gives agents web access: search a SearXNG instance (configured by URL,
or started with blip instance up) and read web pages as markdown. Every call
is one short-lived process, and stdout carries the JSON payload.

Global flags:
  --url string    instance URL (overrides $BLIP_SEARXNG_URL and instance.json); on every command
  --help          show this help; on every command
  --version       print build information (top-level only)

Configuration (highest first):
  the --url flag > $BLIP_SEARXNG_URL (alias SEARXNG_URL) > instance.json from
  blip instance up. Nothing configured is exit 4, with a hint naming both
  fixes: pass --url, or run blip instance up.
  Flag and environment URLs are user-managed, even when they match the
  recorded URL. Without an override, search and doctor verify managed state
  before sending requests.

Bounding output:
  Bound work with the tool's own flags — search --limit or search --urls, and
  read --max-chars — never with a pipeline: one envelope is the whole output,
  and piping blip through head or wc reports the last stage's exit code, not
  blip's.

Streams:
  stdout carries command payloads or plain-text lifecycle status. stderr carries
  warnings as plain text lines and errors as a single-line JSON object of the shape
  {"error":{"code":"…","message":"…"}}.

Exit codes:

Per-command details:
  blip <command> --help prints that command's section.

`

const helpGoldenSearch = `Usage:
  blip search [flags] <query…>
  blip search --query - [flags]

Search the SearXNG instance and print the envelope. --urls prints one result
URL per line instead. Invalid managed state is refused before HTTP (exit 5).
A URL supplied by flag or environment is user-managed and skips that check.

Flags:
  -n, --limit int          maximum results to show (default 10; applied client-side)
      --time-range string  restrict results to day|week|month|year
      --urls               print one result URL per line instead of the envelope
      --query string       query text; only "-" (read stdin) is accepted

Query syntax:
  Engine, category and language selection are part of the query; SearXNG
  parses them itself. Common forms:
    !gh nerdctl           search GitHub
    !images red panda     search the images category
  A matched bang is stripped from the echoed query. A token with a "!" or ":"
  prefix that the instance did not consume was searched as literal text; it
  is reported on stderr as a warning and listed in unknown_bangs.

Bounding output:
  Keep the envelope small with --limit (and --urls); never pipe blip through
  head or wc: one envelope is the whole output, and a pipeline reports the
  last stage's exit code, not blip's.

Exit codes:
`

// helpGoldenRead carries job 0328's character-cap prose and job 0421's proxy
// inputs and output metadata; the other bytes remain frozen.
const helpGoldenRead = `Usage:
  blip read [flags] <url…>
  blip read [flags] -

Read URLs are positional and repeatable; "-" reads the URL list from stdin,
one URL per line.

Output is one JSON array, one object per URL, in input order — whatever the
count.

Read flags:
  --max-chars int         character budget per URL (default 20000; 0 means the default)
  --outline               only the heading outline
  --section <id|heading>  one section by id or heading text; repeatable
  --for <query>           rank passages against the query
  --links                 main-content links only
  --proxy URL             use one SOCKS5 endpoint
  --proxies FILE          draw one SOCKS5 endpoint from a pool file
  --allow-private         permit loopback, private, link-local and other non-public targets (shared-address, benchmarking, reserved and multicast ranges)

The view flags --outline, --section, --for and --links are mutually
exclusive: any two truthy views in one call is exit 2. --max-chars composes
with each of them. The budget is shared by content and the view's arrays
(outline entries, section metadata and links, as applicable). Omission notices
do not count against the budget and can put output over it.

Multi-URL semantics: every URL is processed even if some fail. A failed URL
is an entry pairing its url with an error object whose code and message keys
mirror the stderr error; check error.code per entry. At least one URL that
produced content is exit 0, none at all is exit 7. A single URL keeps its
own 3/4/5.

Proxy precedence: --proxies FILE > --proxy URL > BLIP_READ_PROXIES >
BLIP_READ_PROXY > direct. Only the winning input is validated; blank env
values are unset. Use unauthenticated socks5:// or socks5h:// URLs with a host
and port, without paths, queries or fragments. A pool is a regular text file
up to 1 MiB with one endpoint per line, ignoring blank lines and surrounding
whitespace. One randomly selected entry serves every URL and redirect, with
no proxy switching or direct fallback. Read resolves target names locally
even with socks5h:// and applies the same destination checks as direct reads.
Proxied stdout entries (including errors) add proxy_url naming the selected
endpoint, not an exit IP or proof of connection. Direct reads omit it.

Redirects are followed only within the named site's registrable domain, at
most 5 hops; a refused hop is error.code redirect_blocked naming the target,
so no silent destination change ever happens.

Bounding output:
  Bound every call with --max-chars; never pipe blip through head or wc: one
  array is the whole output, and a pipeline reports the last stage's exit
  code, not blip's.

Exit codes:
`

const helpGoldenDoctor = `Usage:
  blip doctor [flags]

Diagnose the local setup: the resolved instance URL and its source, the
instance record, and /healthz reachability. Offline and fast by default,
with no engine traffic. Invalid managed state is reported before HTTP (exit
5). A URL supplied by flag or environment is user-managed: doctor reports
local record findings but does not verify the managed container.

Flags:
      --probe          also read /config and probe enabled engines (online, slower)

Findings are the payload: doctor writes its single-line JSON to stdout on
every diagnosis, including failing ones, so the findings and the exit code
carry the severity; stderr carries no diagnosis.

Exit codes:
`

const helpGoldenInstance = `Usage:
  blip instance up [flags]
  blip instance down [flags]

Start the managed SearXNG instance or report it already running, and print
lifecycle status on stdout. up creates only from a clean instance state and
never replaces a running container; refresh deliberately with down then up.
Errors and warnings go to stderr; no bare URL is printed.

Stop and remove the managed instance's owned containers, generated state and
settings, and their anonymous volumes. down is best-effort: every safe step
is attempted, the first failure is reported once, and nothing is printed on
stdout when it fails. The image cache and the state directory are retained.

Managed files live in ~/.local/state/blip/, resolved from the account of the
UID in the ownership label; the directory is the lock and is never replaced.
up and down fail immediately with exit 4 when it is locked.

Flags:

The global --url flag is validated here and not used: the destination comes
from the instance state.

Exit codes:
`

// M21 (architect job 0399 task 1): the instance section states the explicit
// lifecycle contract: a cold create or verified reuse, no silent replacement,
// plain-text status on stdout, the fixed account-home path and directory lock,
// scoped down cleanup, and the deliberate `down` then `up` refresh. The old
// bare-URL substitution example and replacement promise are gone.
func TestHelpInstanceDescribesExplicitLifecycle(t *testing.T) {
	isolate(t)
	cases := []struct {
		name string
		args []string
	}{
		{name: "composed document", args: []string{"--help"}},
		{name: "instance", args: []string{"instance", "--help"}},
		{name: "instance up", args: []string{"instance", "up", "--help"}},
		{name: "instance down", args: []string{"instance", "down", "--help"}},
	}
	facts := []string{
		"--image string",
		"overrides the default docker.io/searxng/searxng:latest",
		"creates only from a clean instance state",
		"never replaces a running container",
		"refresh deliberately with down then up",
		"lifecycle status on stdout",
		"~/.local/state/blip/",
		"the directory is the lock",
		"anonymous volumes",
		"image cache and the state directory are retained",
		"down rejects",
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text := runHelp(t, tc.args...)
			squashed := strings.ToLower(strings.Join(strings.Fields(text), " "))
			for _, fact := range facts {
				if !strings.Contains(squashed, fact) {
					t.Fatalf("%v help does not carry %q:\n%s", tc.args, fact, text)
				}
			}
			for _, stale := range []string{"searxng_url=$(blip instance up)", "prints only the url line", "replacement"} {
				if strings.Contains(squashed, stale) {
					t.Fatalf("%v help still carries the superseded lifecycle wording %q:\n%s", tc.args, stale, text)
				}
			}
		})
	}

	section := runHelp(t, "instance", "--help")
	rest := helpWithoutFlagsBlock(t, "instance", section)
	if strings.Contains(rest, "docker.io/searxng/searxng:latest") {
		t.Fatalf("the default ref appears outside the instance flags block:\n%s", rest)
	}
}
