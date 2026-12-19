package cli_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/encador/blip/internal/cli"
)

// stdinOf replaces process stdin for a search query or read URL list.
func stdinOf(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = f
	t.Cleanup(func() {
		os.Stdin = old
		f.Close()
	})
}

// runSearchCanceled exercises selection and validation without letting a valid
// selection reach DuckDuckGo: the canceled context ends the request as
// unreachable before any origin connection.
func runSearchCanceledRaw(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out, errOut bytes.Buffer
	code := cli.Run(ctx, append([]string{"search"}, args...), &out, &errOut)
	return code, out.String(), errOut.String()
}

func runSearchCanceled(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	// The query is valid so flag and proxy selection run before the canceled
	// request; a missing query would stop earlier.
	return runSearchCanceledRaw(t, append(args, "test")...)
}

// runSearchLiveRaw runs search with a context that stays live while finite
// stdin is collected, so validation cases test their local checks rather than
// pre-input cancellation.
func runSearchLiveRaw(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out, errOut bytes.Buffer
	code := cli.Run(ctx, append([]string{"search"}, args...), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestSearchProxySelectionCanceled(t *testing.T) {
	p := newReadSOCKS(t, "")
	pool := readProxyPool(t, p.endpoint)
	missing := filepath.Join(t.TempDir(), "absent")
	const secret = "socks5://sensitive-user@127.0.0.1:1"
	for _, tc := range []struct {
		name string
		env  map[string]string
		args []string
	}{
		{name: "no setting"},
		{name: "single flag", args: []string{"--proxy", p.endpoint}},
		{name: "pool flag", args: []string{"--proxies", pool}},
		{name: "pool env", env: map[string]string{"BLIP_PROXIES": pool}},
		{name: "single env", env: map[string]string{"BLIP_PROXY": p.endpoint}},
		{name: "pool flag over single flag", args: []string{"--proxies", pool, "--proxy", secret}},
		{name: "pool flag over single env", args: []string{"--proxies", pool}, env: map[string]string{"BLIP_PROXY": secret}},
		{name: "single flag over pool env", args: []string{"--proxy", p.endpoint}, env: map[string]string{"BLIP_PROXIES": missing}},
		{name: "pool env over single env", env: map[string]string{"BLIP_PROXIES": pool, "BLIP_PROXY": secret}},
		{name: "no-proxy over invalid flags and envs", args: []string{"--no-proxy", "--proxies", missing, "--proxy", secret}, env: map[string]string{"BLIP_PROXIES": missing, "BLIP_PROXY": secret}},
		{name: "no-proxy over valid trap", args: []string{"--no-proxy", "--proxy", p.endpoint}, env: map[string]string{"BLIP_PROXIES": pool, "BLIP_PROXY": p.endpoint}},
		{name: "false no-proxy uses the valid flag", args: []string{"--no-proxy=false", "--proxy", p.endpoint}, env: map[string]string{"BLIP_PROXIES": missing, "BLIP_PROXY": secret}},
		{name: "blank env is unset", env: map[string]string{"BLIP_PROXIES": "  ", "BLIP_PROXY": "\t"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearReadProxyEnv(t)
			for key, value := range tc.env {
				t.Setenv(key, value)
			}
			before := p.accepts.Load()
			code, out, errOut := runSearchCanceled(t, tc.args...)
			if code != 4 || out != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q; want unreachable with empty stdout", code, out, errOut)
			}
			kind, _ := decodeErr(t, strings.TrimSpace(errOut))
			if kind != "unreachable" {
				t.Fatalf("error code %q, want unreachable", kind)
			}
			if p.accepts.Load() != before {
				t.Fatalf("canceled search connected to the trap %d times", p.accepts.Load()-before)
			}
		})
	}
}

func TestSearchProxyInvalidWinners(t *testing.T) {
	p := newReadSOCKS(t, "")
	pool := readProxyPool(t, p.endpoint)
	missing := filepath.Join(t.TempDir(), "absent")
	nonRegular := t.TempDir()
	oversized := filepath.Join(t.TempDir(), "oversized")
	if err := os.WriteFile(oversized, bytes.Repeat([]byte(" "), (1<<20)+1), 0600); err != nil {
		t.Fatal(err)
	}
	const secret = "socks5://sensitive-user@127.0.0.1:1"
	badPool := readProxyPool(t, " ", secret)
	emptyPool := readProxyPool(t)
	for _, tc := range []struct {
		name, diagnostic, line string
		env                    map[string]string
		args                   []string
		forbidden              []string
	}{
		{name: "blank pool flag", args: []string{"--proxies="}, diagnostic: "--proxies"},
		{name: "empty pool", args: []string{"--proxies", emptyPool}, diagnostic: "--proxies: pool file has no endpoints", forbidden: []string{emptyPool}},
		{name: "blank URL flag", args: []string{"--proxy="}, diagnostic: "--proxy"},
		{name: "invalid URL flag", args: []string{"--proxy", secret}, diagnostic: "--proxy", forbidden: []string{secret}},
		{name: "missing pool", args: []string{"--proxies", missing}, diagnostic: "--proxies: cannot open", forbidden: []string{missing}},
		{name: "non-regular pool", args: []string{"--proxies", nonRegular}, diagnostic: "--proxies: expected a regular pool file", forbidden: []string{nonRegular}},
		{name: "oversized pool", args: []string{"--proxies", oversized}, diagnostic: "--proxies: pool file exceeds 1 MiB", forbidden: []string{oversized}},
		{name: "bad line names its number", args: []string{"--proxies", badPool}, diagnostic: "--proxies: bad SOCKS5 endpoint on line 2", line: "line 2", forbidden: []string{badPool, secret}},
		{name: "invalid pool env", env: map[string]string{"BLIP_PROXIES": badPool}, diagnostic: "BLIP_PROXIES: bad SOCKS5 endpoint on line 2", line: "line 2", forbidden: []string{badPool, secret}},
		{name: "invalid URL env", env: map[string]string{"BLIP_PROXY": secret}, diagnostic: "BLIP_PROXY", forbidden: []string{secret}},
		{name: "missing env pool", env: map[string]string{"BLIP_PROXIES": missing}, diagnostic: "BLIP_PROXIES: cannot open", forbidden: []string{missing}},
		{name: "pool flag over valid URL flag", args: []string{"--proxies", missing, "--proxy", p.endpoint}, diagnostic: "--proxies: cannot open", forbidden: []string{missing}},
		{name: "URL flag over pool env", args: []string{"--proxy", secret}, env: map[string]string{"BLIP_PROXIES": pool}, diagnostic: "--proxy", forbidden: []string{secret}},
		{name: "pool env over URL env", env: map[string]string{"BLIP_PROXIES": missing, "BLIP_PROXY": p.endpoint}, diagnostic: "BLIP_PROXIES: cannot open", forbidden: []string{missing}},
		{name: "false no-proxy validates the winner", args: []string{"--no-proxy=false", "--proxy", secret}, diagnostic: "--proxy", forbidden: []string{secret}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearReadProxyEnv(t)
			for key, value := range tc.env {
				t.Setenv(key, value)
			}
			before := p.accepts.Load()
			code, out, errOut := runSearchCanceled(t, tc.args...)
			if code != 2 || out != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q; want invalid_flag with empty stdout", code, out, errOut)
			}
			kind, msg := decodeErr(t, strings.TrimSpace(errOut))
			if kind != "invalid_flag" || !strings.Contains(msg, "invalid "+tc.diagnostic) || strings.Contains(strings.ToLower(msg), "unknown flag") {
				t.Fatalf("error (%q, %q), want invalid %s", kind, msg, tc.diagnostic)
			}
			if tc.line != "" && !strings.Contains(msg, tc.line) {
				t.Fatalf("error %q does not name %s", msg, tc.line)
			}
			for _, forbidden := range tc.forbidden {
				if strings.Contains(msg, forbidden) {
					t.Fatalf("error %q discloses %q", msg, forbidden)
				}
			}
			if p.accepts.Load() != before {
				t.Fatalf("invalid winner reached the trap %d times", p.accepts.Load()-before)
			}

			// Help wins over invalid proxy values without opening the pool or
			// dialing, and it discloses neither the path nor the secret.
			helpArgs := append(append([]string{}, tc.args...), "--help")
			code, out, errOut = runSearchCanceled(t, helpArgs...)
			if code != 0 || errOut != "" || !strings.HasPrefix(out, "Usage:") {
				t.Fatalf("help with invalid input: exit %d, stdout %q, stderr %q", code, out, errOut)
			}
			for _, forbidden := range tc.forbidden {
				if strings.Contains(out, forbidden) || strings.Contains(errOut, forbidden) {
					t.Fatalf("help with invalid input discloses %q", forbidden)
				}
			}
			if p.accepts.Load() != before {
				t.Fatalf("help reached the trap %d times", p.accepts.Load()-before)
			}
		})
	}
}

func TestSearchProxyRetiredNamesIgnored(t *testing.T) {
	const secret = "socks5://sensitive-user@127.0.0.1:1"
	missing := filepath.Join(t.TempDir(), "absent")
	for _, tc := range []struct{ name, key, value string }{
		{"search pool", "BLIP_SEARCH_PROXIES", missing},
		{"search single", "BLIP_SEARCH_PROXY", secret},
		{"read pool", "BLIP_READ_PROXIES", missing},
		{"read single", "BLIP_READ_PROXY", secret},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearReadProxyEnv(t)
			t.Setenv(tc.key, tc.value)
			code, out, errOut := runSearchCanceled(t)
			if code != 4 || out != "" {
				t.Fatalf("retired %s changed search: exit %d, stdout %q, stderr %q", tc.key, code, out, errOut)
			}
			kind, _ := decodeErr(t, strings.TrimSpace(errOut))
			if kind != "unreachable" {
				t.Fatalf("retired %s produced error code %q, want unreachable", tc.key, kind)
			}
		})
	}
}

func TestSearchProxyPerCallOverride(t *testing.T) {
	p := newReadSOCKS(t, "")
	const secret = "socks5://sensitive-user@127.0.0.1:1"
	clearReadProxyEnv(t)
	t.Setenv("BLIP_PROXY", secret)

	code, out, errOut := runSearchCanceled(t, "--proxy", p.endpoint)
	if code != 4 || out != "" {
		t.Fatalf("valid flag over invalid env: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	kind, _ := decodeErr(t, strings.TrimSpace(errOut))
	if kind != "unreachable" {
		t.Fatalf("valid flag over invalid env: error code %q, want unreachable", kind)
	}

	code, out, errOut = runSearchCanceled(t)
	if code != 2 || out != "" {
		t.Fatalf("next call without the flag: exit %d, stdout %q, stderr %q; want the env winner validated", code, out, errOut)
	}
	kind, msg := decodeErr(t, strings.TrimSpace(errOut))
	if kind != "invalid_flag" || !strings.Contains(msg, "BLIP_PROXY") || strings.Contains(strings.ToLower(msg), "unknown flag") {
		t.Fatalf("next call without the flag: error (%q, %q), want invalid BLIP_PROXY", kind, msg)
	}

	code, out, errOut = runSearchCanceled(t, "--no-proxy")
	if code != 4 || out != "" {
		t.Fatalf("--no-proxy over invalid env: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	kind, _ = decodeErr(t, strings.TrimSpace(errOut))
	if kind != "unreachable" {
		t.Fatalf("--no-proxy over invalid env: error code %q, want unreachable", kind)
	}
}

func TestSearchProxyMalformedNoProxy(t *testing.T) {
	p := newReadSOCKS(t, "")
	clearReadProxyEnv(t)
	before := p.accepts.Load()
	code, out, errOut := runSearchCanceled(t, "--no-proxy=maybe")
	if code != 2 || out != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q; want invalid_flag with empty stdout", code, out, errOut)
	}
	kind, msg := decodeErr(t, strings.TrimSpace(errOut))
	if kind != "invalid_flag" || !strings.Contains(msg, "--no-proxy") || strings.Contains(strings.ToLower(msg), "unknown flag") {
		t.Fatalf("error (%q, %q), want a --no-proxy syntax error", kind, msg)
	}
	if p.accepts.Load() != before {
		t.Fatalf("malformed --no-proxy reached the trap")
	}

	// --no-proxy skips proxy values and pool reads, not the parser: the
	// missing value for a lower flag still fails before any request.
	code, out, errOut = runSearchCanceledRaw(t, "--no-proxy", "--proxies")
	if code != 2 || out != "" {
		t.Fatalf("malformed lower flag: exit %d, stdout %q, stderr %q; want invalid_flag", code, out, errOut)
	}
	kind, msg = decodeErr(t, strings.TrimSpace(errOut))
	if kind != "invalid_flag" || !strings.Contains(msg, "--proxies") || strings.Contains(strings.ToLower(msg), "unknown flag") {
		t.Fatalf("malformed lower flag: error (%q, %q), want a --proxies syntax error", kind, msg)
	}
	if p.accepts.Load() != before {
		t.Fatalf("malformed lower flag reached the trap")
	}
}

func TestSearchInvalidQueryBeforeHTTP(t *testing.T) {
	var hits atomic.Int64
	trap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer trap.Close()
	t.Setenv("BLIP_SEARXNG_URL", trap.URL)
	for _, tc := range []struct {
		name  string
		args  []string
		stdin string
		want  string
	}{
		{"missing", nil, "", "no query"},
		{"blank positional", []string{" \t", "　"}, "", "no query"},
		{"blank stdin", []string{"-"}, "", "no query"},
		{"padded empty stdin", []string{"-"}, " \r\n\t 　", "no query"},
		{"over 500 runes", []string{strings.Repeat("é", 501)}, "", "500"},
		{"over 500 runes with quote", []string{strings.Repeat("é", 501) + "\""}, "", "500"},
		{"oversized stdin", []string{"-"}, strings.Repeat(" ", (64<<10)+1), "64 KiB"},
		{"oversized quote stdin", []string{"-"}, strings.Repeat(" ", 64<<10) + "\"", "64 KiB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdinOf(t, tc.stdin)
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, append([]string{"search"}, tc.args...)...)
			if code != 2 || out.Len() != 0 {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, &out, &errb)
			}
			kind, msg := decodeErr(t, errb.String())
			if kind != "invalid_flag" || !strings.Contains(msg, tc.want) {
				t.Fatalf("error (%q, %q), want invalid_flag containing %q", kind, msg, tc.want)
			}
		})
	}
	if hits.Load() != 0 {
		t.Fatalf("trap saw %d requests", hits.Load())
	}
}

// siteOperatorMsg is the fixed diagnostic for rejected site: queries (DESIGN §6).
const (
	siteOperatorMsg = "search query contains a site: operator. Do not use site: or literal double quotes in search queries."
	doubleQuoteMsg  = "search query contains a literal double quote. Do not use site: or literal double quotes in search queries."
)

// Help wins over a site- or quote-tainted query and an explicit bad pool, as
// over any invalid query input: the output is the ordinary search help.
func TestSearchHelpWinsOverInvalidInput(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	clearReadProxyEnv(t)
	stdinOf(t, "")
	ordinary := runHelp(t, "search", "--help")
	for _, tc := range []struct {
		name  string
		query string
	}{
		{name: "site query", query: "site:example.org"},
		{name: "quoted query", query: `"test"`},
		{name: "site and quote", query: `site:example.org "test"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := runSearchCanceledRaw(t, "--proxies", missing, tc.query, "--help")
			if code != 0 || errOut != "" || out != ordinary {
				t.Fatalf("help with invalid input: exit %d, stdout %q, stderr %q; want ordinary search help", code, out, errOut)
			}
		})
	}
}

// A site: query is rejected locally: validation fails before proxy
// resolution and any egress rather than sending a request the provider
// answers with a challenge.
func TestSearchSiteOperatorRejected(t *testing.T) {
	p := newReadSOCKS(t, "")
	pool := readProxyPool(t, p.endpoint)
	missing := filepath.Join(t.TempDir(), "absent")
	for _, tc := range []struct {
		name  string
		pool  string
		args  []string
		stdin string
	}{
		// A missing winning pool still gives the query diagnostic, not a
		// proxy error, so the check runs before proxy validation.
		{name: "positional alone", pool: missing, args: []string{"site:example.org"}},
		{name: "both site and quote", pool: missing, args: []string{"site:example.org", `"test"`}},
		{name: "positional after a word", pool: missing, args: []string{"ducks", "site:example.org"}},
		{name: "mixed case", pool: missing, args: []string{"Site:EXAMPLE.ORG"}},
		{name: "bare operator", pool: missing, args: []string{"site:"}},
		{name: "exclusion after --", pool: missing, args: []string{"--", "-site:example.org"}},
		{name: "dash mixed case", pool: missing, args: []string{"--", "-SITE:example.org"}},
		{name: "stdin alone", pool: missing, args: []string{"-"}, stdin: "site:example.org"},
		{name: "stdin padded", pool: missing, args: []string{"-"}, stdin: " \r\nsite:example.org\t "},
		{name: "stdin after a tab", pool: missing, args: []string{"-"}, stdin: "ducks\n\tsite:example.org\n"},
		{name: "stdin after a newline", pool: missing, args: []string{"-"}, stdin: "ducks\r\nsite:example.org"},
		// A usable winning pool gives the same rejection with no SOCKS
		// contact, DNS or HTTP.
		{name: "positional with a usable pool", pool: pool, args: []string{"site:example.org"}},
		{name: "stdin with a usable pool", pool: pool, args: []string{"-"}, stdin: "ducks\nsite:example.org\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdinOf(t, tc.stdin)
			clearReadProxyEnv(t)
			before := p.accepts.Load()
			run := runSearchCanceledRaw
			if tc.stdin != "" {
				run = runSearchLiveRaw
			}
			code, out, errOut := run(t, append([]string{"--proxies", tc.pool}, tc.args...)...)
			if code != 2 || out != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q; want invalid_flag with empty stdout", code, out, errOut)
			}
			if strings.Count(errOut, "\n") != 1 || !strings.HasSuffix(errOut, "\n") {
				t.Fatalf("want one JSON stderr line, got %q", errOut)
			}
			kind, msg := decodeErr(t, strings.TrimSpace(errOut))
			if kind != "invalid_flag" || msg != siteOperatorMsg {
				t.Fatalf("error (%q, %q), want invalid_flag with the fixed diagnostic %q", kind, msg, siteOperatorMsg)
			}
			if strings.Contains(msg, "example.org") {
				t.Fatalf("diagnostic %q echoes the site value", msg)
			}
			if p.accepts.Load() != before {
				t.Fatalf("rejected query reached the trap %d times", p.accepts.Load()-before)
			}
		})
	}
}

// Literal ASCII double quotes are rejected locally in any position: validation
// fails before proxy resolution and any egress, with a fixed diagnostic that
// does not echo the query.
func TestSearchDoubleQuoteRejected(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	for _, tc := range []struct {
		name  string
		args  []string
		stdin string
	}{
		{name: "quoted word", args: []string{`"test"`}},
		{name: "quoted prefix with words", args: []string{`"test" in here`}},
		{name: "quote after a word", args: []string{"another", `"test"`}},
		{name: "quote inside a word", args: []string{`ab"cd`}},
		{name: "single unmatched quote", args: []string{`"`}},
		{name: "escaped quote", args: []string{`test\"`}},
		{name: "padded multiline stdin quote", args: []string{"-"}, stdin: " \r\n\tfirst line with \"quoted\" text\nsecond line\t \n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdinOf(t, tc.stdin)
			clearReadProxyEnv(t)
			run := runSearchCanceledRaw
			if tc.stdin != "" {
				run = runSearchLiveRaw
			}
			code, out, errOut := run(t, append([]string{"--proxies", missing}, tc.args...)...)
			if code != 2 || out != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q; want invalid_flag with empty stdout", code, out, errOut)
			}
			if strings.Count(errOut, "\n") != 1 || !strings.HasSuffix(errOut, "\n") {
				t.Fatalf("want one JSON stderr line, got %q", errOut)
			}
			kind, msg := decodeErr(t, strings.TrimSpace(errOut))
			if kind != "invalid_flag" || msg != doubleQuoteMsg {
				t.Fatalf("error (%q, %q), want invalid_flag with the fixed diagnostic %q", kind, msg, doubleQuoteMsg)
			}
		})
	}
}

// The existing stdin and size diagnostics still win over the site: check.
func TestSearchSiteOperatorOrdering(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	for _, tc := range []struct {
		name  string
		args  []string
		stdin string
		want  string
	}{
		{name: "rune cap wins", args: []string{strings.Repeat("é", 501) + `" site:x`}, want: "500"},
		{name: "stdin cap wins", args: []string{"-"}, stdin: strings.Repeat("site:x ", (64<<10)/7+1) + `"`, want: "64 KiB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdinOf(t, tc.stdin)
			clearReadProxyEnv(t)
			run := runSearchCanceledRaw
			if tc.stdin != "" {
				run = runSearchLiveRaw
			}
			code, out, errOut := run(t, append([]string{"--proxies", missing}, tc.args...)...)
			if code != 2 || out != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q; want invalid_flag with empty stdout", code, out, errOut)
			}
			kind, msg := decodeErr(t, strings.TrimSpace(errOut))
			if kind != "invalid_flag" || !strings.Contains(msg, tc.want) {
				t.Fatalf("error (%q, %q), want the existing diagnostic containing %q", kind, msg, tc.want)
			}
		})
	}
}

// Ordinary words and URLs that merely contain site: — plus apostrophes,
// typographic quotes, and plain stdin — pass both query checks and reach
// existing proxy validation, proven without egress by a missing pool.
func TestSearchSiteOperatorPassedThrough(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	for _, tc := range []struct {
		name  string
		args  []string
		stdin string
	}{
		{name: "embedded word", args: []string{"website:ducks"}},
		{name: "hyphenated word", args: []string{"on-site:ducks"}},
		{name: "site inside a url path", args: []string{"https://example.org/site:ducks"}},
		{name: "site inside a url query", args: []string{"https://example.org/?q=site:ducks"}},
		{name: "bare word without colon", args: []string{"site"}},
		{name: "dashed word without colon", args: []string{"--", "-site"}},
		// One leading "-" is stripped; two dashes are not the exclusion form.
		{name: "two leading dashes", args: []string{"--", "--site:ducks"}},
		{name: "stdin embedded word", args: []string{"-"}, stdin: "website:ducks"},
		{name: "plain word test", args: []string{"test"}},
		{name: "apostrophe", args: []string{"don't"}},
		{name: "typographic quotes", args: []string{"“test”"}},
		{name: "plain stdin", args: []string{"-"}, stdin: "test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdinOf(t, tc.stdin)
			clearReadProxyEnv(t)
			run := runSearchCanceledRaw
			if tc.stdin != "" {
				run = runSearchLiveRaw
			}
			code, out, errOut := run(t, append([]string{"--proxies", missing}, tc.args...)...)
			if code != 2 || out != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q; want invalid_flag with empty stdout", code, out, errOut)
			}
			kind, msg := decodeErr(t, strings.TrimSpace(errOut))
			if kind != "invalid_flag" || !strings.Contains(msg, "invalid --proxies: cannot open") {
				t.Fatalf("error (%q, %q), want the missing-pool proxy diagnostic", kind, msg)
			}
			if strings.Contains(msg, "search query contains") || strings.Contains(msg, "Do not use site:") {
				t.Fatalf("accepted query was rejected by query validation: %q", msg)
			}
		})
	}
}

// The search help carries the pool's retry limit, the qualifying-failure
// rule and the two debug routing fields (DESIGN §6), drops stale claims,
// and states the query warning once on its own line immediately before the
// shell/script guidance.
func TestSearchHelpContent(t *testing.T) {
	args := []string{"search", "--help"}
	runHelpFactCases(t, []helpFactCase{
		{
			name: "pool rotation and retry rule",
			args: args,
			want: []string{
				"DuckDuckGo Lite",
				"one initial endpoint",
				"three distinct alternates",
				"202 challenges",
				"unusable search page",
				"local policy refusals",
				"oversized bodies",
				"single --proxy",
			},
			regexps: []string{`(?i)no mode falls back to direct`},
		},
		{
			name: "routing debug fields",
			args: args,
			want: []string{"proxy_url", "proxy_rotations", "0 = none"},
		},
	})
	text := runHelp(t, args...)
	composed := runHelp(t, "--help")
	for _, stale := range []string{
		"does not report the selected proxy",
		"no proxy retry",
		"Specifying a site with site: is not supported.",
	} {
		for name, doc := range map[string]string{"search": text, "top-level": composed} {
			if strings.Contains(doc, stale) {
				t.Errorf("%s help keeps the stale claim %q", name, stale)
			}
		}
	}
	if got := exactLineCount(text, searchWarningLine); got != 1 {
		t.Errorf("search help carries the query warning on its own line %d times, want exactly 1", got)
	}
	if got := strings.Count(text, searchWarningLine); got != 1 {
		t.Errorf("search help carries the query warning %d times, want exactly 1", got)
	}
	flat := strings.Join(strings.Fields(text), " ")
	if got := strings.Count(flat, searchShellGuidance); got != 1 {
		t.Errorf("search help carries the shell/script guidance %d times, want exactly 1", got)
	}
	if !strings.Contains(flat, searchWarningLine+" "+searchShellGuidance) {
		t.Error("search help does not place the shell/script guidance directly after the query warning")
	}
}
