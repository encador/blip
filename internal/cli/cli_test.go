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
	if got, want := runHelp(t, "--version"), "blip dev\ncommit dev\ndate dev\n"; got != want {
		t.Fatalf("--version output %q, want %q", got, want)
	}
}

func TestBareHelpMatchesHelpFlag(t *testing.T) {
	clearReadProxyEnv(t)
	t.Setenv("BLIP_PROXIES", filepath.Join(t.TempDir(), "absent"))
	var bareOut, bareErr bytes.Buffer
	bareCode := cli.Run(context.Background(), nil, &bareOut, &bareErr)
	if bareCode != 0 || bareErr.Len() != 0 {
		t.Fatalf("bare blip: exit %d, stdout %q, stderr %q; want exit 0 with empty stderr", bareCode, &bareOut, &bareErr)
	}
	var helpOut, helpErr bytes.Buffer
	helpCode := cli.Run(context.Background(), []string{"--help"}, &helpOut, &helpErr)
	if helpCode != 0 || helpErr.Len() != 0 {
		t.Fatalf("--help: exit %d, stdout %q, stderr %q; want exit 0 with empty stderr", helpCode, &helpOut, &helpErr)
	}
	if bareOut.String() != helpOut.String() {
		t.Fatalf("bare output differs from --help:\nbare: %q\nhelp: %q", bareOut.String(), helpOut.String())
	}
	if !strings.HasPrefix(bareOut.String(), "Usage:") {
		t.Fatalf("bare output is not the help document: %q", bareOut.String())
	}
}

func TestComposedHelp(t *testing.T) {
	text := runHelp(t, "--help", "--version")
	search := runHelp(t, "search", "--help")
	read := runHelp(t, "read", "--help")
	header, sections, ok := strings.Cut(text, "\n\n"+search)
	if !ok || sections != "\n"+read || strings.Count(text, "Usage:\n") != 3 {
		t.Fatalf("composed help does not have exactly the two verbatim command sections: %q", text)
	}
	for name, help := range map[string]string{"header": header, "search": search, "read": read} {
		if strings.ContainsAny(help, "\r\x1b") || !strings.HasPrefix(help, "Usage:\n") {
			t.Errorf("%s help is not plain usage text: %q", name, help)
		}
	}
	for _, want := range []string{"stdout", "stderr", "exit status", "unsupported media type", "7  multi-URL read"} {
		if !strings.Contains(header, want) {
			t.Errorf("header missing %q", want)
		}
	}
	for _, want := range []string{"DuckDuckGo Lite", "blip search [flags] -", "0 success", "2 bad arguments", "3 no results", "4 unreachable", "5 upstream"} {
		if !strings.Contains(search, want) {
			t.Errorf("search help missing %q", want)
		}
	}
	// The search wording and layout are pinned once in TestSearchHelpContent;
	// cutting the exact section above already pins its single verbatim copy
	// in the composed top-level help.
	for _, retired := range []string{"SearXNG", "doctor", "instance up", "instance down", "--url", "--limit", "--time-range", "--query"} {
		if strings.Contains(text, retired) {
			t.Errorf("help advertises retired surface %q", retired)
		}
	}

	// Both command sections carry the shared proxy flags and their
	// precedence; the names themselves are defined once in the whole
	// composed document, not repeated as a definition in each section.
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
	for _, definition := range []*regexp.Regexp{
		regexp.MustCompile(`(?mi)^[ \t]*BLIP_PROXIES[ \t]+[^\n]*pool file`),
		regexp.MustCompile(`(?mi)^[ \t]*BLIP_PROXY[ \t]+[^\n]*SOCKS5 URL`),
	} {
		if !definition.MatchString(header) || len(definition.FindAllString(text, -1)) != 1 {
			t.Errorf("want one shared definition in the header matching %s", definition)
		}
	}
}

var proxyPrecedence = regexp.MustCompile(`(?i)--no-proxy\s*>\s*--proxies(?:\s+FILE)?\s*>\s*--proxy(?:\s+URL)?\s*>\s*BLIP_PROXIES\s*>\s*BLIP_PROXY\s*>\s*direct`)

// searchWarningLine is the composed search-help sentence for rejected query
// syntax.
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
