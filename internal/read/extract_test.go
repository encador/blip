package read_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/encador/blip/internal/read"
)

func pageResult(body, contentType string) *read.FetchResult {
	return &read.FetchResult{
		FinalURL:    "http://example.org/page",
		Status:      200,
		ContentType: contentType,
		Body:        []byte(body),
	}
}

const simplePage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Sample Page</title>
<meta property="article:published_time" content="2024-03-01">
<meta property="article:modified_time" content="2024-04-02">
</head>
<body>
<article>
<h1>Sample Page</h1>
<h2>Service</h2>
<p>The service handles requests with care and answers politely every time it is called.</p>
<h2>Usage</h2>
<p>Run the tool once, then read the output it printed on stdout for details.</p>
</article>
</body>
</html>`

func TestExtractDocumentShape(t *testing.T) {
	fr := pageResult(simplePage, "text/html; charset=utf-8")

	doc, err := read.Extract("http://example.org/page", fr, 0)
	if err != nil {
		t.Fatalf("extraction must succeed on a plain page: %v", err)
	}
	if doc.URL != "http://example.org/page" {
		t.Fatalf("url %q, want the named URL", doc.URL)
	}
	if doc.FinalURL != fr.FinalURL {
		t.Fatalf("final_url %q, want %q", doc.FinalURL, fr.FinalURL)
	}
	if doc.Title != "Sample Page" {
		t.Fatalf("title %q, want %q", doc.Title, "Sample Page")
	}
	if doc.Lang != "en" {
		t.Fatalf("lang %q, want %q", doc.Lang, "en")
	}
	if doc.ContentType != "text/html; charset=utf-8" {
		t.Fatalf("content_type %q, want passthrough", doc.ContentType)
	}
	if doc.Extraction != "http" {
		t.Fatalf("extraction %q, want the constant http", doc.Extraction)
	}
	if doc.Published != "2024-03-01" || doc.Modified != "2024-04-02" {
		t.Fatalf("published %v / modified %v, want the meta dates", doc.Published, doc.Modified)
	}
	if len(doc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want 2", len(doc.Outline))
	}
	s0, s1 := doc.Outline[0], doc.Outline[1]
	if s0.ID != "service" || s0.Level != 2 || s0.Title != "Service" || s0.Chars == 0 {
		t.Fatalf("outline[0] is %+v, want id service, level 2, title Service, chars > 0", s0)
	}
	if s1.ID != "usage" || s1.Level != 2 || s1.Title != "Usage" {
		t.Fatalf("outline[1] is %+v, want id usage, level 2, title Usage", s1)
	}
	if !strings.Contains(doc.Content, "## Service") || !strings.Contains(doc.Content, "## Usage") {
		t.Fatalf("content %q must carry the headings as markdown", doc.Content)
	}
	if !strings.Contains(doc.Content, "answers politely") {
		t.Fatalf("content %q must carry the paragraph text", doc.Content)
	}
	if doc.Truncated {
		t.Fatal("a small page must not be truncated")
	}
	if doc.Chars != len([]rune(doc.Content)) {
		t.Fatalf("chars %d, want the rune count of content (%d)", doc.Chars, len([]rune(doc.Content)))
	}

	// sections/links keys are always emitted, empty by default.
	b, merr := json.Marshal(doc)
	if merr != nil {
		t.Fatal(merr)
	}
	var m map[string]any
	if uerr := json.Unmarshal(b, &m); uerr != nil {
		t.Fatal(uerr)
	}
	if _, ok := m["sections"]; !ok {
		t.Fatal("the sections key must always be emitted")
	}
	if _, ok := m["links"]; !ok {
		t.Fatal("the links key must always be emitted")
	}
	if sec, ok := m["sections"].([]any); !ok || len(sec) != 0 {
		t.Fatalf("sections must be an empty array by default, got %v", m["sections"])
	}
	if ln, ok := m["links"].([]any); !ok || len(ln) != 0 {
		t.Fatalf("links must be an empty array by default, got %v", m["links"])
	}
	if out, ok := m["outline"].([]any); !ok || len(out) != 2 {
		t.Fatalf("outline must be a populated array, got %v", m["outline"])
	}
}

func TestExtractDuplicateHeadingIDs(t *testing.T) {
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Dup</title></head>
<body><article>
<h2>Service</h2><p>First service text.</p>
<h2>Service</h2><p>Second service text.</p>
<h2>Details</h2><p>Detail text.</p>
</article></body></html>`

	doc, err := read.Extract("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if len(doc.Outline) != 3 {
		t.Fatalf("outline has %d entries, want 3", len(doc.Outline))
	}
	wantIDs := []string{"service", "service-2", "details"}
	for i, want := range wantIDs {
		if doc.Outline[i].ID != want {
			t.Fatalf("outline[%d].ID %q, want %q", i, doc.Outline[i].ID, want)
		}
	}
}

func TestExtractNeedsJS(t *testing.T) {
	page := `<!doctype html><html><head><meta charset="utf-8"><title>App</title>
<script src="/app.js"></script></head>
<body><div id="root">Loading</div></body></html>`

	_, err := read.Extract("http://example.org/app", pageResult(page, "text/html; charset=utf-8"), 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNeedsJS {
		t.Fatalf("code %q, want needs_js for a near-empty body with scripts", rerr.Code)
	}
}

func TestExtractEmpty(t *testing.T) {
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Nothing</title></head>
<body><p> </p></body></html>`

	_, err := read.Extract("http://example.org/blank", pageResult(page, "text/html; charset=utf-8"), 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeEmpty {
		t.Fatalf("code %q, want empty for nothing extractable and no scripts", rerr.Code)
	}
}

func TestExtractCharsetDecoded(t *testing.T) {
	// "Zürich" in ISO-8859-1 bytes.
	page := "<!doctype html><html><head><meta charset=\"iso-8859-1\"><title>Stadt</title></head>" +
		"<body><article><h1>Stadt</h1><p>Z\xfcrich ist eine Stadt am Wasser.</p></article></body></html>"

	doc, err := read.Extract("http://example.org/stadt", pageResult(page, "text/html; charset=iso-8859-1"), 0)
	if err != nil {
		t.Fatalf("a non-UTF-8 page must decode and extract: %v", err)
	}
	if !strings.Contains(doc.Content, "Zürich") {
		t.Fatalf("content %q must carry the decoded text", doc.Content)
	}
}

func TestExtractHostilePageBails(t *testing.T) {
	var b strings.Builder
	b.WriteString("<!doctype html><html><body>")
	for i := 0; i < 50001; i++ {
		b.WriteString("<b>")
	}
	b.WriteString("</body></html>")

	_, err := read.Extract("http://example.org/hostile", pageResult(b.String(), "text/html; charset=utf-8"), 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeTooLarge {
		t.Fatalf("code %q, want too_large from the tokenizer pre-scan", rerr.Code)
	}
}

// bigPage builds a page of n sections, each a single paragraph of the
// given char count, ending in a distinct sentinel word.
func bigPage(n, per int) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Big</title></head><body><article>")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "<h2>S%d</h2><p>", i)
		for j := 0; j < per-6; j++ {
			b.WriteByte('a')
		}
		fmt.Fprintf(&b, " end%d</p>", i)
	}
	b.WriteString("</article></body></html>")
	return b.String()
}

func TestExtractStructuralTruncationDefault(t *testing.T) {
	page := bigPage(8, 3000)

	doc, err := read.Extract("http://example.org/big", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("an oversize page extracts with truncation: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("an oversize page must be marked truncated")
	}
	if len(doc.Outline) != 8 {
		t.Fatalf("outline has %d entries, want all 8 (kept and omitted)", len(doc.Outline))
	}
	// Six sections fit under the 20000 default; S7 and S8 are dropped
	// whole - their sentinel words are absent, S6's is intact.
	if !strings.Contains(doc.Content, "## S6") || !strings.Contains(doc.Content, "end6") {
		t.Fatal("the sixth section must be kept whole")
	}
	if strings.Contains(doc.Content, "## S7") || strings.Contains(doc.Content, "end7") ||
		strings.Contains(doc.Content, "## S8") || strings.Contains(doc.Content, "end8") {
		t.Fatal("whole sections must be dropped, not cut mid-section")
	}
	if !strings.Contains(doc.Content, "sections omitted (") {
		t.Fatalf("content %q must carry the structural truncation marker", doc.Content)
	}
	if !strings.Contains(doc.Content, "2 sections omitted (") {
		t.Fatalf("the marker must count 2 omitted sections: %q", doc.Content)
	}
	if strings.HasSuffix(strings.TrimSpace(doc.Content), ")") != true {
		t.Fatal("the marker ends the content")
	}
	if doc.Chars > 20000+len("… 2 sections omitted (6000 chars)")+8 {
		t.Fatalf("chars %d must respect the 20000 cap plus the marker", doc.Chars)
	}
}

func TestExtractStructuralTruncationSmallCap(t *testing.T) {
	page := bigPage(8, 3000)

	// Two sections fit under 6100 chars; six are omitted.
	doc, err := read.Extract("http://example.org/big", pageResult(page, "text/html; charset=utf-8"), 6100)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if !strings.Contains(doc.Content, "## S2") || strings.Contains(doc.Content, "## S3") {
		t.Fatalf("only the first two sections fit under 6100 chars: %q", doc.Content)
	}
	if !strings.Contains(doc.Content, "6 sections omitted (") {
		t.Fatalf("the marker must count 6 omitted sections: %q", doc.Content)
	}
}

func TestExtractSingleOversizeSection(t *testing.T) {
	page := bigPage(1, 25000)

	doc, err := read.Extract("http://example.org/huge", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a single oversize section is kept whole: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the page exceeds the cap and must be marked truncated")
	}
	if !strings.Contains(doc.Content, "end1") {
		t.Fatal("the only section must be kept whole, never cut mid-sentence")
	}
	if strings.Contains(doc.Content, "omitted") {
		t.Fatalf("nothing was droppable, so no marker: %q", doc.Content)
	}
}

func TestExtractMetadataAbsent(t *testing.T) {
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Bare</title></head>
<body><article><h1>Bare</h1><p>A page with enough text to extract properly and enough words to pass the body threshold.</p></article></body></html>`

	doc, err := read.Extract("http://example.org/bare", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	b, merr := json.Marshal(doc)
	if merr != nil {
		t.Fatal(merr)
	}
	var m map[string]any
	if uerr := json.Unmarshal(b, &m); uerr != nil {
		t.Fatal(uerr)
	}
	if v, ok := m["published"]; !ok || v != nil {
		t.Fatalf("published must be present and null without metadata, got %v", v)
	}
	if v, ok := m["modified"]; !ok || v != nil {
		t.Fatalf("modified must be present and null without metadata, got %v", v)
	}
}
