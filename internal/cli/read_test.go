package cli_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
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

// readCountingPage serves body under contentType and returns its URL plus a
// request counter, proving refusals happen before any fetch.
func readCountingPage(t *testing.T, contentType, body string) (string, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", contentType)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &hits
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

// wantReadKeys asserts an object's decoded key set is exactly want: no
// missing keys and no extra keys.
func wantReadKeys(t *testing.T, label string, obj map[string]any, want ...string) {
	t.Helper()
	wantSet := make(map[string]struct{}, len(want))
	for _, k := range want {
		wantSet[k] = struct{}{}
	}
	var missing, extra []string
	for k := range wantSet {
		if _, ok := obj[k]; !ok {
			missing = append(missing, k)
		}
	}
	for k := range obj {
		if _, ok := wantSet[k]; !ok {
			extra = append(extra, k)
		}
	}
	if len(missing) > 0 || len(extra) > 0 {
		t.Errorf("%s: key set mismatch: missing %v, unexpected %v", label, missing, extra)
	}
}

// readSuccessKeys is the common direct success metadata plus the view's
// data keys. Body views (the views that carry chars) also carry the additive
// full_chars field; array-only outline and links views omit it.
func readSuccessKeys(data ...string) []string {
	keys := []string{
		"url", "final_url", "title", "published", "modified", "lang",
		"content_type", "extraction", "needs_js", "truncated", "proxy_rotations",
	}
	for _, d := range data {
		if d == "chars" {
			keys = append(keys, "full_chars")
			break
		}
	}
	return append(keys, data...)
}

// wantReadDirectSuccess asserts the exact key set and common metadata of a
// direct successful entry.
func wantReadDirectSuccess(t *testing.T, label string, doc map[string]any, page, title, lang, contentType string, truncated bool, data ...string) {
	t.Helper()
	wantReadKeys(t, label, doc, readSuccessKeys(data...)...)
	if doc["url"] != page {
		t.Errorf("%s: url %v, want %q", label, doc["url"], page)
	}
	if doc["final_url"] != page {
		t.Errorf("%s: final_url %v, want %q", label, doc["final_url"], page)
	}
	if doc["title"] != title {
		t.Errorf("%s: title %v, want %q", label, doc["title"], title)
	}
	for _, key := range []string{"published", "modified"} {
		v, ok := doc[key]
		if !ok || v != nil {
			t.Errorf("%s: %s %v (present %v), want present null", label, key, v, ok)
		}
	}
	if doc["lang"] != lang {
		t.Errorf("%s: lang %v, want %q", label, doc["lang"], lang)
	}
	if doc["content_type"] != contentType {
		t.Errorf("%s: content_type %v, want %q", label, doc["content_type"], contentType)
	}
	if doc["extraction"] != "http" {
		t.Errorf("%s: extraction %v, want http", label, doc["extraction"])
	}
	if doc["needs_js"] != false {
		t.Errorf("%s: needs_js %v, want false", label, doc["needs_js"])
	}
	if doc["truncated"] != truncated {
		t.Errorf("%s: truncated %v, want %v", label, doc["truncated"], truncated)
	}
	if doc["proxy_rotations"] != float64(0) {
		t.Errorf("%s: proxy_rotations %v, want 0", label, doc["proxy_rotations"])
	}
	if _, ok := doc["proxy_url"]; ok {
		t.Errorf("%s: direct entry carries proxy_url", label)
	}
}

// wantReadFailureEntry asserts a direct multi-URL failure entry is exactly
// {url, error: {code, message}, proxy_rotations}: no success data or metadata.
func wantReadFailureEntry(t *testing.T, label string, doc map[string]any, page, wantCode string) {
	t.Helper()
	wantReadKeys(t, label, doc, "url", "error", "proxy_rotations")
	if doc["url"] != page {
		t.Errorf("%s: url %v, want %q", label, doc["url"], page)
	}
	if doc["proxy_rotations"] != float64(0) {
		t.Errorf("%s: proxy_rotations %v, want 0", label, doc["proxy_rotations"])
	}
	e, ok := doc["error"].(map[string]any)
	if !ok {
		t.Fatalf("%s: error is %T (%v), want an object", label, doc["error"], doc["error"])
	}
	wantReadKeys(t, label+" error", e, "code", "message")
	if e["code"] != wantCode {
		t.Errorf("%s: error code %v, want %q", label, e["code"], wantCode)
	}
	if msg, _ := e["message"].(string); msg == "" {
		t.Errorf("%s: error message is empty", label)
	}
}

// wantReadSingleError asserts the single-URL stderr contract: one-line JSON
// with exactly {error: {code, message}}, returning the message.
func wantReadSingleError(t *testing.T, label, stderr, wantCode string) string {
	t.Helper()
	line := strings.TrimSpace(stderr)
	if line == "" || strings.Contains(line, "\n") {
		t.Fatalf("%s: stderr %q is not a single-line JSON error object", label, stderr)
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(line), &obj); err != nil {
		t.Fatalf("%s: stderr is not JSON: %q: %v", label, stderr, err)
	}
	wantReadKeys(t, label, obj, "error")
	e, ok := obj["error"].(map[string]any)
	if !ok {
		t.Fatalf("%s: error is %T (%v), want an object", label, obj["error"], obj["error"])
	}
	wantReadKeys(t, label+" error", e, "code", "message")
	if e["code"] != wantCode {
		t.Errorf("%s: error code %v, want %q", label, e["code"], wantCode)
	}
	msg, _ := e["message"].(string)
	if msg == "" {
		t.Errorf("%s: error message is empty", label)
	}
	return msg
}

// wantReadEntryArray asserts key is a non-null JSON array of the expected
// length (zero when want is empty).
func wantReadEntryArray(t *testing.T, label string, doc map[string]any, key string, want int) []any {
	t.Helper()
	v, ok := doc[key]
	if !ok {
		t.Fatalf("%s: missing %s key", label, key)
	}
	arr, ok := v.([]any)
	if !ok {
		t.Fatalf("%s: %s is %T (%v), want JSON array", label, key, v, v)
	}
	if len(arr) != want {
		t.Fatalf("%s: %s has %d entries, want %d: %v", label, key, len(arr), want, arr)
	}
	return arr
}

func wantReadSectionEntry(t *testing.T, label string, got any, id string, level int, title string, chars int) {
	t.Helper()
	m, ok := got.(map[string]any)
	if !ok {
		t.Fatalf("%s: section entry is %T (%v), want an object", label, got, got)
	}
	wantReadKeys(t, label, m, "id", "level", "title", "chars")
	if m["id"] != id || m["level"] != float64(level) || m["title"] != title || m["chars"] != float64(chars) {
		t.Errorf("%s: section %v, want {id:%q level:%d title:%q chars:%d}", label, m, id, level, title, chars)
	}
}

type readWantLink struct {
	text string
	url  string
}

func wantReadLinks(t *testing.T, label string, doc map[string]any, want []readWantLink) {
	t.Helper()
	arr := wantReadEntryArray(t, label, doc, "links", len(want))
	for i, w := range want {
		m, ok := arr[i].(map[string]any)
		if !ok {
			t.Fatalf("%s: links[%d] is %T (%v), want an object", label, i, arr[i], arr[i])
		}
		wantReadKeys(t, fmt.Sprintf("%s links[%d]", label, i), m, "text", "url")
		if m["text"] != w.text || m["url"] != w.url {
			t.Errorf("%s: links[%d] is %v, want {text:%q url:%q}", label, i, m, w.text, w.url)
		}
	}
}

func wantReadChars(t *testing.T, label string, doc map[string]any, want int) {
	t.Helper()
	v, ok := doc["chars"]
	if !ok {
		t.Errorf("%s: missing chars key", label)
		return
	}
	if v != float64(want) {
		t.Errorf("%s: chars %v, want %d", label, v, want)
	}
	if c, _ := doc["content"].(string); v != float64(len([]rune(c))) {
		t.Errorf("%s: chars %v does not equal the %d runes of content", label, v, len([]rune(c)))
	}
}

func wantReadFullChars(t *testing.T, label string, doc map[string]any, want int) {
	t.Helper()
	v, ok := doc["full_chars"]
	if !ok {
		t.Errorf("%s: missing full_chars key", label)
		return
	}
	if v != float64(want) {
		t.Errorf("%s: full_chars %v, want %d", label, v, want)
	}
}

func TestReadSingleSuccessArrayAlways(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	wantReadDirectSuccess(t, "single default", doc, page, "Manual", "en", "text/html; charset=utf-8", false, "content", "chars")
	if c, _ := doc["content"].(string); !strings.Contains(c, "## Service") {
		t.Fatalf("content %q must carry the markdown", c)
	}
	wantReadChars(t, "single default", doc, 226)
	if errb.Len() != 0 {
		t.Fatalf("read wrote to stderr: %q", errb.String())
	}
}

func TestReadSingleFailureIsStderrObject(t *testing.T) {
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", deadURL(t))
	if code != 4 {
		t.Fatalf("read: exit code %d, want 4", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a single-URL failure writes nothing to stdout, got %q", out.String())
	}
	wantReadSingleError(t, "single failure", errb.String(), "unreachable")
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
	// "Release notes are plain text.", chars 29, content_type echoed).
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
	if c, _ := doc["content"].(string); c != "Release notes are plain text." {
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
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", good, dead)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0 (one URL produced content)", code)
	}
	if errb.Len() != 0 {
		t.Fatalf("a multi-URL batch writes nothing to stderr, got %q", errb.String())
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 2 {
		t.Fatalf("every URL is an entry, got %d", len(arr))
	}
	wantReadDirectSuccess(t, "mixed good entry", arr[0], good, "Manual", "en", "text/html; charset=utf-8", false, "content", "chars")
	wantReadFullChars(t, "mixed good entry", arr[0], 226)
	if c, _ := arr[0]["content"].(string); !strings.Contains(c, "## Service") {
		t.Fatalf("the good entry carries content, got %q", c)
	}
	wantReadFailureEntry(t, "mixed bad entry", arr[1], dead, "unreachable")
}

func TestReadMultiAllFailedExit7(t *testing.T) {
	dead1, dead2 := deadURL(t), deadURL(t)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", dead1, dead2)
	if code != 7 {
		t.Fatalf("read: exit code %d, want 7 (no URL produced content)", code)
	}
	if errb.Len() != 0 {
		t.Fatalf("all-failed multi-URL stderr %q, want empty", errb.String())
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 2 {
		t.Fatalf("every URL is an entry, got %d", len(arr))
	}
	wantReadFailureEntry(t, "all-failed entry 0", arr[0], dead1, "unreachable")
	wantReadFailureEntry(t, "all-failed entry 1", arr[1], dead2, "unreachable")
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
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--max-chars", "6100", page)
	if code != 0 {
		t.Fatalf("read: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("one URL, got %d entries", len(arr))
	}
	doc := arr[0]
	wantReadDirectSuccess(t, "default cap", doc, page, "Big", "en", "text/html; charset=utf-8", true, "content", "chars")
	if c, _ := doc["content"].(string); !strings.Contains(c, "sections omitted (") {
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

func TestReadHelpFullCharsAndStreams(t *testing.T) {
	checkReadSizeAndStreamAdvice(t, "read help", runHelp(t, "read", "--help"))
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
	good, hits := readCountingPage(t, "text/html; charset=utf-8", readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", good, "not a url")
	if code != 2 {
		t.Fatalf("read: exit code %d, want 2 (a malformed URL is a bad argument, not a fetch failure)", code)
	}
	if out.Len() != 0 {
		t.Fatalf("a bad-argument call writes nothing to stdout, got %q", out.String())
	}
	if hits.Load() != 0 {
		t.Fatalf("every named URL must be validated before any request, got %d origin hits", hits.Load())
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

// Cancellation while either command waits for an open empty stdin pipe must
// return promptly with one invalid_flag JSON line saying stdin was interrupted,
// before the writer closes and without starting a request.
func TestCLIStdinCancellation(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "read", args: []string{"read", "--no-proxy", "-"}},
		{name: "search", args: []string{"search", "--no-proxy", "-"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearReadProxyEnv(t)
			oldStdin := os.Stdin
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			os.Stdin = r
			ctx, cancel := context.WithCancel(context.Background())
			var out, errb bytes.Buffer
			started := make(chan struct{})
			done := make(chan struct{})
			var code int
			go func() {
				close(started)
				code = cli.Run(ctx, tc.args, &out, &errb)
				close(done)
			}()
			t.Cleanup(func() {
				cancel()
				_ = w.Close()
				_ = r.Close()
				select {
				case <-done:
				case <-time.After(2 * time.Second):
					t.Errorf("%s: command did not return after cleanup closed stdin", tc.name)
				}
				os.Stdin = oldStdin
			})
			<-started
			// Give the live command time to enter its stdin wait without an
			// internal hook; the writer stays open throughout.
			select {
			case <-done:
				t.Fatalf("%s: command returned exit %d before stdin cancellation", tc.name, code)
			case <-time.After(200 * time.Millisecond):
			}
			cancel()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatalf("%s: command did not return within 2s of cancellation while the pipe writer stayed open", tc.name)
			}
			stderr := errb.String()
			if code != 2 || out.Len() != 0 {
				t.Fatalf("%s: exit %d, stdout %q, stderr %q; want exit 2 with empty stdout", tc.name, code, out.String(), stderr)
			}
			if strings.Count(stderr, "\n") != 1 || !strings.HasSuffix(stderr, "\n") {
				t.Fatalf("%s: stderr %q, want exactly one JSON line", tc.name, stderr)
			}
			kind, msg := decodeErr(t, stderr)
			if kind != "invalid_flag" {
				t.Fatalf("%s: error code %q, want invalid_flag", tc.name, kind)
			}
			lower := strings.ToLower(msg)
			if !strings.Contains(lower, "stdin") || !strings.Contains(lower, "interrupt") {
				t.Fatalf("%s: message %q does not say stdin was interrupted", tc.name, msg)
			}
		})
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
// loopback-relative URL — 45 runes per entry on a five-digit httptest port
// (20 text + 25 URL, measured through the real pipeline).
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
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--outline", page)
	if code != 0 {
		t.Fatalf("read --outline: exit code %d, want 0", code)
	}
	if errb.Len() != 0 {
		t.Fatalf("read wrote to stderr: %q", errb.String())
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("a single URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	wantReadDirectSuccess(t, "outline view", doc, page, "Manual", "en", "text/html; charset=utf-8", false, "outline")
	outline := wantReadEntryArray(t, "outline view", doc, "outline", 2)
	wantReadSectionEntry(t, "outline view entry 0", outline[0], "service", 2, "Service", 115)
	wantReadSectionEntry(t, "outline view entry 1", outline[1], "usage", 2, "Usage", 108)
}

func TestReadLinksView(t *testing.T) {
	page := readPage(t, readLinksPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--links", page)
	if code != 0 {
		t.Fatalf("read --links: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	wantReadDirectSuccess(t, "links view", doc, page, "External References", "en", "text/html; charset=utf-8", false, "links")
	wantReadLinks(t, "links view", doc, []readWantLink{{text: "documentation", url: page + "/docs"}})
}

func TestReadSectionView(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--section", "service", page)
	if code != 0 {
		t.Fatalf("read --section service: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	wantReadDirectSuccess(t, "section view", doc, page, "Manual", "en", "text/html; charset=utf-8", false, "sections", "content", "chars")
	sections := wantReadEntryArray(t, "section view", doc, "sections", 1)
	wantReadSectionEntry(t, "section view entry 0", sections[0], "service", 2, "Service", 115)
	const wantContent = "## Service\n\nThe service handles requests with care and answers politely every single time it is called by a client.\n"
	if c, _ := doc["content"].(string); c != wantContent {
		t.Fatalf("content %q, want %q", c, wantContent)
	}
	wantReadChars(t, "section view", doc, len([]rune(wantContent)))
}

func TestReadSectionRepeatable(t *testing.T) {
	page := readPage(t, readBodyPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--section", "usage", "--section", "service", "--section", "service", page)
	if code != 0 {
		t.Fatalf("read with repeated --section values: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	wantReadDirectSuccess(t, "repeatable section", doc, page, "Manual", "en", "text/html; charset=utf-8", false, "sections", "content", "chars")
	sections := wantReadEntryArray(t, "repeatable section", doc, "sections", 2)
	wantReadSectionEntry(t, "repeatable section entry 0", sections[0], "service", 2, "Service", 115)
	wantReadSectionEntry(t, "repeatable section entry 1", sections[1], "usage", 2, "Usage", 108)
	const wantContent = "## Service\n\nThe service handles requests with care and answers politely every single time it is called by a client.\n\n## Usage\n\nRun the tool once, then read the output it printed on stdout for further details about the result.\n"
	if c, _ := doc["content"].(string); c != wantContent {
		t.Fatalf("content %q, want document order service then usage once each", c)
	}
	wantReadChars(t, "repeatable section", doc, len([]rune(wantContent)))
}

func TestReadViewFlagsMutuallyExclusive(t *testing.T) {
	page, hits := readCountingPage(t, "text/html; charset=utf-8", readBodyPage)

	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{name: "outline and links", args: []string{"--outline", "--links"}, want: []string{"--outline", "--links"}},
		{name: "outline and section", args: []string{"--outline", "--section", "service"}, want: []string{"--outline", "--section"}},
		{name: "section and links", args: []string{"--section", "service", "--links"}, want: []string{"--section", "--links"}},
		{name: "all three", args: []string{"--outline", "--section", "service", "--links"}, want: []string{"--outline", "--section"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"read", "--allow-private", "--no-proxy"}, tc.args...)
			args = append(args, page)
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, args...)
			if code != 2 {
				t.Fatalf("conflict: exit code %d, want 2", code)
			}
			if out.Len() != 0 {
				t.Fatalf("conflict writes nothing to stdout, got %q", out.String())
			}
			if hits.Load() != 0 {
				t.Fatalf("a view-flag conflict fetched the target %d times, want 0", hits.Load())
			}
			msg := wantReadSingleError(t, "view conflict", errb.String(), "invalid_flag")
			for _, flag := range tc.want {
				if !strings.Contains(msg, flag) {
					t.Fatalf("message %q, want %s named", msg, flag)
				}
			}
		})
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

func TestReadViewMultiMixedExit0(t *testing.T) {
	good := readPage(t, readBodyPage)
	other := readPage(t, readNoServicePage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--section", "service", good, other)
	if code != 0 {
		t.Fatalf("mixed multi-URL view: exit code %d, want 0", code)
	}
	if errb.Len() != 0 {
		t.Fatalf("mixed multi-URL view wrote to stderr: %q", errb.String())
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 2 {
		t.Fatalf("two URLs yield two entries, got %d", len(arr))
	}
	wantReadDirectSuccess(t, "mixed view good entry", arr[0], good, "Manual", "en", "text/html; charset=utf-8", false, "sections", "content", "chars")
	sections := wantReadEntryArray(t, "mixed view good entry", arr[0], "sections", 1)
	wantReadSectionEntry(t, "mixed view good entry", sections[0], "service", 2, "Service", 115)
	wantReadFailureEntry(t, "mixed view bad entry", arr[1], other, "no_section")
}

func TestReadViewMultiAllFailedExit7(t *testing.T) {
	a := readPage(t, readNoServicePage)
	b := readPage(t, readNoServicePage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--section", "service", a, b)
	if code != 7 {
		t.Fatalf("all-failed multi-URL view: exit code %d, want 7", code)
	}
	if errb.Len() != 0 {
		t.Fatalf("all-failed multi-URL view wrote to stderr: %q", errb.String())
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 2 {
		t.Fatalf("two URLs yield two entries, got %d", len(arr))
	}
	wantReadFailureEntry(t, "all-failed view entry 0", arr[0], a, "no_section")
	wantReadFailureEntry(t, "all-failed view entry 1", arr[1], b, "no_section")
}

func TestReadViewMaxCharsComposes(t *testing.T) {
	page := readPage(t, readLinksCapPage)
	const label = "bbbbbbbbbbbbbbbbbbbb"
	weight := len([]rune(label)) + len([]rune(page+"/l1"))
	if got := len([]rune(page + "/l1")); got != len([]rune(page+"/l2")) {
		t.Fatalf("fixture URLs %v and %v differ in rune length", page+"/l1", page+"/l2")
	}
	capChars := weight * 2
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--links", "--max-chars", fmt.Sprint(capChars), page)
	if code != 0 {
		t.Fatalf("read --links --max-chars %d: exit code %d, want 0", capChars, code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	wantReadDirectSuccess(t, "links cap composition", doc, page, "Further Reading", "en", "text/html; charset=utf-8", true, "links")
	wantReadLinks(t, "links cap composition", doc, []readWantLink{
		{text: label, url: page + "/l1"},
		{text: "cccccccccccccccccccc", url: page + "/l2"},
	})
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
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", page, "--outline")
	if code != 0 {
		t.Fatalf("view flag after the positional: exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	wantReadDirectSuccess(t, "outline after positional", doc, page, "Manual", "en", "text/html; charset=utf-8", false, "outline")
	outline := wantReadEntryArray(t, "outline after positional", doc, "outline", 2)
	wantReadSectionEntry(t, "outline after positional entry 0", outline[0], "service", 2, "Service", 115)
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
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--links", deadURL(t))
	if code != 4 {
		t.Fatalf("read --links on a dead target: exit code %d, want 4", code)
	}
	if out.Len() != 0 {
		t.Fatalf("single-URL view failure stdout %q, want empty", out.String())
	}
	wantReadSingleError(t, "view single failure", errb.String(), "unreachable")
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
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--section", " service ", page)
	if code != 0 {
		t.Fatalf("read --section ' service ': exit code %d, want 0", code)
	}
	arr := decodeReadArray(t, out.String())
	doc := arr[0]
	wantReadDirectSuccess(t, "padded section", doc, page, "Manual", "en", "text/html; charset=utf-8", false, "sections", "content", "chars")
	sections := wantReadEntryArray(t, "padded section", doc, "sections", 1)
	wantReadSectionEntry(t, "padded section entry 0", sections[0], "service", 2, "Service", 115)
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
	// The 5000-heading fixture's outline weighs 62 786 runes (measured,
	// probe 0223) and the page carries no links. The links view never emits
	// or charges the outline: even at a 1-char cap its payload carries only
	// links: [] with truncated false (an empty applicable array omitted
	// nothing), with no outline key, marker prose, content or chars.
	page := readPage(t, readHeadingFarmPage())

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--links", "--max-chars", "1", page)
	if code != 0 {
		t.Fatalf("read --links --max-chars 1: exit code %d, want 0", code)
	}
	if len(out.Bytes()) > 2000 {
		t.Fatalf("stdout is %d bytes, want the payload bounded well under 2000: no outline may appear in a links view", len(out.Bytes()))
	}
	arr := decodeReadArray(t, out.String())
	if len(arr) != 1 {
		t.Fatalf("one URL yields a one-element array, got %d entries", len(arr))
	}
	doc := arr[0]
	wantReadDirectSuccess(t, "links bounded heading farm", doc, page, "Big", "en", "text/html; charset=utf-8", false, "links")
	wantReadLinks(t, "links bounded heading farm", doc, nil)
}

func TestReadExplicitFalseViewFlag(t *testing.T) {
	// An explicitly false view flag selects nothing; combined with another
	// selected view it acts like the other view, alone it stands as default.
	linksPage := readPage(t, readLinksPage)

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--outline=false", "--links", linksPage)
	if code != 0 {
		t.Fatalf("--outline=false --links: exit code %d, want 0: a false flag selects nothing", code)
	}
	doc := decodeReadArray(t, out.String())[0]
	wantReadDirectSuccess(t, "false outline with links", doc, linksPage, "External References", "en", "text/html; charset=utf-8", false, "links")
	wantReadLinks(t, "false outline with links", doc, []readWantLink{{text: "documentation", url: linksPage + "/docs"}})

	bodyPage := readPage(t, readBodyPage)
	var out2, errb2 bytes.Buffer
	code = runCLI(t, &out2, &errb2, "read", "--allow-private", "--no-proxy", "--outline=false", "--section", "service", bodyPage)
	if code != 0 {
		t.Fatalf("--outline=false --section service: exit code %d, want 0", code)
	}
	secDoc := decodeReadArray(t, out2.String())[0]
	wantReadDirectSuccess(t, "false outline with section", secDoc, bodyPage, "Manual", "en", "text/html; charset=utf-8", false, "sections", "content", "chars")
	sections := wantReadEntryArray(t, "false outline with section", secDoc, "sections", 1)
	wantReadSectionEntry(t, "false outline with section", sections[0], "service", 2, "Service", 115)

	// A false flag alone selects nothing, so the default view stands.
	var out3, errb3 bytes.Buffer
	code = runCLI(t, &out3, &errb3, "read", "--allow-private", "--no-proxy", "--outline=false", bodyPage)
	if code != 0 {
		t.Fatalf("--outline=false alone: exit code %d, want 0", code)
	}
	defDoc := decodeReadArray(t, out3.String())[0]
	wantReadDirectSuccess(t, "false outline alone default", defDoc, bodyPage, "Manual", "en", "text/html; charset=utf-8", false, "content", "chars")
	if c, _ := defDoc["content"].(string); !strings.HasPrefix(c, "## Service") {
		t.Fatalf("content %q, want the default view's markdown body", c)
	}

	var outFalse, errbFalse bytes.Buffer
	code = runCLI(t, &outFalse, &errbFalse, "read", "--allow-private", "--no-proxy", "--links=false", bodyPage)
	if code != 0 {
		t.Fatalf("--links=false alone: exit code %d, want 0", code)
	}
	falseDoc := decodeReadArray(t, outFalse.String())[0]
	wantReadDirectSuccess(t, "false links alone default", falseDoc, bodyPage, "Manual", "en", "text/html; charset=utf-8", false, "content", "chars")

	// A truthy flag still selects a view: two of them stay exclusive and
	// reject before any fetch.
	countPage, hits := readCountingPage(t, "text/html; charset=utf-8", readLinksPage)
	var out4, errb4 bytes.Buffer
	code = runCLI(t, &out4, &errb4, "read", "--allow-private", "--no-proxy", "--outline=true", "--links", countPage)
	if code != 2 {
		t.Fatalf("--outline=true --links: exit code %d, want 2: truthy view flags stay exclusive", code)
	}
	if out4.Len() != 0 || hits.Load() != 0 {
		t.Fatalf("--outline=true --links stdout %q with %d fetches, want empty stdout and no fetch", out4.String(), hits.Load())
	}
	errMsg := wantReadSingleError(t, "truthy view conflict", errb4.String(), "invalid_flag")
	if !strings.Contains(errMsg, "--outline") || !strings.Contains(errMsg, "--links") {
		t.Fatalf("message %q, want both flags named", errMsg)
	}
}

func TestReadOutlineMaxCharsZeroIsDefault(t *testing.T) {
	// --max-chars 0 is the 20000 default, and the outline view gives the
	// full budget to whole entries. The 60-heading page's outline weighs
	// 1122 runes (measured, probe 0223); a 400-char cap keeps the measured
	// 22-entry prefix, drops the trailing 38 whole, and emits no marker
	// prose, only the outline array and truncated: true.
	page := readPage(t, readShortSectionPage(60))

	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--outline", "--max-chars", "0", page)
	if code != 0 {
		t.Fatalf("read --outline --max-chars 0: exit code %d, want 0", code)
	}
	doc := decodeReadArray(t, out.String())[0]
	wantReadDirectSuccess(t, "outline default cap", doc, page, "Index Page", "en", "text/html; charset=utf-8", false, "outline")
	outline := wantReadEntryArray(t, "outline default cap", doc, "outline", 60)
	wantReadSectionEntry(t, "outline default cap entry 0", outline[0], "topic-1", 2, "Topic 1", 66)
	wantReadSectionEntry(t, "outline default cap entry 59", outline[59], "topic-60", 2, "Topic 60", 68)

	var small, smallErr bytes.Buffer
	code = runCLI(t, &small, &smallErr, "read", "--allow-private", "--no-proxy", "--outline", "--max-chars", "400", page)
	if code != 0 {
		t.Fatalf("read --outline --max-chars 400: exit code %d, want 0", code)
	}
	smallDoc := decodeReadArray(t, small.String())[0]
	wantReadDirectSuccess(t, "outline cap 400", smallDoc, page, "Index Page", "en", "text/html; charset=utf-8", true, "outline")
	smallOutline := wantReadEntryArray(t, "outline cap 400", smallDoc, "outline", 22)
	wantReadSectionEntry(t, "outline cap 400 entry 21", smallOutline[21], "topic-22", 2, "Topic 22", 68)
}

// --- M26 task 1: focused read view freeze ---

// readHeadingHeavyPage is the frozen heading-heavy article fixture: a short
// leading section (Opening), a retained main-content link in Links, 40
// filler headings, and a short later Target section. Measured through the
// old pipeline at base f3e3928: 43 outline entries weighing 805 runes, a
// 3033-rune full body, the retained Guide link weighing 29 runes (5 text +
// 24 URL), and Target metadata weighing 15 runes (id 6 + title 6 + level 1
// + chars 2) over its 63-rune chunk. The old pipeline at --max-chars 120
// spent the budget on 6 outline entries first: default cut Opening to
// "## Opening\n\nSt" and appended outline markers, section target returned
// sections: [] with markers, and links returned a clipped "http://example"
// entry. New behavior at cap 120: default keeps the whole 49-rune Opening
// section, section target returns its whole 63-rune chunk, and links keeps
// the whole 29-rune Guide link, with no outline key or outline marker.
func readHeadingHeavyPage() string {
	var b strings.Builder
	b.WriteString(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Reference Notes</title></head>
<body><article>
`)
	b.WriteString(`<h2>Opening</h2>
<p>Start here with a short opening note.</p>
`)
	b.WriteString(`<h2>Links</h2>
<p>Follow the <a href="http://example.org/guide">Guide</a> for the full details.</p>
`)
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&b, "<h2>Topic %02d</h2>\n<p>Filler text for topic %02d keeps the article body healthy.</p>\n", i, i)
	}
	b.WriteString(`<h2>Target</h2>
<p>The target section holds the requested short answer.</p>
`)
	b.WriteString(`</article></body></html>` + "\n")
	return b.String()
}

func TestReadForRemovedBeforeFetch(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "separate value", args: []string{"--for", "query"}},
		{name: "equals value", args: []string{"--for=query"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page, hits := readCountingPage(t, "text/html; charset=utf-8", readBodyPage)
			args := append([]string{"read", "--allow-private", "--no-proxy"}, tc.args...)
			args = append(args, page)
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, args...)
			if code != 2 {
				t.Fatalf("%v: exit code %d, want 2", tc.args, code)
			}
			if out.Len() != 0 {
				t.Fatalf("%v: stdout %q, want empty", tc.args, out.String())
			}
			if hits.Load() != 0 {
				t.Fatalf("%v: fetched the target %d times, want 0", tc.args, hits.Load())
			}
			msg := wantReadSingleError(t, "retired --for", errb.String(), "invalid_flag")
			if !strings.Contains(msg, "--for") {
				t.Fatalf("message %q, want the retired flag named", msg)
			}
		})
	}
}

func TestReadHeadingHeavyFixtureSelectedData(t *testing.T) {
	page := readPage(t, readHeadingHeavyPage())
	const contentType = "text/html; charset=utf-8"

	t.Run("default whole leading section", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--max-chars", "120", page)
		if code != 0 {
			t.Fatalf("default cap 120: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "heading heavy default", doc, page, "Reference Notes", "en", contentType, true, "content", "chars")
		const wantContent = "## Opening\n\nStart here with a short opening note.\n\n… 42 sections omitted (2899 chars)\n"
		c, _ := doc["content"].(string)
		if c != wantContent {
			t.Fatalf("content %q, want whole Opening plus the body marker %q", c, wantContent)
		}
		wantReadChars(t, "heading heavy default", doc, 86)
		if strings.Contains(c, "outline") {
			t.Fatalf("content %q carries outline-driven prose", c)
		}
	})

	t.Run("section target", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--section", "target", "--max-chars", "120", page)
		if code != 0 {
			t.Fatalf("section target cap 120: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "heading heavy section", doc, page, "Reference Notes", "en", contentType, false, "sections", "content", "chars")
		sections := wantReadEntryArray(t, "heading heavy section", doc, "sections", 1)
		wantReadSectionEntry(t, "heading heavy section entry", sections[0], "target", 2, "Target", 63)
		const wantContent = "## Target\n\nThe target section holds the requested short answer.\n"
		if c, _ := doc["content"].(string); c != wantContent {
			t.Fatalf("content %q, want %q", c, wantContent)
		}
		wantReadChars(t, "heading heavy section", doc, 64)
	})

	t.Run("links whole", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--links", "--max-chars", "120", page)
		if code != 0 {
			t.Fatalf("links cap 120: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "heading heavy links", doc, page, "Reference Notes", "en", contentType, false, "links")
		wantReadLinks(t, "heading heavy links", doc, []readWantLink{{text: "Guide", url: "http://example.org/guide"}})
	})
}

func TestReadOutlineControls(t *testing.T) {
	const atx = "## Intro\n\nFirst section prose for the intro.\n\n## Details\n\nSecond section prose with details.\n"
	const contentType = "text/markdown; charset=utf-8"

	t.Run("ATX headings exact IDs and order", func(t *testing.T) {
		page := readPageType(t, contentType, atx)
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--outline", page)
		if code != 0 {
			t.Fatalf("outline ATX: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "outline ATX", doc, page, "", "", contentType, false, "outline")
		outline := wantReadEntryArray(t, "outline ATX", doc, "outline", 2)
		wantReadSectionEntry(t, "outline ATX entry 0", outline[0], "intro", 2, "Intro", 44)
		wantReadSectionEntry(t, "outline ATX entry 1", outline[1], "details", 2, "Details", 46)
	})

	t.Run("ATX no-fit 1 rune", func(t *testing.T) {
		page := readPageType(t, contentType, atx)
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--outline", "--max-chars", "1", page)
		if code != 0 {
			t.Fatalf("outline ATX cap 1: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "outline ATX cap 1", doc, page, "", "", contentType, true, "outline")
		wantReadEntryArray(t, "outline ATX cap 1", doc, "outline", 0)
	})

	t.Run("headingless control", func(t *testing.T) {
		page := readPageType(t, contentType, "Only plain markdown prose with no headings at all.\n")
		for _, capChars := range []string{"", "1"} {
			args := []string{"read", "--allow-private", "--no-proxy", "--outline"}
			if capChars != "" {
				args = append(args, "--max-chars", capChars)
			}
			args = append(args, page)
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, args...)
			if code != 0 {
				t.Fatalf("headingless outline cap %q: exit code %d, want 0", capChars, code)
			}
			doc := decodeReadArray(t, out.String())[0]
			wantReadDirectSuccess(t, "headingless outline cap "+capChars, doc, page, "", "", contentType, false, "outline")
			wantReadEntryArray(t, "headingless outline cap "+capChars, doc, "outline", 0)
		}
	})
}

const readLinksUnicodePage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Unicode Links</title></head>
<body><article>
<h2>Reading</h2>
<p>Start with <a href="http://example.org/guide/alpha">Café 日本</a> and
<a href="http://example.org/b">Beta</a> and <a href="http://example.org/c">Gamma</a>
for more material; enough surrounding prose keeps this paragraph and the
main content region healthy for extraction across every link here.</p>
</article></body></html>
`

func TestReadLinksWholePrefixAndWeights(t *testing.T) {
	// Measured links: Café 日本 -> http://example.org/guide/alpha weighs
	// 7+30 = 37 runes (its label is 12 bytes, proving rune weights); Beta ->
	// http://example.org/b weighs 4+20 = 24; Gamma -> http://example.org/c
	// weighs 5+20 = 25.
	page := readPage(t, readLinksUnicodePage)
	link1 := readWantLink{text: "Café 日本", url: "http://example.org/guide/alpha"}
	link2 := readWantLink{text: "Beta", url: "http://example.org/b"}
	link3 := readWantLink{text: "Gamma", url: "http://example.org/c"}
	const contentType = "text/html; charset=utf-8"

	for _, tc := range []struct {
		name      string
		capChars  string
		want      []readWantLink
		truncated bool
	}{
		{name: "first fits exactly at rune weight", capChars: "37", want: []readWantLink{link1}, truncated: true},
		{name: "stops before second", capChars: "60", want: []readWantLink{link1}, truncated: true},
		{name: "two fit exactly", capChars: "61", want: []readWantLink{link1, link2}, truncated: true},
		{name: "all three fit exactly", capChars: "86", want: []readWantLink{link1, link2, link3}, truncated: false},
		{name: "first below rune weight", capChars: "36", want: nil, truncated: true},
		{name: "first too expensive no skip ahead", capChars: "24", want: nil, truncated: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--links", "--max-chars", tc.capChars, page)
			if code != 0 {
				t.Fatalf("links cap %s: exit code %d, want 0", tc.capChars, code)
			}
			doc := decodeReadArray(t, out.String())[0]
			wantReadDirectSuccess(t, "links cap "+tc.capChars, doc, page, "Unicode Links", "en", contentType, tc.truncated, "links")
			wantReadLinks(t, "links cap "+tc.capChars, doc, tc.want)
		})
	}

	t.Run("no links page", func(t *testing.T) {
		bodyPage := readPage(t, readBodyPage)
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--links", bodyPage)
		if code != 0 {
			t.Fatalf("no-links page: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "no links page", doc, bodyPage, "Manual", "en", contentType, false, "links")
		wantReadLinks(t, "no links page", doc, nil)
	})
}

const readSectionSelectPage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Operations Guide</title></head>
<body>
<article>
<h2>Service</h2><p>The service handles requests with care and answers politely every single time.</p>
<h2>Setup</h2><p>Run the installer once and follow the steps it prints on the console.</p>
<h2>Service</h2><p>The second service section repeats the heading with different prose inside.</p>
<h2>service-2</h2><p>A section literally titled service-2, distinct from the suffixed duplicate above.</p>
<h2>Using Service</h2><p>First using-service section with its own prose to fill the line.</p>
<h2>Using Service</h2><p>Second using-service section, same title, later in the document order.</p>
</article>
</body>
</html>
`

func TestReadSectionSelectionAndCaps(t *testing.T) {
	const contentType = "text/html; charset=utf-8"
	page := readPage(t, readSectionSelectPage)
	reverseDuplicate := []string{"--section", "setup", "--section", "service", "--section", "service"}

	for _, tc := range []struct {
		name      string
		args      []string
		maxChars  string
		truncated bool
		want      []struct {
			id, title string
			chars     int
		}
		content   string
		chars     int
		fullChars int
	}{
		{
			name: "id order and repeat",
			args: reverseDuplicate,
			want: []struct {
				id, title string
				chars     int
			}{{"service", "Service", 90}, {"setup", "Setup", 79}},
			content:   "## Service\n\nThe service handles requests with care and answers politely every single time.\n\n## Setup\n\nRun the installer once and follow the steps it prints on the console.\n",
			chars:     172,
			fullChars: 172,
		},
		{
			name: "exact title",
			args: []string{"--section", "Setup"},
			want: []struct {
				id, title string
				chars     int
			}{{"setup", "Setup", 79}},
			content:   "## Setup\n\nRun the installer once and follow the steps it prints on the console.\n",
			chars:     80,
			fullChars: 80,
		},
		{
			name: "duplicate title first match",
			args: []string{"--section", "Using Service"},
			want: []struct {
				id, title string
				chars     int
			}{{"using-service", "Using Service", 82}},
			content:   "## Using Service\n\nFirst using-service section with its own prose to fill the line.\n",
			chars:     83,
			fullChars: 83,
		},
		{
			name: "id wins over literal title",
			args: []string{"--section", "service-2"},
			want: []struct {
				id, title string
				chars     int
			}{{"service-2", "Service", 87}},
			content:   "## Service\n\nThe second service section repeats the heading with different prose inside.\n",
			chars:     88,
			fullChars: 88,
		},
		{
			name:      "reverse duplicate metadata does not fit",
			args:      reverseDuplicate,
			maxChars:  "1",
			truncated: true,
			content:   "… 2 section entries omitted (30 chars)\n",
			chars:     39,
			fullChars: 172,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"read", "--allow-private", "--no-proxy"}, tc.args...)
			if tc.maxChars != "" {
				args = append(args, "--max-chars", tc.maxChars)
			}
			args = append(args, page)
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, args...)
			if code != 0 {
				t.Fatalf("%s: exit code %d, want 0", tc.name, code)
			}
			doc := decodeReadArray(t, out.String())[0]
			wantReadDirectSuccess(t, tc.name, doc, page, "Operations Guide", "en", contentType, tc.truncated, "sections", "content", "chars")
			sections := wantReadEntryArray(t, tc.name, doc, "sections", len(tc.want))
			for i, w := range tc.want {
				wantReadSectionEntry(t, fmt.Sprintf("%s entry %d", tc.name, i), sections[i], w.id, 2, w.title, w.chars)
			}
			if c, _ := doc["content"].(string); c != tc.content {
				t.Fatalf("%s: content %q, want %q", tc.name, c, tc.content)
			}
			wantReadChars(t, tc.name, doc, tc.chars)
			wantReadFullChars(t, tc.name, doc, tc.fullChars)
		})
	}

	t.Run("missing among valid all or nothing", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--section", "service", "--section", "nope", page)
		if code != 3 {
			t.Fatalf("missing section: exit code %d, want 3", code)
		}
		if out.Len() != 0 {
			t.Fatalf("missing section stdout %q, want empty", out.String())
		}
		msg := wantReadSingleError(t, "missing section", errb.String(), "no_section")
		if !strings.Contains(msg, "nope") {
			t.Fatalf("message %q, want the missing value named", msg)
		}
	})

	headingHeavy := readPage(t, readHeadingHeavyPage())
	for _, tc := range []struct {
		name    string
		capN    string
		url     string
		section string
		chars   int
	}{
		{name: "metadata does not fit", capN: "14", url: headingHeavy, section: "target", chars: 39},
		{name: "metadata fits content does not", capN: "15", url: headingHeavy, section: "target", chars: 32},
		{name: "cut within keeps entry paired", capN: "35", url: headingHeavy, section: "target", chars: 41},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--section", tc.section, "--max-chars", tc.capN, tc.url)
			if code != 0 {
				t.Fatalf("%s: exit code %d, want 0", tc.name, code)
			}
			doc := decodeReadArray(t, out.String())[0]
			wantReadDirectSuccess(t, tc.name, doc, tc.url, "Reference Notes", "en", contentType, true, "sections", "content", "chars")
			sections := wantReadEntryArray(t, tc.name, doc, "sections", map[string]int{"14": 0, "15": 0, "35": 1}[tc.capN])
			if len(sections) == 1 {
				wantReadSectionEntry(t, tc.name+" entry", sections[0], "target", 2, "Target", 63)
			}
			wantReadChars(t, tc.name, doc, tc.chars)
			c, _ := doc["content"].(string)
			switch tc.capN {
			case "14":
				if c != "… 1 section entries omitted (15 chars)\n" {
					t.Fatalf("content %q, want the metadata omission marker", c)
				}
			case "15":
				if c != "… 1 sections omitted (63 chars)\n" {
					t.Fatalf("content %q, want the chunk omission marker with no paired section", c)
				}
			case "35":
				if c != "## Target\n\nThe targe\n\n… 43 chars omitted\n" {
					t.Fatalf("content %q, want the within-chunk cut marker", c)
				}
			}
		})
	}

	t.Run("selected metadata first then content remainder", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--section", "setup", "--section", "service", "--max-chars", "120", page)
		if code != 0 {
			t.Fatalf("multi section cap: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "multi section cap", doc, page, "Operations Guide", "en", contentType, true, "sections", "content", "chars")
		sections := wantReadEntryArray(t, "multi section cap", doc, "sections", 1)
		wantReadSectionEntry(t, "multi section cap entry", sections[0], "service", 2, "Service", 90)
		const wantContent = "## Service\n\nThe service handles requests with care and answers politely every single time.\n\n… 1 sections omitted (79 chars)\n"
		if c, _ := doc["content"].(string); c != wantContent {
			t.Fatalf("content %q, want %q", c, wantContent)
		}
		wantReadChars(t, "multi section cap", doc, 124)
	})
}

const readFenceFirstMarkdown = "## Code\n\nBefore the fence.\n\n```go\nfirst line of the fence\nsecond line of the fence\nthird line of the fence\n```\n\nAfter the fence.\n\n## Tail\n\nTail prose.\n"

const readLongHeadingMarkdown = "## A Very Long Heading Title That Exceeds The Small Cap\n\nBody prose under the long heading.\n\n## Next\n\nShort next section.\n"

func TestReadDefaultAndSectionFenceHeadingAtomicity(t *testing.T) {
	const contentType = "text/markdown; charset=utf-8"

	t.Run("default fence truncation", func(t *testing.T) {
		page := readPageType(t, contentType, readFenceFirstMarkdown)
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--max-chars", "40", page)
		if code != 0 {
			t.Fatalf("default fence cap: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "default fence cap", doc, page, "", "", contentType, true, "content", "chars")
		const wantContent = "## Code\n\nBefore the fence.\n\n… 1 sections, 2 paragraphs omitted (118 chars)\n"
		if c, _ := doc["content"].(string); c != wantContent {
			t.Fatalf("content %q, want fence dropped whole with marker %q", c, wantContent)
		}
		if strings.Contains(fmt.Sprint(doc["content"]), "```") {
			t.Fatalf("content %q carries a partial fence", doc["content"])
		}
		wantReadChars(t, "default fence cap", doc, 75)
	})

	t.Run("section fence truncation", func(t *testing.T) {
		page := readPageType(t, contentType, readFenceFirstMarkdown)
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--section", "code", "--max-chars", "40", page)
		if code != 0 {
			t.Fatalf("section fence cap: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "section fence cap", doc, page, "", "", contentType, true, "sections", "content", "chars")
		sections := wantReadEntryArray(t, "section fence cap", doc, "sections", 1)
		wantReadSectionEntry(t, "section fence cap entry", sections[0], "code", 2, "Code", 128)
		const wantContent = "## Code\n\nBefore the fence.\n\n… 2 paragraphs omitted (98 chars)\n"
		if c, _ := doc["content"].(string); c != wantContent {
			t.Fatalf("content %q, want fence dropped whole with marker %q", c, wantContent)
		}
		if strings.Contains(fmt.Sprint(doc["content"]), "```") {
			t.Fatalf("content %q carries a partial fence", doc["content"])
		}
		wantReadChars(t, "section fence cap", doc, 62)
	})

	t.Run("heading kept whole and body cut", func(t *testing.T) {
		page := readPageType(t, contentType, readLongHeadingMarkdown)
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--max-chars", "60", page)
		if code != 0 {
			t.Fatalf("long heading cap 60: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "long heading cap 60", doc, page, "", "", contentType, true, "content", "chars")
		const wantContent = "## A Very Long Heading Title That Exceeds The Small Cap\n\nBod\n\n… 1 sections omitted (28 chars)\n… 31 chars omitted\n"
		if c, _ := doc["content"].(string); c != wantContent {
			t.Fatalf("content %q, want whole heading and cut body %q", c, wantContent)
		}
		wantReadChars(t, "long heading cap 60", doc, 113)
	})

	t.Run("heading line never clipped", func(t *testing.T) {
		page := readPageType(t, contentType, readLongHeadingMarkdown)
		var out, errb bytes.Buffer
		code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "--max-chars", "20", page)
		if code != 0 {
			t.Fatalf("long heading cap 20: exit code %d, want 0", code)
		}
		doc := decodeReadArray(t, out.String())[0]
		wantReadDirectSuccess(t, "long heading cap 20", doc, page, "", "", contentType, true, "content", "chars")
		const wantContent = "… 2 sections omitted (119 chars)\n"
		c, _ := doc["content"].(string)
		if c != wantContent {
			t.Fatalf("content %q, want whole sections dropped with marker %q", c, wantContent)
		}
		if strings.Contains(c, "## A Very Long") {
			t.Fatalf("content %q carries a clipped heading", c)
		}
		wantReadChars(t, "long heading cap 20", doc, 33)
	})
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

// Credentialed loopback query and escaped source fragment with a redirect
// carrying its own escaped fragment: url/final_url retain the respective
// fragments without userinfo, first-hop Basic auth is not inherited, and
// Referer keeps the source path and query only on same-origin hops.
func TestReadRedirectPayloadURLsAndReferer(t *testing.T) {
	type seen struct{ host, uri, auth, referer string }
	var mu sync.Mutex
	var reqs []seen
	handler := func(host, next string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			reqs = append(reqs, seen{host, r.URL.RequestURI(), r.Header.Get("Authorization"), r.Referer()})
			mu.Unlock()
			if next != "" && r.URL.Path == "/start" {
				http.Redirect(w, r, next, http.StatusFound)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, readBodyPage)
		}
	}
	const location = "/hop?z=2#next%2Ffrag"
	for _, tc := range []struct {
		name  string
		cross bool
	}{
		{name: "same origin"},
		{name: "cross origin", cross: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mu.Lock()
			reqs = nil
			mu.Unlock()
			var target *httptest.Server
			next := location
			if tc.cross {
				target = httptest.NewServer(handler("target", ""))
				defer target.Close()
				next = target.URL + location
			}
			source := httptest.NewServer(handler("source", next))
			defer source.Close()

			raw := strings.Replace(source.URL, "http://", "http://user:secret@", 1) + "/start?q=1&next=%2F#frag%20one"
			named := strings.Replace(raw, "user:secret@", "", 1)
			wantFinal, wantReferer, finalHost := source.URL+location, source.URL+"/start?q=1&next=%2F", "source"
			if tc.cross {
				wantFinal, wantReferer, finalHost = target.URL+location, "", "target"
			}
			var out, errb bytes.Buffer
			code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", raw)
			if code != 0 || errb.Len() != 0 {
				t.Fatalf("read: exit code %d, want 0; stderr %q", code, errb.String())
			}
			if strings.Contains(out.String(), "secret") {
				t.Fatalf("stdout must not carry the credential: %q", out.String())
			}
			arr := decodeReadArray(t, out.String())
			if len(arr) != 1 || arr[0]["url"] != named || arr[0]["final_url"] != wantFinal {
				t.Fatalf("array = %v, want one entry with url %q and final_url %q", arr, named, wantFinal)
			}
			mu.Lock()
			got := append([]seen(nil), reqs...)
			mu.Unlock()
			wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:secret"))
			wantFirst := seen{"source", "/start?q=1&next=%2F", wantAuth, ""}
			wantHop := seen{finalHost, "/hop?z=2", "", wantReferer}
			if len(got) != 2 || got[0] != wantFirst || got[1] != wantHop {
				t.Fatalf("requests = %+v, want %+v then %+v", got, wantFirst, wantHop)
			}
		})
	}
}

// malformedGzipBody is a fully delivered gzip-encoded response whose header
// fails gzip.ErrHeader on every route.
const malformedGzipBody = "this is a fully delivered malformed gzip header long enough for gzip.ErrHeader"

func writeMalformedGzip(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Set("Content-Length", strconv.Itoa(len(malformedGzipBody)))
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, malformedGzipBody)
}

func TestReadSingleGzipCorruptionExitFive(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeMalformedGzip(w)
	}))
	defer origin.Close()
	target := origin.URL + "/x"
	var out, errb bytes.Buffer
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", target)
	if code != 5 {
		t.Fatalf("read corrupted gzip: exit code %d, want 5; stdout %q stderr %q", code, out.String(), errb.String())
	}
	if out.Len() != 0 {
		t.Fatalf("a single-URL failure writes nothing to stdout, got %q", out.String())
	}
	stderr := errb.String()
	if strings.Count(stderr, "\n") != 1 || !strings.HasSuffix(stderr, "\n") {
		t.Fatalf("stderr %q, want exactly one JSON line", stderr)
	}
	msg := wantReadSingleError(t, "single gzip corruption", stderr, "invalid_response")
	if !strings.Contains(msg, target) {
		t.Fatalf("error message %q does not name the target %q", msg, target)
	}
}

func TestReadMixedProxiedGzipFailurePreservesRouting(t *testing.T) {
	clearReadProxyEnv(t)
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bad":
			writeMalformedGzip(w)
		case "/good":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, readBodyPage)
		default:
			http.NotFound(w, r)
		}
	}))
	defer origin.Close()
	port := readPort(t, origin)
	first := newReadSOCKS(t, "", port)
	second := newReadSOCKS(t, "", port)
	pool := readProxyPool(t, first.endpoint, second.endpoint)
	badURL, goodURL := origin.URL+"/bad", origin.URL+"/good"
	out, _ := runReadProxy(t, 0, "--allow-private", "--proxies", pool, badURL, goodURL)
	arr := decodeReadArray(t, out)
	if len(arr) != 2 {
		t.Fatalf("two URLs yield two entries, got %d: %s", len(arr), out)
	}
	failed, good := arr[0], arr[1]
	wantReadKeys(t, "mixed proxied gzip failed entry", failed, "url", "error", "proxy_url", "proxy_rotations")
	if failed["url"] != badURL || failed["proxy_rotations"] != float64(0) {
		t.Fatalf("failed entry = %v, want url %q with 0 rotations and no body keys", failed, badURL)
	}
	failure, ok := failed["error"].(map[string]any)
	if !ok {
		t.Fatalf("failed entry error = %T (%v), want object", failed["error"], failed["error"])
	}
	wantReadKeys(t, "mixed proxied gzip failure error", failure, "code", "message")
	if failure["code"] != "invalid_response" {
		t.Fatalf("failed entry error code %v, want invalid_response", failure["code"])
	}
	wantReadKeys(t, "mixed proxied gzip success entry", good, append(readSuccessKeys("content", "chars"), "proxy_url")...)
	if good["url"] != goodURL || good["final_url"] != goodURL || good["proxy_rotations"] != float64(0) {
		t.Fatalf("success entry = %v, want url/final_url %q and 0 rotations", good, goodURL)
	}
	if content, _ := good["content"].(string); !strings.Contains(content, "## Service") {
		t.Fatalf("success entry content %q lacks the extracted page", content)
	}
	reported, _ := failed["proxy_url"].(string)
	if goodProxy, _ := good["proxy_url"].(string); reported == "" || reported != goodProxy {
		t.Fatalf("routing proxy_url = %q / %q, want the same selected endpoint", reported, goodProxy)
	}
	chosen, alternate := first, second
	if reported == second.endpoint {
		chosen, alternate = second, first
	} else if reported != first.endpoint {
		t.Fatalf("reported proxy_url %q is not a pool endpoint", reported)
	}
	if chosen.accepts.Load() != 2 || alternate.accepts.Load() != 0 {
		t.Fatalf("accepts selected/alternate = %d/%d, want 2/0 (no retry on confirmed corruption)", chosen.accepts.Load(), alternate.accepts.Load())
	}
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

func TestReadNamedCredentialsPositionalAndStdin(t *testing.T) {
	type seen struct{ path, auth, referer string }
	for _, tc := range []struct {
		name  string
		stdin bool
	}{
		{name: "positional"},
		{name: "stdin", stdin: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var reqs []seen
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				reqs = append(reqs, seen{r.URL.Path, r.Header.Get("Authorization"), r.Referer()})
				mu.Unlock()
				switch r.URL.Path {
				case "/start":
					http.Redirect(w, r, "/next", http.StatusFound)
				case "/next":
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					fmt.Fprint(w, readBodyPage)
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()

			raw := strings.Replace(srv.URL, "http://", "http://user:sekret@", 1) + "/start"
			wantURL := srv.URL + "/start"
			wantFinal := srv.URL + "/next"
			var out, errb bytes.Buffer
			var code int
			if tc.stdin {
				stdinOf(t, raw+"\n")
				code = runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", "-")
			} else {
				code = runCLI(t, &out, &errb, "read", "--allow-private", "--no-proxy", raw)
			}
			if code != 0 {
				t.Fatalf("read credentialed %s: exit code %d, want 0; stderr %q", tc.name, code, errb.String())
			}
			if errb.Len() != 0 {
				t.Fatalf("credentialed %s stderr %q, want empty", tc.name, errb.String())
			}
			if strings.Count(out.String(), "\n") != 1 || !strings.HasSuffix(out.String(), "\n") {
				t.Fatalf("credentialed %s stdout %q, want one single-line JSON array", tc.name, out.String())
			}
			if strings.Contains(out.String(), "sekret") {
				t.Fatalf("stdout must not carry credentials: %q", out.String())
			}
			arr := decodeReadArray(t, out.String())
			if len(arr) != 1 {
				t.Fatalf("credentialed %s yielded %d entries, want 1", tc.name, len(arr))
			}
			wantReadKeys(t, "credentialed "+tc.name, arr[0], readSuccessKeys("content", "chars")...)
			if arr[0]["url"] != wantURL {
				t.Fatalf("url %v, want the redacted named URL %q", arr[0]["url"], wantURL)
			}
			if arr[0]["final_url"] != wantFinal {
				t.Fatalf("final_url %v, want the redacted redirect target %q", arr[0]["final_url"], wantFinal)
			}
			if content, _ := arr[0]["content"].(string); !strings.Contains(content, "## Service") {
				t.Fatalf("content %q, want the extracted page", content)
			}

			mu.Lock()
			got := append([]seen(nil), reqs...)
			mu.Unlock()
			if len(got) != 2 {
				t.Fatalf("origin requests %+v, want /start then /next", got)
			}
			wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:sekret"))
			if got[0].path != "/start" || got[0].auth != wantAuth || got[0].referer != "" {
				t.Fatalf("named hop = %+v, want Basic auth on /start with no Referer", got[0])
			}
			if got[1].path != "/next" || got[1].auth != "" || got[1].referer != wantURL {
				t.Fatalf("relative hop = %+v, want no Authorization and exact Referer %q", got[1], wantURL)
			}
		})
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
// redirect rule, and the exit codes. M26 task 1 removes ranking and makes each
// view carry only its selected data: the flags and view-budget rows are
// re-pinned for that contract. One row per fact; see helpFactCase.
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
			want: []string{"--max-chars", "20000", "--outline", "--section", "--links", "mutually exclusive", "--allow-private"},
			wantAny: [][]string{
				{"character budget per URL", "per-URL character budget", "character budget per url"},
				{"0 means the default", "0 → the default", "0 selects the default", "0 keeps the default", "0 restores the default"},
			},
		},
		{
			// M26 task 1: each view emits only its selected data keys from
			// one per-URL budget; array-only views use truncated, not marker
			// prose.
			name: "view keys and budgets",
			args: args,
			want: []string{"--max-chars", "content", "chars", "outline", "sections", "links", "truncated", "budget"},
			wantAny: [][]string{
				{"selected", "only", "applicable"},
				{"per URL", "per-URL", "each URL", "one per URL"},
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
			name: "per-URL content bound",
			args: args,
			want: []string{"--max-chars"},
			wantAny: [][]string{
				{"per-URL", "per URL", "each URL"},
			},
			regexps: []string{
				`(?i)(character budget per URL|per[- ]URL[^.]{0,120}(rune|character|content))`,
				`(?i)(\bnot\b|\bnever\b|rather than|instead of)[^.]{0,120}\bjson\b|\bjson\b[^.]{0,120}(\bnot\b|rather than|instead of)`,
			},
		},
		{
			name: "redirects",
			args: args,
			want: []string{"redirect", "redirect_blocked"},
			wantAny: [][]string{
				{"five redirects per URL", "5 redirects per URL"},
			},
			regexps: []string{
				`(?i)redirects?[^.]{0,70}(cross[- ]?(sites?|hosts?)|across[^.]{0,30}(sites?|hosts?)|any[^.]{0,30}(site|host)|not limited to)`,
				`(?i)(five|5)[- ]redirects? per URL[^.]{0,80}(across[^.]{0,40}retr|retr[^.]{0,40}across)`,
			},
		},
		{
			name: "redirect safety rules",
			args: args,
			want: []string{"redirect_blocked"},
			wantAny: [][]string{
				{"guard", "private-address", "private address", "address guard"},
				{"downgrade", "https→http", "https->http", "https to http"},
				{"every destination", "every hop", "each hop", "each destination", "all destinations", "redirect hops", "every redirect"},
				{"non-http", "non-http(s)", "http or https", "http(s) only", "http(s) URLs", "http(s) target"},
			},
		},
		{
			name: "final_url",
			args: args,
			want: []string{"final_url"},
			regexps: []string{
				`(?i)final_url[^.]{0,100}((resulting|final|reached) URL|URL (reached|resulting|final))`,
				`(?i)final_url[^.]{0,100}((without|no|free of|stripped of) userinfo|userinfo (removed|stripped|redacted|omitted))`,
			},
		},
		{
			name: "credentials and plain HTTP",
			args: args,
			want: []string{"credentials"},
			regexps: []string{
				`(?i)\b(Basic|Authorization)\b`,
				`(?i)credentials?[^.]{0,80}(own|their|its|that)[^.]{0,30}request`,
				`(?i)(not|never) (forwarded|passed|sent)[^.]{0,60}(later|subsequent|next|redirect) hops?`,
				`(?i)(unencrypted|cleartext)[^.]{0,60}plain ?HTTP|plain ?HTTP[^.]{0,60}(unencrypted|cleartext)`,
			},
		},
		{
			name:  "exit codes",
			args:  args,
			codes: []string{"0", "2", "3", "4", "5", "7"},
		},
	})
}

// M26 task 1: both help surfaces drop the retired ranking flag and the read
// section describes its frozen views.
func TestReadHelpRemovesRankingAndDescribesViews(t *testing.T) {
	read := runHelp(t, "read", "--help")
	top := runHelp(t, "--help")
	for name, text := range map[string]string{"read": read, "top-level": top} {
		flat := strings.Join(strings.Fields(text), " ")
		for _, retired := range []string{"--for", "no_match", "ranking", "rank passages"} {
			if containsAnyFold(flat, []string{retired}) {
				t.Errorf("%s help still advertises retired ranking surface %q", name, retired)
			}
		}
		if strings.Contains(strings.ToLower(flat), "rank") {
			t.Errorf("%s help still mentions ranking", name)
		}
	}
	flat := strings.Join(strings.Fields(read), " ")
	for _, want := range []string{"--outline", "--section", "--links", "content", "chars", "outline", "sections", "links", "truncated", "budget"} {
		if !containsAnyFold(flat, []string{want}) {
			t.Errorf("read help does not describe the frozen view contract: missing %q", want)
		}
	}
}

// Case 3 of job 0299's contract, frozen by job 0301: read's exit-5 line names
// its DESIGN §7 causes — a refused redirect (redirect_blocked), an
// unsupported media type led by PDFs (unsupported_type: the 2026-11-27
// DECISIONS row makes every PDF exit 5), a body over the internal cap
// (too_large), and a non-2xx final status (http_error). The 0303 review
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
		{name: "a refused redirect (redirect_blocked)", markers: []string{"redirect_blocked", "redirect"}},
		{name: "an unsupported media type (unsupported_type)", markers: []string{"unsupported_type", "unsupported media type", "unsupported type"}},
		{name: "a body over the internal cap (too_large)", markers: []string{"too_large", "too large", "cap"}},
		{name: "a non-2xx final status (http_error)", markers: []string{"http_error", "non-2xx", "status"}},
		{name: "an invalid response (invalid_response)", markers: []string{"invalid_response"}},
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
			http.Redirect(w, r, "ftp://192.0.2.9/elsewhere", http.StatusFound)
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

func TestReadProxyFollowsCrossSiteRedirect(t *testing.T) {
	clearReadProxyEnv(t)
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/done" {
			http.NotFound(w, r)
			return
		}
		hits.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, readBodyPage)
	}))
	defer target.Close()
	targetPort := readPort(t, target)
	// 127.0.0.2 is a different site from the named 127.0.0.1 origin;
	// the proxy fixture tunnels its port to the 127.0.0.1 target server.
	location := "http://127.0.0.2:" + targetPort + "/done"
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, location, http.StatusFound)
	}))
	defer origin.Close()
	p := newReadSOCKS(t, "", readPort(t, origin), targetPort)
	out, errOut := runReadProxy(t, 0, "--allow-private", "--proxy", p.endpoint, origin.URL)
	if errOut != "" {
		t.Fatalf("cross-site redirect through proxy stderr %q, want empty", errOut)
	}
	arr := decodeReadArray(t, out)
	if len(arr) != 1 || arr[0]["url"] != origin.URL || arr[0]["final_url"] != location || hits.Load() != 1 {
		t.Fatalf("cross-site redirect through proxy: %s (hits %d)", out, hits.Load())
	}
	if content, _ := arr[0]["content"].(string); !strings.Contains(content, "## Service") {
		t.Fatalf("content %q, want the extracted target page", content)
	}
	wantConnects := origin.Listener.Addr().String() + ",127.0.0.2:" + targetPort
	if strings.Join(p.connects(), ",") != wantConnects {
		t.Fatalf("SOCKS CONNECTs %v, want %s", p.connects(), wantConnects)
	}
}

func TestReadProxyForbiddenRedirect(t *testing.T) {
	clearReadProxyEnv(t)
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	defer target.Close()
	targetPort := readPort(t, target)
	// A non-http(s) Location is still a genuine refusal after the site
	// allowlist is retired, so it must be refused before any routing.
	location := "ftp://127.0.0.2:" + targetPort + "/x"
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, location, http.StatusFound)
	}))
	defer origin.Close()
	p := newReadSOCKS(t, "", readPort(t, origin), targetPort)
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
			http.Redirect(w, r, "ftp://192.0.2.9/x", http.StatusFound)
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
