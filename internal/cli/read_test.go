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
	// 41 chars per link: a 90-char cap keeps two and drops three.
	code := runCLI(t, &out, &errb, "read", "--allow-private", "--links", "--max-chars", "90", page)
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
