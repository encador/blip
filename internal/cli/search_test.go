package cli_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/encador/blip/internal/state"
	"github.com/encador/blip/internal/testutil"
)

// isolate removes every configuration source and points the account-home seam
// at a disposable home with no managed state. XDG_STATE_HOME is set to a
// different directory: the managed path must never come from the environment.
func isolate(t *testing.T) {
	t.Helper()
	t.Setenv("BLIP_SEARXNG_URL", "")
	t.Setenv("SEARXNG_URL", "")
	t.Setenv("BLIP_SEARCH_PROXIES", "")
	t.Setenv("BLIP_SEARCH_PROXY", "")
	t.Setenv("PATH", t.TempDir()) // Never detect the dev VM runtime in a CLI fixture.
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	home := t.TempDir()
	old := state.LookupAccountHome
	state.LookupAccountHome = func(uid string) (string, error) {
		if uid != strconv.Itoa(os.Getuid()) {
			return "", fmt.Errorf("test: account lookup asked for uid %q, want %q", uid, strconv.Itoa(os.Getuid()))
		}
		return home, nil
	}
	t.Cleanup(func() { state.LookupAccountHome = old })
}

// stdinOf replaces the process stdin with the given content for the
// duration of the test; the CLI reads os.Stdin for --query -.
func stdinOf(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write stdin file: %v", err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open stdin file: %v", err)
	}
	old := os.Stdin
	os.Stdin = f
	t.Cleanup(func() {
		os.Stdin = old
		f.Close()
	})
}

// canned installs a two-result response with an unknown bang in the echo.
func canned(s *testutil.SearXNG) {
	s.RespondSearch("!gihub nerdctl", []testutil.Result{
		{Title: "nerdctl", URL: "https://example.com/nerdctl", Content: "Docker-compatible CLI for containerd.", Engines: []string{"google"}, Score: 3.2},
		{Title: "nerdctl docs", URL: "https://example.com/docs", Content: "Docs.", Engines: []string{"duckduckgo"}, Score: 1.5},
	}, [][]string{{"brave", "Suspended: too many requests"}})
}

func TestSearchPipedJSON(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	canned(s)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url", s.URL, "search", "nerdctl")
	if code != 0 {
		t.Fatalf("search: exit code %d, want 0", code)
	}
	wantStderr := "blip: unknown bang \"!gihub\" searched as text\n" +
		"blip: unresponsive engine brave: Suspended: too many requests\n"
	if errb.String() != wantStderr {
		t.Fatalf("search stderr:\n got: %q\nwant: %q (both warnings; the mode no longer suppresses either)", errb.String(), wantStderr)
	}
	blob := out.String()
	if strings.Count(blob, "\n") != 1 || !strings.HasSuffix(blob, "\n") {
		t.Fatalf("stdout must be a single JSON line: %q", blob)
	}
	var env map[string]any
	if err := json.Unmarshal([]byte(blob), &env); err != nil {
		t.Fatalf("stdout is not JSON: %v", err)
	}
	wantKeys := []string{"schema", "query", "results", "unresponsive_engines", "unknown_bangs"}
	if len(env) != len(wantKeys) {
		t.Fatalf("envelope keys %v, want exactly %v", env, wantKeys)
	}
	for _, k := range wantKeys {
		if _, ok := env[k]; !ok {
			t.Fatalf("envelope key %q missing: %v", k, env)
		}
	}
	if env["schema"] != float64(1) {
		t.Fatalf("schema = %v, want 1", env["schema"])
	}
	if env["query"] != "!gihub nerdctl" {
		t.Fatalf("query = %v, want the instance's echo", env["query"])
	}
	if res, ok := env["results"].([]any); !ok || len(res) != 2 {
		t.Fatalf("results = %v, want the two canned results", env["results"])
	}
	if got, ok := env["unresponsive_engines"].([]any); !ok || len(got) != 1 {
		t.Fatalf("unresponsive_engines = %v, want one passthrough entry", env["unresponsive_engines"])
	}
	if got, ok := env["unknown_bangs"].([]any); !ok || len(got) != 1 || got[0] != "!gihub" {
		t.Fatalf("unknown_bangs = %v, want [\"!gihub\"]", env["unknown_bangs"])
	}
}

func TestSearchURLsMode(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	canned(s)

	t.Run("piped", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "search", "nerdctl", "--url", s.URL, "--urls")
		if code != 0 {
			t.Fatalf("exit code %d, want 0", code)
		}
		want := "https://example.com/nerdctl\nhttps://example.com/docs\n"
		if out.String() != want {
			t.Fatalf("--urls piped: stdout %q, want %q", out.String(), want)
		}
		// Warnings are independent of the payload mode: the fixture's
		// unknown bang and unresponsive engine both warn on stderr.
		w := "blip: unknown bang \"!gihub\" searched as text\n" +
			"blip: unresponsive engine brave: Suspended: too many requests\n"
		if errb.String() != w {
			t.Fatalf("--urls piped stderr:\n got: %q\nwant: %q", errb.String(), w)
		}
	})

	t.Run("char device", func(t *testing.T) {
		// --urls is always text; with the mode gone, a character
		// device gets the same lines (written where they vanish, the
		// exit code is the pin).
		devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		if err != nil {
			t.Fatalf("open %s: %v", os.DevNull, err)
		}
		defer devnull.Close()
		var errb bytes.Buffer
		code := runCLI(t, devnull, &errb, "search", "nerdctl", "--url", s.URL, "--urls")
		if code != 0 {
			t.Fatalf("--urls on a char device: exit code %d, want 0", code)
		}
	})
}

func TestSearchURLAfterCommandWord(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	canned(s)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "nerdctl", "--url", s.URL)
	if code != 0 {
		t.Fatalf("--url after the command word: exit code %d, want 0", code)
	}
	if seen := s.Requests(); len(seen) == 0 || seen[0].Params.Get("q") != "nerdctl" {
		t.Fatalf("--url after the command word did not reach the instance: %v", seen)
	}

	var out2, errb2 bytes.Buffer
	code = runCLI(t, &out2, &errb2, "search", "x", "--url", "://bad")
	if code != 2 {
		t.Fatalf("bad --url after the command word: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb2.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("bad --url after the command word: error code %q, want invalid_flag", errCode)
	}
}

func TestSearchUnknownBangsWarnOnStderr(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	canned(s)

	// JSON mode: the envelope carries the bangs and stderr still warns
	// in plain text (the JSON object shape on stderr is for errors).
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "nerdctl", "--url", s.URL)
	if code != 0 {
		t.Fatalf("unknown bangs: exit code %d, want 0 (a warning, not an error)", code)
	}
	want := "blip: unknown bang \"!gihub\" searched as text\n" +
		"blip: unresponsive engine brave: Suspended: too many requests\n"
	if errb.String() != want {
		t.Fatalf("stderr:\n got: %q\nwant: %q (both warnings always)", errb.String(), want)
	}
	var env map[string]any
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("stdout is not the envelope: %v", err)
	}
	if got, _ := env["unknown_bangs"].([]any); len(got) != 1 || got[0] != "!gihub" {
		t.Fatalf("unknown_bangs = %v, want [\"!gihub\"]", env["unknown_bangs"])
	}
}

func TestSearchExternalBang(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	const target = "https://duckduckgo.com/?q=x"
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", target)
		w.WriteHeader(http.StatusFound)
	})

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "!!g", "x", "--url", s.URL)
	if code != 2 {
		t.Fatalf("external bang: exit code %d, want 2", code)
	}
	if out.Len() != 0 {
		t.Fatalf("external bang wrote to stdout: %q", out.String())
	}
	errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "external_bang" {
		t.Fatalf("external bang: error code %q, want external_bang", errCode)
	}
	if !strings.Contains(message, target) {
		t.Fatalf("external bang: message %q does not name the target %q", message, target)
	}
}

func TestSearchLimit(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	s.RespondSearch("x", testutil.Fill(12), nil)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "x", "--url", s.URL, "--limit", "5")
	if code != 0 {
		t.Fatalf("--limit 5: exit code %d, want 0", code)
	}
	var env map[string]any
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("--limit 5: stdout is not the envelope: %v", err)
	}
	if res, _ := env["results"].([]any); len(res) != 5 {
		t.Fatalf("--limit 5: %d results, want 5", len(res))
	}

	var out2, errb2 bytes.Buffer
	code = runCLI(t, &out2, &errb2, "search", "x", "--url", s.URL, "-n", "3")
	if code != 0 {
		t.Fatalf("-n 3: exit code %d, want 0", code)
	}
	var env2 map[string]any
	if err := json.Unmarshal(out2.Bytes(), &env2); err != nil {
		t.Fatalf("-n 3: stdout is not the envelope: %v", err)
	}
	if res, _ := env2["results"].([]any); len(res) != 3 {
		t.Fatalf("-n 3: %d results, want 3", len(res))
	}

	for _, bad := range []string{"0", "-1", "abc"} {
		var out3, errb3 bytes.Buffer
		code := runCLI(t, &out3, &errb3, "search", "x", "--url", s.URL, "--limit", bad)
		if code != 2 {
			t.Fatalf("--limit %s: exit code %d, want 2", bad, code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb3.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("--limit %s: error code %q, want invalid_flag", bad, errCode)
		}
	}
}

func TestSearchTimeRange(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	canned(s)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "nerdctl", "--url", s.URL, "--time-range", "day")
	if code != 0 {
		t.Fatalf("--time-range day: exit code %d, want 0", code)
	}
	seen := s.Requests()
	last := seen[len(seen)-1]
	if last.Params.Get("time_range") != "day" {
		t.Fatalf("--time-range day sent time_range %q, want day", last.Params.Get("time_range"))
	}

	var out2, errb2 bytes.Buffer
	code = runCLI(t, &out2, &errb2, "search", "nerdctl", "--url", s.URL, "--time-range", "hour")
	if code != 2 {
		t.Fatalf("--time-range hour: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb2.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("--time-range hour: error code %q, want invalid_flag", errCode)
	}
}

func TestSearchQueryFromStdin(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	canned(s)

	stdinOf(t, " nerdctl extra\n")
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "--query", "-", "--url", s.URL)
	if code != 0 {
		t.Fatalf("--query -: exit code %d, want 0", code)
	}
	if seen := s.Requests(); len(seen) == 0 || seen[0].Params.Get("q") != "nerdctl extra" {
		t.Fatalf("--query - did not send the trimmed stdin query: %v", seen)
	}

	for name, content := range map[string]string{"empty": "", "whitespace": " \n\t \n"} {
		t.Run(name, func(t *testing.T) {
			stdinOf(t, content)
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, "search", "--query", "-", "--url", s.URL)
			if code != 2 {
				t.Fatalf("stdin %q: exit code %d, want 2", content, code)
			}
			errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
			if errCode != "invalid_flag" {
				t.Fatalf("stdin %q: error code %q, want invalid_flag", content, errCode)
			}
		})
	}

	var outC, errbC bytes.Buffer
	code = runCLI(t, &outC, &errbC, "search", "positional", "--query", "-", "--url", s.URL)
	if code != 2 {
		t.Fatalf("positional plus --query -: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errbC.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("positional plus --query -: error code %q, want invalid_flag", errCode)
	}

	var outT, errbT bytes.Buffer
	code = runCLI(t, &outT, &errbT, "search", "--query", "text", "--url", s.URL)
	if code != 2 {
		t.Fatalf("--query text: exit code %d, want 2", code)
	}
	errCode, _ = decodeErr(t, strings.TrimSpace(errbT.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("--query text: error code %q, want invalid_flag", errCode)
	}
}

func TestSearchNoQuery(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	canned(s)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "--url", s.URL)
	if code != 2 {
		t.Fatalf("no query: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("no query: error code %q, want invalid_flag", errCode)
	}

	// Argument errors win over configuration: an unconfigured search
	// with no query is still exit 2, not the exit-4 hint.
	var out2, errb2 bytes.Buffer
	code = runCLI(t, &out2, &errb2, "search")
	if code != 2 {
		t.Fatalf("no query, nothing configured: exit code %d, want 2", code)
	}
}

func TestSearchQueryLength(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	canned(s)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", strings.Repeat("q", 500), "--url", s.URL)
	if code != 0 {
		t.Fatalf("500-rune query: exit code %d, want 0", code)
	}

	var out2, errb2 bytes.Buffer
	code = runCLI(t, &out2, &errb2, "search", strings.Repeat("é", 501), "--url", s.URL)
	if code != 2 {
		t.Fatalf("501-rune query: exit code %d, want 2 (runes, not bytes)", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb2.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("501-rune query: error code %q, want invalid_flag", errCode)
	}
}

func TestSearchZeroResults(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	s.RespondSearch("zzz", nil, nil)

	t.Run("piped", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "search", "zzz", "--url", s.URL)
		if code != 3 {
			t.Fatalf("zero results: exit code %d, want 3", code)
		}
		var env map[string]any
		if err := json.Unmarshal(out.Bytes(), &env); err != nil {
			t.Fatalf("zero results: stdout is not the envelope: %v", err)
		}
		if !strings.Contains(out.String(), `"results":[]`) {
			t.Fatalf("zero results: envelope %q does not carry results:[]", out.String())
		}
	})

	t.Run("urls", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "search", "zzz", "--url", s.URL, "--urls")
		if code != 3 {
			t.Fatalf("zero results --urls: exit code %d, want 3", code)
		}
		if out.Len() != 0 {
			t.Fatalf("zero results --urls wrote to stdout: %q", out.String())
		}
	})
}

func TestSearchFailureTaxonomy(t *testing.T) {
	isolate(t)

	t.Run("unreachable", func(t *testing.T) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		addr := l.Addr().String()
		l.Close()

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "search", "x", "--url", "http://"+addr)
		if code != 4 {
			t.Fatalf("unreachable: exit code %d, want 4", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "unreachable" {
			t.Fatalf("unreachable: error code %q, want unreachable", errCode)
		}
	})

	t.Run("format_refused", func(t *testing.T) {
		s := testutil.Start(t)
		s.Respond(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte("<html><body>403</body></html>"))
		})
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "search", "x", "--url", s.URL)
		if code != 5 {
			t.Fatalf("403: exit code %d, want 5", code)
		}
		errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "format_refused" {
			t.Fatalf("403: error code %q, want format_refused", errCode)
		}
		if !strings.Contains(message, "search.formats") {
			t.Fatalf("403: message %q does not hint search.formats", message)
		}
		// The 403 states the fact and its advice is conditional: the cause
		// is not knowable from the status itself (DESIGN §6, 2026-11-28),
		// so an unconditional settings.yml instruction is the guess this
		// case forbids.
		if !strings.Contains(message, "403") {
			t.Fatalf("403: message %q does not state the 403", message)
		}
		low := strings.ToLower(message)
		conditional := func(s string) bool {
			return strings.Contains(s, "if ") || strings.Contains(s, "when ") || strings.Contains(s, "unless ")
		}
		if at := strings.Index(low, "settings.yml"); at >= 0 {
			if !conditional(low[:at]) {
				t.Fatalf("403: message %q gives the settings.yml advice unconditionally", message)
			}
		} else if !conditional(low) {
			t.Fatalf("403: message %q carries no conditional advice", message)
		}
	})

	t.Run("http_error", func(t *testing.T) {
		s := testutil.Start(t)
		s.Respond(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "search", "x", "--url", s.URL)
		if code != 4 {
			t.Fatalf("500: exit code %d, want 4", code)
		}
		errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "http_error" {
			t.Fatalf("500: error code %q, want http_error", errCode)
		}
		if !strings.Contains(message, "500") {
			t.Fatalf("500: message %q does not name the status", message)
		}
	})

	t.Run("unexpected_redirect", func(t *testing.T) {
		s := testutil.Start(t)
		const target = "/search2?q=x"
		s.Respond(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", target)
			w.WriteHeader(http.StatusFound)
		})
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "search", "x", "--url", s.URL)
		if code != 4 {
			t.Fatalf("same-origin 302: exit code %d, want 4", code)
		}
		errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "unexpected_redirect" {
			t.Fatalf("same-origin 302: error code %q, want unexpected_redirect", errCode)
		}
		if !strings.Contains(message, target) {
			t.Fatalf("same-origin 302: message %q does not name the target %q", message, target)
		}
		if !strings.Contains(message, "not followed") {
			t.Fatalf("same-origin 302: message %q does not state that the redirect was not followed", message)
		}
		if out.Len() != 0 {
			t.Fatalf("same-origin 302 wrote to stdout: %q", out.String())
		}
	})

	t.Run("invalid_response", func(t *testing.T) {
		s := testutil.Start(t)
		s.Respond(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("{}"))
		})
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "search", "x", "--url", s.URL)
		if code != 5 {
			t.Fatalf("200 {}: exit code %d, want 5", code)
		}
		errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_response" {
			t.Fatalf("200 {}: error code %q, want invalid_response", errCode)
		}
		// The body failure for `{}` is the missing upstream results key: the
		// message names what failed rather than claiming the instance is down.
		if !strings.Contains(strings.ToLower(message), "results") {
			t.Fatalf("200 {}: message %q does not name the body failure (no results key)", message)
		}
		if out.Len() != 0 {
			t.Fatalf("200 {} wrote to stdout: %q", out.String())
		}
	})
}

func TestSearchHelp(t *testing.T) {
	isolate(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "--help")
	if code != 0 {
		t.Fatalf("search --help: exit code %d, want 0", code)
	}
	text := out.String()
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		t.Fatalf("search --help must be text: %q", text)
	}
	for _, want := range []string{"--limit", "--time-range", "--urls", "--query", "!gh", "Common forms:", "!!"} {
		if !strings.Contains(text, want) {
			t.Fatalf("search --help does not mention %q: %q", want, text)
		}
	}
	// Corrected in place by job 0301 (case 6 of job 0299): the loop used to
	// require ":fr", the language prefix of the ":fr !wp" example the fix
	// replaces because it teaches wikipedia, an engine the embedded keep_only
	// set dropped. The language-selection form is pinned structurally instead,
	// so the replacement example passes with any two-letter prefix.
	if !regexp.MustCompile(`:[a-z]{2}\s+![a-z0-9]+`).MatchString(text) {
		t.Fatalf("search --help carries no language-prefixed bang example (:xx !bang): %q", text)
	}
	if errb.Len() != 0 {
		t.Fatalf("search --help wrote to stderr: %q", errb.String())
	}
}

// Cases pinned by review 0025 for the task 2 diff.

// Case 2 of job 0289 (routing) — `search --help` prints search's own section,
// exit 0, stderr empty: the limit flag and the query syntax, and it does not
// print read's section. Measured at this base: green (search has carried its
// own text since M1); the case freezes it against the composed surface.
func TestSearchHelpIsItsOwnSection(t *testing.T) {
	isolate(t)

	text := runHelp(t, "search", "--help")
	wantSectionUsage(t, "search --help", text, "search")
	for _, want := range []string{"--limit", "!gh"} {
		if !strings.Contains(text, want) {
			t.Fatalf("search --help does not mention %q: %q", want, text)
		}
	}
	if strings.Contains(text, "blip read") {
		t.Fatalf("search --help prints read's section: %q", text)
	}
}

// Case 12 of review 0291 (one of the four spellings job 0288 measured): a
// parse error beats --help inside a command's own flagset, so
// `search --help --version` is exit 2 `invalid_flag` with stdout empty and no
// help text. --version is top-level only, removed from every subcommand
// flagset, so pflag rejects it before the help check runs; the rule is
// uniform with any unknown flag, and --help wins over a bad --url alone
// (--url is validated after the flagset parses). One representative is
// pinned; permutations of the same rule (`instance down --image x --help`) are
// not.
// Measured at this base: exit 2, `invalid_flag` "unknown flag: --version",
// stdout empty — green, so this pins the outcome rather than reddening.
func TestSearchHelpLosesToParseError(t *testing.T) {
	isolate(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "--help", "--version")
	if code != 2 {
		t.Fatalf("search --help --version: exit %d, want 2; stderr %q", code, errb.String())
	}
	if out.Len() != 0 {
		t.Fatalf("search --help --version printed help to stdout: %q", out.String())
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("search --help --version stderr must be a single-line JSON object: %q", errb.String())
	}
	errCode, _ := decodeErr(t, line)
	if errCode != "invalid_flag" {
		t.Fatalf("search --help --version: error code %q, want invalid_flag", errCode)
	}
}

// Case 13 of review 0291: an unknown word's post-word bad --url does not
// outrank --help — `frobnicate --url=garbage --help` is exit 0 with the
// complete document on stdout and stderr empty (the same document `--help`
// prints), not the unknown_command error the bare word answers.
// Measured at this base: exit 0, 3315 bytes byte-identical to `blip --help`,
// stderr empty — green.
func TestUnknownWordBadURLHelpPrintsCompleteDocument(t *testing.T) {
	isolate(t)

	text := runHelp(t, "frobnicate", "--url=garbage", "--help")
	if want := runHelp(t, "--help"); text != want {
		t.Fatalf("frobnicate --url=garbage --help printed %d bytes, want the complete document `blip --help` prints (%d bytes): %q", len(text), len(want), text)
	}
}

func TestGlobalsAfterCommandWord(t *testing.T) {
	isolate(t)

	// DESIGN §3: the global flags belong to every command, in either
	// position. The stub commands keep M1's semantics for them.
	t.Run("read --help", func(t *testing.T) {
		// Corrected in place by job 0289: the composed surface routes read's
		// --help to read's own section, which opens with its own usage block.
		// The old pin asserted the global fallback's "Commands" index — a text
		// the composed design cannot print for read.
		wantSectionUsage(t, "read --help", runHelp(t, "read", "--help"), "read")
	})

	t.Run("doctor --version", func(t *testing.T) {
		// Corrected in place by job 0289: --version is top-level only, so a
		// per-command --version is exit 2 invalid_flag with stdout empty. The
		// old pin asserted exit 0 and the three version lines.
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "doctor", "--version")
		if code != 2 {
			t.Fatalf("doctor --version: exit code %d, want 2; stdout %q", code, out.String())
		}
		if out.Len() != 0 {
			t.Fatalf("doctor --version wrote to stdout: %q", out.String())
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("doctor --version: error code %q, want invalid_flag", errCode)
		}
	})

	t.Run("read --bogus", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--bogus")
		if code != 2 {
			t.Fatalf("read --bogus: exit code %d, want 2", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("read --bogus: error code %q, want invalid_flag", errCode)
		}
	})

	t.Run("doctor honours a post-word --url", func(t *testing.T) {
		// Post-M5 task 2: doctor dials the URL the flag names. env
		// points at a healthy fake; the post-word --url names a closed
		// port and must win over it — exit 4 (unreachable, the closed
		// port) with the fake never asked proves the flag was honoured.
		s := testutil.Start(t)
		s.RespondHealthz(200)
		t.Setenv("BLIP_SEARXNG_URL", s.URL)
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		addr := l.Addr().String()
		l.Close()

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "doctor", "--url", "http://"+addr)
		if code != 4 {
			t.Fatalf("doctor --url <closed port> with env set: exit code %d, want 4 (the flag URL was dialled and is unreachable)", code)
		}
		if requests := s.Requests(); len(requests) != 0 {
			t.Fatalf("the env fake was asked %d times, want zero (the post-word --url outranks env)", len(requests))
		}
	})

	t.Run("doctor unconfigured", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "doctor")
		if code != 4 {
			t.Fatalf("doctor unconfigured: exit code %d, want 4", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "no_url" {
			t.Fatalf("doctor unconfigured: error code %q, want no_url", errCode)
		}
	})
}

func TestHelpWinsOverURLValidation(t *testing.T) {
	isolate(t)

	// M1's order: --help/--version are checked before --url validation.
	// A garbage --url must not hide the help, wherever either appears.
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "--url=garbage", "--help")
	if code != 0 {
		t.Fatalf("--url=garbage --help: exit code %d, want 0", code)
	}
	if text := out.String(); !strings.Contains(text, "Commands") {
		t.Fatalf("--url=garbage --help did not print usage: %q", text)
	}

	var out2, errb2 bytes.Buffer
	code = runCLI(t, &out2, &errb2, "--url=garbage", "search", "--help")
	if code != 0 {
		t.Fatalf("--url=garbage search --help: exit code %d, want 0", code)
	}
	if text := out2.String(); !strings.Contains(text, "--limit") {
		t.Fatalf("--url=garbage search --help did not print search usage: %q", text)
	}
}

func TestRedirectNoLocationIsUnexpectedRedirect(t *testing.T) {
	// A 3xx with no Location is the instance redirecting without naming a
	// target — external_bang only ever answers an absolute foreign
	// Location (DESIGN §6, 2026-11-28), so this is unexpected_redirect (4)
	// with the status named and the redirect not followed.
	isolate(t)
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusFound)
	})

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "!!g", "x", "--url", s.URL)
	if code != 4 {
		t.Fatalf("302 without Location: exit code %d, want 4", code)
	}
	errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "unexpected_redirect" {
		t.Fatalf("302 without Location: error code %q, want unexpected_redirect", errCode)
	}
	if !strings.Contains(message, "302") {
		t.Fatalf("302 without Location: message %q does not name the status", message)
	}
	if !strings.Contains(message, "not followed") {
		t.Fatalf("302 without Location: message %q does not state that the redirect was not followed", message)
	}
}

func TestSearchTimeRangeEmpty(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	canned(s)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "nerdctl", "--url", s.URL, "--time-range", "")
	if code != 2 {
		t.Fatalf("--time-range '': exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("--time-range '': error code %q, want invalid_flag", errCode)
	}
}

// Cases pinned by review 0027 for the fix-forward 0026 diff.

func TestUnknownWordStillHonoursGlobals(t *testing.T) {
	isolate(t)

	// M1 parsed interspersed flags at the top level, so an unknown
	// command word did not stop --help/--version/--url from being read.
	t.Run("frobnicate --help", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "frobnicate", "--help")
		if code != 0 {
			t.Fatalf("frobnicate --help: exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "Commands") {
			t.Fatalf("frobnicate --help did not print usage: %q", text)
		}
	})

	t.Run("instance --help", func(t *testing.T) {
		// Corrected in place by job 0289: bare `instance --help` prints the one
		// merged instance section (the up usage block, --image), not the global
		// fallback's "Commands" index.
		text := runHelp(t, "instance", "--help")
		wantSectionUsage(t, "instance --help", text, "instance up")
		if !strings.Contains(text, "--image") {
			t.Fatalf("instance --help does not print the merged instance section (no --image): %q", text)
		}
	})

	t.Run("frobnicate --bogus", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "frobnicate", "--bogus")
		if code != 2 {
			t.Fatalf("frobnicate --bogus: exit code %d, want 2", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("frobnicate --bogus: error code %q, want invalid_flag", errCode)
		}
	})

	t.Run("bad pre-command url does not hide help", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "--url=garbage", "frobnicate", "--help")
		if code != 0 {
			t.Fatalf("--url=garbage frobnicate --help: exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "Commands") {
			t.Fatalf("--url=garbage frobnicate --help did not print usage: %q", text)
		}
	})

	t.Run("unknown word names the words, not the flags", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "xyz", "--url", "http://ok.example")
		if code != 2 {
			t.Fatalf("instance xyz --url ok: exit code %d, want 2", code)
		}
		errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "unknown_command" {
			t.Fatalf("instance xyz --url ok: error code %q, want unknown_command", errCode)
		}
		if strings.Contains(message, "--url") {
			t.Fatalf("unknown-command message leaks the flag: %q", message)
		}
		if !strings.Contains(message, "instance xyz") {
			t.Fatalf("unknown-command message %q does not name the command words", message)
		}
	})
}

func TestStubCommandURLPrecedence(t *testing.T) {
	isolate(t)

	t.Run("post-word bad url", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--url=garbage")
		if code != 2 {
			t.Fatalf("read --url=garbage: exit code %d, want 2", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("read --url=garbage: error code %q, want invalid_flag", errCode)
		}
	})

	t.Run("post-word version is invalid_flag, bad url or not", func(t *testing.T) {
		// Corrected in place by job 0289: read no longer registers --version
		// (top-level only), so the flag is invalid before any --url validation;
		// the old pin asserted exit 0 with the three version lines. The
		// wins-over-bad-url property moves to the help spelling below.
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--url=garbage", "--version")
		if code != 2 {
			t.Fatalf("read --url=garbage --version: exit code %d, want 2; stdout %q", code, out.String())
		}
		if out.Len() != 0 {
			t.Fatalf("read --url=garbage --version wrote to stdout: %q", out.String())
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("read --url=garbage --version: error code %q, want invalid_flag", errCode)
		}
	})

	t.Run("post-word bad url does not hide help", func(t *testing.T) {
		// Corrected in place by job 0289: the wins-over-bad-url property this
		// case pins now holds for help, and doctor's help is its own section —
		// the marker is doctor's --probe, not the old Commands index.
		text := runHelp(t, "doctor", "--url=garbage", "--help")
		wantSectionUsage(t, "doctor --url=garbage --help", text, "doctor")
		if !strings.Contains(text, "--probe") {
			t.Fatalf("doctor --url=garbage --help does not print doctor's section (no --probe): %q", text)
		}
	})

	t.Run("bad post-word url beats env", func(t *testing.T) {
		t.Setenv("BLIP_SEARXNG_URL", "http://env.example")
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "doctor", "--url=garbage")
		if code != 2 {
			t.Fatalf("doctor --url=garbage with env set: exit code %d, want 2", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("doctor --url=garbage with env set: error code %q, want invalid_flag", errCode)
		}
	})

	t.Run("last url wins over an earlier bad one", func(t *testing.T) {
		s := testutil.Start(t)
		canned(s)
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "--url=garbage", "search", "nerdctl", "--url", s.URL)
		if code != 0 {
			t.Fatalf("--url=garbage search nerdctl --url <fake>: exit code %d, want 0 (the last --url wins, as in M1)", code)
		}
		var env map[string]any
		if err := json.Unmarshal(out.Bytes(), &env); err != nil {
			t.Fatalf("stdout is not the envelope: %v", err)
		}
		if env["query"] != "!gihub nerdctl" {
			t.Fatalf("the request did not go to the instance named by the last --url: %v", env["query"])
		}
	})
}

// Cases pinned by review 0029 for the fix-forward 0028 diff.

func TestInstanceSubcommandWithGlobalsBeforeWord(t *testing.T) {
	isolate(t)

	// A global flag may sit between "instance" and its subcommand word:
	// M1's interspersed parse reached the up/down dispatch that way, and
	// "instance up" is a known command whatever precedes the word.
	t.Run("valid url before up", func(t *testing.T) {
		// Re-frozen by job 0151: the stub expectation is gone, but the case's
		// point survives — "instance up" is a known command whatever precedes
		// the word, so a global flag before it reaches the real flow.
		testCLIReuseWithArgs(t, "instance", "--url", "http://ok.example", "up")
	})

	t.Run("bad url before up", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "--url=garbage", "up")
		if code != 2 {
			t.Fatalf("instance --url=garbage up: exit code %d, want 2", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("instance --url=garbage up: error code %q, want invalid_flag", errCode)
		}
	})

	t.Run("help before up", func(t *testing.T) {
		// Corrected by job 0295 in place (task 2's routing pin): --help
		// anywhere within a command's parse prints that command's section,
		// uniform, no exceptions. The interim pin here was the complete
		// document; it now pins the instance section and the absence of the
		// header's Commands: index.
		// Measured at this base: `instance --help up` prints the complete
		// document (header plus every section), so this case reddens for the
		// routing gap it corrects.
		text := runHelp(t, "instance", "--help", "up")
		wantSectionUsage(t, "instance --help up", text, "instance up")
		if strings.Contains(text, "Commands:") {
			t.Fatalf("instance --help up printed the complete document, not the instance section: %q", text)
		}
	})

	t.Run("last-wins then unknown word", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "--url=garbage", "frobnicate", "--url", "http://ok.example")
		if code != 2 {
			t.Fatalf("--url=garbage frobnicate --url ok: exit code %d, want 2", code)
		}
		errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "unknown_command" || !strings.Contains(message, "frobnicate") {
			t.Fatalf("--url=garbage frobnicate --url ok: error %q (%q), want unknown_command naming frobnicate", errCode, message)
		}
	})

	t.Run("version after unknown word with bad url", func(t *testing.T) {
		// Corrected in place by job 0328 (architect 0326 task 1): a post-word
		// --version is an unknown flag, never a flag the unknown-command
		// fallback reconsiders, and the parse error precedes --url validation.
		// The old pin asserted exit 0 with the three version lines.
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "frobnicate", "--url=garbage", "--version")
		if code != 2 {
			t.Fatalf("frobnicate --url=garbage --version: exit code %d, want 2; stdout %q", code, out.String())
		}
		if out.Len() != 0 {
			t.Fatalf("frobnicate --url=garbage --version wrote to stdout: %q", out.String())
		}
		errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("frobnicate --url=garbage --version: error code %q, want invalid_flag", errCode)
		}
		if !strings.Contains(message, "--version") {
			t.Fatalf("frobnicate --url=garbage --version: message %q does not identify --version", message)
		}
	})

	t.Run("dangling url after unknown word", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "--url=http://ok.example", "frobnicate", "--url")
		if code != 2 {
			t.Fatalf("dangling --url after unknown word: exit code %d, want 2", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("dangling --url after unknown word: error code %q, want invalid_flag", errCode)
		}
	})

	t.Run("bare instance unconfigured", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance")
		if code != 2 {
			t.Fatalf("bare instance: exit code %d, want 2", code)
		}
		errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "unknown_command" || !strings.Contains(message, "instance") {
			t.Fatalf("bare instance: error %q (%q), want unknown_command naming instance", errCode, message)
		}
	})
}

// Green locks pinned by review 0031 (all pass against 0030's
// implementation; they freeze the instance branch's uncovered corners).

func TestInstanceBranchLocks(t *testing.T) {
	isolate(t)

	t.Run("valid pre-word url, bad post-word url", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "--url=http://ok.example", "instance", "--url=garbage", "up")
		if code != 2 {
			t.Fatalf("exit code %d, want 2", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("error code %q, want invalid_flag (the last --url is the one in effect)", errCode)
		}
	})

	t.Run("empty post-word url", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "up", "--url", "")
		if code != 2 {
			t.Fatalf("exit code %d, want 2", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("error code %q, want invalid_flag (a passed empty --url is a bad value)", errCode)
		}
	})

	t.Run("help wins over unknown instance word", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "xyz", "--help")
		if code != 0 {
			t.Fatalf("exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "Commands") {
			t.Fatalf("did not print usage: %q", text)
		}
	})

	t.Run("down with unknown flag", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "down", "--bogus")
		if code != 2 {
			t.Fatalf("exit code %d, want 2", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("error code %q, want invalid_flag", errCode)
		}
	})

	t.Run("version before down", func(t *testing.T) {
		// Corrected in place by job 0328 (architect 0326 task 1): the parser
		// between `instance` and its subcommand no longer registers --version,
		// so the flag is an unknown flag with empty stdout. The old pin
		// asserted exit 0 and the three version lines.
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "--version", "down")
		if code != 2 {
			t.Fatalf("instance --version down: exit code %d, want 2; stdout %q", code, out.String())
		}
		if out.Len() != 0 {
			t.Fatalf("instance --version down wrote to stdout: %q", out.String())
		}
		errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("instance --version down: error code %q, want invalid_flag", errCode)
		}
		if !strings.Contains(message, "--version") {
			t.Fatalf("instance --version down: message %q does not identify --version", message)
		}
	})

	t.Run("bad pre-word url beats unknown command", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "--url=garbage", "instance")
		if code != 2 {
			t.Fatalf("exit code %d, want 2", code)
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "invalid_flag" {
			t.Fatalf("error code %q, want invalid_flag", errCode)
		}
	})
}

// Pinned by job 0032: with the output mode gone, warnings are plain text
// lines on stderr in every case — including the unresponsive engines that
// were previously human-mode only.

func TestUnresponsiveEnginesAlwaysWarn(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	s.RespondSearch("nerdctl", []testutil.Result{
		{Title: "t", URL: "https://example.com/x", Content: "c", Engines: []string{"google"}},
	}, [][]string{{"brave", "Suspended: too many requests"}, {"duckduckgo", "error", "timeout"}})

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "nerdctl", "--url", s.URL)
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	want := "blip: unresponsive engine brave: Suspended: too many requests\n" +
		"blip: unresponsive engine duckduckgo: error: timeout\n"
	if errb.String() != want {
		t.Fatalf("unresponsive warnings on stderr:\n got: %q\nwant: %q", errb.String(), want)
	}
	var env map[string]any
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("stdout is not the envelope: %v", err)
	}
	if got, _ := env["unresponsive_engines"].([]any); len(got) != 2 {
		t.Fatalf("envelope unresponsive_engines = %v, want the two passthrough entries", env["unresponsive_engines"])
	}
}

func TestCharDeviceSearchIsModeless(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	s.RespondSearch("nerdctl", []testutil.Result{
		{Title: "t", URL: "https://example.com/x", Content: "c", Engines: []string{"google"}},
	}, [][]string{{"brave", "Suspended: too many requests"}})

	// The payload goes to the character device and is unread from there;
	// the pins are the exit code and the warnings, which the mode never
	// owned. A search on a terminal behaves exactly like a piped one.
	devnull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("open %s: %v", os.DevNull, err)
	}
	defer devnull.Close()
	var errb bytes.Buffer
	code := runCLI(t, devnull, &errb, "search", "nerdctl", "--url", s.URL)
	if code != 0 {
		t.Fatalf("search on a char device: exit code %d, want 0", code)
	}
	if want := "blip: unresponsive engine brave: Suspended: too many requests\n"; errb.String() != want {
		t.Fatalf("search on a char device stderr:\n got: %q\nwant: %q", errb.String(), want)
	}

	// Zero results on a char device keeps exit 3; there is no
	// "zzz — 0 results" header line any more, and nothing is required on
	// stderr.
	s.RespondSearch("zzz", nil, nil)
	var errb2 bytes.Buffer
	code = runCLI(t, devnull, &errb2, "search", "zzz", "--url", s.URL)
	if code != 3 {
		t.Fatalf("zero results on a char device: exit code %d, want 3", code)
	}
	if errb2.Len() != 0 {
		t.Fatalf("zero results on a char device wrote to stderr: %q", errb2.String())
	}
}

// Green lock pinned by review 0035: an empty unresponsive entry warns
// nothing and breaks nothing.

func TestUnresponsiveEmptyEntrySkips(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	s.RespondSearch("nerdctl", []testutil.Result{
		{Title: "t", URL: "https://example.com/x", Content: "c", Engines: []string{"google"}},
	}, [][]string{{}, {"brave", "Suspended: too many requests"}})

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "nerdctl", "--url", s.URL)
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	if want := "blip: unresponsive engine brave: Suspended: too many requests\n"; errb.String() != want {
		t.Fatalf("stderr:\n got: %q\nwant: %q (the empty entry is skipped)", errb.String(), want)
	}
}

// Cases pinned by job 0270 for the M9 task 6 diff (DESIGN §6, 2026-11-28):
// search's own bounds — the 8 MiB instance-facing body cap, the 64 KiB
// stdin query cap, and the capped stderr warnings.

func TestSearchBodyOverCapIsTooLarge(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	body := `{"query":"x","results":[{"title":"t","url":"https://example.com/x","content":"` +
		strings.Repeat("a", (8<<20)+1024) + `"}]}`
	t.Logf("fixture: %d-byte valid /search body, %d bytes over the 8 MiB cap", len(body), len(body)-(8<<20))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	})

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "x", "--url", s.URL)
	if code != 5 {
		t.Fatalf("body over the 8 MiB cap: exit code %d, want 5", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "too_large" {
		t.Fatalf("body over the 8 MiB cap: error code %q, want too_large", errCode)
	}
	if out.Len() != 0 {
		t.Fatalf("body over the 8 MiB cap wrote %d bytes to stdout, want none", out.Len())
	}
}

func TestSearchQueryStdinOverCap(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	canned(s)

	// A marker plus filler: 70 000 bytes is over the 64 KiB stdin cap, and
	// the marker makes an echo of the query detectable.
	const stdinBytes = 70000
	content := "NEEDLEQUERY" + strings.Repeat("q", stdinBytes-len("NEEDLEQUERY"))
	t.Logf("fixture: %d-byte stdin query, %d bytes over the 64 KiB cap", len(content), len(content)-65536)
	stdinOf(t, content)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "--query", "-", "--url", s.URL)
	if code != 2 {
		t.Fatalf("stdin query over 64 KiB: exit code %d, want 2", code)
	}
	errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("stdin query over 64 KiB: error code %q, want invalid_flag", errCode)
	}
	if strings.Contains(message, "NEEDLEQUERY") {
		t.Fatalf("stdin query over 64 KiB: message %q echoes the query", message)
	}
	if !strings.Contains(message, "65536") &&
		!strings.Contains(message, "64 KiB") && !strings.Contains(message, "64 KB") &&
		!strings.Contains(message, "64KiB") && !strings.Contains(message, "64KB") {
		t.Fatalf("stdin query over 64 KiB: message %q does not name the 64 KiB stdin cap", message)
	}
	if n := len(s.Requests()); n != 0 {
		t.Fatalf("%d search requests sent for a refused stdin query, want none", n)
	}
	if out.Len() != 0 {
		t.Fatalf("refused stdin query wrote %d bytes to stdout, want none", out.Len())
	}
}

func TestUnresponsiveWarningsCapped(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	entries := make([][]string, 20000)
	for i := range entries {
		entries[i] = []string{fmt.Sprintf("engine%d", i), "Suspended"}
	}
	fixture := testutil.SearchBody("x", []testutil.Result{{Title: "t", URL: "https://example.com/x", Content: "c", Engines: []string{"google"}}}, entries)
	t.Logf("fixture: %d unresponsive_engines entries, %d-byte /search body", len(entries), len(fixture))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(fixture))
	})

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "x", "--url", s.URL)
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}

	// The envelope still carries the whole array: the body cap is its bound,
	// not the warning cap.
	var env map[string]any
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("stdout is not the envelope: %v", err)
	}
	if got, _ := env["unresponsive_engines"].([]any); len(got) != len(entries) {
		t.Fatalf("envelope unresponsive_engines = %d entries, want all %d", len(got), len(entries))
	}

	// stderr: exactly ten warnings plus one summary line naming the count.
	lines := strings.Split(strings.TrimSuffix(errb.String(), "\n"), "\n")
	if len(lines) != 11 {
		t.Fatalf("stderr carries %d lines, want 10 warnings plus one summary line (11)", len(lines))
	}
	for i := 0; i < 10; i++ {
		if !strings.Contains(lines[i], "unresponsive engine") {
			t.Fatalf("stderr line %d = %q, want an unresponsive-engine warning", i, lines[i])
		}
	}
	if !strings.Contains(lines[10], "20000") && !strings.Contains(lines[10], "20 000") {
		t.Fatalf("summary line %q does not name the count 20000", lines[10])
	}
}

// Cases pinned by job 0274 (DESIGN §6's 200-rune echo rule, reviewer 0273):
// the flag-value echo in an invalid_flag message. The invalid `--query %q`
// message at internal/cli/search.go is the same rule at another call site;
// this pin represents it and does not pin that one separately.

func TestSearchTimeRangeEchoBounded(t *testing.T) {
	isolate(t)

	// A 300-rune --time-range value is refused before any request: no
	// instance is needed and the fake URL below is never contacted. The
	// message must carry the value's first 200 runes and nothing past them;
	// the MARKER starts at rune 201. Today the whole value is echoed: 354
	// runes (measured, probe 0274).
	const echoRunes = 200
	value := strings.Repeat("z", echoRunes) + "MARKER" + strings.Repeat("z", 94)
	t.Logf("fixture: %d-rune --time-range value, MARKER at runes 201-206", len([]rune(value)))

	// `invalid --time-range "` (22) + the 200-rune echo + the closing quote
	// and the `: want day, week, month or year` wording (32) is 254 runes;
	// the bound leaves room for a truncation note. Today's whole value echo
	// is 354 runes, 54 over this bound.
	const messageBound = 300

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "x", "--time-range", value, "--url", "http://127.0.0.1:1/")
	if code != 2 {
		t.Fatalf("search --time-range with an invalid long value: exit code %d, want 2", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a refused flag value writes nothing to stdout, got %q", out.String())
	}
	errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
	if !strings.Contains(message, strings.Repeat("z", echoRunes)) {
		t.Fatalf("error.message does not carry the value's first %d runes", echoRunes)
	}
	if strings.Contains(message, "MARKER") {
		t.Fatalf("error.message carries the value past the %d-rune echo: %d runes", echoRunes, len([]rune(message)))
	}
	if n := len([]rune(message)); n > messageBound {
		t.Fatalf("error.message is %d runes, want %d at most (the 200-rune echo plus its wording)", n, messageBound)
	}
}

// The search section's facts, frozen by job 0295 (task 2 of
// work/0287-agent-help.architect/job.md): usage forms including --query -,
// the flags with their defaults, the query syntax the instance parses (and the
// refused external bangs), the bounding line naming search's own flags, and
// its exit codes. One row per fact; see helpFactCase.
// Measured at this base: the usage and flags rows are already carried by the
// section task 1 moved in (green, regression pins); the query-syntax, bounding
// and exit-code rows redden — unknown_bangs/external_bang, the head/wc rule
// and the exit table are nowhere in the text.
func TestSearchHelpContent(t *testing.T) {
	isolate(t)
	args := []string{"search", "--help"}
	runHelpFactCases(t, []helpFactCase{
		{
			name: "usage forms",
			args: args,
			want: []string{"blip search", "--query -"},
			wantAny: [][]string{
				{"<query", "query…", "query words"},
			},
		},
		{
			name: "flags",
			args: args,
			want: []string{"-n, --limit", "--time-range", "day|week|month|year", "--urls"},
			wantAny: [][]string{
				{"default 10", "defaults to 10", "default: 10", "default is 10"},
			},
		},
		{
			// Corrected in place by job 0301 (case 6 of job 0299): the row
			// used to require the ":fr !wp" example, which teaches wikipedia —
			// an engine the embedded keep_only set dropped (DECISIONS
			// 2026-11-27: "!wp" degrades to the unknown-bang warning). The
			// language-prefix form stays pinned structurally, so the row keeps
			// its fact (language selection is part of the query) without
			// naming a pruned engine; the bang-to-keep_only check is case 5's
			// (TestSearchHelpExampleBangsAreKeptEngines).
			name: "query syntax",
			args: args,
			want: []string{"!gh", "!images", "stripped", "unknown_bangs", "external_bang", "stderr"},
			wantAny: [][]string{
				{"exit 2", "exit code 2", "exit status 2"},
			},
			regexps: []string{
				`(^|\s):[a-z]{2}\s+![a-z0-9]+`,
			},
		},
		{
			name:    "bounding line",
			args:    args,
			want:    []string{"--limit", "--urls"},
			regexps: []string{`(?i)(\bhead\b[^.]{0,240}--limit|--limit[^.]{0,240}\bhead\b)`},
		},
		{
			name:  "exit codes",
			args:  args,
			codes: []string{"0", "2", "3", "4", "5"},
		},
		{
			// Pinned by job 0298 from review 0297: search's code 5 used to
			// carry doctor's "problems found". DESIGN §5 defines 5 as the
			// upstream-or-policy error, and the header table says so; the
			// regexp is scoped to the exit-codes block's code-5 line, so the
			// list of 0/2/3/4 above it cannot satisfy it.
			// Corrected in place by job 0301 (case 6 of job 0299): the
			// alternation used to accept "paywall", a code reserved and never
			// emitted in v1 that is no search concept at all; a search exit-5
			// line naming it is case 1's failure, not this row's pass.
			name:  "exit 5 is upstream or policy",
			args:  args,
			codes: []string{"5"},
			regexps: []string{
				`(?i)exit codes:[^0-9]{0,80}0[^0-9]{0,120}2[^0-9]{0,120}3[^0-9]{0,120}4[^0-9]{0,160}5[^0-9]{0,60}(upstream|policy|403)`,
			},
			absent: []string{"problems found"},
		},
	})
}

// Case 1 of job 0299's contract, frozen by job 0301: search's exit-5 line names
// exactly DESIGN §6's instance-facing causes — a 403 html-only instance
// (format_refused), an unusable 2xx body (invalid_response), the 8 MiB body
// cap (too_large) — in prose or codes, and names neither `paywall` (reserved,
// never emitted in v1; DECISIONS 2026-11-24) nor any redirect cause: a
// cross-site redirect in search is external_bang (2) or unexpected_redirect
// (4), never 5.
// Measured before the fix: the line reads "5 upstream or policy error (403
// html-only instance, paywall, blocked cross-site redirect)" — two impossible
// causes named, the two real ones omitted — so this case fails today for that
// reason.
func TestSearchHelpExitFiveNamesTheDesignCauses(t *testing.T) {
	isolate(t)
	line := strings.ToLower(helpExitEntry(t, "search", runHelp(t, "search", "--help"), "5"))
	t.Logf("measured search code-5 entry: %q", line)

	causes := []struct {
		name    string
		markers []string
	}{
		{name: "a 403 html-only instance (format_refused)", markers: []string{"format_refused", "403"}},
		{name: "an unusable 2xx body (invalid_response)", markers: []string{"invalid_response", "unusable"}},
		{name: "the 8 MiB body cap (too_large)", markers: []string{"too_large", "8 mib", "8mib", "8 mb"}},
	}
	for _, cause := range causes {
		if !containsAnyFold(line, cause.markers) {
			t.Fatalf("search's exit-5 entry does not name %s (none of %q); measured entry: %q", cause.name, cause.markers, line)
		}
	}
	for _, forbidden := range []string{"paywall", "redirect", "302", "cross-site", "cross site"} {
		if strings.Contains(line, forbidden) {
			t.Fatalf("search's exit-5 entry carries %q, which DESIGN §6 says is not a search exit-5 cause; measured entry: %q", forbidden, line)
		}
	}
}

// Case 2 of job 0299's contract, frozen by job 0301: the `!!` rule states what
// happens — the request is made, SearXNG answers with a 302 to a third-party
// engine, and blip refuses to follow it (exit 2 external_bang naming the
// target) — and the text does not contain "before the request". Measured in
// redirectError (internal/search/search.go), external_bang is classified from
// the instance's 302 response; there is no client-side pre-scan.
// Measured before the fix: the sentence reads "external bangs are refused
// before the request — exit 2 external_bang — because following one would make
// blip talk to a third-party engine." It claims the pre-scan, never says the
// request is made or that SearXNG answers 302, and so fails today.
func TestSearchHelpExternalBangStatesTheUnfollowedRedirect(t *testing.T) {
	isolate(t)
	text := runHelp(t, "search", "--help")
	paragraph := helpBangProse(t, "search", text)
	flat := strings.Join(strings.Fields(paragraph), " ")
	lower := strings.ToLower(flat)
	t.Logf("measured external-bang prose: %q", flat)

	if strings.Contains(strings.ToLower(text), "before the request") {
		t.Fatalf("search --help carries \"before the request\", the client-side pre-scan that does not exist (external_bang is classified from the instance's 302); the text:\n%s", text)
	}
	for _, want := range []string{"external_bang", "target"} {
		if !strings.Contains(lower, want) {
			t.Fatalf("the external-bang prose does not carry %q; measured prose: %q", want, flat)
		}
	}
	if !containsAnyFold(flat, []string{"exit 2", "exit code 2", "exit status 2"}) {
		t.Fatalf("the external-bang prose does not name exit 2; measured prose: %q", flat)
	}
	if !strings.Contains(lower, "302") {
		t.Fatalf("the external-bang prose does not state that SearXNG answers with a 302; measured prose: %q", flat)
	}
	if !containsAnyFold(flat, []string{"refuse to follow", "refuses to follow", "refused to follow", "does not follow", "never follows", "not followed", "unfollowed"}) {
		t.Fatalf("the external-bang prose does not state that blip refuses to follow the redirect; measured prose: %q", flat)
	}
	requestMade := regexp.MustCompile(`(?i)(request[^.]{0,80}(made|sent|issued|performed)|(makes?|sends?|issues?)[^.]{0,40}request)`)
	if !requestMade.MatchString(flat) {
		t.Fatalf("the external-bang prose does not state that the request is made; measured prose: %q", flat)
	}
	if !containsAnyFold(flat, []string{"third-party", "third party"}) {
		t.Fatalf("the external-bang prose does not name the third-party engine the 302 points at; measured prose: %q", flat)
	}
}

// Case 5 of job 0299's contract, frozen by job 0301: every bang named in
// search --help's query-syntax examples must resolve to an engine in the
// embedded keep_only set. The set is read from internal/instance/settings.yml
// at test time (the file is the instance's own settings, so a hand-pinned copy
// would drift); a bang resolves through the stock SearXNG shortcut recorded in
// bangEngines below, or is the engine's own name.
// The examples name !gh, !images and !so. The shortcut map below is measured
// from the upstream master searx/settings.yml (github.com/searxng/searxng),
// where stackoverflow's shortcut is !st and !so is not a shortcut at all; so the
// live ":de !so string formatting" example resolves to no engine and fails this
// case — a blip-managed instance warns it as an unknown bang, the very defect the
// help text is meant to remove. The example must use a real shortcut, e.g.
// ":de !st string formatting".
func TestSearchHelpExampleBangsAreKeptEngines(t *testing.T) {
	isolate(t)
	text := runHelp(t, "search", "--help")
	kept := embeddedKeepOnly(t)
	t.Logf("fixture: %d keep_only entries from internal/instance/settings.yml: %v", len(kept), kept)

	// The stock SearXNG engine shortcut spellings, measured from the upstream
	// master searx/settings.yml (github.com/searxng/searxng): gh is github, st
	// is stackoverflow, su is superuser, ubuntu is askubuntu, mdn is mdn, br is
	// brave, pe is pexels, wci is wikicommons.images and goc is google cse.
	// mankier has no shortcut. A bang that is an engine's own name, or a
	// category such as images, needs no mapping.
	bangEngines := map[string]string{
		"gh":     "github",
		"st":     "stackoverflow",
		"su":     "superuser",
		"ubuntu": "askubuntu",
		"mdn":    "mdn",
		"br":     "brave",
		"pe":     "pexels",
		"wci":    "wikicommons.images",
		"goc":    "google cse",
	}

	bangs := exampleBangs(t, text)
	t.Logf("fixture: query-syntax example bangs: %v", bangs)
	if len(bangs) == 0 {
		t.Fatalf("search --help's query-syntax block names no example bang; the examples are the one place the syntax is taught:\n%s", text)
	}
	if !containsAnyFold(strings.Join(bangs, " "), []string{"gh"}) {
		t.Fatalf("the query-syntax examples no longer carry the !gh example job 0299 says stands; measured bangs: %v", bangs)
	}
	for _, bang := range bangs {
		engine := bang
		if mapped, ok := bangEngines[bang]; ok {
			engine = mapped
		}
		ok := keepsEngine(kept, engine)
		t.Logf("fixture: example bang !%s resolves to engine %q; keep_only carries it: %v", bang, engine, ok)
		if !ok {
			t.Fatalf("the query-syntax example bang !%s resolves to engine %q, which the embedded keep_only set does not keep (it would warn as an unknown bang on a blip-managed instance); keep_only: %v", bang, engine, kept)
		}
	}
}

// embeddedKeepOnly reads the embedded settings' engine allow-list from
// internal/instance/settings.yml, the file `blip instance up` writes into the
// managed instance, and returns its entries lowercased.
func embeddedKeepOnly(t *testing.T) []string {
	t.Helper()
	path := filepath.Join("..", "instance", "settings.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var entries []string
	inList := false
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "keep_only:" {
			inList = true
			continue
		}
		if !inList || trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if !strings.HasPrefix(trimmed, "- ") {
			break
		}
		entries = append(entries, strings.ToLower(strings.TrimSpace(strings.TrimPrefix(trimmed, "- "))))
	}
	if len(entries) == 0 {
		t.Fatalf("%s carries no keep_only entries; the fixture cannot measure the kept set", path)
	}
	return entries
}

// keepsEngine reports whether keep_only holds engine: as a whole entry
// ("google cse"), or as one of the engines an entry names ("brave.images",
// "google cse images" — the images engines a category example needs).
func keepsEngine(kept []string, engine string) bool {
	for _, entry := range kept {
		if entry == engine {
			return true
		}
		for _, field := range strings.Fields(entry) {
			if field == engine {
				return true
			}
		}
	}
	return false
}

// exampleBangs returns the bang names used by the lines of search --help's
// "Common forms:" example block, lowercased and stripped of punctuation.
func exampleBangs(t *testing.T, text string) []string {
	t.Helper()
	var bangs []string
	inBlock, found := false, false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if !inBlock {
			if strings.HasSuffix(trimmed, "Common forms:") {
				inBlock, found = true, true
			}
			continue
		}
		if trimmed == "" {
			break
		}
		if !strings.HasPrefix(trimmed, "!") && !strings.HasPrefix(trimmed, ":") {
			break
		}
		for _, field := range strings.Fields(trimmed) {
			if !strings.HasPrefix(field, "!") {
				continue
			}
			if name := strings.ToLower(strings.Trim(field, "!.,;:")); name != "" {
				bangs = append(bangs, name)
			}
		}
	}
	if !found {
		t.Fatalf("search --help carries no %q example block:\n%s", "Common forms:", text)
	}
	return bangs
}

// Task 2 case 4: managed search validates the installed state, not the
// selected source or the environment. With a recorded pool whose original
// file is gone and the search environment pointing somewhere else, search
// still reaches the managed fixture and never mutates the managed files or
// the runtime.
func TestManagedSearchIgnoresProxySourceAfterInstall(t *testing.T) {
	fx := testCLIProxyStart(t)
	pool := testCLIProxyWritePool(t, filepath.Join(t.TempDir(), "pool.txt"), testCLIProxyURL, testCLIProxyURL2)
	var upOut, upErr bytes.Buffer
	if code := runCLI(t, &upOut, &upErr, "instance", "up", "--proxies", pool); code != 0 {
		t.Fatalf("proxied up: exit %d, want 0; stderr %q", code, upErr.String())
	}
	testCLIProxyWantInstalled(t, fx.fake, "file", testCLIProxyAbsClean(t, pool), []string{testCLIProxyURL, testCLIProxyURL2})

	stateBefore, err := os.ReadFile(testCLIStatePath(t))
	if err != nil {
		t.Fatalf("read state: %v", err)
	}
	settingsBefore, err := os.ReadFile(testCLISettingsPath(t))
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	callsBefore := len(fx.fake.Calls())
	requestsBefore := len(fx.server.Requests())
	if err := os.Remove(pool); err != nil {
		t.Fatalf("remove the original pool: %v", err)
	}
	t.Setenv("BLIP_SEARCH_PROXIES", filepath.Join(t.TempDir(), "missing.txt"))
	t.Setenv("BLIP_SEARCH_PROXY", "http://different.example:1080")
	fx.server.RespondSearch("nerdctl", testutil.Fill(1), nil)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "nerdctl")
	if code != 0 || errb.Len() != 0 {
		t.Fatalf("managed search: exit %d, stdout %q, stderr %q; want exit 0 and empty stderr", code, out.String(), errb.String())
	}
	var env map[string]any
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("managed search stdout is not the envelope: %v", err)
	}

	var searchRequests int
	for _, request := range fx.server.Requests()[requestsBefore:] {
		if request.Path == "/search" {
			searchRequests++
		}
	}
	if searchRequests != 1 {
		t.Fatalf("managed search sent %d /search requests, want one", searchRequests)
	}
	testCLIProxyWantUnchanged(t, stateBefore, settingsBefore)
	testCLIProxyWantReadOnlySince(t, fx.fake, callsBefore)
}
