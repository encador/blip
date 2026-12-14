package cli_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/encador/blip/internal/cli"
)

// readPageType serves body under the given Content-Type and returns its URL.
func readPageType(t *testing.T, contentType, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// readPage serves body as UTF-8 HTML and returns its URL.
func readPage(t *testing.T, body string) string {
	t.Helper()
	return readPageType(t, "text/html; charset=utf-8", body)
}

// readPageStatus serves body under the given status and Content-Type and
// returns its URL.
func readPageStatus(t *testing.T, status int, contentType, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// deadURL returns a loopback URL that nothing listens on.
func deadURL(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	u := "http://127.0.0.1:" + fmt.Sprint(ln.Addr().(*net.TCPAddr).Port)
	ln.Close()
	return u
}

const readBodyPage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Manual</title></head>
<body><article>
<h2>Service</h2>
<p>The service handles requests with care and answers politely every single time it is called by a client.</p>
<h2>Usage</h2>
<p>Run the tool once, then read the output it printed on stdout for further details about the result.</p>
</article></body></html>`

// decodeReadArray parses stdout as the read payload: one JSON array.
func decodeReadArray(t *testing.T, stdout string) []map[string]any {
	t.Helper()
	var arr []map[string]any
	if err := json.Unmarshal([]byte(stdout), &arr); err != nil {
		t.Fatalf("stdout is not a JSON array: %q: %v", stdout, err)
	}
	return arr
}

func TestReadSingleSuccessArrayAlways(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	if doc["url"] != page {
		t.Fatalf("url %v, want %q", doc["url"], page)
	}
	if doc["final_url"] != page {
		t.Fatalf("final_url %v, want %q", doc["final_url"], page)
	}
	if c, _ := doc["content"].(string); !strings.Contains(c, "## Service") {
		t.Fatalf("content %q must carry the markdown", c)
	}
	if _, ok := doc["error"]; ok {
		t.Fatal("a successful entry carries no error key")
	}
	if _, ok := doc["sections"]; !ok {
		t.Fatal("the sections key must always be emitted")
	}
	if _, ok := doc["links"]; !ok {
		t.Fatal("the links key must always be emitted")
	}
	if doc["truncated"] != false {
		t.Fatalf("truncated %v, want false", doc["truncated"])
	}
	if errb.Len() != 0 {
		t.Fatalf("read wrote to stderr: %q", errb.String())
	}
}

func TestReadSingleFailureIsStderrObject(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", deadURL(t))
	if code != 4 {
		t.Fatalf("read: exit code %d, want 4", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a single-URL failure writes nothing to stdout, got %q", out.String())
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "unreachable" {
		t.Fatalf("error code %q, want unreachable", errCode)
	}
}

// Case filed by review 0306 (uncovered #1) — the representative CLI pin for
// read's http_error exit, tying read's exit-5 line to the boundary: a URL
// whose final status is 404, with a short text/html body, is exit 5 with
// error.code http_error and nothing on stdout. The review's other four read
// cases (a bad Location, the body cap, the start-tag cap, the 5-hop limit)
// are permutations pinned at the internal/read boundary (fetch_test.go,
// extract_test.go) and are not repeated here.
func TestReadHTTPErrorExitFive(t *testing.T) {
	missing := readPageStatus(t, http.StatusNotFound, "text/html; charset=utf-8",
		`<!doctype html><html><head><meta charset="utf-8"><title>Missing</title></head>`+
			`<body><p>This page is not here.</p></body></html>`)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", missing)
	if code != 5 {
		t.Fatalf("read: exit code %d, want 5 (a non-2xx final status is a policy error)", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a single-URL http_error failure writes nothing to stdout, got %q", out.String())
	}
	line := strings.TrimSpace(errb.String())
	if strings.Count(line, "\n") != 0 {
		t.Fatalf("stderr must be a single-line JSON error object: %q", errb.String())
	}
	errCode, _ := decodeErr(t, line)
	if errCode != "http_error" {
		t.Fatalf("error code %q, want http_error", errCode)
	}
}

func TestReadBlockedTargetRefused(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	// No --allow-private: the loopback target is refused.
	code := runCLI(t, &out, &errb, "read", page)
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "blocked_target" {
		t.Fatalf("error code %q, want blocked_target", errCode)
	}
}

func TestReadNeedsJSExit(t *testing.T) {
	page := readPage(t, `<!doctype html><html><head><meta charset="utf-8"><title>App</title>
<script src="/app.js"></script></head><body><div id="root">Loading</div></body></html>`)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 3 {
		t.Fatalf("read: exit code %d, want 3", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "needs_js" {
		t.Fatalf("error code %q, want needs_js", errCode)
	}
}

func TestReadEmptyExit(t *testing.T) {
	page := readPage(t, `<!doctype html><html><head><meta charset="utf-8"><title>Nothing</title></head>
<body><p> </p></body></html>`)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 3 {
		t.Fatalf("read: exit code %d, want 3", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "empty" {
		t.Fatalf("error code %q, want empty", errCode)
	}
}

// needsJSArticlePage is the needs_js A/B fixture: one complete short
// article (305 plain runes measured through the read pipeline) whose page
// carries an analytics script tag or does not. The flag keys on the tag,
// never on the body, and the extracted content is the same either way.
func needsJSArticlePage(withScript bool) string {
	script := ""
	if withScript {
		script = `<script src="/analytics.js"></script>`
	}
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Release Notes</title>` + script + `</head>
<body><article>
<h2>Version 2.4</h2>
<p>The scheduler now retries a failed fetch twice, reports the attempt count in the log, and keeps the previous result when both attempts fail, so one flaky request no longer clears the cache. Operators can raise the budget with the fetch_retries setting. A dashboard chart shows the retry count.</p>
</article></body></html>`
}

func TestReadNeedsJSReturnsContent(t *testing.T) {
	// A complete short article with an analytics script returns exit 0, its
	// content, and needs_js: true on the URL object — never the exit-3
	// discard with a false "built by scripts" message.
	page := readPage(t, needsJSArticlePage(true))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 (a short article is content, not a failure)", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	if doc["needs_js"] != true {
		t.Fatalf("needs_js %v, want true on the URL object", doc["needs_js"])
	}
	if c, _ := doc["content"].(string); !strings.Contains(c, "one flaky request no longer clears the cache.") {
		t.Fatalf("content %q must carry the article prose", c)
	}
	if _, ok := doc["error"]; ok {
		t.Fatal("a successful entry carries no error key")
	}
	if errb.Len() != 0 {
		t.Fatalf("read wrote to stderr: %q", errb.String())
	}
}

func TestReadNeedsJSCleanTwin(t *testing.T) {
	// The same article without the script tag: exit 0, needs_js false, and
	// content byte-identical to the scripted twin's — the tag is the A/B
	// pages' only difference.
	cleanURL := readPage(t, needsJSArticlePage(false))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", cleanURL)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 for an unscripted short article", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	clean := arr[0]
	if clean["needs_js"] != false {
		t.Fatalf("needs_js %v, want false on a page that carries no script", clean["needs_js"])
	}

	scriptedURL := readPage(t, needsJSArticlePage(true))
	var sout, serrb bytes.Buffer
	code = runCLI(t, &sout, &serrb, "read", "--allow-private", scriptedURL)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 for the scripted twin", code)
	}
	sarr := decodeReadArray(t, sout.String())
	if len(sarr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(sarr))
	}
	if sarr[0]["content"] != clean["content"] {
		t.Fatalf("content differs with the script tag:\nscripted %q\nclean    %q", sarr[0]["content"], clean["content"])
	}
}

func TestReadNeedsJSShellExit(t *testing.T) {
	// An empty article plus a script src leaves no extracted body, so the
	// taxonomy error stays (TestReadNeedsJSExit pins the loader shell beside
	// it).
	page := readPage(t, `<!doctype html><html><head><meta charset="utf-8"><title>Shell</title><script src="/app.js"></script></head>`+
		`<body><article></article></body></html>`)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 3 {
		t.Fatalf("read: exit code %d, want 3 for a scripted placeholder shell", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a single-URL needs_js failure writes nothing to stdout, got %q", out.String())
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "needs_js" {
		t.Fatalf("error code %q, want needs_js", errCode)
	}
}

func TestReadNeedsJSMultiMixed(t *testing.T) {
	// A flagged short article beside a clean ordinary page: exit 0, both
	// entries in input order, needs_js true on the article's entry only.
	flagged := readPage(t, needsJSArticlePage(true))
	clean := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", flagged, clean)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 (both URLs produced content)", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 2 {
		t.Fatalf("every URL is an entry, got %d", len(arr))
	}
	if arr[0]["url"] != flagged || arr[1]["url"] != clean {
		t.Fatalf("entries keep input order: got %v then %v, want %q then %q", arr[0]["url"], arr[1]["url"], flagged, clean)
	}
	if arr[0]["needs_js"] != true {
		t.Fatalf("needs_js %v, want true for the flagged article", arr[0]["needs_js"])
	}
	if arr[1]["needs_js"] != false {
		t.Fatalf("needs_js %v, want false for the clean page", arr[1]["needs_js"])
	}
	if c, _ := arr[0]["content"].(string); !strings.Contains(c, "one flaky request no longer clears the cache.") {
		t.Fatalf("the flagged entry must carry its content, got %q", c)
	}
	if _, ok := arr[0]["error"]; ok {
		t.Fatal("the flagged entry is a document, not a failure entry")
	}
}

func TestReadNeedsJSKeyPresentAndFalse(t *testing.T) {
	// The needs_js key is fixed on every URL object: present and false on an
	// ordinary page in both payload shapes, the single-URL array and the
	// multi-URL one.
	page := readPage(t, readBodyPage)
	second := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	v, ok := arr[0]["needs_js"]
	if !ok {
		t.Fatal("the needs_js key must be present on a single-URL entry")
	}
	if v != false {
		t.Fatalf("needs_js %v, want false on an ordinary page", v)
	}

	out.Reset()
	errb.Reset()
	code = runCLI(t, &out, &errb, "read", "--allow-private", page, second)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	multi := decodeReadArray(t, out.String())
	if len(multi) != 2 {
		t.Fatalf("every URL is an entry, got %d", len(multi))
	}
	for i, entry := range multi {
		v, ok := entry["needs_js"]
		if !ok {
			t.Fatalf("entry %d must carry the needs_js key", i)
		}
		if v != false {
			t.Fatalf("entry %d needs_js %v, want false on an ordinary page", i, v)
		}
	}
}

func TestReadNeedsJSPlaceholderShellStaysError(t *testing.T) {
	// The placeholder-shell cut, measured from the clean twin: this page's
	// extracted prose is exactly 20 plain runes ("Waiting for the app."),
	// the inclusive edge of the shell rule. A scripted body at most that
	// short is a shell, so the taxonomy error stays.
	page := readPage(t, `<!doctype html><html><head><meta charset="utf-8"><title>Wait</title><script src="/app.js"></script></head>`+
		`<body><article><p>Waiting for the app.</p></article></body></html>`)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 3 {
		t.Fatalf("read: exit code %d, want 3 for a scripted 20-plain-rune shell", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "needs_js" {
		t.Fatalf("error code %q, want needs_js", errCode)
	}
}

func TestReadNeedsJSPlaceholderNoScriptReturns(t *testing.T) {
	// The pinned 20-plain-rune shell with no script tag anywhere: the shell
	// error keys on a script src alone, so the page returns its body — exit
	// 0, needs_js false, content present, no error (measured: content
	// "Waiting for the app.\n", chars 21).
	page := readPage(t, `<!doctype html><html><head><meta charset="utf-8"><title>Wait</title></head>`+
		`<body><article><p>Waiting for the app.</p></article></body></html>`)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 for an unscripted 20-plain-rune body", code)
	}
	if errb.Len() != 0 {
		t.Fatalf("read wrote to stderr: %q", errb.String())
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	v, ok := doc["needs_js"]
	if !ok {
		t.Fatal("the needs_js key must be present on an unscripted placeholder page")
	}
	if v != false {
		t.Fatalf("needs_js %v, want false: no script carries a src", v)
	}
	if c, _ := doc["content"].(string); !strings.Contains(c, "Waiting for the app.") {
		t.Fatalf("content %q must carry the placeholder body", c)
	}
	if chars, _ := doc["chars"].(float64); chars != 21 {
		t.Fatalf("chars %v, want the measured 21", doc["chars"])
	}
	if _, ok := doc["error"]; ok {
		t.Fatal("a successful entry carries no error key")
	}
}

func TestReadNeedsJSPlaceholderAboveCutReturns(t *testing.T) {
	// One step above the cut: this status stub's extracted prose is 23
	// plain runes (measured clean twin: content "All systems are normal.\n",
	// chars 24 with the terminating newline), so the same page shape is
	// content on a scripted page — exit 0, needs_js true, the sentence
	// present.
	page := readPage(t, `<!doctype html><html><head><meta charset="utf-8"><title>Status</title><script src="/app.js"></script></head>`+
		`<body><article><p>All systems are normal.</p></article></body></html>`)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 for a 23-plain-rune scripted stub", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	if doc["needs_js"] != true {
		t.Fatalf("needs_js %v, want true for a scripted stub above the shell cut", doc["needs_js"])
	}
	if c, _ := doc["content"].(string); !strings.Contains(c, "All systems are normal.") {
		t.Fatalf("content %q must carry the stub sentence", c)
	}
	if chars, _ := doc["chars"].(float64); chars != 24 {
		t.Fatalf("chars %v, want the measured 24 (23 plain runes plus the terminating newline)", doc["chars"])
	}
}

func TestReadInlineScriptNeedsJSFalse(t *testing.T) {
	// The flag and the shell error key on a script src alone: an inline
	// (src-less) script leaves the short body in place, so the page returns
	// its content at exit 0 with needs_js false (measured: content
	// "Loading\n", chars 8, 7 plain runes).
	page := readPage(t, `<!doctype html><html><head><meta charset="utf-8"><title>App</title></head>`+
		`<body><div id="root">Loading</div><script>render()</script></body></html>`)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 for an inline-script page with a short body", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	v, ok := doc["needs_js"]
	if !ok {
		t.Fatal("the needs_js key must be present on an inline-script page")
	}
	if v != false {
		t.Fatalf("needs_js %v, want false: no script carries a src", v)
	}
	if c, _ := doc["content"].(string); c != "Loading\n" {
		t.Fatalf("content %q, want the measured %q", c, "Loading\n")
	}
	if chars, _ := doc["chars"].(float64); chars != 8 {
		t.Fatalf("chars %v, want the measured 8", doc["chars"])
	}
}

func TestReadPassthroughNeedsJSKeyPresentAndFalse(t *testing.T) {
	// A text/plain body cannot carry a script, so the passthrough branch
	// emits the same fixed key false (measured: exit 0, content
	// "Release notes are plain text.\n", chars 30, content_type echoed).
	page := readPageType(t, "text/plain; charset=utf-8", "Release notes are plain text.")

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 for a text/plain body", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	v, ok := doc["needs_js"]
	if !ok {
		t.Fatal("the needs_js key must be present on a passthrough entry")
	}
	if v != false {
		t.Fatalf("needs_js %v, want false for a body that cannot carry a script", v)
	}
	if c, _ := doc["content"].(string); c != "Release notes are plain text.\n" {
		t.Fatalf("content %q, want the body emitted verbatim", c)
	}
	if ct, _ := doc["content_type"].(string); ct != "text/plain; charset=utf-8" {
		t.Fatalf("content_type %q, want the declared type echoed", doc["content_type"])
	}
}

func TestReadMultiMixedExit0(t *testing.T) {
	good := readPage(t, readBodyPage)
	dead := deadURL(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", good, dead)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 (one URL produced content)", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 2 {
		t.Fatalf("every URL is an entry, got %d", len(arr))
	}
	if arr[0]["url"] != good {
		t.Fatalf("entries keep input order: first url %v, want %q", arr[0]["url"], good)
	}
	if c, _ := arr[0]["content"].(string); !strings.Contains(c, "## Service") {
		t.Fatalf("the good entry carries content, got %q", c)
	}
	if arr[1]["url"] != dead {
		t.Fatalf("second url %v, want %q", arr[1]["url"], dead)
	}
	e, ok := arr[1]["error"].(map[string]any)
	if !ok {
		t.Fatalf("the failed entry is {url, error}, got %v", arr[1])
	}
	if e["code"] != "unreachable" {
		t.Fatalf("error code %v, want unreachable", e["code"])
	}
	if _, hasContent := arr[1]["content"]; hasContent {
		t.Fatal("a failed entry carries no content key")
	}
}

func TestReadMultiAllFailedExit7(t *testing.T) {
	dead1, dead2 := deadURL(t), deadURL(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", dead1, dead2)
	if code != 7 {
		t.Fatalf("read: exit code %d, want 7 (no URL produced content)", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 2 {
		t.Fatalf("every URL is an entry, got %d", len(arr))
	}
	for i, doc := range arr {
		e, ok := doc["error"].(map[string]any)
		if !ok || e["code"] != "unreachable" {
			t.Fatalf("entry %d must carry an unreachable error, got %v", i, doc)
		}
	}
}

func TestReadStdinDash(t *testing.T) {
	good := readPage(t, readBodyPage)
	dead := deadURL(t)
	stdinOf(t, good+"\n"+dead+"\n")

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "-")
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 2 {
		t.Fatalf("one URL per stdin line, got %d entries", len(arr))
	}
	if arr[0]["url"] != good || arr[1]["url"] != dead {
		t.Fatalf("entries keep stdin order: %v / %v", arr[0]["url"], arr[1]["url"])
	}
}

func TestReadDashWithPositionalRefused(t *testing.T) {
	good := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "-", good)
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadEmptyStdinRefused(t *testing.T) {
	stdinOf(t, "")

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "-")
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadBadNamedURLRefused(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "not a url")
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadMaxCharsFlag(t *testing.T) {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Big</title></head><body><article>")
	for i := 1; i <= 8; i++ {
		fmt.Fprintf(&b, "<h2>S%d</h2><p>", i)
		b.WriteString(strings.Repeat("a", 3000))
		b.WriteString("</p>")
	}
	b.WriteString("</article></body></html>")
	page := readPage(t, b.String())

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--max-chars", "6100", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("one URL, got %d entries", len(arr))
	}
	if arr[0]["truncated"] != true {
		t.Fatalf("truncated %v, want true", arr[0]["truncated"])
	}
	if c, _ := arr[0]["content"].(string); !strings.Contains(c, "sections omitted (") {
		t.Fatalf("content must carry the truncation marker, got %q", c)
	}
}

func TestReadBadMaxCharsRefused(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--max-chars", "foo", page)
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}

	out.Reset()
	errb.Reset()
	code = runCLI(t, &out, &errb, "read", "--allow-private", "--max-chars", "-5", page)
	if code != 2 {
		t.Fatalf("read with a negative --max-chars: exit code %d, want 2", code)
	}
	errCode, _ = decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadHelpStaysText(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--help")
	if code != 0 {
		t.Fatalf("read --help: exit code %d, want 0", code)
	}
	if !strings.Contains(out.String(), "Usage:") {
		t.Fatalf("read --help must print usage, got %q", out.String())
	}
}

// Case 2 of job 0289 (routing) — `read --help` prints read's own section,
// exit 0, stderr empty: the read flags block and read's own usage block, and
// no header Commands: index. Measured at this base: read --help prints the
// global block plus "Read flags" — no read usage line, and the header's
// Commands: index is present (the old global fallback).
func TestReadHelpIsItsOwnSection(t *testing.T) {
	text := runHelp(t, "read", "--help")
	wantSectionUsage(t, "read --help", text, "read")
	if !strings.Contains(text, "Read flags") {
		t.Fatalf("read --help does not carry the read flags block: %q", text)
	}
	if strings.Contains(text, "Commands:") {
		t.Fatalf("read --help carries the header's Commands: index: %q", text)
	}
}

// Cases pinned by review 0060 (task 3 triage).

func TestReadMalformedInMultiFailsWholeCall(t *testing.T) {
	good := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", good, "not a url")
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2 (a malformed URL is a bad argument, not a fetch failure)", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a bad-argument call writes nothing to stdout, got %q", out.String())
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadStdinSingleKeepsSingleExits(t *testing.T) {
	dead := deadURL(t)
	stdinOf(t, dead+"\n")

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "-")
	if code != 4 {
		t.Fatalf("read: exit code %d, want 4 (one URL is the single-URL shape whatever its source)", code)
	}
	if out.Len() != 0 {
		t.Fatalf("single-URL failure writes nothing to stdout, got %q", out.String())
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "unreachable" {
		t.Fatalf("error code %q, want unreachable", errCode)
	}
}

func TestReadMultiAllBlockedExit7(t *testing.T) {
	dead1, dead2 := deadURL(t), deadURL(t)

	var out, errb bytes.Buffer
	// No --allow-private: both loopback targets are blocked, and the
	// multi-URL rule decides the exit, not the per-code mapping.
	code := runCLI(t, &out, &errb, "read", dead1, dead2)
	if code != 7 {
		t.Fatalf("read: exit code %d, want 7 (no URL produced content)", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 2 {
		t.Fatalf("every URL is an entry, got %d", len(arr))
	}
	for i, doc := range arr {
		e, ok := doc["error"].(map[string]any)
		if !ok || e["code"] != "blocked_target" {
			t.Fatalf("entry %d must carry a blocked_target error, got %v", i, doc)
		}
	}
}

func TestReadMaxCharsZeroIsDefault(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out1, out2, errb1, errb2 bytes.Buffer
	code1 := runCLI(t, &out1, &errb1, "read", "--allow-private", "--max-chars", "0", page)
	code2 := runCLI(t, &out2, &errb2, "read", "--allow-private", page)
	if code1 != 0 || code2 != 0 {
		t.Fatalf("exit codes %d/%d, want 0/0", code1, code2)
	}
	if out1.String() != out2.String() {
		t.Fatalf("--max-chars 0 must behave exactly like the default run")
	}
}

func TestReadPositionalURLTrimmed(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", " "+page+" ")
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 (positional URLs trim like stdin lines)", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 || arr[0]["url"] != page {
		t.Fatalf("the padded positional must resolve to the page, got %v", arr)
	}
}

// Cases pinned by review 0062 (0061 triage): the trim's edges.

func TestReadBlankPositionalRefused(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "   ")
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2 (a whitespace-only URL is absent)", code)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must stay empty, got %q", out.String())
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadBlankInMultiFailsWholeCall(t *testing.T) {
	good := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "   ", good)
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a bad-argument call fetches nothing, got %q", out.String())
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadPaddedMalformedNotRescued(t *testing.T) {
	good := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "  not a url  ", good)
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2 (trimming never rescues a malformed URL)", code)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout must stay empty, got %q", out.String())
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadTabNewlinePaddingTrimmed(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "\t"+page+"\n")
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 (all whitespace padding trims)", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 || arr[0]["url"] != page || arr[0]["final_url"] != page {
		t.Fatalf("the padded positional must resolve to the bare page, got %v", arr)
	}
}

func TestReadPaddedDashRefused(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", " - ")
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2 (a padded dash is not the stdin path)", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

// --- M4 task 3: the read view flags (job 0063) ---

const readLinksPage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>External References</title></head>
<body><article>
<h2>Sources</h2>
<p>See the <a href="/docs">documentation</a> for the details, with
enough surrounding prose to keep the paragraph healthy and readable.</p>
</article></body></html>`

const readNoServicePage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Unrelated Subjects</title></head>
<body><article>
<h2>Other</h2>
<p>This page carries a section that is not the one being asked for,
with enough prose to keep the extraction healthy and happy.</p>
</article></body></html>`

// readLinksCapPage: five links, each 20 chars of text over a
// loopback-relative URL — 41 chars per entry.
const readLinksCapPage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Further Reading</title></head>
<body><article>
<h2>Resources</h2>
<p>Lead in with <a href="/l1">bbbbbbbbbbbbbbbbbbbb</a> plus
<a href="/l2">cccccccccccccccccccc</a> and <a href="/l3">dddddddddddddddddddd</a>
and <a href="/l4">eeeeeeeeeeeeeeeeeeee</a> and <a href="/l5">ffffffffffffffffffff</a>
then close with plain words so the paragraph carries real prose too.</p>
</article></body></html>`

func TestReadOutlineView(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--outline", page)
	if code != 0 {
		t.Fatalf("read --outline: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	if c, _ := doc["content"].(string); c != "" {
		t.Fatalf("content %q, want empty for the outline view", c)
	}
	outline, _ := doc["outline"].([]any)
	if len(outline) != 2 {
		t.Fatalf("outline %v, want the two sections", outline)
	}
	if sections, _ := doc["sections"].([]any); len(sections) != 0 {
		t.Fatalf("sections %v, want empty", sections)
	}
	if links, _ := doc["links"].([]any); len(links) != 0 {
		t.Fatalf("links %v, want empty", links)
	}
	if doc["truncated"] != false {
		t.Fatalf("truncated %v, want false", doc["truncated"])
	}
	if errb.Len() != 0 {
		t.Fatalf("read wrote to stderr: %q", errb.String())
	}
}

func TestReadLinksView(t *testing.T) {
	page := readPage(t, readLinksPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--links", page)
	if code != 0 {
		t.Fatalf("read --links: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	links, _ := doc["links"].([]any)
	if len(links) != 1 {
		t.Fatalf("links %v, want the one main-content link", links)
	}
	first, _ := links[0].(map[string]any)
	if first["text"] != "documentation" {
		t.Fatalf("link text %v, want documentation", first["text"])
	}
	if u, _ := first["url"].(string); !strings.HasPrefix(u, page+"/docs") && u != page+"/docs" {
		t.Fatalf("link url %v, want the resolved absolute URL", first["url"])
	}
	if c, _ := doc["content"].(string); c != "" {
		t.Fatalf("content %q, want empty for the links view", c)
	}
}

func TestReadSectionView(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--section", "service", page)
	if code != 0 {
		t.Fatalf("read --section service: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	sections, _ := doc["sections"].([]any)
	if len(sections) != 1 {
		t.Fatalf("sections %v, want the one match", sections)
	}
	first, _ := sections[0].(map[string]any)
	if first["id"] != "service" {
		t.Fatalf("section id %v, want service", first["id"])
	}
	if c, _ := doc["content"].(string); !strings.HasPrefix(c, "## Service") {
		t.Fatalf("content %q, want the section markdown", c)
	}
}

func TestReadSectionRepeatable(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--section", "usage", "--section", "service", page)
	if code != 0 {
		t.Fatalf("read with two --section values: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	sections, _ := doc["sections"].([]any)
	if len(sections) != 2 {
		t.Fatalf("sections %v, want both matches", sections)
	}
	s0, _ := sections[0].(map[string]any)
	if s0["id"] != "service" {
		t.Fatalf("sections[0].id %v, want document order service first", s0["id"])
	}
}

func TestReadForView(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--for", "service", page)
	if code != 0 {
		t.Fatalf("read --for service: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	sections, _ := doc["sections"].([]any)
	if len(sections) != 1 {
		t.Fatalf("sections %v, want the one matching passage", sections)
	}
	first, _ := sections[0].(map[string]any)
	if first["id"] != "service" {
		t.Fatalf("passage parent %v, want the service section", first["id"])
	}
	if c, _ := doc["content"].(string); !strings.HasPrefix(c, "## Service") {
		t.Fatalf("content %q, want the passage under its heading", c)
	}
}

func TestReadViewFlagsMutuallyExclusive(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--outline", "--links", page)
	if code != 2 {
		t.Fatalf("two view flags: exit code %d, want 2", code)
	}
	errCode, errMsg := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
	if !strings.Contains(errMsg, "--outline") || !strings.Contains(errMsg, "--links") {
		t.Fatalf("message %q, want both flags named", errMsg)
	}

	var out2, errb2 bytes.Buffer
	code = runCLI(t, &out2, &errb2, "read", "--allow-private", "--outline", "--section", "service", "--for", "usage", page)
	if code != 2 {
		t.Fatalf("three view flags: exit code %d, want 2", code)
	}
	errCode, _ = decodeErr(t, strings.TrimSpace(errb2.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadSectionNoSectionExit(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--section", "missing-section", page)
	if code != 3 {
		t.Fatalf("read --section missing: exit code %d, want 3", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a single-URL failure writes nothing to stdout, got %q", out.String())
	}
	errCode, errMsg := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "no_section" {
		t.Fatalf("error code %q, want no_section", errCode)
	}
	if !strings.Contains(errMsg, "missing-section") {
		t.Fatalf("message %q, want the missing value named", errMsg)
	}
}

func TestReadForNoMatchExit(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--for", "zebra-unheard-of", page)
	if code != 3 {
		t.Fatalf("read --for with no match: exit code %d, want 3", code)
	}
	errCode, errMsg := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "no_match" {
		t.Fatalf("error code %q, want no_match", errCode)
	}
	if !strings.Contains(errMsg, "zebra-unheard-of") {
		t.Fatalf("message %q, want the query named", errMsg)
	}
}

func TestReadForEmptyQueryRefused(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--for", "", page)
	if code != 2 {
		t.Fatalf("read --for '': exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadViewMultiMixedExit0(t *testing.T) {
	good := readPage(t, readBodyPage)
	other := readPage(t, readNoServicePage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--section", "service", good, other)
	if code != 0 {
		t.Fatalf("mixed multi-URL view: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 2 {
		t.Fatalf("two URLs yield two entries, got %d", len(arr))
	}
	if _, ok := arr[0]["error"]; ok {
		t.Fatalf("the good page must produce content: %v", arr[0])
	}
	e1, _ := arr[1]["error"].(map[string]any)
	if e1["code"] != "no_section" {
		t.Fatalf("entry error %v, want no_section", e1)
	}
}

func TestReadViewMultiAllFailedExit7(t *testing.T) {
	a := readPage(t, readNoServicePage)
	b := readPage(t, readNoServicePage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--section", "service", a, b)
	if code != 7 {
		t.Fatalf("all-failed multi-URL view: exit code %d, want 7", code)
	}
	arr := decodeReadArray(t, out.String())
	for i, doc := range arr {
		e, _ := doc["error"].(map[string]any)
		if e["code"] != "no_section" {
			t.Fatalf("entry %d error %v, want no_section", i, e)
		}
	}
}

func TestReadViewMaxCharsComposes(t *testing.T) {
	page := readPage(t, readLinksCapPage)

	var out, errb bytes.Buffer
	// 41 chars per link: a 90-char links budget keeps two and drops three.
	// The shared budget charges readLinksCapPage's one-entry outline (22
	// runes, measured, probe 0223) first, so the cap is 90 + 22.
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--links", "--max-chars", "112", page)
	if code != 0 {
		t.Fatalf("read --links --max-chars 90: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	links, _ := doc["links"].([]any)
	if len(links) != 2 {
		t.Fatalf("links %v, want 2 under the cap", links)
	}
	if doc["truncated"] != true {
		t.Fatalf("truncated %v, want true", doc["truncated"])
	}
	if c, _ := doc["content"].(string); !strings.Contains(c, "links omitted (") {
		t.Fatalf("content %q, want the marker", c)
	}
}

// --- task 3 review 0086 pins ---

func TestReadSectionEmptyValueRefused(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--section", "", page)
	if code != 2 {
		t.Fatalf("read --section '': exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag: an empty value names nothing", errCode)
	}
}

func TestReadViewFlagAfterPositional(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page, "--outline")
	if code != 0 {
		t.Fatalf("view flag after the positional: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	if c, _ := arr[0]["content"].(string); c != "" {
		t.Fatalf("content %q, want the outline view", c)
	}
}

func TestReadExclusionBeforeFetch(t *testing.T) {
	// The argument error wins over any fetch work: no --allow-private,
	// so the target would be refused — but the exclusion fires first.
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--outline", "--links", deadURL(t))
	if code != 2 {
		t.Fatalf("two view flags on a refused target: exit code %d, want 2", code)
	}
	errCode, errMsg := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag before the fetch", errCode)
	}
	if !strings.Contains(errMsg, "--outline") || !strings.Contains(errMsg, "--links") {
		t.Fatalf("message %q, want both flags named", errMsg)
	}
}

func TestReadHelpWinsOverExclusion(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--help", "--outline", "--links")
	if code != 0 {
		t.Fatalf("read --help with view flags: exit code %d, want 0", code)
	}
	if !strings.Contains(out.String(), "Read flags") || strings.Contains(out.String(), "{") {
		t.Fatalf("stdout %q, want the text usage with the read flags", out.String())
	}
	if errb.Len() != 0 {
		t.Fatalf("help must not write to stderr: %q", errb.String())
	}
}

func TestReadViewSingleFetchFailure(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--links", deadURL(t))
	if code != 4 {
		t.Fatalf("read --links on a dead target: exit code %d, want 4", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "unreachable" {
		t.Fatalf("error code %q, want unreachable under a view flag", errCode)
	}
}

func TestReadViewDoesNotBypassGuard(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--section", "service", page)
	if code != 2 {
		t.Fatalf("read --section without --allow-private: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "blocked_target" {
		t.Fatalf("error code %q, want blocked_target: a view flag never bypasses the guard", errCode)
	}
}

// --- fix review 0088 pins ---

func TestReadSectionRefusalBeforeFetch(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--section", "", deadURL(t))
	if code != 2 {
		t.Fatalf("read --section '' on a dead target: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag before the fetch", errCode)
	}
}

func TestReadExclusionWinsOverEmptyValue(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--outline", "--section", "", page)
	if code != 2 {
		t.Fatalf("exclusion with an empty value: exit code %d, want 2", code)
	}
	errCode, errMsg := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
	if !strings.Contains(errMsg, "cannot be combined") {
		t.Fatalf("message %q, want the exclusion message, not the empty-value one", errMsg)
	}
}

func TestReadSectionBlankAmongRepeats(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--section", "service", "--section", "   ", page)
	if code != 2 {
		t.Fatalf("blank among valid repeats: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

func TestReadSectionPaddedValueTrims(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	// Shell padding is not part of the value (the M3 URL rule): the
	// trimmed value selects.
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--section", " service ", page)
	if code != 0 {
		t.Fatalf("read --section ' service ': exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	sections, _ := arr[0]["sections"].([]any)
	if len(sections) != 1 {
		t.Fatalf("sections %v, want the trimmed selection", sections)
	}
}

func TestReadForBlankRefused(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--for", "   ", page)
	if code != 2 {
		t.Fatalf("read --for blanks: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag: blanks name nothing to rank", errCode)
	}
}

// --- fix review 0090 pins (the --for symmetric plumbing) ---

func TestReadForRefusalBeforeFetch(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--for", "   ", deadURL(t))
	if code != 2 {
		t.Fatalf("read --for blanks on a dead target: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag before the fetch", errCode)
	}
}

func TestReadForExclusionWins(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--for", "", "--links", page)
	if code != 2 {
		t.Fatalf("exclusion with an empty --for: exit code %d, want 2", code)
	}
	errCode, errMsg := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
	if !strings.Contains(errMsg, "cannot be combined") {
		t.Fatalf("message %q, want the exclusion message, not the empty-value one", errMsg)
	}
}

func TestReadForPaddedValueTrims(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--for", "  service  ", page)
	if code != 0 {
		t.Fatalf("read --for ' service ': exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	sections, _ := arr[0]["sections"].([]any)
	if len(sections) != 1 {
		t.Fatalf("sections %v, want the trimmed selection", sections)
	}
	first, _ := sections[0].(map[string]any)
	if first["id"] != "service" {
		t.Fatalf("passage parent %v, want the trimmed query's match", first["id"])
	}
}

func TestReadSectionBlankRefusalBeforeGuard(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--section", "  ", page)
	if code != 2 {
		t.Fatalf("blank --section without --allow-private: exit code %d, want 2", code)
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag: the refusal precedes the guard", errCode)
	}
}

func TestReadForBlankRefusedMultiURL(t *testing.T) {
	good := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--for", "   ", good, deadURL(t))
	if code != 2 {
		t.Fatalf("blank --for over two URLs: exit code %d, want 2", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a whole-call refusal writes nothing to stdout, got %q", out.String())
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
}

// --- M9 task 1 (job 0223): the shared output budget ---

// readHeadingFarmPage is bigPage's shape for this package (the extract
// tests' helper is in another package): 5000 headings, each with one 54-rune
// paragraph. Its outline weighs 62 786 runes (measured, probe 0223) and the
// page carries no links.
func readHeadingFarmPage() string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Big</title></head><body><article>`)
	for i := 1; i <= 5000; i++ {
		fmt.Fprintf(&b, "<h2>S%d</h2><p>", i)
		b.WriteString(strings.Repeat("a", 54))
		fmt.Fprintf(&b, " end%d</p>", i)
	}
	b.WriteString(`</article></body></html>`)
	return b.String()
}

// readShortSectionPage builds n short sections: the 60-heading outline
// weighs 1122 runes (measured, probe 0223); the title is not similar to any
// heading, so none is stripped as a title repeat.
func readShortSectionPage(n int) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Index Page</title></head><body><article>`)
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "<h2>Topic %d</h2><p>Paragraph text for topic %d, with a few words about it.</p>", i, i)
	}
	b.WriteString(`</article></body></html>`)
	return b.String()
}

func TestReadLinksViewPayloadBounded(t *testing.T) {
	// Case 1: the cap bounds the whole payload. The 5000-heading fixture's
	// outline weighs 62 786 runes (5000 entries of 7-11 runes each, measured,
	// probe 0223); before the shared budget it rode outside the cap and this
	// call answered 258 060 bytes on stdout with chars 0 and truncated false
	// (measured on the untouched tree). Under the shared budget the outline
	// drops to its marker first and the links take the remainder - here
	// none, because a 1-char cap leaves nothing and the page has no links.
	page := readPage(t, readHeadingFarmPage())

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--links", "--max-chars", "1", page)
	if code != 0 {
		t.Fatalf("read --links --max-chars 1: exit code %d, want 0", code)
	}
	if len(out.Bytes()) > 2000 {
		t.Fatalf("stdout is %d bytes, want the whole payload bounded well under 2000: the outline may not ride outside the cap", len(out.Bytes()))
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("one URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	if outline, _ := doc["outline"].([]any); len(outline) != 0 {
		t.Fatalf("outline has %d entries, want none: not one entry fits a 1-char cap", len(outline))
	}
	if doc["truncated"] != true {
		t.Fatalf("truncated %v, want true: the whole outline was dropped", doc["truncated"])
	}
	c, _ := doc["content"].(string)
	if !strings.Contains(c, "… 5000 outline entries omitted (62786 chars)") {
		t.Fatalf("content %q, want the outline-entry marker counting all 5000 dropped entries", c)
	}
	if links, _ := doc["links"].([]any); len(links) != 0 {
		t.Fatalf("links %v, want empty: the page carries no links", links)
	}
}

func TestReadExplicitFalseViewFlag(t *testing.T) {
	// Case 8: an explicitly false view flag selects nothing. Before the fix
	// any changed flag counted as a selected view, so --outline=false with
	// --links was exit 2.
	linksPage := readPage(t, readLinksPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--outline=false", "--links", linksPage)
	if code != 0 {
		t.Fatalf("--outline=false --links: exit code %d, want 0: a false flag selects nothing", code)
	}
	doc := decodeReadArray(t, out.String())[0]
	if links, _ := doc["links"].([]any); len(links) != 1 {
		t.Fatalf("links %v, want the one main-content link: the call is the links view", links)
	}
	if c, _ := doc["content"].(string); c != "" {
		t.Fatalf("content %q, want empty for the links view", c)
	}

	bodyPage := readPage(t, readBodyPage)
	var out2, errb2 bytes.Buffer
	code = runCLI(t, &out2, &errb2, "read", "--allow-private", "--outline=false", "--section", "service", bodyPage)
	if code != 0 {
		t.Fatalf("--outline=false --section service: exit code %d, want 0", code)
	}
	secDoc := decodeReadArray(t, out2.String())[0]
	sections, _ := secDoc["sections"].([]any)
	if len(sections) != 1 {
		t.Fatalf("sections %v, want the one match: the call is the section view", sections)
	}
	if first, _ := sections[0].(map[string]any); first["id"] != "service" {
		t.Fatalf("section id %v, want service", first["id"])
	}

	// A false flag alone selects nothing, so the default view stands.
	var out3, errb3 bytes.Buffer
	code = runCLI(t, &out3, &errb3, "read", "--allow-private", "--outline=false", bodyPage)
	if code != 0 {
		t.Fatalf("--outline=false alone: exit code %d, want 0", code)
	}
	defDoc := decodeReadArray(t, out3.String())[0]
	if c, _ := defDoc["content"].(string); !strings.HasPrefix(c, "## Service") {
		t.Fatalf("content %q, want the default view's markdown body", c)
	}
	if outline, _ := defDoc["outline"].([]any); len(outline) != 2 {
		t.Fatalf("outline %v, want the populated outline of the default view", outline)
	}

	// A truthy flag still selects a view: two of them stay exclusive.
	var out4, errb4 bytes.Buffer
	code = runCLI(t, &out4, &errb4, "read", "--allow-private", "--outline=true", "--links", linksPage)
	if code != 2 {
		t.Fatalf("--outline=true --links: exit code %d, want 2: truthy view flags stay exclusive", code)
	}
	errCode, errMsg := decodeErr(t, strings.TrimSpace(errb4.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("error code %q, want invalid_flag", errCode)
	}
	if !strings.Contains(errMsg, "--outline") || !strings.Contains(errMsg, "--links") {
		t.Fatalf("message %q, want both flags named", errMsg)
	}
}

func TestReadOutlineMaxCharsZeroIsDefault(t *testing.T) {
	// Case 9: --max-chars 0 is the 20000 default, and the outline view draws
	// that whole cap. The 60-heading page's outline weighs 1122 runes
	// (measured, probe 0223), so the default keeps every entry; a smaller cap
	// bites, which is the budget dimension the zero pin needs.
	page := readPage(t, readShortSectionPage(60))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--outline", "--max-chars", "0", page)
	if code != 0 {
		t.Fatalf("read --outline --max-chars 0: exit code %d, want 0", code)
	}
	doc := decodeReadArray(t, out.String())[0]
	if outline, _ := doc["outline"].([]any); len(outline) != 60 {
		t.Fatalf("outline has %d entries, want all 60 under the 20000 default", len(outline))
	}
	if doc["truncated"] != false {
		t.Fatalf("truncated %v, want false: 1122 runes of entries fit 20000", doc["truncated"])
	}

	var small, smallErr bytes.Buffer
	code = runCLI(t, &small, &smallErr, "read", "--allow-private", "--outline", "--max-chars", "400", page)
	if code != 0 {
		t.Fatalf("read --outline --max-chars 400: exit code %d, want 0", code)
	}
	smallDoc := decodeReadArray(t, small.String())[0]
	smallOutline, _ := smallDoc["outline"].([]any)
	if len(smallOutline) >= 60 {
		t.Fatalf("outline has %d entries at cap 400, want the trailing entries dropped", len(smallOutline))
	}
	if smallDoc["truncated"] != true {
		t.Fatalf("truncated %v, want true at cap 400", smallDoc["truncated"])
	}
	if c, _ := smallDoc["content"].(string); !strings.Contains(c, "outline entries omitted (") {
		t.Fatalf("content %q, want the outline-entry marker", c)
	}
}

// Cases frozen by job 0256 (architect 0221 task 5): the CLI-level guard
// refusal and the payload's userinfo-stripped url.

func TestReadRefusesPinnedNonPublicTarget(t *testing.T) {
	// Today the CGNAT literal reaches the dial and answers exit 4
	// unreachable; the guard must refuse it as blocked_target (exit 2).
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "http://100.64.0.1/")
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a single-URL guard refusal writes nothing to stdout, got %q", out.String())
	}
	errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "blocked_target" {
		t.Fatalf("error code %q, want blocked_target", errCode)
	}
}

func TestReadPayloadURLNameVerbatim(t *testing.T) {
	// The named URL carries no userinfo: stripping leaves it exactly as
	// written, so the payload's url is the caller's spelling rather than a
	// re-rendering through url.String(). Today a non-ASCII path reaches
	// the payload percent-encoded (/Café-Menu becomes /Caf%C3%A9-Menu).
	page := readPage(t, readBodyPage) + "/Café-Menu"

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	if arr[0]["url"] != page {
		t.Fatalf("url %v, want the named URL verbatim %q", arr[0]["url"], page)
	}
}

func TestReadStripsUserinfoFromPayload(t *testing.T) {
	// A successful single-URL read of a credentialed loopback URL: the
	// payload's url and final_url are both stripped, and no credential
	// reaches stdout or stderr. Today the payload's url echoes it.
	page := readPage(t, readBodyPage)

	t.Run("single-success", func(t *testing.T) {
		raw := strings.Replace(page, "http://", "http://user:sekret@", 1)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", raw)
		if code != 0 {
			t.Fatalf("read: exit code %d, want 0", code)
		}
		if strings.Contains(out.String(), "sekret") {
			t.Fatalf("stdout must not carry the named URL's credentials: %q", out.String())
		}
		if strings.Contains(errb.String(), "sekret") {
			t.Fatalf("stderr must not carry the named URL's credentials: %q", errb.String())
		}
		arr := decodeReadArray(t, out.String())
		if len(arr) != 1 {
			t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
		}
		if arr[0]["url"] != page {
			t.Fatalf("url %v, want the userinfo-stripped %q", arr[0]["url"], page)
		}
		if arr[0]["final_url"] != page {
			t.Fatalf("final_url %v, want the userinfo-stripped %q", arr[0]["final_url"], page)
		}
	})

	t.Run("multi-failure-entry", func(t *testing.T) {
		// A failing credentialed URL beside a live one: the failure
		// entry's url is stripped too.
		dead := deadURL(t)
		deadRaw := strings.Replace(dead, "http://", "http://user:sekret@", 1)

		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", page, deadRaw)
		if code != 0 {
			t.Fatalf("read with one live URL: exit code %d, want 0", code)
		}
		if strings.Contains(out.String(), "sekret") {
			t.Fatalf("stdout must not carry the failing URL's credentials: %q", out.String())
		}
		if strings.Contains(errb.String(), "sekret") {
			t.Fatalf("stderr must not carry the failing URL's credentials: %q", errb.String())
		}
		multi := decodeReadArray(t, out.String())
		if len(multi) != 2 {
			t.Fatalf("every URL is an entry, got %d", len(multi))
		}
		if multi[1]["url"] != dead {
			t.Fatalf("failure entry url %v, want the userinfo-stripped %q", multi[1]["url"], dead)
		}
		e, ok := multi[1]["error"].(map[string]any)
		if !ok || e["code"] != "unreachable" {
			t.Fatalf("the failed entry must carry an unreachable error, got %v", multi[1])
		}
	})
}

func TestReadStripsUserinfoKeepsPathVerbatim(t *testing.T) {
	// A credentialed named URL whose path is non-ASCII: the payload's url
	// is the named URL with exactly "user:pw@" removed and everything else
	// verbatim, so the path stays /Café-Menu rather than the re-escaped
	// /Caf%C3%A9-Menu, and no credential reaches stdout or stderr. Today
	// stripping re-renders the URL through url.String() and the path is
	// percent-encoded.
	page := readPage(t, readBodyPage) + "/Café-Menu"
	raw := strings.Replace(page, "http://", "http://user:pw@", 1)
	want := strings.Replace(raw, "user:pw@", "", 1)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", raw)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	if strings.Contains(out.String(), "user:pw@") {
		t.Fatalf("stdout must not carry the named URL's credentials: %q", out.String())
	}
	if strings.Contains(errb.String(), "user:pw@") {
		t.Fatalf("stderr must not carry the named URL's credentials: %q", errb.String())
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	if arr[0]["url"] != want {
		t.Fatalf("url %v, want the named URL with exactly \"user:pw@\" removed %q", arr[0]["url"], want)
	}
}

// Cases frozen by job 0266 (round 4): the textual userinfo cut's own
// boundary rules.

func TestReadStripsUserinfoKeepsAtOutsideAuthority(t *testing.T) {
	// The cut removes the authority's userinfo only: an '@' after the first
	// '/', '?' or '#' belongs to the path, query or fragment and survives,
	// alongside the verbatim non-ASCII path.
	page := readPage(t, readBodyPage) + "/Café-Menu"
	raw := strings.Replace(page, "http://", "http://user:pw@", 1) + "?to=a@b#f@g"
	want := strings.Replace(raw, "user:pw@", "", 1)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", raw)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	if strings.Contains(out.String(), "user:pw@") {
		t.Fatalf("stdout must not carry the named URL's credentials: %q", out.String())
	}
	if strings.Contains(errb.String(), "user:pw@") {
		t.Fatalf("stderr must not carry the named URL's credentials: %q", errb.String())
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	if arr[0]["url"] != want {
		t.Fatalf("url %v, want the named URL with exactly \"user:pw@\" removed and the query and fragment intact %q", arr[0]["url"], want)
	}
}

func TestReadStripsUserinfoCutsAtLastAt(t *testing.T) {
	// A second '@' inside the userinfo: net/url treats the last '@' of the
	// authority as the delimiter, so the cut removes everything before it
	// and neither the password nor the host-like userinfo tail survives.
	page := readPage(t, readBodyPage)
	host := strings.TrimPrefix(page, "http://")
	raw := "http://user:pw@evil@" + host + "/x"
	want := "http://" + host + "/x"

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", raw)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	for _, credential := range []string{"pw", "evil"} {
		if strings.Contains(out.String(), credential) {
			t.Fatalf("stdout must not carry %q from the userinfo: %q", credential, out.String())
		}
		if strings.Contains(errb.String(), credential) {
			t.Fatalf("stderr must not carry %q from the userinfo: %q", credential, errb.String())
		}
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	if arr[0]["url"] != want {
		t.Fatalf("url %v, want the cut at the last '@' %q", arr[0]["url"], want)
	}
}

// Cases pinned by job 0270 for the M9 task 6 diff (DESIGN §6–§7,
// 2026-11-28): read's stdin cap and the bounded `--for` no_match echo.

func TestReadStdinOverCap(t *testing.T) {
	page := readPage(t, readBodyPage)

	// One byte over the 1 MiB URL-list stdin cap. The blank padding is what
	// makes the list a usable batch today: the URL itself resolves, so the
	// only reason to refuse the call is the size of stdin.
	content := strings.Repeat("\n", (1<<20)+1) + page
	t.Logf("fixture: %d-byte stdin URL list, %d bytes over the 1 MiB cap", len(content), len(content)-(1<<20))
	stdinOf(t, content)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "-")
	if code != 2 {
		t.Fatalf("stdin URL list over 1 MiB: exit code %d, want 2", code)
	}
	errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "invalid_flag" {
		t.Fatalf("stdin URL list over 1 MiB: error code %q, want invalid_flag", errCode)
	}
	if !strings.Contains(message, "1048576") &&
		!strings.Contains(message, "1 MiB") && !strings.Contains(message, "1 MB") &&
		!strings.Contains(message, "1MiB") && !strings.Contains(message, "1MB") {
		t.Fatalf("stdin URL list over 1 MiB: message %q does not name the 1 MiB stdin cap", message)
	}
	if out.Len() != 0 {
		t.Fatalf("refused stdin URL list wrote %d bytes to stdout, want none", out.Len())
	}
}

func TestReadForNoMatchEchoBounded(t *testing.T) {
	// A 1000-term query that matches nothing: every failed entry echoes it,
	// so an unbounded echo multiplies the query by the batch size.
	terms := make([]string, 1000)
	for i := range terms {
		terms[i] = "zterm"
	}
	terms[300] = "MARKERNEEDLE" // rune 1800 of the query: past the 200-rune echo
	query := strings.Join(terms, " ")
	t.Logf("fixture: %d-term query, %d runes", len(terms), len([]rune(query)))

	urls := make([]string, 5)
	for i := range urls {
		urls[i] = readPage(t, readBodyPage)
	}
	args := append([]string{"read", "--allow-private", "--for", query}, urls...)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, args...)
	if code != 7 {
		t.Fatalf("read --for over %d URLs with no match: exit code %d, want 7", len(urls), code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != len(urls) {
		t.Fatalf("%d payload entries, want %d", len(arr), len(urls))
	}

	// The echo is truncated at 200 runes; the fixed wording around it adds a
	// handful, so every message stays far under the query's own length.
	const messageBound = 500
	const echoRunes = 200
	echo := string([]rune(query)[:echoRunes])
	for i, entry := range arr {
		body, _ := entry["error"].(map[string]any)
		msg, _ := body["message"].(string)
		if msg == "" {
			t.Fatalf("entry %d carries no error.message: %v", i, entry)
		}
		if n := len([]rune(msg)); n > messageBound {
			t.Fatalf("entry %d error.message is %d runes, want %d at most (the 200-rune echo plus its wording)", i, n, messageBound)
		}
		if !strings.Contains(msg, echo) {
			t.Fatalf("entry %d error.message does not carry the query echo truncated at %d runes", i, echoRunes)
		}
		if strings.Contains(msg, "MARKERNEEDLE") {
			t.Fatalf("entry %d error.message carries the query past the %d-rune echo: %q", i, echoRunes, msg)
		}
	}
	if n := len(out.String()); n > 20000 {
		t.Fatalf("stdout is %d bytes for %d no_match entries, want bounded by the truncated echo", n, len(urls))
	}
}

// Cases pinned by job 0274 (DESIGN §6's 200-rune echo rule, reviewer 0273):
// the `--section` no_section message's echo of the unmatched value.

func TestReadSectionNoSectionEchoBounded(t *testing.T) {
	// A 300-rune --section value that matches nothing: the no_section
	// message must carry the value's first 200 runes and nothing past them.
	// The MARKER starts at rune 201, so any echo longer than the 200-rune
	// bound carries it. Today the whole value is echoed: 319 runes
	// (measured, probe 0274, against the readBodyPage fixture).
	const echoRunes = 200
	value := strings.Repeat("q", echoRunes) + "MARKER" + strings.Repeat("q", 94)
	t.Logf("fixture: %d-rune --section value, MARKER at runes 201-206", len([]rune(value)))

	// `no section named "` (18) + the 200-rune echo + the closing quote is
	// 219 runes; the bound leaves room for a truncation note. Today's whole
	// value echo is 319 runes, 39 over this bound.
	const messageBound = 280

	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--section", value, page)
	if code != 3 {
		t.Fatalf("read --section with an unmatched long value: exit code %d, want 3", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a single-URL failure writes nothing to stdout, got %q", out.String())
	}
	errCode, message := decodeErr(t, strings.TrimSpace(errb.String()))
	if errCode != "no_section" {
		t.Fatalf("error code %q, want no_section", errCode)
	}
	if !strings.Contains(message, strings.Repeat("q", echoRunes)) {
		t.Fatalf("error.message does not carry the value's first %d runes", echoRunes)
	}
	if strings.Contains(message, "MARKER") {
		t.Fatalf("error.message carries the value past the %d-rune echo: %d runes", echoRunes, len([]rune(message)))
	}
	if n := len([]rune(message)); n > messageBound {
		t.Fatalf("error.message is %d runes, want %d at most (the 200-rune echo plus its wording)", n, messageBound)
	}
}

func TestReadSectionNoSectionEchoBoundedMultiURL(t *testing.T) {
	// The same 300-rune value over a batch: every failed entry echoes it, so
	// an unbounded echo multiplies the value by the batch size. All five
	// URLs are the same fixture, so the call is all-failed (exit 7) and each
	// entry's error.message carries the truncated echo alone.
	const echoRunes = 200
	value := strings.Repeat("q", echoRunes) + "MARKER" + strings.Repeat("q", 94)
	t.Logf("fixture: %d-rune --section value, MARKER at runes 201-206, 5-URL batch", len([]rune(value)))

	const messageBound = 280

	urls := make([]string, 5)
	for i := range urls {
		urls[i] = readPage(t, readBodyPage)
	}
	args := append([]string{"read", "--allow-private", "--section", value}, urls...)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, args...)
	if code != 7 {
		t.Fatalf("read --section over %d URLs with no match: exit code %d, want 7", len(urls), code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != len(urls) {
		t.Fatalf("%d payload entries, want %d", len(arr), len(urls))
	}
	for i, entry := range arr {
		body, _ := entry["error"].(map[string]any)
		msg, _ := body["message"].(string)
		if msg == "" {
			t.Fatalf("entry %d carries no error.message: %v", i, entry)
		}
		if !strings.Contains(msg, strings.Repeat("q", echoRunes)) {
			t.Fatalf("entry %d error.message does not carry the value's first %d runes", i, echoRunes)
		}
		if strings.Contains(msg, "MARKER") {
			t.Fatalf("entry %d error.message carries the value past the %d-rune echo: %d runes", i, echoRunes, len([]rune(msg)))
		}
		if n := len([]rune(msg)); n > messageBound {
			t.Fatalf("entry %d error.message is %d runes, want %d at most (the 200-rune echo plus its wording)", i, n, messageBound)
		}
	}
}

// The read section's facts, frozen by job 0295 (task 2 of
// work/0287-agent-help.architect/job.md): the usage forms (positional,
// repeatable URLs; `-` reads the list from stdin), the output shape (one JSON
// array, one object per URL in order), the flags (the per-URL --max-chars
// character budget, the mutually exclusive views, --allow-private), the
// multi-URL semantics (per-entry error.code, exit 0 on partial, 7 when nothing
// produced content, a single URL keeping its own 3/4/5), the bounding line, the
// redirect rule, and the exit codes. Job 0328 (architect 0326 task 1) re-pins
// the budget as shared by content and the view's arrays, with omission notices
// outside it. One row per fact; see helpFactCase.
// Measured at this base: the flags and budget rows redden on the old
// whole-payload claim; every other row is green.
func TestReadHelpContent(t *testing.T) {
	args := []string{"read", "--help"}
	runHelpFactCases(t, []helpFactCase{
		{
			name: "usage forms",
			args: args,
			want: []string{"blip read", "<url", "stdin"},
			// "repeatable" alone is not enough: read's flag text uses it for
			// --section (`one section by id or heading text; repeatable`), so the
			// fact is pinned as repeatable URLs, near the usage's <url…> token.
			regexps: []string{`(?i)(url[^.]{0,120}repeat|repeat[^.]{0,120}url)`},
		},
		{
			name: "proxy routing",
			args: args,
			want: []string{"--no-proxy", "--proxies FILE", "--proxy URL", "BLIP_PROXIES", "BLIP_PROXY", "proxy_url", "locally", "socks5h://"},
		},
		{
			// Pinned by job 0446 (architect 0443 task 2): a winning pool
			// retries only qualifying failures through bounded alternates.
			name:    "pool rotation",
			args:    args,
			want:    []string{"one initial endpoint", "three distinct alternates", "retry only the failed hop", "local policy refusals", "oversized bodies", "extraction outcomes", "single --proxy"},
			regexps: []string{`(?i)no mode falls back to direct`},
		},
		{
			// Pinned by job 0446: the two debug routing fields on every
			// stdout entry, with the invocation total the sum across entries.
			name: "routing debug fields",
			args: args,
			want: []string{"proxy_url", "proxy_rotations", "sum across entries", "Direct entries omit", "not an exit IP"},
		},
		{
			name: "output shape",
			args: args,
			want: []string{"JSON array", "object"},
			wantAny: [][]string{
				{"in order", "same order", "input order"},
			},
		},
		{
			name: "flags",
			args: args,
			want: []string{"--max-chars", "20000", "--outline", "--section", "--for", "--links", "mutually exclusive", "--allow-private"},
			wantAny: [][]string{
				// Re-pinned by job 0328 (architect 0326 task 1): the cap is a
				// character budget per URL, no longer a whole-payload budget.
				{"character budget per URL", "per-URL character budget", "character budget per url"},
				{"0 means the default", "0 → the default", "0 selects the default", "0 keeps the default", "0 restores the default"},
			},
		},
		{
			// Pinned by job 0328 from architect 0326 task 1: the budget is
			// shared by content and the view's arrays, and omission notices sit
			// outside it — they may put the output over the budget. The old
			// "whole output of every view" claim is gone; the read help golden
			// pins the exact replacement bytes.
			name: "budget scope and omission exception",
			args: args,
			want: []string{"--max-chars", "outline entries", "section metadata", "links"},
			regexps: []string{
				`(?i)shared[\s\S]{0,60}content[\s\S]{0,80}(arrays|outline|links)`,
				`(?i)omission notices?[\s\S]{0,160}(do not count|not counted|don't count|exempt|outside)`,
				`(?i)omission notices?[\s\S]{0,240}(over (it|the budget)|exceed)`,
			},
		},
		{
			// Pinned by job 0298 from review 0297's uncovered facts: the views
			// paragraph must say the cap composes with the views. The window
			// starts at the view-flag sentence and crosses its period, so the
			// read-flag listing (where --max-chars precedes --outline and no
			// view sentence precedes it) cannot satisfy it; deleting the
			// composition sentence reddens the row.
			name: "views compose with the cap",
			args: args,
			want: []string{"--max-chars"},
			regexps: []string{
				`(?i)(view flags|mutually exclusive)[\s\S]{0,240}--max-chars[\s\S]{0,80}(composes|capping)`,
			},
		},
		{
			name: "multi-URL semantics",
			args: args,
			want: []string{"error.code", "at least one", "url"},
			wantAny: [][]string{
				{"exit 0", "exit code 0"},
				{"3/4/5", "3, 4, 5", "3, 4 and 5", "its own 3", "single URL keeps", "own code"},
			},
		},
		{
			name:    "bounding line",
			args:    args,
			want:    []string{"--max-chars"},
			regexps: []string{`(?i)(\bhead\b[^.]{0,300}--max-chars|--max-chars[^.]{0,300}\bhead\b)`},
		},
		{
			name: "redirects",
			args: args,
			want: []string{"registrable", "redirect", "silent"},
			wantAny: [][]string{
				{"5 hops", "five hops", "≤ 5", "<= 5", "max 5", "at most 5"},
			},
		},
		{
			name:  "exit codes",
			args:  args,
			codes: []string{"0", "2", "3", "4", "5", "7"},
		},
	})
}

// Case 3 of job 0299's contract, frozen by job 0301: read's exit-5 line names
// its DESIGN §7 causes — a refused cross-site redirect (redirect_blocked), an
// unsupported media type led by PDFs (unsupported_type: the 2026-11-27
// DECISIONS row makes every PDF exit 5), a body over the internal cap
// (too_large), and a non-2xx final status (http_error). The case's other half,
// `blip --help`'s 5-row naming "unsupported media type", is
// covered by the composed-help pin in cli_test.go. The 0303 review
// found http_error missing: fetch returns read.CodeHTTPError for a non-2xx final
// status and read.go:266 maps that code to exit 5, so an exit-5 line that does
// not name it omits a cause its command emits, and this case fails until the
// writer names it.
func TestReadHelpExitFiveNamesItsDesignCauses(t *testing.T) {
	entry := strings.ToLower(helpExitEntry(t, "read", runHelp(t, "read", "--help"), "5"))
	t.Logf("measured read code-5 entry: %q", entry)

	causes := []struct {
		name    string
		markers []string
	}{
		{name: "a refused cross-site redirect (redirect_blocked)", markers: []string{"redirect_blocked", "redirect"}},
		{name: "an unsupported media type (unsupported_type)", markers: []string{"unsupported_type", "unsupported media type", "unsupported type"}},
		{name: "a body over the internal cap (too_large)", markers: []string{"too_large", "too large", "cap"}},
		{name: "a non-2xx final status (http_error)", markers: []string{"http_error", "non-2xx", "status"}},
	}
	for _, cause := range causes {
		if !containsAnyFold(entry, cause.markers) {
			t.Fatalf("read's exit-5 entry does not name %s (none of %q); measured entry: %q", cause.name, cause.markers, entry)
		}
	}
	if !strings.Contains(entry, "pdf") {
		t.Fatalf("read's exit-5 entry does not lead the unsupported media types with PDFs; measured entry: %q", entry)
	}
}

// --- job 0316: one raw-line fence rule at the CLI --for boundary ---

// rawLineFenceCLIMarkdownBody is case 1's fixture, with the closer carrying
// a tab before its CR in the CRLF form. Measured on base 7ad9369: both line
// endings exit 3 no_match for "fencedtoken".
func rawLineFenceCLIMarkdownBody(crlf bool) string {
	lines := []string{
		"## Opening",
		"",
		"~~~ demo `sample`",
		"## Not a section",
		"",
		"slot[key](fencedtoken)",
		"~~~~",
		"",
		"## Closing",
		"",
		"Last thing.",
	}
	nl := "\n"
	if crlf {
		nl = "\r\n"
		lines[6] = "~~~~\t"
	}
	return strings.Join(lines, nl) + nl
}

// readForFencedFixture runs --for fencedtoken over a loopback fixture and
// returns its one successful passage payload and content.
func readForFencedFixture(t *testing.T, contentType, body string) (map[string]any, string) {
	t.Helper()
	page := readPageType(t, contentType, body)
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--for", "fencedtoken", page)
	if code != 0 {
		t.Fatalf("read --for fencedtoken: exit code %d, want 0; stderr %q", code, errb.String())
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	sections, _ := doc["sections"].([]any)
	if len(sections) != 1 {
		t.Fatalf("sections %v, want the one matching fenced passage", sections)
	}
	content, _ := doc["content"].(string)
	return doc, content
}

func TestReadForRawLineFenceQueries(t *testing.T) {
	t.Run("case 1 LF", func(t *testing.T) {
		_, content := readForFencedFixture(t, "text/markdown; charset=utf-8", rawLineFenceCLIMarkdownBody(false))
		for _, want := range []string{"~~~ demo `sample`", "## Not a section", "slot[key](fencedtoken)", "~~~~"} {
			if !strings.Contains(content, want) {
				t.Fatalf("content %q, want the whole fenced block with %q", content, want)
			}
		}
	})

	t.Run("case 1 CRLF", func(t *testing.T) {
		_, content := readForFencedFixture(t, "text/markdown; charset=utf-8", rawLineFenceCLIMarkdownBody(true))
		for _, want := range []string{"~~~ demo `sample`", "## Not a section", "slot[key](fencedtoken)", "~~~~"} {
			if !strings.Contains(content, want) {
				t.Fatalf("content %q, want the whole fenced block with %q", content, want)
			}
		}
	})

	t.Run("case 2 text/plain", func(t *testing.T) {
		const body = "## Opening\n\n~~~ demo `sample`\n## Not a section\n\nslot[key](fencedtoken)\n~~~~\n"
		_, content := readForFencedFixture(t, "text/plain; charset=utf-8", body)
		for _, want := range []string{"~~~ demo `sample`", "## Not a section", "slot[key](fencedtoken)", "~~~~"} {
			if !strings.Contains(content, want) {
				t.Fatalf("content %q, want the whole fenced block with %q", content, want)
			}
		}
	})

	t.Run("case 3 headingless fence", func(t *testing.T) {
		body := "````go\n" + strings.Repeat("prefix ", 180) + "\n```` not a closer\n\nslot[key](fencedtoken)\n`````\n"
		_, content := readForFencedFixture(t, "text/markdown; charset=utf-8", body)
		if !strings.HasPrefix(content, "````go\n") || !strings.HasSuffix(content, "`````\n") {
			t.Fatalf("content %q, want the complete block from its four-backtick opener to its five-backtick closer", content)
		}
		if !strings.Contains(content, strings.Repeat("prefix ", 180)) {
			t.Fatalf("content %q, want the full 1260-char line kept whole", content)
		}
		if !strings.Contains(content, "```` not a closer\n\nslot[key](fencedtoken)\n") {
			t.Fatalf("content %q, want the shorter run with trailing text kept inside the block and the internal blank line intact", content)
		}
	})

	t.Run("case 3 unfenced paragraph stays no_match", func(t *testing.T) {
		page := readPageType(t, "text/markdown; charset=utf-8", "slot[key](fencedtoken)\n")
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--for", "fencedtoken", page)
		if code != 3 {
			t.Fatalf("read --for over an unfenced link destination: exit code %d, want 3; stderr %q", code, errb.String())
		}
		errCode, _ := decodeErr(t, strings.TrimSpace(errb.String()))
		if errCode != "no_match" {
			t.Fatalf("error code %q, want no_match: an inline link destination is not ranking text", errCode)
		}
	})
}

// readSOCKS tunnels only numeric CONNECTs to ports owned by this test.
// Mapping by port lets a public-class TEST-NET IP stand in for a public
// destination without any public traffic.
type readSOCKS struct {
	endpoint string
	accepts  atomic.Int32
	mu       sync.Mutex
	targets  []string
	stalling chan struct{}
	finished chan struct{}
}

func newReadSOCKS(t *testing.T, mode string, ports ...string) *readSOCKS {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &readSOCKS{endpoint: "socks5://" + ln.Addr().String()}
	if mode == "stall" {
		p.stalling, p.finished = make(chan struct{}, 1), make(chan struct{}, 1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var handlers sync.WaitGroup
	handlers.Add(1)
	go func() {
		defer handlers.Done()
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			p.accepts.Add(1)
			handlers.Go(func() {
				defer conn.Close()
				stop := context.AfterFunc(ctx, func() { conn.Close() })
				defer stop()
				conn.SetDeadline(time.Now().Add(12 * time.Second))
				p.serve(conn, mode, ports)
			})
		}
	}()
	t.Cleanup(func() { cancel(); ln.Close(); handlers.Wait() })
	return p
}

func (p *readSOCKS) serve(conn net.Conn, mode string, ports []string) {
	var hello [3]byte
	if _, err := io.ReadFull(conn, hello[:]); err != nil || hello != [3]byte{5, 1, 0} {
		return
	}
	if mode == "stall" {
		select {
		case p.stalling <- struct{}{}:
		default:
		}
		io.Copy(io.Discard, conn) // Wait for the client to close the handshake.
		select {
		case p.finished <- struct{}{}:
		default:
		}
		return
	}
	if mode == "reject" {
		conn.Write([]byte{5, 255})
		return
	}
	if _, err := conn.Write([]byte{5, 0}); err != nil {
		return
	}
	var header [4]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil || header[0] != 5 || header[1] != 1 {
		return
	}
	var size int
	switch header[3] {
	case 1:
		size = net.IPv4len
	case 4:
		size = net.IPv6len
	default:
		p.record("non-numeric CONNECT")
		return
	}
	raw := make([]byte, size+2)
	if _, err := io.ReadFull(conn, raw); err != nil {
		return
	}
	port := strconv.Itoa(int(binary.BigEndian.Uint16(raw[size:])))
	p.record(net.JoinHostPort(net.IP(raw[:size]).String(), port))
	for _, allowed := range ports {
		if port != allowed {
			continue
		}
		origin, err := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", port), time.Second)
		if err != nil {
			return
		}
		defer origin.Close()
		if _, err := conn.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0}); err != nil {
			return
		}
		done := make(chan struct{})
		go func() { io.Copy(origin, conn); origin.Close(); close(done) }()
		io.Copy(conn, origin)
		conn.Close()
		<-done
		return
	}
	conn.Write([]byte{5, 2, 0, 1, 0, 0, 0, 0, 0, 0})
}

func (p *readSOCKS) record(target string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.targets = append(p.targets, target)
}

func (p *readSOCKS) connects() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.targets...)
}

func readPort(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return port
}

func readProxyPool(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pool")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func clearReadProxyEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"BLIP_PROXIES", "BLIP_PROXY",
		"BLIP_READ_PROXIES", "BLIP_READ_PROXY",
		"BLIP_SEARCH_PROXIES", "BLIP_SEARCH_PROXY",
	} {
		t.Setenv(key, "")
	}
}

func runReadProxy(t *testing.T, want int, args ...string) (string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	got := cli.Run(ctx, append([]string{"read"}, args...), &out, &errOut)
	if got != want || (want == 0 && errOut.Len() != 0) {
		t.Fatalf("exit %d, want %d; stdout %q, stderr %q", got, want, out.String(), errOut.String())
	}
	return out.String(), errOut.String()
}

func wantReadProxyError(t *testing.T, out, stderr, want string) string {
	t.Helper()
	code, message := decodeErr(t, strings.TrimSpace(stderr))
	if out != "" || code != want {
		t.Fatalf("stdout %q, error code %q; want empty stdout and %s", out, code, want)
	}
	var envelope map[string]map[string]string
	if err := json.Unmarshal([]byte(stderr), &envelope); err != nil || len(envelope) != 1 || len(envelope["error"]) != 2 || message == "" {
		t.Fatalf("unexpected stderr envelope: %q", stderr)
	}
	return message
}

func TestReadProxySelection(t *testing.T) {
	var hits atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, readBodyPage)
	}))
	defer origin.Close()
	for _, tc := range []struct {
		name, poolEnv, urlEnv string
		flags                 []string
		proxied               bool
	}{
		{name: "direct ignores retired and ambient", poolEnv: "  ", urlEnv: "  "},
		{name: "single flag", flags: []string{"--proxy", "endpoint"}, proxied: true},
		{name: "single env", urlEnv: "endpoint", proxied: true},
		{name: "pool env", poolEnv: "pool", proxied: true},
		{name: "singleton file", flags: []string{"--proxies", "pool"}, proxied: true},
		{name: "both flags", flags: []string{"--proxy", "bad", "--proxies", "pool"}, poolEnv: "missing", urlEnv: "bad", proxied: true},
		{name: "both env", poolEnv: "pool", urlEnv: "bad", proxied: true},
		{name: "URL flag over pool env", flags: []string{"--proxy", "endpoint"}, poolEnv: "missing", proxied: true},
		{name: "pool flag over URL env", flags: []string{"--proxies", "pool"}, urlEnv: "bad", proxied: true},
		{name: "no-proxy over invalid lower inputs", flags: []string{"--no-proxy", "--proxies", "missing", "--proxy", "bad"}, poolEnv: "missing", urlEnv: "bad"},
		{name: "no-proxy over valid trap", flags: []string{"--no-proxy", "--proxy", "endpoint"}, poolEnv: "pool", urlEnv: "endpoint"},
		{name: "false no-proxy selects the flag", flags: []string{"--no-proxy=false", "--proxy", "endpoint"}, poolEnv: "missing", urlEnv: "bad", proxied: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newReadSOCKS(t, "", readPort(t, origin))
			values := map[string]string{"endpoint": p.endpoint, "pool": readProxyPool(t, "  ", "  "+p.endpoint+"  "), "missing": filepath.Join(t.TempDir(), "absent")}
			value := func(s string) string {
				if v, ok := values[s]; ok {
					return v
				}
				return s
			}
			t.Setenv("BLIP_PROXIES", value(tc.poolEnv))
			t.Setenv("BLIP_PROXY", value(tc.urlEnv))
			// The retired names are invalid so an app that still honors
			// them fails instead of silently selecting their value.
			t.Setenv("BLIP_READ_PROXIES", values["missing"])
			t.Setenv("BLIP_READ_PROXY", "bad")
			t.Setenv("BLIP_SEARCH_PROXIES", values["missing"])
			t.Setenv("BLIP_SEARCH_PROXY", "bad")
			for _, key := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
				t.Setenv(key, p.endpoint)
			}
			t.Setenv("NO_PROXY", "")
			t.Setenv("no_proxy", "")
			target := origin.URL
			if !tc.proxied {
				// The stock ambient proxy selector exempts loopback literals
				// and bare localhost; the rooted name still resolves locally.
				target = "http://localhost.:" + readPort(t, origin)
			}
			args := []string{"--allow-private", target}
			for _, arg := range tc.flags {
				args = append(args, value(arg))
			}
			before := hits.Load()
			out, _ := runReadProxy(t, 0, args...)
			arr := decodeReadArray(t, out)
			if len(arr) != 1 || !strings.Contains(fmt.Sprint(arr[0]["content"]), "## Service") || hits.Load() != before+1 {
				t.Fatalf("expected one extracted document and origin hit, got %s", out)
			}
			got, present := arr[0]["proxy_url"]
			if tc.proxied {
				if got != p.endpoint || strings.Join(p.connects(), ",") != origin.Listener.Addr().String() {
					t.Fatalf("reported %v and SOCKS CONNECT %v; want chosen endpoint and exact origin", got, p.connects())
				}
			} else if present || p.accepts.Load() != 0 {
				t.Fatalf("direct read reported %v (present %v) and SOCKS accepted %d", got, present, p.accepts.Load())
			}
		})
	}
}

func TestReadProxyInvalidInputAndHelp(t *testing.T) {
	var hits atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, readBodyPage)
	}))
	defer origin.Close()
	const secret = "socks5://sensitive-user@127.0.0.1:1"
	badPool := readProxyPool(t, " ", secret)
	missingPool := filepath.Join(t.TempDir(), "absent")
	nonRegular := t.TempDir()
	oversized := filepath.Join(t.TempDir(), "oversized")
	if err := os.WriteFile(oversized, bytes.Repeat([]byte(" "), (1<<20)+1), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, env, value, diagnostic, forbidden string
		flags                                   []string
	}{
		{name: "blank pool flag wins", flags: []string{"--proxies=", "--proxy", "socks5://127.0.0.1:1"}, diagnostic: "--proxies"},
		{name: "blank pool file", flags: []string{"--proxies", readProxyPool(t, "", "  ", "\t")}, diagnostic: "--proxies: pool file has no endpoints"},
		{name: "empty pool file", flags: []string{"--proxies", readProxyPool(t)}, diagnostic: "--proxies: pool file has no endpoints"},
		{name: "blank URL", flags: []string{"--proxy="}, diagnostic: "--proxy"},
		{name: "invalid URL", flags: []string{"--proxy", secret}, diagnostic: "--proxy"},
		{name: "non-regular pool", flags: []string{"--proxies", nonRegular}, diagnostic: "--proxies: expected a regular pool file", forbidden: nonRegular},
		{name: "oversized pool", flags: []string{"--proxies", oversized}, diagnostic: "--proxies: pool file exceeds 1 MiB", forbidden: oversized},
		{name: "bad pool line flag", flags: []string{"--proxies", badPool}, diagnostic: "--proxies: bad SOCKS5 endpoint on line 2"},
		{name: "invalid pool entry", env: "BLIP_PROXIES", value: badPool, diagnostic: "BLIP_PROXIES: bad SOCKS5 endpoint on line 2"},
		{name: "invalid env URL", env: "BLIP_PROXY", value: secret, diagnostic: "BLIP_PROXY"},
		{name: "missing pool", flags: []string{"--proxies", missingPool}, diagnostic: "--proxies: cannot open", forbidden: missingPool},
		{name: "missing env pool", env: "BLIP_PROXIES", value: missingPool, diagnostic: "BLIP_PROXIES: cannot open", forbidden: missingPool},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearReadProxyEnv(t)
			if tc.env != "" {
				t.Setenv(tc.env, tc.value)
			}
			before := hits.Load()
			args := append([]string{"--allow-private", origin.URL}, tc.flags...)
			out, errOut := runReadProxy(t, 2, args...)
			msg := wantReadProxyError(t, out, errOut, "invalid_flag")
			if !strings.Contains(msg, "invalid "+tc.diagnostic) || strings.Contains(msg, "sensitive-user") || strings.Contains(msg, badPool) || (tc.forbidden != "" && strings.Contains(msg, tc.forbidden)) || hits.Load() != before {
				t.Fatalf("expected redacted error for %s and no origin hit, got %q and %d hits", tc.diagnostic, msg, hits.Load())
			}
			out, _ = runReadProxy(t, 0, append(args, "--help")...)
			if !strings.HasPrefix(out, "Usage:") || hits.Load() != before || strings.Contains(out, "sensitive-user") || strings.Contains(out, badPool) || (tc.forbidden != "" && strings.Contains(out, tc.forbidden)) {
				t.Fatalf("expected help without fetching or disclosure, got %q and %d hits", out, hits.Load())
			}
		})
	}
}

func TestReadProxyRetiredNamesIgnored(t *testing.T) {
	var hits atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, readBodyPage)
	}))
	defer origin.Close()
	p := newReadSOCKS(t, "", readPort(t, origin))
	pool := readProxyPool(t, p.endpoint)
	for _, tc := range []struct{ name, key, value string }{
		{"read pool", "BLIP_READ_PROXIES", pool},
		{"read single", "BLIP_READ_PROXY", p.endpoint},
		{"search pool", "BLIP_SEARCH_PROXIES", pool},
		{"search single", "BLIP_SEARCH_PROXY", p.endpoint},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearReadProxyEnv(t)
			t.Setenv(tc.key, tc.value)
			beforeHits, beforeAccepts := hits.Load(), p.accepts.Load()
			out, _ := runReadProxy(t, 0, "--allow-private", origin.URL)
			arr := decodeReadArray(t, out)
			if len(arr) != 1 || !strings.Contains(fmt.Sprint(arr[0]["content"]), "## Service") || hits.Load() != beforeHits+1 {
				t.Fatalf("retired %s changed the direct read: %s", tc.key, out)
			}
			if got, present := arr[0]["proxy_url"]; present || p.accepts.Load() != beforeAccepts {
				t.Fatalf("retired %s selected %v (present %v), SOCKS accepted %d", tc.key, got, present, p.accepts.Load()-beforeAccepts)
			}
		})
	}
}

func TestReadProxyPerCallOverride(t *testing.T) {
	var hits atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, readBodyPage)
	}))
	defer origin.Close()
	envProxy := newReadSOCKS(t, "", readPort(t, origin))
	flagProxy := newReadSOCKS(t, "", readPort(t, origin))
	clearReadProxyEnv(t)
	t.Setenv("BLIP_PROXY", envProxy.endpoint)

	out, _ := runReadProxy(t, 0, "--allow-private", "--proxy", flagProxy.endpoint, origin.URL)
	arr := decodeReadArray(t, out)
	if len(arr) != 1 || arr[0]["proxy_url"] != flagProxy.endpoint || flagProxy.accepts.Load() == 0 || envProxy.accepts.Load() != 0 {
		t.Fatalf("a flag must override the environment for this call only: %s", out)
	}

	out, _ = runReadProxy(t, 0, "--allow-private", origin.URL)
	arr = decodeReadArray(t, out)
	if len(arr) != 1 || arr[0]["proxy_url"] != envProxy.endpoint || envProxy.accepts.Load() == 0 {
		t.Fatalf("the next call must use the shared environment again: %s", out)
	}
}

func TestReadProxyNoProxyValidation(t *testing.T) {
	var hits atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, readBodyPage)
	}))
	defer origin.Close()
	p := newReadSOCKS(t, "", readPort(t, origin))

	t.Run("false validates the winning flag", func(t *testing.T) {
		clearReadProxyEnv(t)
		before := hits.Load()
		out, errOut := runReadProxy(t, 2, "--allow-private", "--no-proxy=false", "--proxy", "bad", origin.URL)
		msg := wantReadProxyError(t, out, errOut, "invalid_flag")
		if !strings.Contains(msg, "--proxy") || strings.Contains(strings.ToLower(msg), "unknown flag") || hits.Load() != before {
			t.Fatalf("false must leave normal validation in effect, got %q and %d hits", msg, hits.Load())
		}
	})

	t.Run("false applies normal precedence", func(t *testing.T) {
		clearReadProxyEnv(t)
		t.Setenv("BLIP_PROXIES", filepath.Join(t.TempDir(), "absent"))
		out, _ := runReadProxy(t, 0, "--allow-private", "--no-proxy=false", "--proxy", p.endpoint, origin.URL)
		arr := decodeReadArray(t, out)
		if len(arr) != 1 || arr[0]["proxy_url"] != p.endpoint || p.accepts.Load() == 0 {
			t.Fatalf("false must keep normal precedence and use the valid flag: %s", out)
		}
	})

	t.Run("malformed bool is still parsed", func(t *testing.T) {
		clearReadProxyEnv(t)
		before := hits.Load()
		out, errOut := runReadProxy(t, 2, "--allow-private", "--no-proxy=maybe", origin.URL)
		msg := wantReadProxyError(t, out, errOut, "invalid_flag")
		if !strings.Contains(msg, "--no-proxy") || strings.Contains(strings.ToLower(msg), "unknown flag") || hits.Load() != before {
			t.Fatalf("malformed --no-proxy must remain a syntax error, got %q", msg)
		}
	})

	t.Run("malformed lower flag is still parsed", func(t *testing.T) {
		clearReadProxyEnv(t)
		before := hits.Load()
		out, errOut := runReadProxy(t, 2, "--allow-private", "--no-proxy", "--proxies")
		msg := wantReadProxyError(t, out, errOut, "invalid_flag")
		if !strings.Contains(msg, "--proxies") || strings.Contains(strings.ToLower(msg), "unknown flag") || hits.Load() != before {
			t.Fatalf("--no-proxy must not hide malformed lower flag syntax, got %q", msg)
		}
	})
}

func TestReadProxyPoolUsesOneEndpoint(t *testing.T) {
	clearReadProxyEnv(t)
	// Re-pinned by job 0446 (architect 0443 task 2): a 404 is now a
	// qualifying failure that rotates, so the one-endpoint property is
	// pinned with a terminal redirect refusal instead — no qualifying
	// failure, no switching.
	var hits atomic.Int32
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/blocked" {
			http.Redirect(w, r, "http://192.0.2.9/elsewhere", http.StatusFound)
			return
		}
		w.Header().Set("Connection", "close") // Force an independent dial for the second URL.
		fmt.Fprint(w, readBodyPage)
	}))
	defer final.Close()
	start := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, final.URL+"/done", http.StatusFound)
	}))
	defer start.Close()
	ports := []string{readPort(t, start), readPort(t, final)}
	p, q := newReadSOCKS(t, "", ports...), newReadSOCKS(t, "", ports...)
	path := readProxyPool(t, p.endpoint, q.endpoint)
	out, _ := runReadProxy(t, 0, "--allow-private", "--proxies", path, start.URL, final.URL+"/blocked")
	arr := decodeReadArray(t, out)
	if len(arr) != 2 || arr[0]["url"] != start.URL || arr[0]["final_url"] != final.URL+"/done" || arr[1]["url"] != final.URL+"/blocked" || hits.Load() != 2 {
		t.Fatalf("redirect and refusal not observed in order: %s", out)
	}
	failure, _ := arr[1]["error"].(map[string]any)
	if failure["code"] != "redirect_blocked" || arr[0]["proxy_url"] != arr[1]["proxy_url"] {
		t.Fatalf("entries must include the refusal and report the same proxy: %s", out)
	}
	if arr[0]["proxy_rotations"] != float64(0) || arr[1]["proxy_rotations"] != float64(0) {
		t.Fatalf("without a qualifying failure no entry rotates: %s", out)
	}
	if arr[0]["proxy_url"] == q.endpoint {
		p, q = q, p
	}
	want := []string{start.Listener.Addr().String(), final.Listener.Addr().String(), final.Listener.Addr().String()}
	if arr[0]["proxy_url"] != p.endpoint || strings.Join(p.connects(), ",") != strings.Join(want, ",") || q.accepts.Load() != 0 {
		t.Fatalf("expected just the reported proxy to connect to both origins: %v / %v; %s", p.connects(), q.connects(), out)
	}
}

func TestReadProxyDestinationGuard(t *testing.T) {
	for _, tc := range []struct {
		name, host, expected string
		allow                bool
	}{
		{name: "private literal blocked", host: "127.0.0.1"},
		{name: "private DNS blocked", host: "localhost"},
		{name: "literal allowed", host: "127.0.0.1", allow: true, expected: "127.0.0.1"},
		{name: "IPv6 literal allowed", host: "::1", allow: true, expected: "::1"},
		{name: "locally resolved socks5h", host: "localhost", allow: true},
		{name: "private proxy for public-class target", host: "192.0.2.1", expected: "192.0.2.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearReadProxyEnv(t)
			var hits atomic.Int32
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				fmt.Fprint(w, readBodyPage)
			}))
			defer origin.Close()
			port := readPort(t, origin)
			p := newReadSOCKS(t, "", port)
			endpoint := strings.Replace(p.endpoint, "socks5://", "socks5h://", 1)
			args := []string{"--proxy", endpoint, "http://" + net.JoinHostPort(tc.host, port)}
			if tc.allow {
				args = append(args, "--allow-private")
			}
			if !tc.allow && tc.expected == "" {
				out, errOut := runReadProxy(t, 2, args...)
				msg := wantReadProxyError(t, out, errOut, "blocked_target")
				if !strings.Contains(msg, tc.host) || len(p.connects()) != 0 || hits.Load() != 0 {
					t.Fatalf("blocked target reached SOCKS or origin, or lost its diagnostic: %v, %d, %q", p.connects(), hits.Load(), msg)
				}
				return
			}
			out, _ := runReadProxy(t, 0, args...)
			arr := decodeReadArray(t, out)
			targets := p.connects()
			if len(arr) != 1 || arr[0]["proxy_url"] != endpoint || len(targets) != 1 || hits.Load() != 1 {
				t.Fatalf("expected one routed success, got %s, CONNECTs %v, origin hits %d", out, targets, hits.Load())
			}
			host, gotPort, err := net.SplitHostPort(targets[0])
			if err != nil || gotPort != port || (tc.expected != "" && host != tc.expected) || (tc.expected == "" && !net.ParseIP(host).IsLoopback()) {
				t.Fatalf("unexpected numeric destination %q", targets[0])
			}
		})
	}
}

func TestReadProxyForbiddenRedirect(t *testing.T) {
	clearReadProxyEnv(t)
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer target.Close()
	location := "http://localhost:" + readPort(t, target)
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, location, http.StatusFound)
	}))
	defer origin.Close()
	p := newReadSOCKS(t, "", readPort(t, origin), readPort(t, target))
	out, errOut := runReadProxy(t, 5, "--allow-private", "--proxy", p.endpoint, origin.URL)
	msg := wantReadProxyError(t, out, errOut, "redirect_blocked")
	if !strings.Contains(msg, location) || strings.Join(p.connects(), ",") != origin.Listener.Addr().String() || hits.Load() != 0 {
		t.Fatalf("forbidden hop not refused before routing: %q, CONNECTs %v, target hits %d", msg, p.connects(), hits.Load())
	}
}

func TestReadProxyFailureNoFallback(t *testing.T) {
	for _, mode := range []string{"reject", "stall"} {
		t.Run(mode, func(t *testing.T) {
			clearReadProxyEnv(t)
			var hits atomic.Int32
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				fmt.Fprint(w, readBodyPage)
			}))
			defer origin.Close()
			p := newReadSOCKS(t, mode)
			args := []string{"--allow-private", origin.URL}
			var alternate *readSOCKS
			if mode == "reject" {
				alternate = newReadSOCKS(t, mode)
				args = append(args, "--proxies", readProxyPool(t, p.endpoint, alternate.endpoint))
			} else {
				args = append(args, "--proxy", p.endpoint)
			}
			start := time.Now()
			out, errOut := runReadProxy(t, 4, args...)
			msg := wantReadProxyError(t, out, errOut, "unreachable")
			attempts := p.accepts.Load()
			if alternate != nil {
				attempts += alternate.accepts.Load()
			}
			// A rejecting pool rotates to its one alternate and exhausts there;
			// a single explicit proxy stays one bounded attempt.
			wantAttempts := int32(1)
			if alternate != nil {
				wantAttempts = 2
			}
			if attempts != wantAttempts || hits.Load() != 0 || time.Since(start) > 8*time.Second || strings.Contains(msg, p.endpoint) {
				t.Fatalf("failure was not bounded: proxy attempts %d (want %d), origin hits %d, elapsed %s, message %q", attempts, wantAttempts, hits.Load(), time.Since(start), msg)
			}
			if alternate != nil {
				// Both entries of an exhausted pool report the last selected
				// endpoint; only the first URL's failure spent the last advance.
				beforeP, beforeQ := p.accepts.Load(), alternate.accepts.Load()
				out, errOut := runReadProxy(t, 7, append(args, origin.URL+"/again")...)
				arr := decodeReadArray(t, out)
				if errOut != "" || len(arr) != 2 || arr[0]["proxy_url"] != arr[1]["proxy_url"] ||
					(arr[0]["proxy_url"] != p.endpoint && arr[0]["proxy_url"] != alternate.endpoint) || hits.Load() != 0 {
					t.Fatalf("all-failed multi-read lost route or stream semantics: %s / %s", out, errOut)
				}
				if arr[0]["proxy_rotations"] != float64(1) || arr[1]["proxy_rotations"] != float64(0) {
					t.Fatalf("rotations %v and %v, want 1 then 0 once the pool is spent", arr[0]["proxy_rotations"], arr[1]["proxy_rotations"])
				}
				delta := (p.accepts.Load() - beforeP) + (alternate.accepts.Load() - beforeQ)
				if delta != 3 {
					t.Fatalf("endpoint attempts %d, want 3: one first-endpoint failure, then two on the last selected", delta)
				}
				for _, entry := range arr {
					failure, _ := entry["error"].(map[string]any)
					if failure["code"] != "unreachable" {
						t.Fatalf("expected unreachable entry: %v", entry)
					}
				}
			}
			runReadProxy(t, 0, "--allow-private", origin.URL) // Direct origin is reachable.
		})
	}
}

func TestReadProxyCancellationClosesHandshake(t *testing.T) {
	for _, scheme := range []string{"http", "https"} {
		t.Run(scheme, func(t *testing.T) {
			clearReadProxyEnv(t)
			p := newReadSOCKS(t, "stall")
			url := scheme + strings.TrimPrefix(deadURL(t), "http")
			ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
			defer cancel()
			done := make(chan int, 1)
			go func() {
				done <- cli.Run(ctx, []string{"read", "--allow-private", "--proxy", p.endpoint, url}, io.Discard, io.Discard)
			}()
			select {
			case <-p.stalling:
			case code := <-done:
				t.Fatalf("read exited %d before reaching the SOCKS handshake", code)
			case <-ctx.Done():
				t.Fatal("SOCKS handshake did not start")
			}
			cancel()
			deadline := time.NewTimer(2 * time.Second)
			defer deadline.Stop()
			select {
			case <-p.finished:
			case <-deadline.C:
				t.Fatal("SOCKS handshake outlived request cancellation")
			}
			select {
			case code := <-done:
				if code != 4 {
					t.Fatalf("exit %d, want unreachable (4)", code)
				}
			case <-deadline.C:
				t.Fatal("read did not return after request cancellation")
			}
		})
	}
}

// A child isolates the system root pool; Go caches it per process.
func TestReadProxyTLSChild(t *testing.T) {
	if os.Getenv("BLIP_TEST_READ_TLS_CHILD") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Exit(cli.Run(context.Background(), os.Args[i+1:], os.Stdout, os.Stderr))
		}
	}
	t.Fatal("missing CLI arguments")
}

func TestReadProxyTLS(t *testing.T) {
	clearReadProxyEnv(t)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "root.pem")
	if err := os.WriteFile(root, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	requests := make(chan string, 4)
	origin := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Host + " " + r.TLS.ServerName + " " + r.Proto
		fmt.Fprint(w, readBodyPage)
	}))
	origin.EnableHTTP2 = true
	origin.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	origin.StartTLS()
	defer origin.Close()
	port := readPort(t, origin)
	p := newReadSOCKS(t, "", port)
	for _, tc := range []struct {
		name, roots string
		proxied     bool
	}{
		{name: "direct fixture baseline", roots: root},
		{name: "trusted proxy", roots: root, proxied: true},
		{name: "untrusted proxy", roots: filepath.Join(dir, "absent"), proxied: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			args := []string{"-test.run=^TestReadProxyTLSChild$", "--", "read", "--allow-private", "https://localhost:" + port}
			if tc.proxied {
				args = append(args, "--proxy", p.endpoint)
			}
			cmd := exec.CommandContext(ctx, os.Args[0], args...)
			cmd.Env = append(os.Environ(), "BLIP_TEST_READ_TLS_CHILD=1", "SSL_CERT_DIR="+dir, "SSL_CERT_FILE="+tc.roots)
			// Pin empty roots in the untrusted case: SSL_CERT_DIR is additive.
			if tc.roots != root {
				cmd.Env = append(cmd.Env, "SSL_CERT_DIR="+t.TempDir())
			}
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			before := len(p.connects())
			out, err := cmd.Output()
			if tc.roots != root {
				exit, ok := err.(*exec.ExitError)
				if !ok || exit.ExitCode() != 4 || len(requests) != 0 {
					t.Fatalf("expected TLS verification failure before HTTP, got %v, %d requests: %s", err, len(requests), stderr.String())
				}
				wantReadProxyError(t, string(out), stderr.String(), "unreachable")
			} else {
				if err != nil || stderr.Len() != 0 {
					t.Fatalf("trusted TLS fetch: %v: %s", err, stderr.String())
				}
				select {
				case got := <-requests:
					if want := "localhost:" + port + " localhost HTTP/2.0"; got != want {
						t.Fatalf("origin observed %q, want %q", got, want)
					}
				default:
					t.Fatal("no TLS request observed")
				}
			}
			if tc.proxied {
				targets := p.connects()
				if len(targets) != before+1 {
					t.Fatalf("expected one new numeric tunnel, got %v", targets)
				}
				host, gotPort, err := net.SplitHostPort(targets[before])
				if err != nil || gotPort != port || !net.ParseIP(host).IsLoopback() {
					t.Fatalf("unexpected numeric TLS destination %q", targets[before])
				}
			}
		})
	}
}

// A winning pool rotates on exit-dependent failures at the CLI boundary:
// the failed GET retries through the alternate and the entry reports the
// winning endpoint and the advance (DESIGN §7).
func TestReadPoolRotation(t *testing.T) {
	// The CONNECT-rejection recovery itself is pinned at the read package
	// level, where the route order is fixed, and at the CLI level by the
	// both-rejecting pool in TestReadProxyFailureNoFallback; a mixed
	// rejecting/tunnel pool here could not decide which endpoint the random
	// draw selects first.

	t.Run("terminal HTTP error status", func(t *testing.T) {
		clearReadProxyEnv(t)
		var calls atomic.Int32
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				http.Error(w, "upstream sad", http.StatusServiceUnavailable)
				return
			}
			fmt.Fprint(w, readBodyPage)
		}))
		defer origin.Close()
		port := readPort(t, origin)
		first := newReadSOCKS(t, "", port)
		second := newReadSOCKS(t, "", port)
		pool := readProxyPool(t, first.endpoint, second.endpoint)
		out, _ := runReadProxy(t, 0, "--allow-private", "--proxies", pool, origin.URL)
		arr := decodeReadArray(t, out)
		if len(arr) != 1 || !strings.Contains(fmt.Sprint(arr[0]["content"]), "## Service") || calls.Load() != 2 {
			t.Fatalf("an HTTP error status did not rotate to a fresh response: %s", out)
		}
		if arr[0]["proxy_rotations"] != float64(1) {
			t.Fatalf("rotations %v, want 1", arr[0]["proxy_rotations"])
		}
		winner, _ := arr[0]["proxy_url"].(string)
		if winner != first.endpoint && winner != second.endpoint {
			t.Fatalf("winning endpoint %q is not a pool entry", winner)
		}
		if first.accepts.Load() != 1 || second.accepts.Load() != 1 {
			t.Fatalf("endpoint attempts %d and %d, want exactly one each", first.accepts.Load(), second.accepts.Load())
		}
	})

	t.Run("interrupted otherwise-successful body", func(t *testing.T) {
		clearReadProxyEnv(t)
		var calls atomic.Int32
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				w.Header().Set("Content-Length", "4096")
				w.WriteHeader(http.StatusOK)
				fmt.Fprint(w, readBodyPage)
				if hj, ok := w.(http.Hijacker); ok {
					conn, buf, _ := hj.Hijack()
					_ = buf
					conn.Close()
				}
				return
			}
			fmt.Fprint(w, readBodyPage)
		}))
		defer origin.Close()
		port := readPort(t, origin)
		first := newReadSOCKS(t, "", port)
		second := newReadSOCKS(t, "", port)
		pool := readProxyPool(t, first.endpoint, second.endpoint)
		out, _ := runReadProxy(t, 0, "--allow-private", "--proxies", pool, origin.URL)
		arr := decodeReadArray(t, out)
		if len(arr) != 1 || !strings.Contains(fmt.Sprint(arr[0]["content"]), "## Service") || calls.Load() != 2 {
			t.Fatalf("an interrupted body did not rotate to a fresh response: %s", out)
		}
		if arr[0]["proxy_rotations"] != float64(1) {
			t.Fatalf("rotations %v, want 1", arr[0]["proxy_rotations"])
		}
	})

	t.Run("route-independent local refusals never rotate", func(t *testing.T) {
		clearReadProxyEnv(t)
		var hits atomic.Int32
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			fmt.Fprint(w, readBodyPage)
		}))
		defer origin.Close()
		port := readPort(t, origin)
		first := newReadSOCKS(t, "", port)
		second := newReadSOCKS(t, "", port)
		pool := readProxyPool(t, first.endpoint, second.endpoint)
		out, errOut := runReadProxy(t, 2, "--allow-private=false", "--proxies", pool, "http://127.0.0.9:"+port)
		msg := wantReadProxyError(t, out, errOut, "blocked_target")
		if !strings.Contains(msg, "127.0.0.9") || first.accepts.Load() != 0 || second.accepts.Load() != 0 || hits.Load() != 0 {
			t.Fatalf("a private target reached a proxy or lost its diagnostic: %q, accepts %d/%d", msg, first.accepts.Load(), second.accepts.Load())
		}
	})
}

// The pool's ordered selection: at most four distinct endpoints are
// attempted, deduplicated across schemes, case and equivalent spellings,
// never revisiting a discarded one (DESIGN §4).
func TestReadPoolSamplingAndDedup(t *testing.T) {
	clearReadProxyEnv(t)

	newRejecting := func() *readSOCKS { return newReadSOCKS(t, "reject") }

	t.Run("five distinct endpoints allow exactly four attempts", func(t *testing.T) {
		pool := make([]string, 0, 5)
		fixtures := make([]*readSOCKS, 0, 5)
		for i := 0; i < 5; i++ {
			p := newRejecting()
			pool = append(pool, p.endpoint)
			fixtures = append(fixtures, p)
		}
		var total int32
		for _, p := range fixtures {
			total += p.accepts.Load()
		}
		if total != 0 {
			t.Fatalf("baseline accepts %d", total)
		}
		out, errOut := runReadProxy(t, 4, "--allow-private", "--proxies", readProxyPool(t, pool...), "http://192.0.2.1:80/x")
		wantReadProxyError(t, out, errOut, "unreachable")
		total = 0
		for _, p := range fixtures {
			if got := p.accepts.Load(); got > 1 {
				t.Fatalf("an endpoint was revisited: %d accepts", got)
			}
			total += p.accepts.Load()
		}
		if total != 4 {
			t.Fatalf("total endpoint attempts %d, want exactly 4 of 5", total)
		}
	})

	t.Run("duplicate spellings collapse to one endpoint", func(t *testing.T) {
		p := newRejecting()
		_, port, _ := net.SplitHostPort(strings.TrimPrefix(p.endpoint, "socks5://"))
		lines := []string{
			"socks5://127.0.0.1:" + port,
			"socks5h://127.0.0.1:" + port,
			"socks5://127.0.0.1:0" + port,
			"socks5h://127.0.0.1:0" + port,
			"SOCKS5://127.0.0.1:" + port,
			"  socks5h://127.0.0.1:" + port + "  ",
		}
		out, errOut := runReadProxy(t, 4, "--allow-private", "--proxies", readProxyPool(t, lines...), "http://192.0.2.1:80/x")
		wantReadProxyError(t, out, errOut, "unreachable")
		if p.accepts.Load() != 1 {
			t.Fatalf("the collapsed endpoint was attempted %d times, want exactly one", p.accepts.Load())
		}
	})

	t.Run("duplicates reduce a pool to its two distinct endpoints", func(t *testing.T) {
		p, q := newRejecting(), newRejecting()
		_, pport, _ := net.SplitHostPort(strings.TrimPrefix(p.endpoint, "socks5://"))
		_, qport, _ := net.SplitHostPort(strings.TrimPrefix(q.endpoint, "socks5://"))
		lines := []string{
			"socks5://127.0.0.1:" + pport,
			"socks5h://127.0.0.1:" + pport,
			"socks5://127.0.0.1:" + qport,
			"socks5h://127.0.0.1:0" + qport,
		}
		out, errOut := runReadProxy(t, 4, "--allow-private", "--proxies", readProxyPool(t, lines...), "http://192.0.2.1:80/x")
		wantReadProxyError(t, out, errOut, "unreachable")
		if p.accepts.Load() != 1 || q.accepts.Load() != 1 {
			t.Fatalf("distinct endpoints attempted %d and %d times, want one each", p.accepts.Load(), q.accepts.Load())
		}
	})
}

func TestReadPoolMappedIPv4AliasDedup(t *testing.T) {
	clearReadProxyEnv(t)
	p := newReadSOCKS(t, "reject")
	_, port, err := net.SplitHostPort(strings.TrimPrefix(p.endpoint, "socks5://"))
	if err != nil {
		t.Fatal(err)
	}
	firstTrimmed := "socks5://127.0.0.1:" + port
	pool := readProxyPool(t,
		"  "+firstTrimmed+"  ",
		"socks5://[::ffff:127.0.0.1]:"+port,
	)
	urlA := "http://192.0.2.1:80/a"
	urlB := "http://192.0.2.1:80/b"
	out, errOut := runReadProxy(t, 7, "--proxies", pool, urlA, urlB)
	if errOut != "" {
		t.Fatalf("all-failed multi-read stderr %q, want empty", errOut)
	}
	arr := decodeReadArray(t, out)
	if len(arr) != 2 {
		t.Fatalf("want two entries, got %d: %s", len(arr), out)
	}
	for i, wantURL := range []string{urlA, urlB} {
		if arr[i]["url"] != wantURL {
			t.Fatalf("entry %d url %v, want %q", i, arr[i]["url"], wantURL)
		}
		if arr[i]["proxy_url"] != firstTrimmed {
			t.Fatalf("entry %d proxy_url %v, want the first trimmed IPv4 spelling %q: the mapped alias must collapse to the same endpoint (listener accepts %d)", i, arr[i]["proxy_url"], firstTrimmed, p.accepts.Load())
		}
		if arr[i]["proxy_rotations"] != float64(0) {
			t.Fatalf("entry %d rotations %v, want 0 for one distinct endpoint (listener accepts %d, want 2)", i, arr[i]["proxy_rotations"], p.accepts.Load())
		}
		failure, _ := arr[i]["error"].(map[string]any)
		if failure["code"] != "unreachable" {
			t.Fatalf("entry %d error %v, want unreachable", i, arr[i]["error"])
		}
	}
	if p.accepts.Load() != 2 {
		t.Fatalf("listener accepts %d, want one per named URL (2): the mapped IPv4 alias must not spend a second pool attempt", p.accepts.Load())
	}
}

func TestReadPoolDifferentPortsRemainDistinct(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mappedFirst bool
	}{
		{name: "padded IPv4 line first"},
		{name: "mapped alias line first", mappedFirst: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearReadProxyEnv(t)
			p := newReadSOCKS(t, "reject")
			q := newReadSOCKS(t, "reject")
			_, pport, _ := net.SplitHostPort(strings.TrimPrefix(p.endpoint, "socks5://"))
			_, qport, _ := net.SplitHostPort(strings.TrimPrefix(q.endpoint, "socks5://"))
			ipv4Line := "  socks5://127.0.0.1:" + pport + "  "
			mappedLine := "socks5://[::ffff:127.0.0.1]:" + qport
			lines := []string{ipv4Line, mappedLine}
			if tc.mappedFirst {
				lines = []string{mappedLine, ipv4Line}
			}
			out, errOut := runReadProxy(t, 4, "--proxies", readProxyPool(t, lines...), "http://192.0.2.1:80/x")
			wantReadProxyError(t, out, errOut, "unreachable")
			if p.accepts.Load() != 1 || q.accepts.Load() != 1 {
				t.Fatalf("different ports attempted %d and %d times, want one each independent of pool line order", p.accepts.Load(), q.accepts.Load())
			}
		})
	}
}

// The debug routing fields on every stdout entry (DESIGN §7): per-entry
// rotations that sum to the invocation total, the winning endpoint per
// entry, and no endpoint on direct entries.
func TestReadPoolEntryRoutingFields(t *testing.T) {
	clearReadProxyEnv(t)
	var failOnce atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/once":
			if failOnce.Add(1) == 1 {
				http.Error(w, "sad", http.StatusServiceUnavailable)
				return
			}
		case "/blocked":
			http.Redirect(w, r, "http://192.0.2.9:80/elsewhere", http.StatusFound)
			return
		}
		fmt.Fprint(w, readBodyPage)
	}))
	defer origin.Close()
	port := readPort(t, origin)
	first := newReadSOCKS(t, "", port)
	second := newReadSOCKS(t, "", port)
	pool := readProxyPool(t, first.endpoint, second.endpoint)

	out, _ := runReadProxy(t, 0, "--allow-private", "--proxies", pool, origin.URL+"/once", origin.URL+"/plain", origin.URL+"/blocked")
	arr := decodeReadArray(t, out)
	if len(arr) != 3 {
		t.Fatalf("want three entries, got %d: %s", len(arr), out)
	}
	if arr[0]["proxy_rotations"] != float64(1) {
		t.Fatalf("first entry rotations %v, want 1", arr[0]["proxy_rotations"])
	}
	if arr[0]["proxy_url"] != second.endpoint && arr[0]["proxy_url"] != first.endpoint {
		t.Fatalf("first entry route %v", arr[0]["proxy_url"])
	}
	// The rotating URL's success names the endpoint that survived; the
	// plain URL stays there without switching; the refused redirect is a
	// terminal entry on the same endpoint.
	later := arr[0]["proxy_url"].(string)
	if arr[1]["proxy_url"] != later || arr[1]["proxy_rotations"] != float64(0) {
		t.Fatalf("second entry route %v with %v rotations, want the last endpoint and 0", arr[1]["proxy_url"], arr[1]["proxy_rotations"])
	}
	if arr[2]["proxy_url"] != later || arr[2]["proxy_rotations"] != float64(0) {
		t.Fatalf("third entry route %v with %v rotations, want the last endpoint and 0", arr[2]["proxy_url"], arr[2]["proxy_rotations"])
	}
	failure, _ := arr[2]["error"].(map[string]any)
	if failure["code"] != "redirect_blocked" {
		t.Fatalf("third entry error %v, want redirect_blocked", failure)
	}

	t.Run("single proxy reports zero rotations", func(t *testing.T) {
		tunnel := newReadSOCKS(t, "", port)
		out, _ := runReadProxy(t, 0, "--allow-private", "--proxy", tunnel.endpoint, origin.URL+"/plain")
		arr := decodeReadArray(t, out)
		if len(arr) != 1 || arr[0]["proxy_url"] != tunnel.endpoint || arr[0]["proxy_rotations"] != float64(0) {
			t.Fatalf("single-proxy entry %v", arr)
		}
	})

	t.Run("direct omits the endpoint and still counts zero", func(t *testing.T) {
		out, _ := runReadProxy(t, 0, "--allow-private", "--no-proxy", origin.URL+"/plain")
		arr := decodeReadArray(t, out)
		if len(arr) != 1 {
			t.Fatalf("direct entry: %s", out)
		}
		if _, present := arr[0]["proxy_url"]; present {
			t.Fatalf("direct entry carries proxy_url: %v", arr[0])
		}
		if _, present := arr[0]["proxy_rotations"]; !present || arr[0]["proxy_rotations"] != float64(0) {
			t.Fatalf("direct entry rotations %v, want an explicit 0", arr[0]["proxy_rotations"])
		}
	})
}

// Cancellation during a stalled pool attempt starts no later retry and
// leaves the handshake bounded (DESIGN §7).
func TestReadPoolCancellationClosesHandshake(t *testing.T) {
	clearReadProxyEnv(t)
	stalled := newReadSOCKS(t, "stall")
	alternate := newReadSOCKS(t, "stall")
	pool := readProxyPool(t, stalled.endpoint, alternate.endpoint)
	url := deadURL(t)
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()
	done := make(chan int, 1)
	go func() {
		done <- cli.Run(ctx, []string{"read", "--allow-private", "--proxies", pool, url}, io.Discard, io.Discard)
	}()
	// The pool's first draw is random, so either stall fixture may serve
	// the attempt; cancellation must close whichever handshake started.
	stallStarted := stalled.stalling
	alternateStarted := alternate.stalling
	select {
	case <-stallStarted:
	case <-alternateStarted:
	case code := <-done:
		t.Fatalf("read exited %d before reaching the SOCKS handshake", code)
	case <-ctx.Done():
		t.Fatal("SOCKS handshake did not start")
	}
	cancel()
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	select {
	case <-stalled.finished:
	case <-alternate.finished:
	case <-deadline.C:
		t.Fatal("SOCKS handshake outlived request cancellation")
	}
	select {
	case code := <-done:
		if code != 4 {
			t.Fatalf("exit %d, want unreachable (4)", code)
		}
	case <-deadline.C:
		t.Fatal("read did not return after request cancellation")
	}
	if total := stalled.accepts.Load() + alternate.accepts.Load(); total != 1 {
		t.Fatalf("cancellation made %d pool attempts, want exactly the one stalled attempt", total)
	}
}

// An extraction failure after a rotation keeps the entry's route metadata:
// the failed extraction is terminal (no further rotation), and the entry
// still names the winning endpoint and its own advance (DESIGN §7).
func TestReadPoolExtractionFailureAfterRotation(t *testing.T) {
	clearReadProxyEnv(t)
	shell := `<!doctype html><html><head><title>Shell</title></head><body><article></article><script src="/app.js"></script></body></html>`
	var calls atomic.Int32
	var good atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/once":
			if calls.Add(1) == 1 {
				http.Error(w, "sad", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, shell)
		default:
			good.Add(1)
			fmt.Fprint(w, readBodyPage)
		}
	}))
	defer origin.Close()
	port := readPort(t, origin)
	first := newReadSOCKS(t, "", port)
	second := newReadSOCKS(t, "", port)
	pool := readProxyPool(t, first.endpoint, second.endpoint)
	out, _ := runReadProxy(t, 0, "--allow-private", "--proxies", pool, origin.URL+"/once", origin.URL+"/plain")
	arr := decodeReadArray(t, out)
	if len(arr) != 2 {
		t.Fatalf("want two entries, got %d: %s", len(arr), out)
	}
	failure, _ := arr[0]["error"].(map[string]any)
	if failure["code"] != "needs_js" {
		t.Fatalf("first entry error %v, want needs_js", failure)
	}
	if arr[0]["proxy_rotations"] != float64(1) || arr[1]["proxy_rotations"] != float64(0) {
		t.Fatalf("rotations %v then %v, want 1 then 0", arr[0]["proxy_rotations"], arr[1]["proxy_rotations"])
	}
	if arr[0]["proxy_url"] != arr[1]["proxy_url"] || (arr[0]["proxy_url"] != first.endpoint && arr[0]["proxy_url"] != second.endpoint) {
		t.Fatalf("entries must share the winning endpoint: %s", out)
	}
	if calls.Load() != 2 || good.Load() != 1 {
		t.Fatalf("origin calls %d and %d, want the 503, the retry and one good page", calls.Load(), good.Load())
	}
}
