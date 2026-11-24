package cli_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/encador/blip/internal/testutil"
)

// isolate removes every configuration source: no env URL, no alias, and an
// empty XDG_STATE_HOME with no instance.json.
func isolate(t *testing.T) {
	t.Helper()
	t.Setenv("BLIP_SEARXNG_URL", "")
	t.Setenv("SEARXNG_URL", "")
	t.Setenv("XDG_STATE_HOME", t.TempDir())
}

// ptyStdout returns a stdout that Stat()s as a character device (a real
// terminal, so the CLI renders human text) and a readback function that
// returns everything written, with the terminal's CRLF translation
// normalised back to plain newlines. Linux-only, like blip's tests (§1).
func ptyStdout(t *testing.T) (*os.File, func() string) {
	t.Helper()
	const (
		tiocgptn   = 0x80045430 // get pty number
		tiocsptlck = 0x40045431 // unlock the slave
	)
	ioctl := func(fd uintptr, req uint32, arg unsafe.Pointer) error {
		if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(req), uintptr(arg)); errno != 0 {
			return errno
		}
		return nil
	}
	master, err := os.OpenFile("/dev/ptmx", syscall.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatalf("open /dev/ptmx: %v", err)
	}
	t.Cleanup(func() { master.Close() })
	var n uint32
	if err := ioctl(master.Fd(), tiocgptn, unsafe.Pointer(&n)); err != nil {
		t.Fatalf("TIOCGPTN: %v", err)
	}
	var unlock int32
	if err := ioctl(master.Fd(), tiocsptlck, unsafe.Pointer(&unlock)); err != nil {
		t.Fatalf("unlock pty: %v", err)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), syscall.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatalf("open pty slave: %v", err)
	}
	t.Cleanup(func() { slave.Close() })
	readback := func() string {
		slave.Close()
		var b strings.Builder
		buf := make([]byte, 4096)
		for {
			m, err := master.Read(buf)
			if m > 0 {
				b.Write(buf[:m])
			}
			if err != nil {
				break
			}
		}
		return strings.ReplaceAll(b.String(), "\r\n", "\n")
	}
	return slave, readback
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
	if want := "blip: unknown bang \"!gihub\" searched as text\n"; errb.String() != want {
		t.Fatalf("search stderr:\n got: %q\nwant: %q (the bang warning, nothing else)", errb.String(), want)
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
		// Warnings are independent of the output mode of stdout: the
		// canned fixture's unknown bang still warns on stderr.
		if w := "blip: unknown bang \"!gihub\" searched as text\n"; errb.String() != w {
			t.Fatalf("--urls piped stderr:\n got: %q\nwant: %q", errb.String(), w)
		}
	})

	t.Run("char device", func(t *testing.T) {
		stdout, readback := ptyStdout(t)
		var errb bytes.Buffer
		code := runCLI(t, stdout, &errb, "search", "nerdctl", "--url", s.URL, "--urls")
		if code != 0 {
			t.Fatalf("exit code %d, want 0", code)
		}
		if got := readback(); got != "https://example.com/nerdctl\nhttps://example.com/docs\n" {
			t.Fatalf("--urls on a terminal: stdout %q, want URLs only", got)
		}
	})
}

func TestSearchHumanRendering(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	long := strings.Repeat("x", 600)
	s.RespondSearch("!gihub nerdctl", []testutil.Result{
		{Title: "nerdctl", URL: "https://example.com/nerdctl", Content: "Docker-compatible CLI for containerd.", Engines: []string{"google"}},
		{Title: "nerdctl docs", URL: "https://example.com/docs", Content: long, Engines: []string{"duckduckgo"}},
		{Title: "nerdctl repo", URL: "https://example.com/repo", Content: "", Engines: []string{"github"}},
	}, [][]string{{"brave", "Suspended: too many requests"}, {"duckduckgo", "error", "timeout"}})

	stdout, readback := ptyStdout(t)
	var errb bytes.Buffer
	code := runCLI(t, stdout, &errb, "search", "!gihub", "nerdctl", "--url", s.URL)
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}

	var want strings.Builder
	// The header carries the echoed query, bangs included: what was
	// actually searched is what the header says.
	want.WriteString("!gihub nerdctl — 3 results\n")
	want.WriteString("1. nerdctl\n")
	want.WriteString("    https://example.com/nerdctl\n")
	want.WriteString("    Docker-compatible CLI for containerd.\n")
	want.WriteString("2. nerdctl docs\n")
	want.WriteString("    https://example.com/docs\n")
	want.WriteString("    " + strings.Repeat("x", 500) + "…\n")
	want.WriteString("3. nerdctl repo\n")
	want.WriteString("    https://example.com/repo\n")
	if got := readback(); got != want.String() {
		t.Fatalf("human rendering:\n got: %q\nwant: %q", got, want.String())
	}

	wantWarn := "blip: unknown bang \"!gihub\" searched as text\n" +
		"blip: unresponsive engine brave: Suspended: too many requests\n" +
		"blip: unresponsive engine duckduckgo: error: timeout\n"
	if errb.String() != wantWarn {
		t.Fatalf("human stderr:\n got: %q\nwant: %q", errb.String(), wantWarn)
	}
}

func TestSearchHumanOneResultAndZeroResults(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	s.RespondSearch("solo", []testutil.Result{
		{Title: "only", URL: "https://example.com/only", Content: "one", Engines: []string{"google"}},
	}, nil)

	stdout, readback := ptyStdout(t)
	var errb bytes.Buffer
	code := runCLI(t, stdout, &errb, "search", "solo", "--url", s.URL)
	if code != 0 {
		t.Fatalf("exit code %d, want 0", code)
	}
	want := "solo — 1 result\n1. only\n    https://example.com/only\n    one\n"
	if got := readback(); got != want {
		t.Fatalf("one-result rendering:\n got: %q\nwant: %q", got, want)
	}

	s.RespondSearch("zzz", nil, nil)
	stdout, readback = ptyStdout(t)
	var errb2 bytes.Buffer
	code = runCLI(t, stdout, &errb2, "search", "zzz", "--url", s.URL)
	if code != 3 {
		t.Fatalf("zero results: exit code %d, want 3", code)
	}
	if got, want := readback(), "zzz — 0 results\n"; got != want {
		t.Fatalf("zero-result rendering:\n got: %q\nwant: %q", got, want)
	}
	if errb2.Len() != 0 {
		t.Fatalf("zero results wrote to stderr: %q", errb2.String())
	}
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
	if want := "blip: unknown bang \"!gihub\" searched as text\n"; errb.String() != want {
		t.Fatalf("JSON-mode stderr:\n got: %q\nwant: %q", errb.String(), want)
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

	// Human mode: the same failure renders as text on stderr.
	stdout, readback := ptyStdout(t)
	var errb2 bytes.Buffer
	code = runCLI(t, stdout, &errb2, "search", "!!g", "x", "--url", s.URL)
	if code != 2 {
		t.Fatalf("external bang (human): exit code %d, want 2", code)
	}
	if got := readback(); got != "" {
		t.Fatalf("external bang (human) wrote to stdout: %q", got)
	}
	if msg := errb2.String(); strings.HasPrefix(strings.TrimSpace(msg), "{") || !strings.Contains(msg, target) {
		t.Fatalf("external bang (human) stderr must be text naming the target: %q", msg)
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
	for _, want := range []string{"--limit", "--time-range", "--urls", "--query", "!gh", ":fr", "!!"} {
		if !strings.Contains(text, want) {
			t.Fatalf("search --help does not mention %q: %q", want, text)
		}
	}
	if errb.Len() != 0 {
		t.Fatalf("search --help wrote to stderr: %q", errb.String())
	}
}

// Cases pinned by review 0025 for the task 2 diff.

func TestGlobalsAfterCommandWord(t *testing.T) {
	isolate(t)

	// DESIGN §3: the global flags belong to every command, in either
	// position. The stub commands keep M1's semantics for them.
	t.Run("read --help", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--help")
		if code != 0 {
			t.Fatalf("read --help: exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "Commands") {
			t.Fatalf("read --help did not print usage: %q", text)
		}
	})

	t.Run("doctor --version", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "doctor", "--version")
		if code != 0 {
			t.Fatalf("doctor --version: exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "blip dev") {
			t.Fatalf("doctor --version did not print version: %q", text)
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
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "doctor", "--url", "http://x.example")
		if code != 2 {
			t.Fatalf("doctor --url http://x.example: exit code %d, want 2 (flag honoured, command still a stub)", code)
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

func TestExternalBangNoLocation(t *testing.T) {
	isolate(t)
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusFound)
	})

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "search", "!!g", "x", "--url", s.URL)
	if code != 2 {
		t.Fatalf("302 without Location: exit code %d, want 2", code)
	}
	errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "external_bang" {
		t.Fatalf("302 without Location: error code %q, want external_bang", errCode)
	}
	if !strings.Contains(message, "302") {
		t.Fatalf("302 without Location: message %q does not name the status", message)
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
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "--help")
		if code != 0 {
			t.Fatalf("instance --help: exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "Commands") {
			t.Fatalf("instance --help did not print usage: %q", text)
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

	t.Run("post-word bad url does not hide version", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--url=garbage", "--version")
		if code != 0 {
			t.Fatalf("read --url=garbage --version: exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "blip dev") {
			t.Fatalf("read --url=garbage --version did not print version: %q", text)
		}
	})

	t.Run("post-word bad url does not hide help", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "doctor", "--url=garbage", "--help")
		if code != 0 {
			t.Fatalf("doctor --url=garbage --help: exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "Commands") {
			t.Fatalf("doctor --url=garbage --help did not print usage: %q", text)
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
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "--url", "http://ok.example", "up")
		if code != 2 {
			t.Fatalf("instance --url ok up: exit code %d, want 2 (the stub, not an unknown command)", code)
		}
		errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode == "unknown_command" {
			t.Fatalf(`instance --url ok up: "instance up" is a known command, not unknown: %q`, message)
		}
		if !strings.Contains(message, "instance up") {
			t.Fatalf("instance --url ok up: message %q does not name instance up", message)
		}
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
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "--help", "up")
		if code != 0 {
			t.Fatalf("instance --help up: exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "Commands") {
			t.Fatalf("instance --help up did not print usage: %q", text)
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
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "frobnicate", "--url=garbage", "--version")
		if code != 0 {
			t.Fatalf("frobnicate --url=garbage --version: exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "blip dev") {
			t.Fatalf("frobnicate --url=garbage --version did not print version: %q", text)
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
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "instance", "--version", "down")
		if code != 0 {
			t.Fatalf("exit code %d, want 0", code)
		}
		if text := out.String(); !strings.Contains(text, "blip dev") {
			t.Fatalf("did not print version: %q", text)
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
