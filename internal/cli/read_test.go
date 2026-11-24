package cli_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// readPage serves body as UTF-8 HTML and returns its URL.
func readPage(t *testing.T, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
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
