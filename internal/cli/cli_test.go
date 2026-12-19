package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/encador/blip/internal/cli"
)

func runCLI(t *testing.T, stdout, stderr io.Writer, args ...string) int {
	t.Helper()
	clearReadProxyEnv(t)
	return cli.Run(context.Background(), args, stdout, stderr)
}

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

func runHelp(t *testing.T, args ...string) string {
	t.Helper()
	var out, errb bytes.Buffer
	if code := runCLI(t, &out, &errb, args...); code != 0 || errb.Len() != 0 {
		t.Fatalf("%v: exit %d, stdout %q, stderr %q", args, code, &out, &errb)
	}
	return out.String()
}

func TestVersionPrintsBuildInfo(t *testing.T) {
	if got, want := runHelp(t, "--version"), "blip unknown\ncommit unknown\ndate unknown\n"; got != want {
		t.Fatalf("--version output %q, want %q", got, want)
	}
}

func TestBareHelpMatchesHelpFlag(t *testing.T) {
	offlineEnv(t)
	outputs := map[string]string{}
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "bare", args: nil},
		{name: "--help", args: []string{"--help"}},
		{name: "help over version", args: []string{"--help", "--version"}},
		{name: "unknown command with help", args: []string{"frobnicate", "--help"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := runCLIRaw(tc.args...)
			if code != 0 || errOut != "" {
				t.Fatalf("%v: exit %d, stdout %q, stderr %q; want exit 0 with empty stderr", tc.args, code, out, errOut)
			}
			if strings.ContainsAny(out, "\r\x1b") || !strings.HasPrefix(out, "Usage:") {
				t.Fatalf("%v: output is not plain usage text: %q", tc.args, out)
			}
			outputs[tc.name] = out
		})
	}
	if len(outputs) == 0 {
		t.Fatal("no help outputs captured")
	}
	want := outputs["--help"]
	for name, out := range outputs {
		if out != want {
			t.Fatalf("%s output differs from --help:\ngot:  %q\nwant: %q", name, out, want)
		}
	}
}

func TestRootHelpCompactIndex(t *testing.T) {
	offlineEnv(t)
	code, out, errOut := runCLIRaw("--help")
	if code != 0 || errOut != "" || strings.ContainsAny(out, "\r\x1b") {
		t.Fatalf("--help: exit %d, stdout %q, stderr %q; want plain offline help", code, out, errOut)
	}
	if got := strings.Count(out, "Usage:"); got != 1 {
		t.Errorf("root help has %d Usage blocks, want 1: %q", got, out)
	}
	if got, want := menuLabels(t, out), []string{"search", "read", "skill"}; !slices.Equal(got, want) {
		t.Errorf("root command menu labels %v, want %v", got, want)
	}
	if got, want := globalFlags(t, out), []string{"--help", "--version"}; !slices.Equal(got, want) {
		t.Errorf("root global flags %v, want %v", got, want)
	}
	flat := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{"blip <command> --help", "blip skill show"} {
		if !strings.Contains(flat, want) {
			t.Errorf("root help missing pointer %q", want)
		}
	}
	for _, unwanted := range []string{
		"Search flags:", "Read flags:", "Proxy precedence:", "Multi-URL semantics",
		"blip search [flags]", "blip read [flags]", searchWarningLine,
		"read its output in full",
	} {
		if strings.Contains(out, unwanted) {
			t.Errorf("compact root index carries command section or guide text %q", unwanted)
		}
	}
	if regexp.MustCompile(`(?m)^\s*#{1,2} `).MatchString(out) {
		t.Errorf("compact root index carries a Markdown heading: %q", out)
	}
}

func TestCommandHelp(t *testing.T) {
	offlineEnv(t)
	root := runHelpRaw(t, "--help")
	search := runHelpRaw(t, "search", "--help")
	read := runHelpRaw(t, "read", "--help")
	for name, help := range map[string]string{"search": search, "read": read} {
		if strings.ContainsAny(help, "\r\x1b") || !strings.HasPrefix(help, "Usage:\n") {
			t.Errorf("%s help is not plain usage text: %q", name, help)
		}
	}
	for _, want := range []string{"DuckDuckGo Lite", "blip search [flags] -", "0 success", "2 bad arguments", "3 no results", "4 unreachable", "5 upstream"} {
		if !strings.Contains(search, want) {
			t.Errorf("search help missing %q", want)
		}
	}
	for _, want := range []string{"Read flags", "unsupported media type", "Multi-URL semantics", "7 no URL produced content", "stdout", "stderr"} {
		if !strings.Contains(read, want) {
			t.Errorf("read help missing %q", want)
		}
	}
	// The search wording and layout are pinned once in TestSearchHelpContent;
	// command help stays a self-contained reference.
	for _, retired := range []string{"SearXNG", "doctor", "instance up", "instance down", "--url", "--limit", "--time-range", "--query"} {
		for name, doc := range map[string]string{"top-level": root, "search": search, "read": read} {
			if strings.Contains(doc, retired) {
				t.Errorf("%s help advertises retired surface %q", name, retired)
			}
		}
	}

	// Both command sections carry the shared proxy flags and their
	// precedence.
	for name, help := range map[string]string{"search": search, "read": read} {
		flat := strings.Join(strings.Fields(help), " ")
		for _, want := range []string{"--no-proxy", "--proxies", "--proxy", "BLIP_PROXIES", "BLIP_PROXY"} {
			if !strings.Contains(flat, want) {
				t.Errorf("%s help missing shared proxy input %q", name, want)
			}
		}
		if !proxyPrecedence.MatchString(flat) {
			t.Errorf("%s help does not state the proxy precedence: %q", name, flat)
		}
	}
}

var proxyPrecedence = regexp.MustCompile(`(?i)--no-proxy\s*>\s*--proxies(?:\s+FILE)?\s*>\s*--proxy(?:\s+URL)?\s*>\s*BLIP_PROXIES\s*>\s*BLIP_PROXY\s*>\s*direct`)

// searchWarningLine is the search-help sentence for rejected query syntax.
const searchWarningLine = "Do not use site: or literal double quotes in search queries."

// searchShellGuidance is the approved shell example and script guidance,
// flattened for matching across help line wraps.
const searchShellGuidance = `Shell quoting is fine: blip search "two words" passes one argument without quote characters. blip search '"two words"' passes literal quotes and is rejected. In scripts, pass the query text as an argument, not its JSON encoding.`

func exactLineCount(text, line string) int {
	count := 0
	for _, candidate := range strings.Split(text, "\n") {
		if candidate == line {
			count++
		}
	}
	return count
}

func TestCommandErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code string
		text string
	}{
		{[]string{"--help=false"}, "usage", "blip --help"},
		{[]string{"--version=false"}, "usage", "blip --help"},
		{[]string{"--"}, "usage", "blip --help"},
		{[]string{"frobnicate"}, "unknown_command", "frobnicate"},
		{[]string{"doctor"}, "unknown_command", "doctor"},
		{[]string{"instance", "up"}, "unknown_command", "instance up"},
		{[]string{"instance", "down"}, "unknown_command", "instance down"},
		{[]string{"--bogus"}, "invalid_flag", "unknown flag"},
		{[]string{"--url=http://127.0.0.1:1", "read", "--help"}, "invalid_flag", "unknown flag: --url"},
		{[]string{"search", "--url=http://127.0.0.1:1", "--help"}, "invalid_flag", "unknown flag: --url"},
		{[]string{"read", "--url=http://127.0.0.1:1", "--help"}, "invalid_flag", "unknown flag: --url"},
		{[]string{"search", "--limit=1", "--help"}, "invalid_flag", "unknown flag: --limit"},
		{[]string{"search", "-n1", "--help"}, "invalid_flag", "unknown shorthand flag"},
		{[]string{"search", "--urls", "--help"}, "invalid_flag", "unknown flag: --urls"},
		{[]string{"search", "--time-range=day", "--help"}, "invalid_flag", "unknown flag: --time-range"},
		{[]string{"search", "--query=-", "--help"}, "invalid_flag", "unknown flag: --query"},
		{[]string{"search", "--version", "--help"}, "invalid_flag", "unknown flag: --version"},
		{[]string{"read", "--version"}, "invalid_flag", "unknown flag: --version"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := runCLI(t, &out, &errb, tc.args...); code != 2 || out.Len() != 0 {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, &out, &errb)
			}
			if strings.Count(errb.String(), "\n") != 1 || !strings.HasSuffix(errb.String(), "\n") {
				t.Fatalf("want single-line JSON stderr, got %q", &errb)
			}
			code, msg := decodeErr(t, errb.String())
			if code != tc.code || !strings.Contains(msg, tc.text) {
				t.Fatalf("error (%q, %q), want %q containing %q", code, msg, tc.code, tc.text)
			}
		})
	}
}

func TestCharDeviceErrorIsJSON(t *testing.T) {
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devnull.Close()
	var errb bytes.Buffer
	if code := runCLI(t, devnull, &errb, "frobnicate"); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if code, _ := decodeErr(t, errb.String()); code != "unknown_command" {
		t.Fatalf("error code %q, want unknown_command", code)
	}
}

func wantSectionUsage(t *testing.T, name, text, command string) {
	t.Helper()
	block, _, _ := strings.Cut(strings.TrimLeft(text, "\n"), "\n\n")
	if !strings.HasPrefix(block, "Usage:") || !strings.Contains(block, "blip "+command) || strings.Contains(block, "blip [global flags]") {
		t.Fatalf("%s: opening usage block %q does not name only blip %s", name, block, command)
	}
}

type helpFactCase struct {
	name    string
	args    []string
	want    []string
	wantAny [][]string
	regexps []string
	codes   []string
}

func runHelpFactCases(t *testing.T, cases []helpFactCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			text := runHelp(t, tc.args...)
			flat := strings.Join(strings.Fields(text), " ")
			for _, want := range tc.want {
				if !containsAnyFold(flat, []string{want}) {
					t.Errorf("help missing %q", want)
				}
			}
			for _, group := range tc.wantAny {
				if !containsAnyFold(flat, group) {
					t.Errorf("help missing all alternatives %q", group)
				}
			}
			for _, pattern := range tc.regexps {
				if !regexp.MustCompile(pattern).MatchString(flat) {
					t.Errorf("help does not match %q", pattern)
				}
			}
			for _, code := range tc.codes {
				helpExitEntry(t, tc.name, text, code)
			}
		})
	}
}

func helpExitEntry(t *testing.T, name, text, code string) string {
	t.Helper()
	_, block, ok := strings.Cut(text, "Exit codes:\n")
	if !ok {
		t.Fatalf("%s: missing Exit codes block", name)
	}
	block, _, _ = strings.Cut(block, "\n\n")
	for _, entry := range strings.Split(strings.Join(strings.Fields(block), " "), " · ") {
		if strings.HasPrefix(entry, code+" ") {
			return entry
		}
	}
	t.Fatalf("%s: Exit codes block has no entry for %s: %q", name, code, block)
	return ""
}

func containsAnyFold(text string, markers []string) bool {
	for _, marker := range markers {
		if strings.Contains(strings.ToLower(text), strings.ToLower(marker)) {
			return true
		}
	}
	return false
}

// --- M28 skill and compact-help boundary pins ---

const (
	reasonClaudeNotFound = "claude not found on PATH"
	requiredSkillPointer = "Run `blip skill show` and read its output in full before using Blip for a task. Do not pipe it into `head`, `tail`, or any other filter or reducer. If your tool truncates the output, capture it and read the complete output before continuing."
)

func offlineEnv(t *testing.T) {
	t.Helper()
	clearReadProxyEnv(t)
	t.Setenv("HOME", "")
	t.Setenv("BLIP_PROXIES", filepath.Join(t.TempDir(), "absent"))
	t.Setenv("PATH", t.TempDir())
}

func runCLIRaw(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := cli.Run(context.Background(), args, &out, &errb)
	return code, out.String(), errb.String()
}

func runHelpRaw(t *testing.T, args ...string) string {
	t.Helper()
	code, out, errOut := runCLIRaw(args...)
	if code != 0 || errOut != "" {
		t.Fatalf("%v: exit %d, stdout %q, stderr %q", args, code, out, errOut)
	}
	return out
}

func helpBlock(t *testing.T, text, header string, flags bool) []string {
	t.Helper()
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lower := strings.ToLower(strings.TrimSpace(line))
		isMenu := header == "commands:" && (lower == "commands:" || lower == "subcommands:" || strings.HasSuffix(lower, " commands:") || strings.HasSuffix(lower, " subcommands:"))
		if lower != header && !isMenu {
			continue
		}
		var items []string
		for _, entry := range lines[i+1:] {
			if strings.TrimSpace(entry) == "" || (!flags && entry == strings.TrimLeft(entry, " \t")) {
				break
			}
			if f := strings.Fields(entry); len(f) > 0 && strings.HasPrefix(f[0], "--") == flags {
				items = append(items, f[0])
			}
		}
		if len(items) > 0 {
			return items
		}
		break
	}
	t.Fatalf("help has no %s block: %q", header, text)
	return nil
}

func menuLabels(t *testing.T, text string) []string { return helpBlock(t, text, "commands:", false) }

func globalFlags(t *testing.T, text string) []string {
	return helpBlock(t, text, "global flags:", true)
}

type skillOutcome struct {
	Path   string
	Status string
	Reason string
}

func requirePlainSkillOutput(t *testing.T, label, text string) {
	t.Helper()
	for _, r := range text {
		if r != '\n' && !strconv.IsPrint(r) {
			t.Fatalf("%s: output contains raw nonprintable %q (U+%04X): %q", label, r, r, text)
		}
	}
}

func hasSkillStatusPrefix(line, status string) bool {
	if !strings.HasPrefix(line, status) {
		return false
	}
	if len(line) == len(status) {
		return true
	}
	b := line[len(status)]
	return !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_')
}

func checkSkillLine(t *testing.T, label, line string, want skillOutcome) {
	t.Helper()
	if !hasSkillStatusPrefix(line, want.Status) {
		t.Errorf("%s: line %q does not start with status %q", label, line, want.Status)
	}
	if quoted := strconv.Quote(want.Path); !strings.Contains(line, quoted) {
		t.Errorf("%s: line %q lacks Go-quoted path %s", label, line, quoted)
	}
	if want.Reason != "" && !strings.Contains(line, want.Reason) {
		t.Errorf("%s: line %q lacks reason %q", label, line, want.Reason)
	}
}

func wantSkillOutcomes(t *testing.T, label, stdout string, want ...skillOutcome) {
	t.Helper()
	requirePlainSkillOutput(t, label, stdout)
	if stdout == "" || !strings.HasSuffix(stdout, "\n") {
		t.Fatalf("%s: want newline-terminated plain lines, got %q", label, stdout)
	}
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if len(lines) != len(want) {
		t.Fatalf("%s: got %d plain lines %q, want %d outcomes %+v", label, len(lines), stdout, len(want), want)
	}
	for i, w := range want {
		checkSkillLine(t, label, lines[i], w)
	}
}

func wantJSONCLIError(t *testing.T, label string, code int, stdout, stderr, wantCode string) string {
	t.Helper()
	if code != 2 || stdout != "" || strings.Count(stderr, "\n") != 1 || !strings.HasSuffix(stderr, "\n") {
		t.Fatalf("%s: want exit 2, empty stdout, one JSON stderr line; got exit %d, stdout %q, stderr %q", label, code, stdout, stderr)
	}
	gotCode, msg := decodeErr(t, stderr)
	if gotCode != wantCode || msg == "" {
		t.Fatalf("%s: error (%q, %q), want code %q and nonempty message", label, gotCode, msg, wantCode)
	}
	return msg
}

func skillHomePaths(home string) (shared, claude string) {
	return filepath.Join(home, ".agents", "skills", "blip", "SKILL.md"),
		filepath.Join(home, ".claude", "skills", "blip", "SKILL.md")
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func writeTestFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must(t, os.WriteFile(path, []byte(content), mode))
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	return string(data)
}

func wantFileContent(t *testing.T, label, path, want string) {
	t.Helper()
	if got := readTestFile(t, path); got != want {
		t.Fatalf("%s: %s content:\ngot:  %q\nwant: %q", label, path, got, want)
	}
}

func requireAbsent(t *testing.T, label, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("%s: %s is not absent (error %v)", label, path, err)
	}
}

func requireMtime(t *testing.T, label, path string, want time.Time) {
	t.Helper()
	info, err := os.Stat(path)
	must(t, err)
	if !info.ModTime().Equal(want) {
		t.Fatalf("%s: %s was rewritten: mtime %v, want %v", label, path, info.ModTime(), want)
	}
}

func addClaudeSentinel(t *testing.T, bin string) string {
	t.Helper()
	marker := filepath.Join(t.TempDir(), "claude-invoked")
	t.Setenv("CLAUDE_SENTINEL", marker)
	writeTestFile(t, filepath.Join(bin, "claude"), "#!/bin/sh\nprintf invoked > \"$CLAUDE_SENTINEL\"\n", 0o755)
	return marker
}

func requireClaudeNotInvoked(t *testing.T, label, marker string) {
	t.Helper()
	if _, err := os.Lstat(marker); !os.IsNotExist(err) {
		t.Fatalf("%s: sentinel claude was invoked (%v)", label, err)
	}
}

func hasAnyWordFold(text string, words ...string) bool {
	lower := strings.ToLower(text)
	for _, word := range words {
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(strings.ToLower(word)) + `\b`).MatchString(lower) {
			return true
		}
	}
	return false
}

func anyParagraph(text string, match func(string) bool) bool {
	for _, block := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n") {
		if match(strings.Join(strings.Fields(block), " ")) {
			return true
		}
	}
	return false
}

// checkReadSizeAndStreamAdvice pins the Task 3 help/guide clauses shared by
// `read --help` and `skill show`. Wrapping, case and technical markup are
// normalized; each row is one expected clause, not a synonym bag.
func checkReadSizeAndStreamAdvice(t *testing.T, surface, out string) {
	t.Helper()
	norm := strings.ToLower(out)
	norm = strings.NewReplacer("`", "", "–", "-", "—", "-").Replace(norm)
	norm = strings.Join(strings.Fields(norm), " ")
	clauses := []struct{ name, want string }{
		{"full_chars definition", "full_chars counts runes in the complete selected body before the cap"},
		{"full_chars rerun", "for a default read, rerun with --max-chars set to full_chars"},
		{"section metadata budget", "--section needs extra budget for metadata"},
		{"one success stream", "one successful url returns a one-element json array on stdout"},
		{"one failure stream", "one failed url leaves stdout empty and writes a json error to stderr with its specific exit status"},
		{"multi-url stream", "multiple urls return a json array on stdout in input order"},
		{"failed entry check", "check error.code on each failed entry"},
		{"partial success exit", "exit 0 if any url succeeds"},
		{"all failed exit", "exit 7 if all urls fail"},
	}
	for _, c := range clauses {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(norm, c.want) {
				t.Errorf("%s: missing clause %q", surface, c.want)
			}
		})
	}
}

func wantSkillFailure(t *testing.T, label, op string, code int, stdout, stderr string, want ...skillOutcome) []string {
	t.Helper()
	if code != 2 || stdout != "" {
		t.Fatalf("%s: want exit 2 with empty stdout, got exit %d, stdout %q, stderr %q", label, code, stdout, stderr)
	}
	requirePlainSkillOutput(t, label, stderr)
	if stderr == "" || !strings.HasSuffix(stderr, "\n") {
		t.Fatalf("%s: want newline-terminated plain text on stderr, got %q", label, stderr)
	}
	lines := strings.Split(strings.TrimSuffix(stderr, "\n"), "\n")
	if len(lines) != len(want)+1 {
		t.Fatalf("%s: want one heading line and %d destination lines, got %d lines: %q", label, len(want), len(lines), stderr)
	}
	diagnostic := "skill " + op + " failed"
	if !strings.HasPrefix(lines[0], diagnostic) {
		t.Fatalf("%s: first line %q lacks operation heading %q", label, lines[0], diagnostic)
	}
	dest := lines[1:]
	for i, w := range want {
		checkSkillLine(t, label, dest[i], w)
	}
	return dest
}

func wantSkillTextCLIError(t *testing.T, label, op string, code int, stdout, stderr string, wants ...string) string {
	t.Helper()
	if code != 2 || stdout != "" {
		t.Fatalf("%s: want exit 2 with empty stdout, got exit %d, stdout %q, stderr %q", label, code, stdout, stderr)
	}
	requirePlainSkillOutput(t, label, stderr)
	if stderr == "" || !strings.HasSuffix(stderr, "\n") || strings.Count(stderr, "\n") != 1 {
		t.Fatalf("%s: want one newline-terminated text line on stderr, got %q", label, stderr)
	}
	line := strings.TrimSuffix(stderr, "\n")
	if json.Valid([]byte(line)) {
		t.Fatalf("%s: want human-readable diagnostic, got JSON %q", label, line)
	}
	diagnostic := "skill " + op + " failed"
	if !strings.Contains(line, diagnostic) {
		t.Fatalf("%s: line %q lacks operation diagnostic %q", label, line, diagnostic)
	}
	for _, want := range wants {
		if !strings.Contains(line, want) {
			t.Fatalf("%s: line %q lacks %q", label, line, want)
		}
	}
	return line
}

func wantSkillWrapper(t *testing.T, content string) {
	t.Helper()
	m := regexp.MustCompile(`(?s)^---\n(.*?)\n---\n(.*)$`).FindStringSubmatch(content)
	if m == nil {
		t.Fatalf("wrapper lacks Agent Skills frontmatter delimiters: %q", content)
	}
	if !regexp.MustCompile(`(?m)^name:[ \t]*blip[ \t]*$`).MatchString(m[1]) {
		t.Fatalf("wrapper frontmatter missing name: blip: %q", m[1])
	}
	desc := regexp.MustCompile(`(?m)^description:[ \t]*(.+)$`).FindStringSubmatch(m[1])
	if desc == nil {
		t.Fatalf("wrapper frontmatter missing description: %q", m[1])
	}
	for _, word := range []string{"web", "search", "read"} {
		if !hasAnyWordFold(desc[1], word) {
			t.Fatalf("wrapper description does not identify %s as a word: %q", word, desc[1])
		}
	}
	body := strings.Join(strings.Fields(strings.ReplaceAll(m[2], ">", " ")), " ")
	if !strings.Contains(body, requiredSkillPointer) {
		t.Fatalf("wrapper does not carry the full required pointer: %q", content)
	}
}

func runSkillSuccess(t *testing.T, label string, args ...string) string {
	t.Helper()
	code, out, errOut := runCLIRaw(args...)
	if code != 0 || errOut != "" {
		t.Fatalf("%s %v: exit %d, stdout %q, stderr %q; want clean success", label, args, code, out, errOut)
	}
	return out
}

func TestSkillHelpOffline(t *testing.T) {
	offlineEnv(t)
	menu, help := runHelpRaw(t, "skill"), runHelpRaw(t, "skill", "--help")
	if help != menu || strings.ContainsAny(menu, "\r\x1b") || !strings.HasPrefix(menu, "Usage:") {
		t.Fatalf("skill menu must match skill --help and be plain usage: menu %q, --help %q", menu, help)
	}
	if got, want := menuLabels(t, menu), []string{"show", "install", "remove"}; !slices.Equal(got, want) {
		t.Errorf("skill menu labels %v, want %v", got, want)
	}
	partial := regexp.MustCompile(`(?i)\b(other|remaining|another)\s+(paths?|destinations?|targets?)\b`)
	retry := regexp.MustCompile(`(?i)\bretry(?:ing)?\b`)
	safe := regexp.MustCompile(`(?i)\bsafe(?:ly)?\b`)
	heading := regexp.MustCompile(`(?m)^\s*#{1,2} `)
	for _, leaf := range []string{"show", "install", "remove"} {
		t.Run("leaf help "+leaf, func(t *testing.T) {
			out := runHelpRaw(t, "skill", leaf, "--help")
			if strings.ContainsAny(out, "\r\x1b") || !strings.HasPrefix(strings.TrimSpace(out), "Usage:") || !strings.Contains(out, "blip skill "+leaf) {
				t.Fatalf("skill %s --help is not a plain leaf reference naming the leaf: %q", leaf, out)
			}
			if leaf == "show" {
				if heading.MatchString(out) {
					t.Fatalf("skill show --help executed the guide: %q", out)
				}
				return
			}
			partialOK := anyParagraph(out, func(p string) bool {
				return partial.MatchString(p) && hasAnyWordFold(p, "succeed", "succeeds", "succeeded", "change", "changed")
			})
			safeOK := anyParagraph(out, func(p string) bool { return retry.MatchString(p) && safe.MatchString(p) })
			if !partialOK || !safeOK {
				t.Errorf("skill %s --help lacks partial-success (%v) or safe-retry (%v): %q", leaf, partialOK, safeOK, out)
			}
		})
	}
}

func TestSkillShowGuide(t *testing.T) {
	offlineEnv(t)
	code, out, errOut := runCLIRaw("skill", "show")
	if code != 0 || errOut != "" || strings.ContainsAny(out, "\r\x1b") || strings.HasPrefix(strings.TrimLeft(out, "\n"), "---") {
		t.Fatalf("skill show: exit %d, stdout %q, stderr %q; want offline plain non-frontmatter guide", code, out, errOut)
	}
	flat := strings.Join(strings.Fields(out), " ")
	lower := strings.ToLower(flat)
	searchAt := regexp.MustCompile(`(?i)\bsearch\w*\b`).FindStringIndex(flat)
	chooseAt := regexp.MustCompile(`(?i)\b(?:choose|select|pick)\w*\b`).FindStringIndex(flat)
	readAfterChoose := chooseAt != nil && regexp.MustCompile(`(?i)\b(?:read|reading)\b`).FindStringIndex(flat[chooseAt[0]:]) != nil
	workflow := strings.Contains(lower, "blip search") && strings.Contains(lower, "blip read") && searchAt != nil && chooseAt != nil && searchAt[0] < chooseAt[0] && readAfterChoose
	negative := func(p string) bool {
		return containsAnyFold(p, []string{"do not", "don't", "never", "avoid", "reject", "forbid", "unsupported", "cannot", "not allowed", "not supported"})
	}
	has := func(marker string, ok func(string) bool) bool {
		return anyParagraph(out, func(p string) bool { return strings.Contains(strings.ToLower(p), marker) && ok(p) })
	}
	exitZero := regexp.MustCompile(`(?i)\bexit(?:s|ed)?(?: (?:status|code))? (?:of )?0\b`)
	errorAtZero := anyParagraph(out, func(p string) bool {
		l := strings.ToLower(p)
		return strings.Contains(l, "error") && exitZero.MatchString(p) && hasAnyWordFold(p, "each", "every", "per") && (hasAnyWordFold(p, "url", "urls", "entry", "entries", "result", "results") || strings.Contains(l, "error.code"))
	})
	facts := []struct {
		name string
		ok   bool
		want string
	}{
		{"markdown headings", regexp.MustCompile(`(?m)^#{1,6} `).MatchString(out), "want plain Markdown headings"},
		{"search then choose then read", workflow, "guide does not teach blip search, then choose, then blip read"},
		{"bounded read", strings.Contains(lower, "read") && (strings.Contains(lower, "bounded") || strings.Contains(lower, "--max-chars")), "guide does not pin a bounded read"},
		{"site rule", has("site:", negative), "guide lacks the site: rule"},
		{"literal double quote rule", has("double quote", negative), "guide lacks the literal double-quote rule"},
		{"outline then section", strings.Contains(lower, "--outline") && strings.Contains(lower, "--section") && strings.Index(lower, "--outline") < strings.Index(lower, "--section"), "guide does not present --outline before --section"},
		{"links separately", has("--links", func(p string) bool {
			return containsAnyFold(p, []string{"separate", "separately", "on its own", "alone", "instead", "independently", "not combine", "not combined", "not with", "mutually exclusive"})
		}), "guide does not say to use --links separately"},
		{"max-chars is per-URL content", has("--max-chars", func(p string) bool {
			l := strings.ToLower(p)
			return (strings.Contains(l, "per-url") || strings.Contains(l, "per url") || strings.Contains(l, "each url")) && containsAnyFold(p, []string{"content", "rune", "character", "text"})
		}), "guide does not pin --max-chars as a per-URL content budget"},
		{"max-chars is not JSON size", anyParagraph(out, func(p string) bool {
			return hasAnyWordFold(p, "json") && (hasAnyWordFold(p, "not", "never") || containsAnyFold(p, []string{"rather than", "instead of"}))
		}), "guide does not say --max-chars is not a JSON size limit"},
		{"truncated", strings.Contains(lower, "truncated"), "guide does not mention truncated"},
		{"final_url is checked", has("final_url", func(p string) bool {
			return containsAnyFold(p, []string{"check", "verify", "inspect", "confirm", "review", "compare", "redirect", "reached", "actual"})
		}), "guide does not teach checking final_url"},
		{"stdout and stderr", hasAnyWordFold(out, "stdout") && hasAnyWordFold(out, "stderr"), "guide does not explain stdout and stderr"},
		{"preserve exit status without reducer", anyParagraph(out, func(p string) bool {
			return containsAnyFold(p, []string{"exit status", "exit code", "process status"}) && containsAnyFold(p, []string{"preserv", "keep", "retain", "report", "without"}) && containsAnyFold(p, []string{"pipe", "piping", "head", "tail", "wc", "filter", "reducer"})
		}), "guide does not teach preserving exit status without a reducer"},
		{"each URL error even at exit 0", errorAtZero, "guide does not teach checking each URL's error even at exit 0"},
		{"search help pointer", strings.Contains(flat, "blip search --help"), "guide lacks the blip search --help pointer"},
		{"read help pointer", strings.Contains(flat, "blip read --help"), "guide lacks the blip read --help pointer"},
	}
	for _, fact := range facts {
		t.Run(fact.name, func(t *testing.T) {
			if !fact.ok {
				t.Errorf("%s: %q", fact.want, out)
			}
		})
	}
	checkReadSizeAndStreamAdvice(t, "skill show", out)
}

func TestSkillInvalidInvocations(t *testing.T) {
	clearReadProxyEnv(t)
	for _, tc := range []struct {
		name     string
		args     []string
		wantCode string
	}{
		{"unknown subcommand", []string{"skill", "bogus"}, "unknown_command"},
		{"show extra positional", []string{"skill", "show", "extra"}, "invalid_flag"},
		{"install extra positional", []string{"skill", "install", "extra"}, "invalid_flag"},
		{"remove extra positional", []string{"skill", "remove", "extra"}, "invalid_flag"},
		{"show unknown flag", []string{"skill", "show", "--bogus"}, "invalid_flag"},
		{"install unknown flag", []string{"skill", "install", "--bogus"}, "invalid_flag"},
		{"remove unknown flag", []string{"skill", "remove", "--bogus"}, "invalid_flag"},
		{"top-level malformed help", []string{"skill", "--help=maybe"}, "invalid_flag"},
		{"show malformed help", []string{"skill", "show", "--help=maybe"}, "invalid_flag"},
		{"install malformed help", []string{"skill", "install", "--help=maybe"}, "invalid_flag"},
		{"remove malformed help", []string{"skill", "remove", "--help=maybe"}, "invalid_flag"},
		{"show extra positional alongside help", []string{"skill", "show", "extra", "--help"}, "invalid_flag"},
		{"install extra positional alongside help", []string{"skill", "install", "--help", "extra"}, "invalid_flag"},
		{"remove unknown flag alongside help", []string{"skill", "remove", "--bogus", "--help"}, "invalid_flag"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, bin := t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("PATH", bin)
			code, out, errOut := runCLIRaw(tc.args...)
			wantJSONCLIError(t, tc.name, code, out, errOut, tc.wantCode)
			if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
				t.Fatalf("invalid invocation had effects in HOME: %v (%v)", entries, err)
			}
		})
	}
}

func TestSkillMissingHome(t *testing.T) {
	clearReadProxyEnv(t)
	for _, home := range []struct {
		name  string
		empty bool
	}{{"missing", false}, {"empty", true}} {
		for _, op := range []string{"install", "remove"} {
			name := op + " " + home.name + " HOME"
			t.Run(name, func(t *testing.T) {
				work := t.TempDir()
				t.Chdir(work)
				t.Setenv("PATH", t.TempDir())
				t.Setenv("HOME", "")
				if !home.empty {
					if err := os.Unsetenv("HOME"); err != nil {
						t.Fatal(err)
					}
				}
				code, out, errOut := runCLIRaw("skill", op)
				wantSkillTextCLIError(t, name, op, code, out, errOut, "home directory", "not defined")
				if entries, err := os.ReadDir(work); err != nil || len(entries) != 0 {
					t.Fatalf("%s: unresolved HOME touched paths: %v (%v)", name, entries, err)
				}
			})
		}
	}
}

func TestSkillRelativeHome(t *testing.T) {
	clearReadProxyEnv(t)
	work, bin := t.TempDir(), t.TempDir()
	t.Chdir(work)
	relative := "relative-home-café-\n-\x1b[31m"
	t.Setenv("HOME", relative)
	t.Setenv("PATH", bin)
	for _, op := range []string{"install", "remove"} {
		t.Run(op, func(t *testing.T) {
			code, out, errOut := runCLIRaw("skill", op)
			wantSkillTextCLIError(t, op+" relative HOME", op, code, out, errOut,
				"home directory", "not absolute", "relative-home-café-", `\n`, `\x1b`)
			if entries, err := os.ReadDir(work); err != nil || len(entries) != 0 {
				t.Fatalf("%s: relative HOME touched paths: %v (%v)", op, entries, err)
			}
		})
	}
}

func TestSkillInstallAndRemoveLifecycle(t *testing.T) {
	clearReadProxyEnv(t)
	home, bin := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin)
	t.Setenv("BLIP_PROXIES", filepath.Join(t.TempDir(), "absent"))
	shared, claude := skillHomePaths(home)
	claudeParent := filepath.Join(home, ".claude")
	skipped := skillOutcome{Path: claude, Status: "skipped", Reason: reasonClaudeNotFound}
	step := func(label, op string, want ...skillOutcome) {
		wantSkillOutcomes(t, label, runSkillSuccess(t, label, "skill", op), want...)
	}
	step("first install", "install", skillOutcome{Path: shared, Status: "installed"}, skipped)
	sharedBytes := readTestFile(t, shared)
	wantSkillWrapper(t, sharedBytes)
	requireAbsent(t, "first install", claude)
	requireAbsent(t, "first install", claudeParent)
	fixedShared := time.Unix(1700000000, 0)
	must(t, os.Chtimes(shared, fixedShared, fixedShared))
	step("second install", "install", skillOutcome{Path: shared, Status: "unchanged"}, skipped)
	wantFileContent(t, "second install", shared, sharedBytes)
	requireMtime(t, "second install", shared, fixedShared)
	requireAbsent(t, "second install", claude)
	requireAbsent(t, "second install", claudeParent)
	marker := addClaudeSentinel(t, bin)
	step("install with Claude", "install", skillOutcome{Path: shared, Status: "unchanged"}, skillOutcome{Path: claude, Status: "installed"})
	requireClaudeNotInvoked(t, "install with Claude", marker)
	wantFileContent(t, "install with Claude", claude, sharedBytes)
	wantSkillWrapper(t, readTestFile(t, claude))
	requireMtime(t, "install with Claude", shared, fixedShared)
	fixedClaude := time.Unix(1700000100, 0)
	must(t, os.Chtimes(claude, fixedClaude, fixedClaude))
	step("repeat install with Claude", "install", skillOutcome{Path: shared, Status: "unchanged"}, skillOutcome{Path: claude, Status: "unchanged"})
	requireClaudeNotInvoked(t, "repeat install with Claude", marker)
	wantFileContent(t, "repeat install with Claude", claude, sharedBytes)
	requireMtime(t, "repeat install with Claude", claude, fixedClaude)
	wantFileContent(t, "repeat install with Claude", shared, sharedBytes)
	requireMtime(t, "repeat install with Claude", shared, fixedShared)
	sharedDir, claudeDir := filepath.Dir(shared), filepath.Dir(claude)
	unrelated := map[string]string{
		filepath.Join(filepath.Dir(sharedDir), "keep-beside.txt"):         "agents beside\n",
		filepath.Join(filepath.Dir(sharedDir), "other-skill", "SKILL.md"): "other agents skill\n",
		filepath.Join(sharedDir, "keep-inside.txt"):                       "agents inside\n",
		filepath.Join(filepath.Dir(claudeDir), "keep-beside.txt"):         "claude beside\n",
		filepath.Join(filepath.Dir(claudeDir), "other-skill", "SKILL.md"): "other claude skill\n",
		filepath.Join(claudeDir, "keep-inside.txt"):                       "claude inside\n",
	}
	for path, content := range unrelated {
		writeTestFile(t, path, content, 0o600)
	}
	must(t, os.Remove(filepath.Join(bin, "claude")))
	requireAbsent(t, "Claude sentinel removed", filepath.Join(bin, "claude"))
	step("first remove", "remove", skillOutcome{Path: shared, Status: "removed"}, skillOutcome{Path: claude, Status: "removed"})
	requireClaudeNotInvoked(t, "first remove", marker)
	requireAbsent(t, "first remove", shared)
	requireAbsent(t, "first remove", claude)
	for _, dir := range []string{sharedDir, filepath.Dir(sharedDir), claudeDir, filepath.Dir(claudeDir)} {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			t.Fatalf("directory %s did not survive removal: %v", dir, err)
		}
	}
	for path, content := range unrelated {
		wantFileContent(t, "first remove unrelated", path, content)
	}
	step("second remove", "remove", skillOutcome{Path: shared, Status: "absent"}, skillOutcome{Path: claude, Status: "absent"})
	requireClaudeNotInvoked(t, "second remove", marker)
	requireAbsent(t, "second remove", shared)
	requireAbsent(t, "second remove", claude)
	for path, content := range unrelated {
		wantFileContent(t, "second remove unrelated", path, content)
	}
}

func TestSkillInstallSkipsWithoutInspectingClaude(t *testing.T) {
	clearReadProxyEnv(t)
	home, bin := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin)
	t.Setenv("BLIP_PROXIES", filepath.Join(t.TempDir(), "absent"))
	shared, claude := skillHomePaths(home)
	claudeParent := filepath.Join(home, ".claude")
	const nondirectory = "this is a regular file, not a directory\n"
	writeTestFile(t, claudeParent, nondirectory, 0o600)

	wantSkillOutcomes(t, "install with nondirectory .claude", runSkillSuccess(t, "install with nondirectory .claude", "skill", "install"), skillOutcome{Path: shared, Status: "installed"}, skillOutcome{Path: claude, Status: "skipped", Reason: reasonClaudeNotFound})
	wantSkillWrapper(t, readTestFile(t, shared))
	wantFileContent(t, "nondirectory .claude", claudeParent, nondirectory)
	if info, err := os.Stat(claudeParent); err != nil || !info.Mode().IsRegular() {
		t.Fatalf(".claude regular file changed: mode %v, error %v", info, err)
	}
}

func TestSkillInstallAndRemoveWithEscapedHome(t *testing.T) {
	clearReadProxyEnv(t)
	home := filepath.Join(t.TempDir(), "café-\"q\"-\\-\n-\x1b[31m-\u2028-home")
	must(t, os.MkdirAll(home, 0o755))
	bin := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin)
	t.Setenv("BLIP_PROXIES", filepath.Join(t.TempDir(), "absent"))
	shared, claude := skillHomePaths(home)
	skipped := skillOutcome{Path: claude, Status: "skipped", Reason: reasonClaudeNotFound}

	wantSkillOutcomes(t, "escaped install without Claude",
		runSkillSuccess(t, "escaped install without Claude", "skill", "install"),
		skillOutcome{Path: shared, Status: "installed"}, skipped)
	wantSkillWrapper(t, readTestFile(t, shared))
	requireAbsent(t, "escaped install without Claude", claude)

	marker := addClaudeSentinel(t, bin)
	wantSkillOutcomes(t, "escaped install with Claude",
		runSkillSuccess(t, "escaped install with Claude", "skill", "install"),
		skillOutcome{Path: shared, Status: "unchanged"}, skillOutcome{Path: claude, Status: "installed"})
	requireClaudeNotInvoked(t, "escaped install with Claude", marker)
	wantSkillWrapper(t, readTestFile(t, claude))

	wantSkillOutcomes(t, "escaped remove",
		runSkillSuccess(t, "escaped remove", "skill", "remove"),
		skillOutcome{Path: shared, Status: "removed"}, skillOutcome{Path: claude, Status: "removed"})
	requireClaudeNotInvoked(t, "escaped remove", marker)
	requireAbsent(t, "escaped remove", shared)
	requireAbsent(t, "escaped remove", claude)
}

func TestSkillFailureEscapesDynamicFilesystemDiagnostic(t *testing.T) {
	clearReadProxyEnv(t)
	home := filepath.Join(t.TempDir(), "café-\"q\"-\\-\n-\x1b[31m-\u2028-home")
	must(t, os.MkdirAll(home, 0o755))
	bin := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin)
	t.Setenv("BLIP_PROXIES", filepath.Join(t.TempDir(), "absent"))
	shared, claude := skillHomePaths(home)
	skillDir := filepath.Dir(shared)
	const agentsContent = "regular file at .agents\n"
	agents := filepath.Join(home, ".agents")
	writeTestFile(t, agents, agentsContent, 0o600)
	checkAgents := func(label string) {
		t.Helper()
		if info, err := os.Lstat(agents); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("%s: .agents regular file not preserved: info %v error %v", label, info, err)
		}
		wantFileContent(t, label+" .agents", agents, agentsContent)
	}
	marker := addClaudeSentinel(t, bin)
	quotedSkillDir := strconv.Quote(skillDir)
	bareSkillDir := strings.TrimSuffix(strings.TrimPrefix(quotedSkillDir, `"`), `"`)
	checkDiagnostic := func(label, line string) {
		t.Helper()
		_, reason, ok := strings.Cut(line, "cannot inspect skill directory")
		if !ok {
			t.Errorf("%s: line %q lacks existing inspect failure reason", label, line)
			return
		}
		if !strings.Contains(reason, quotedSkillDir) && !strings.Contains(reason, bareSkillDir) {
			t.Errorf("%s: reason %q lacks escaped embedded path %s", label, reason, quotedSkillDir)
		}
	}

	code, out, errOut := runCLIRaw("skill", "install")
	dest := wantSkillFailure(t, "escaped dynamic filesystem diagnostic/install", "install", code, out, errOut,
		skillOutcome{Path: shared, Status: "filesystem error", Reason: "not a directory"},
		skillOutcome{Path: claude, Status: "installed"})
	checkDiagnostic("escaped dynamic filesystem diagnostic/install", dest[0])
	requireClaudeNotInvoked(t, "escaped dynamic filesystem diagnostic/install", marker)
	wantSkillWrapper(t, readTestFile(t, claude))
	checkAgents("escaped dynamic filesystem diagnostic/install")

	code, out, errOut = runCLIRaw("skill", "remove")
	dest = wantSkillFailure(t, "escaped dynamic filesystem diagnostic/remove", "remove", code, out, errOut,
		skillOutcome{Path: shared, Status: "filesystem error", Reason: "not a directory"},
		skillOutcome{Path: claude, Status: "removed"})
	checkDiagnostic("escaped dynamic filesystem diagnostic/remove", dest[0])
	requireClaudeNotInvoked(t, "escaped dynamic filesystem diagnostic/remove", marker)
	requireAbsent(t, "escaped dynamic filesystem diagnostic/remove claude", claude)
	checkAgents("escaped dynamic filesystem diagnostic/remove")
}

const (
	foreignWrapper = "foreign wrapper\n"
	editedWrapper  = "---\nname: blip\ndescription: edited regular wrapper\n---\n\nEdited wrapper body.\n"
	partialWrapper = "---\nname: blip\ndescription: partial wrapper without closing delimiter\n"
	parentBlock    = "parent path is a regular file\n"
)

func wantSymlink(t *testing.T, label, link, target string) {
	t.Helper()
	info, err := os.Lstat(link)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("%s symlink not preserved: mode %v error %v", label, info, err)
	}
	if got, err := os.Readlink(link); err != nil || got != target {
		t.Fatalf("%s symlink target = %q, %v; want %q", label, got, err, target)
	}
}

func setupSkillFixture(t *testing.T, kind, op, home, wrapper string) func() {
	t.Helper()
	dir := filepath.Dir(wrapper)
	switch kind {
	case "foreign", "edited", "partial":
		content := map[string]string{"foreign": foreignWrapper, "edited": editedWrapper, "partial": partialWrapper}[kind]
		if kind == "edited" && op == "remove" {
			content = readTestFile(t, wrapper) + "\nEdited.\n"
		}
		writeTestFile(t, wrapper, content, 0o600)
		return func() { wantFileContent(t, kind+" wrapper", wrapper, content) }
	case "symlink-wrapper":
		target := filepath.Join(home, "outside-wrapper-target.txt")
		targetContent := "symlink target bytes\n"
		if op == "remove" {
			targetContent = readTestFile(t, wrapper)
		}
		must(t, os.MkdirAll(dir, 0o755))
		if err := os.Remove(wrapper); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		writeTestFile(t, target, targetContent, 0o600)
		must(t, os.Symlink(target, wrapper))
		return func() {
			wantSymlink(t, "wrapper", wrapper, target)
			wantFileContent(t, "symlink wrapper target", target, targetContent)
		}
	case "symlink-dir":
		target := filepath.Join(home, "outside-skill-dir")
		const keep = "outside skill dir keep\n"
		must(t, os.MkdirAll(filepath.Dir(dir), 0o755))
		must(t, os.RemoveAll(dir))
		writeTestFile(t, filepath.Join(target, "keep.txt"), keep, 0o600)
		must(t, os.Symlink(target, dir))
		return func() {
			wantSymlink(t, "skill directory", dir, target)
			wantFileContent(t, "skill directory symlink target", filepath.Join(target, "keep.txt"), keep)
			requireAbsent(t, "skill directory symlink target", filepath.Join(target, "SKILL.md"))
		}
	case "dir-wrapper":
		must(t, os.RemoveAll(wrapper))
		must(t, os.MkdirAll(wrapper, 0o755))
		const insideContent = "inside directory wrapper\n"
		inside := filepath.Join(wrapper, "inside.txt")
		writeTestFile(t, inside, insideContent, 0o600)
		return func() {
			if info, err := os.Lstat(wrapper); err != nil || !info.IsDir() {
				t.Fatalf("directory wrapper not preserved: mode %v error %v", info, err)
			}
			wantFileContent(t, "directory wrapper content", inside, insideContent)
		}
	case "parent-file":
		must(t, os.MkdirAll(filepath.Dir(dir), 0o755))
		must(t, os.RemoveAll(dir))
		writeTestFile(t, dir, parentBlock, 0o600)
		return func() {
			if info, err := os.Lstat(dir); err != nil || !info.Mode().IsRegular() {
				t.Fatalf("parent regular file not preserved: mode %v error %v", info, err)
			}
			wantFileContent(t, "parent regular file content", dir, parentBlock)
		}
	default:
		t.Fatalf("unknown fixture kind %q", kind)
		return nil
	}
}

func TestSkillConflictAndIO(t *testing.T) {
	type expectation struct {
		status, reason string
	}
	type failureCase struct {
		name, op, kind, failSide, wantOther string
		wantShared, wantClaude              expectation
		claude                              bool
	}
	var cases []failureCase
	for _, fixture := range []struct{ name, kind, status, reason string }{
		{"foreign regular wrapper", "foreign", "conflict", "existing skill wrapper differs from the bundled wrapper"},
		{"edited regular wrapper", "edited", "conflict", "existing skill wrapper differs from the bundled wrapper"},
		{"partial regular wrapper", "partial", "conflict", "existing skill wrapper differs from the bundled wrapper"},
		{"symlink at wrapper", "symlink-wrapper", "conflict", "skill wrapper is a symlink"},
		{"symlink at skill directory", "symlink-dir", "conflict", "skill directory is a symlink"},
		{"directory at wrapper", "dir-wrapper", "conflict", "skill wrapper is a directory, not a regular file"},
		{"regular file at parent", "parent-file", "filesystem error", "skill directory path is a regular file, not a directory"},
	} {
		failed := expectation{status: fixture.status, reason: fixture.reason}
		cases = append(cases,
			failureCase{name: fixture.name + "/install", op: "install", kind: fixture.kind, failSide: "shared",
				wantShared: failed, wantClaude: expectation{status: "installed"}, wantOther: "installed", claude: true},
			failureCase{name: fixture.name + "/remove", op: "remove", kind: fixture.kind, failSide: "shared",
				wantShared: failed, wantClaude: expectation{status: "removed"}, wantOther: "removed", claude: true},
		)
	}
	cases = append(cases,
		failureCase{name: "claude parent regular file/install", op: "install", kind: "parent-file", failSide: "claude",
			wantShared: expectation{status: "installed"},
			wantClaude: expectation{status: "filesystem error", reason: "skill directory path is a regular file, not a directory"},
			wantOther:  "installed", claude: true},
		failureCase{name: "claude symlink at wrapper/remove", op: "remove", kind: "symlink-wrapper", failSide: "claude",
			wantShared: expectation{status: "removed"},
			wantClaude: expectation{status: "conflict", reason: "skill wrapper is a symlink"},
			wantOther:  "removed", claude: true},
		failureCase{name: "mixed conflict and IO/install", op: "install", kind: "mixed",
			wantShared: expectation{status: "conflict", reason: "existing skill wrapper differs from the bundled wrapper"},
			wantClaude: expectation{status: "filesystem error", reason: "skill directory path is a regular file, not a directory"},
			claude:     true},
		failureCase{name: "mixed conflict and IO/remove", op: "remove", kind: "mixed",
			wantShared: expectation{status: "conflict", reason: "existing skill wrapper differs from the bundled wrapper"},
			wantClaude: expectation{status: "filesystem error", reason: "skill directory path is a regular file, not a directory"},
			claude:     true},
		failureCase{name: "shared conflict without Claude/install", op: "install", kind: "foreign", failSide: "shared",
			wantShared: expectation{status: "conflict", reason: "existing skill wrapper differs from the bundled wrapper"},
			wantClaude: expectation{status: "skipped", reason: reasonClaudeNotFound},
			wantOther:  "skipped", claude: false},
	)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearReadProxyEnv(t)
			home, bin := t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("PATH", bin)
			t.Setenv("BLIP_PROXIES", filepath.Join(t.TempDir(), "absent"))
			var marker string
			if tc.claude {
				marker = addClaudeSentinel(t, bin)
			}
			shared, claude := skillHomePaths(home)
			failPath, otherPath := shared, claude
			if tc.failSide == "claude" {
				failPath, otherPath = claude, shared
			}

			if tc.op == "remove" && tc.wantOther == "removed" {
				wantSkillOutcomes(t, "setup install", runSkillSuccess(t, "setup install", "skill", "install"), skillOutcome{Path: shared, Status: "installed"}, skillOutcome{Path: claude, Status: "installed"})
				if marker != "" {
					requireClaudeNotInvoked(t, "setup install", marker)
				}
			}

			var verify func()
			if tc.kind == "mixed" {
				verifyShared := setupSkillFixture(t, "foreign", tc.op, home, shared)
				verifyClaude := setupSkillFixture(t, "parent-file", tc.op, home, claude)
				verify = func() { verifyShared(); verifyClaude() }
			} else {
				verify = setupSkillFixture(t, tc.kind, tc.op, home, failPath)
			}

			code, out, errOut := runCLIRaw("skill", tc.op)
			wantSkillFailure(t, tc.name, tc.op, code, out, errOut,
				skillOutcome{Path: shared, Status: tc.wantShared.status, Reason: tc.wantShared.reason},
				skillOutcome{Path: claude, Status: tc.wantClaude.status, Reason: tc.wantClaude.reason})
			if tc.wantOther != "" {
				if tc.wantOther == "installed" {
					wantSkillWrapper(t, readTestFile(t, otherPath))
				} else {
					requireAbsent(t, tc.name+" other path", otherPath)
				}
			}
			if !tc.claude {
				requireAbsent(t, tc.name+" claude home", filepath.Join(home, ".claude"))
			}
			if marker != "" {
				requireClaudeNotInvoked(t, tc.op, marker)
			}
			verify()
		})
	}
}
