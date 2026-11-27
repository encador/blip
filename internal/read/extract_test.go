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

// Cases pinned by review 0052 (task 2 triage).

func TestExtractIDCollisionSuffixing(t *testing.T) {
	// "Service 2" slugs to service-2 naturally; the second "Service"
	// must not collide with it - ids are unique within the run.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Ids</title></head>
<body><article>
<h2>Service</h2><p>First service text with enough words to matter.</p>
<h2>Service 2</h2><p>Second service text with enough words to matter.</p>
<h2>Service</h2><p>Third service text with enough words to matter.</p>
<h2>Details</h2><p>Detail text with enough words to matter here.</p>
</article></body></html>`

	doc, err := read.Extract("http://example.org/ids", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	want := []string{"service", "service-2", "service-3", "details"}
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline has %d entries, want %d", len(doc.Outline), len(want))
	}
	for i, id := range want {
		if doc.Outline[i].ID != id {
			t.Fatalf("outline[%d].ID %q, want %q", i, doc.Outline[i].ID, id)
		}
	}
}

func TestExtractOversizeFirstSectionMarker(t *testing.T) {
	// The preamble plus the first section exceed the cap and more
	// sections follow: the first section is kept whole and the dropped
	// rest is counted in a marker.
	first := strings.Repeat("a", 24900) + " end1"
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Mix</title></head><body><article>" +
		"<p>" + strings.Repeat("i", 200) + "</p>" +
		"<h2>Big</h2><p>" + first + "</p>" +
		"<h2>Tail</h2><p>A short tail section.</p>" +
		"</article></body></html>"

	doc, err := read.Extract("http://example.org/mix", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the page exceeds the cap and must be marked truncated")
	}
	if !strings.Contains(doc.Content, "end1") {
		t.Fatal("the first section must be kept whole")
	}
	if !strings.Contains(doc.Content, "1 sections omitted (") {
		t.Fatalf("the dropped tail section must be counted in a marker: %q", doc.Content)
	}
	if len(doc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want 2", len(doc.Outline))
	}
}

func TestExtractHeadingTitlesParseCorrectly(t *testing.T) {
	// A heading "C#" keeps its hash (a closing ATX sequence needs a
	// preceding space), and a section's title is right even when a
	// blockquoted heading breaks DOM/markdown alignment elsewhere.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Lang</title></head>
<body><article>
<p>Intro text for the page.</p>
<blockquote><h2>Quoted</h2></blockquote>
<h2>C#</h2><p>Language notes with enough words to extract.</p>
</article></body></html>`

	doc, err := read.Extract("http://example.org/lang", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	found := false
	for _, s := range doc.Outline {
		if s.ID == "c" {
			found = true
			if s.Title != "C#" {
				t.Fatalf("the C# heading must keep its hash, title %q", s.Title)
			}
		}
	}
	if !found {
		t.Fatalf("the C# section must exist in the outline: %+v", doc.Outline)
	}
}

func TestExtractCJKSlug(t *testing.T) {
	// CJK letters are letters: unicode.IsLetter, not an ASCII fold.
	page := `<!doctype html><html lang="ja"><head><meta charset="utf-8"><title>JP</title></head>
<body><article><h2>日本語 見出し</h2><p>本文のテキストはここにあります。</p></article></body></html>`

	doc, err := read.Extract("http://example.org/jp", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if len(doc.Outline) == 0 {
		t.Fatal("the heading must produce a section")
	}
	if doc.Outline[0].ID != "日本語-見出し" {
		t.Fatalf("id %q, want the CJK slug 日本語-見出し", doc.Outline[0].ID)
	}
}

func TestExtractHeadinglessOversizePage(t *testing.T) {
	// No headings: no structural boundary exists, and a mid-sentence
	// cut is forbidden, so the body is returned whole and unmarked.
	body := strings.Repeat("w", 30000)
	page := "<!doctype html><html><head><meta charset=\"utf-8\"><title>Plain</title></head><body><article><p>" +
		body + "</p></article></body></html>"

	doc, err := read.Extract("http://example.org/plain", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a headingless page must extract: %v", err)
	}
	if doc.Truncated {
		t.Fatal("nothing was droppable, so the page is not marked truncated")
	}
	if strings.Contains(doc.Content, "omitted") {
		t.Fatalf("no marker without dropped sections: %q", doc.Content)
	}
	if len([]rune(doc.Content)) < 30000 {
		t.Fatal("the body must be returned whole - never a mid-sentence cut")
	}
}

func TestExtractCharsetDefaultUTF8(t *testing.T) {
	// No charset declared anywhere: UTF-8 is the web default and must
	// not be sniffed into a legacy single-byte encoding.
	page := "<!doctype html><html><head><title>Zuri</title></head>" +
		"<body><article><h1>Zuri</h1><p>Zürich ist eine Stadt am Wasser.</p></article></body></html>"

	doc, err := read.Extract("http://example.org/zuri", pageResult(page, "text/html"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if !strings.Contains(doc.Content, "Zürich") {
		t.Fatalf("an undeclared charset must decode as UTF-8, content %q", doc.Content)
	}
}

func TestExtractEmptyMetaContentIgnored(t *testing.T) {
	// An empty meta value is absent, not an empty string - and it does
	// not block a later non-empty tag.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Meta</title>
<meta property="article:published_time" content="">
<meta property="article:published_time" content="2024-05-06">
</head><body><article><h1>Meta</h1><p>Body text with enough words to pass the threshold comfortably.</p></article></body></html>`

	doc, err := read.Extract("http://example.org/meta", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if doc.Published != "2024-05-06" {
		t.Fatalf("published %v, want the later non-empty meta value", doc.Published)
	}
}

func TestExtractNeedsJSPlainTextThreshold(t *testing.T) {
	// The needs_js threshold measures extracted prose, not markdown
	// syntax: a page whose links would inflate the markdown over 500
	// chars, but whose prose is short, still classifies needs_js with
	// a script present.
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><title>Links</title><script src="/app.js"></script></head><body><article>`)
	for i := 0; i < 12; i++ {
		fmt.Fprintf(&b, `<p><a href="http://example.org/very/long/path/segment/%d">link</a> words in a row here.</p>`, i)
	}
	b.WriteString(`</article></body></html>`)

	_, err := read.Extract("http://example.org/links", pageResult(b.String(), "text/html; charset=utf-8"), 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNeedsJS {
		t.Fatalf("code %q, want needs_js: the threshold counts prose, not markdown syntax", rerr.Code)
	}
}

// Cases pinned by review 0054 (task 2 fix triage).

func TestExtractHeadingInlineMarkupStripped(t *testing.T) {
	// A heading carrying an inline link: the title is the plain text,
	// the slug of that text - never the markdown syntax.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Guide</title></head>
<body><article><h2><a href="https://example.org/docs">Docs</a></h2><p>Documentation text with enough words to pass.</p></article></body></html>`

	doc, err := read.Extract("http://example.org/docs", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if len(doc.Outline) == 0 {
		t.Fatal("the heading must produce a section")
	}
	if doc.Outline[0].Title != "Docs" {
		t.Fatalf("title %q, want the plain text Docs", doc.Outline[0].Title)
	}
	if doc.Outline[0].ID != "docs" {
		t.Fatalf("id %q, want the plain-text slug docs", doc.Outline[0].ID)
	}
}

func TestExtractCombiningMarksSlug(t *testing.T) {
	// Combining marks belong to their base letters: नमस्ते slugs as one
	// word, not split at the virama.
	page := `<!doctype html><html lang="hi"><head><meta charset="utf-8"><title>HI</title></head>
<body><article><h2>नमस्ते दुनिया</h2><p>यह एक परीक्षण पृष्ठ है जिसमें पर्याप्त शब्द हैं।</p></article></body></html>`

	doc, err := read.Extract("http://example.org/hi", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if len(doc.Outline) == 0 {
		t.Fatal("the heading must produce a section")
	}
	if doc.Outline[0].ID != "नमस्ते-दुनिया" {
		t.Fatalf("id %q, want नमस्ते-दुनिया (combining marks stay with their base letters)", doc.Outline[0].ID)
	}
}

func TestExtractMetaContentTrimmed(t *testing.T) {
	// A meta value with surrounding whitespace trims to its content.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Trim</title>
<meta property="article:published_time" content="  2024-06-07  ">
</head><body><article><h1>Trim</h1><p>Body text with enough words to pass the threshold comfortably.</p></article></body></html>`

	doc, err := read.Extract("http://example.org/trim", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if doc.Published != "2024-06-07" {
		t.Fatalf("published %v, want the trimmed value 2024-06-07", doc.Published)
	}
}

func TestExtractOversizePreambleOneSection(t *testing.T) {
	// An undroppable oversize preamble with a real section after it:
	// the content comes back whole, truncated is true (the page exceeds
	// the cap and sections exist), and nothing is counted as dropped.
	preamble := strings.Repeat("i", 25000)
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Mix</title></head><body><article>" +
		"<p>" + preamble + "</p>" +
		"<h2>Only</h2><p>short</p>" +
		"</article></body></html>"

	doc, err := read.Extract("http://example.org/pre", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the page exceeds the cap and has sections: truncated is true")
	}
	if strings.Contains(doc.Content, "omitted") {
		t.Fatalf("nothing was dropped, so no marker: %q", doc.Content)
	}
	if !strings.Contains(doc.Content, "## Only") || !strings.Contains(doc.Content, "short") {
		t.Fatal("the section must be present whole")
	}
}

func TestExtractLinkHeavyProsePasses(t *testing.T) {
	// The flip side of the prose threshold: link-heavy prose that is
	// long enough stays a normal document even with a script present.
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><title>Prose</title><script src="/app.js"></script></head><body><article>`)
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, `<p>Sentence number %d carries <a href="http://example.org/very/long/path/segment/%d">a link</a> plus enough plain prose to keep the measure honest here.</p>`, i, i)
	}
	b.WriteString(`</article></body></html>`)

	doc, err := read.Extract("http://example.org/prose", pageResult(b.String(), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("real prose over the threshold is a normal document: %v", err)
	}
	if doc.Truncated {
		t.Fatal("the page is small enough not to truncate")
	}
}

func TestExtractImageOnlyPage(t *testing.T) {
	// A page that is only an image: the extractor yields no text, and
	// empty is the honest answer for a text consumer.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Img</title></head>
<body><article><img src="http://example.org/a.png"></article></body></html>`

	_, err := read.Extract("http://example.org/img", pageResult(page, "text/html; charset=utf-8"), 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeEmpty {
		t.Fatalf("code %q, want empty: no text is extractable from an image-only page", rerr.Code)
	}
}

func TestExtractBaseIsStrippedFinalURL(t *testing.T) {
	// Relative links resolve against the userinfo-stripped FinalURL - a
	// credentialed named URL never leaks into resolved targets.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Rel</title></head>
<body><article><h1>Rel</h1><p><a href="next">Next page</a> plus enough prose around the link to pass the threshold measure.</p></article></body></html>`

	fr := &read.FetchResult{
		FinalURL:    "http://user:pw@example.org/dir/page",
		Status:      200,
		ContentType: "text/html; charset=utf-8",
		Body:        []byte(page),
	}
	doc, err := read.Extract("http://example.org/dir/page", fr, 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if !strings.Contains(doc.Content, "(http://example.org/dir/next)") {
		t.Fatalf("the relative link must resolve against the stripped FinalURL: %q", doc.Content)
	}
	if strings.Contains(doc.Content, "user:pw") {
		t.Fatalf("credentials must never reach content: %q", doc.Content)
	}
}

// Cases pinned by review 0056 (task 2 re-split: heading plain-text
// reduction, complete spec).

func headingPage(title, heading string) string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>` + title +
		`</title></head><body><article><h2>` + heading +
		`</h2><p>Body text with enough words to pass the threshold measure.</p></article></body></html>`
}

func extractHeading(t *testing.T, title, heading string) read.Section {
	t.Helper()
	doc, err := read.Extract("http://example.org/h", pageResult(headingPage(title, heading), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if len(doc.Outline) == 0 {
		t.Fatalf("the heading %q must survive extraction", heading)
	}
	return doc.Outline[0]
}

func TestExtractUnderscoreHeadingKeptLiteral(t *testing.T) {
	// A mid-word underscore is literal text, not an emphasis marker.
	s := extractHeading(t, "Cfg", "config_load options")
	if s.Title != "config_load options" {
		t.Fatalf("title %q, want the literal underscores kept", s.Title)
	}
	if s.ID != "config-load-options" {
		t.Fatalf("id %q, want config-load-options (the slug folds the underscore)", s.ID)
	}
}

func TestExtractLoneAsteriskKeptLiteral(t *testing.T) {
	// A lone * is arithmetic, not emphasis.
	s := extractHeading(t, "Math", "5 * 3 arithmetic")
	if s.Title != "5 * 3 arithmetic" {
		t.Fatalf("title %q, want the lone asterisk kept", s.Title)
	}
	if s.ID != "5-3-arithmetic" {
		t.Fatalf("id %q, want 5-3-arithmetic", s.ID)
	}
}

func TestExtractUnmatchedBacktickKeptLiteral(t *testing.T) {
	// A backtick with no pair is literal text.
	s := extractHeading(t, "Keys", "Press `S to save")
	if s.Title != "Press `S to save" {
		t.Fatalf("title %q, want the unmatched backtick kept", s.Title)
	}
	if s.ID != "press-s-to-save" {
		t.Fatalf("id %q, want press-s-to-save", s.ID)
	}
}

func TestExtractCodeSpanWithBacktick(t *testing.T) {
	// A code span with a doubled delimiter keeps its inner backtick.
	s := extractHeading(t, "Code", "the ``a`b`` flag")
	if s.Title != "the a`b flag" {
		t.Fatalf("title %q, want the code span's text with its backtick", s.Title)
	}
}

func TestExtractLinkDestinationWithParens(t *testing.T) {
	// A destination with balanced parens stays inside the link; the
	// title is the label.
	s := extractHeading(t, "Wiki", `<a href="http://en.wikipedia.org/wiki/Foo_(bar)">Foo (bar)</a>`)
	if s.Title != "Foo (bar)" {
		t.Fatalf("title %q, want the link label Foo (bar)", s.Title)
	}
	if s.ID != "foo-bar" {
		t.Fatalf("id %q, want foo-bar", s.ID)
	}
}

func TestExtractEscapedBracketInLabel(t *testing.T) {
	// An escaped bracket inside a label does not close it.
	s := extractHeading(t, "Esc", `<a href="http://x">a]b</a>`)
	if s.Title != "a]b" {
		t.Fatalf("title %q, want a]b", s.Title)
	}
}

func TestExtractBareMarkSlugFallsBack(t *testing.T) {
	// A heading that is only a combining mark: the slug is empty and
	// the section fallback fires.
	doc, err := read.Extract("http://example.org/m", pageResult(headingPage("Mark", "́"), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if len(doc.Outline) == 0 {
		t.Fatal("the heading must produce a section")
	}
	if doc.Outline[0].ID != "section" {
		t.Fatalf("id %q, want the section fallback", doc.Outline[0].ID)
	}
}

// --- M4: the read views (DESIGN §7 view-payload block, job 0063) ---

func outlineView(t *testing.T, body string, maxChars int) *read.Document {
	t.Helper()
	doc, err := read.ExtractView("http://example.org/page", pageResult(body, "text/html; charset=utf-8"), read.View{Kind: read.ViewOutline}, maxChars)
	if err != nil {
		t.Fatalf("the outline view must succeed on a plain page: %v", err)
	}
	return doc
}

func linksView(t *testing.T, body string, maxChars int) *read.Document {
	t.Helper()
	doc, err := read.ExtractView("http://example.org/page", pageResult(body, "text/html; charset=utf-8"), read.View{Kind: read.ViewLinks}, maxChars)
	if err != nil {
		t.Fatalf("the links view must succeed on a plain page: %v", err)
	}
	return doc
}

func TestExtractOutlineView(t *testing.T) {
	doc := outlineView(t, simplePage, 0)

	if doc.Content != "" {
		t.Fatalf("content %q, want empty for the outline view", doc.Content)
	}
	if len(doc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want 2", len(doc.Outline))
	}
	s0 := doc.Outline[0]
	if s0.ID != "service" || s0.Level != 2 || s0.Title != "Service" || s0.Chars == 0 {
		t.Fatalf("outline[0] is %+v, want id service, level 2, title Service, chars > 0", s0)
	}
	if doc.Sections == nil || len(doc.Sections) != 0 {
		t.Fatalf("sections must be empty for the outline view, got %v", doc.Sections)
	}
	if doc.Links == nil || len(doc.Links) != 0 {
		t.Fatalf("links must be empty for the outline view, got %v", doc.Links)
	}
	if doc.Truncated {
		t.Fatal("a small page must not be truncated")
	}
	if doc.Chars != 0 {
		t.Fatalf("chars %d, want the rune count of the empty content", doc.Chars)
	}
	if doc.Title != "Sample Page" {
		t.Fatalf("title %q, want the page title: views keep the metadata", doc.Title)
	}
}

func TestExtractOutlineViewSmallCap(t *testing.T) {
	// bigPage(8, 300): eight sections of 306 chars each (measured, probe
	// 0065). A 650-char cap keeps two whole entries (612) and drops the
	// trailing six (1836).
	doc := outlineView(t, bigPage(8, 300), 650)

	if len(doc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want 2 under the cap", len(doc.Outline))
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "… 6 sections omitted (") || !strings.HasSuffix(doc.Content, " chars)\n") {
		t.Fatalf("content %q, want the whole-item marker", doc.Content)
	}
	if doc.Outline[0].Chars == 0 || doc.Outline[1].Chars == 0 {
		t.Fatal("kept entries must carry their chars")
	}
}

const linksPage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Links and More</title></head>
<body>
<article>
<h1>Guide</h1>
<p>See the <a href="/docs/intro">introduction</a> first, then the
<a href="http://other.example.org/manual">manual</a> for every detail
about how the service is configured and maintained over time.</p>
</article>
</body>
</html>`

func TestExtractLinksView(t *testing.T) {
	doc := linksView(t, linksPage, 0)

	want := []read.Link{
		{Text: "introduction", URL: "http://example.org/docs/intro"},
		{Text: "manual", URL: "http://other.example.org/manual"},
	}
	if len(doc.Links) != len(want) {
		t.Fatalf("links %v, want exactly %d", doc.Links, len(want))
	}
	for i, w := range want {
		if doc.Links[i] != w {
			t.Fatalf("links[%d] is %+v, want %+v", i, doc.Links[i], w)
		}
	}
	if doc.Content != "" {
		t.Fatalf("content %q, want empty for the links view", doc.Content)
	}
	if len(doc.Outline) != 1 || doc.Outline[0].ID != "guide" {
		t.Fatalf("outline %v, want the populated outline", doc.Outline)
	}
	if doc.Truncated {
		t.Fatal("a small page must not be truncated")
	}
}

const linksFilterPage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Filtering Rules</title></head>
<body>
<article>
<h1>Filter</h1>
<p>Keep <a href="/one">one</a> and skip a <a href="#anchor">fragment</a>,
a <a href="mailto:x@example.org">mail</a> address, and an
<a href="/empty-text">   </a> anchor with no text at all, then close
the paragraph with enough plain words to keep the body healthy.</p>
</article>
</body>
</html>`

func TestExtractLinksFiltering(t *testing.T) {
	doc := linksView(t, linksFilterPage, 0)

	want := []read.Link{{Text: "one", URL: "http://example.org/one"}}
	if len(doc.Links) != 1 || doc.Links[0] != want[0] {
		t.Fatalf("links %v, want exactly the http link with text", doc.Links)
	}
}

const linksNavPage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Main Content Page</title></head>
<body>
<nav><a href="/home">Home</a> <a href="/about">About</a></nav>
<article>
<h1>Main</h1>
<p>The inner <a href="/inner">inner link</a> belongs to the main
content, with surrounding prose long enough that the extraction keeps
the whole paragraph as it stands here.</p>
</article>
<footer><a href="/tos">Terms</a></footer>
</body>
</html>`

func TestExtractLinksMainContentOnly(t *testing.T) {
	doc := linksView(t, linksNavPage, 0)

	want := []read.Link{{Text: "inner link", URL: "http://example.org/inner"}}
	if len(doc.Links) != 1 || doc.Links[0] != want[0] {
		t.Fatalf("links %v, want exactly the main-content link", doc.Links)
	}
}

// linksCapPage: five links, each 20 chars of text over a 22-char URL —
// 42 chars per entry.
const linksCapPage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Cap Test</title></head>
<body>
<article>
<h1>Cap</h1>
<p>Lead in with <a href="/l1">bbbbbbbbbbbbbbbbbbbb</a> plus
<a href="/l2">cccccccccccccccccccc</a> and <a href="/l3">dddddddddddddddddddd</a>
and <a href="/l4">eeeeeeeeeeeeeeeeeeee</a> and <a href="/l5">ffffffffffffffffffff</a>
then close with plain words so the paragraph carries real prose too.</p>
</article>
</body>
</html>`

func TestExtractLinksViewSmallCap(t *testing.T) {
	// 41 chars per link (20 text + 21 url, measured, probe 0065): a
	// 90-char cap keeps two (82) and drops three (123).
	doc := linksView(t, linksCapPage, 90)

	if len(doc.Links) != 2 {
		t.Fatalf("links has %d entries, want 2 under the cap", len(doc.Links))
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "… 3 links omitted (") || !strings.HasSuffix(doc.Content, " chars)\n") {
		t.Fatalf("content %q, want the whole-item marker", doc.Content)
	}
	if doc.Links[0].URL != "http://example.org/l1" || doc.Links[1].URL != "http://example.org/l2" {
		t.Fatalf("links %v, want the leading entries kept", doc.Links)
	}
}

func TestExtractViewTaxonomyFiresFirst(t *testing.T) {
	// The failure taxonomy runs before any view: a needs_js page
	// answers needs_js even under --outline.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>App</title>
<script src="/app.js"></script></head>
<body><div id="root">Loading</div></body></html>`

	_, err := read.ExtractView("http://example.org/app", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewOutline}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNeedsJS {
		t.Fatalf("code %q, want needs_js: the taxonomy fires before the view", rerr.Code)
	}
}

func TestExtractViewDefaultMatchesExtract(t *testing.T) {
	// The default view is Extract byte for byte: no view flag, no
	// behaviour change.
	fr := pageResult(simplePage, "text/html; charset=utf-8")
	viaView, err := read.ExtractView("http://example.org/page", fr, read.View{Kind: read.ViewDefault}, 0)
	if err != nil {
		t.Fatalf("the default view must extract: %v", err)
	}
	plain, err := read.Extract("http://example.org/page", pageResult(simplePage, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extract must succeed: %v", err)
	}
	vb, merr := json.Marshal(viaView)
	if merr != nil {
		t.Fatal(merr)
	}
	pb, merr := json.Marshal(plain)
	if merr != nil {
		t.Fatal(merr)
	}
	if string(vb) != string(pb) {
		t.Fatalf("the default view drifted from Extract:\n%s\n%s", vb, pb)
	}
}

// --- task 1 review pins (job 0066's uncovered cases) ---

func TestExtractOutlineViewFirstItemExceeds(t *testing.T) {
	// The first entry alone exceeds the cap: it is kept whole, the rest
	// dropped with the marker (M3's first-section-exceeds rule).
	doc := outlineView(t, bigPage(3, 3000), 1000)

	if len(doc.Outline) != 1 || doc.Outline[0].ID != "s1" {
		t.Fatalf("outline %v, want only the first section kept whole", doc.Outline)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "… 2 sections omitted (") || !strings.HasSuffix(doc.Content, " chars)\n") {
		t.Fatalf("content %q, want the marker over the two dropped entries", doc.Content)
	}
}

func TestExtractLinksViewFirstItemExceeds(t *testing.T) {
	// 41 chars per link against a 30-char cap: the first link is kept
	// whole, the other four dropped with the marker.
	doc := linksView(t, linksCapPage, 30)

	if len(doc.Links) != 1 || doc.Links[0].URL != "http://example.org/l1" {
		t.Fatalf("links %v, want only the first link kept whole", doc.Links)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "… 4 links omitted (") || !strings.HasSuffix(doc.Content, " chars)\n") {
		t.Fatalf("content %q, want the marker over the four dropped links", doc.Content)
	}
}

func TestExtractLinksViewCapBoundary(t *testing.T) {
	// 41 chars per link: 5×41 = 205 fits exactly, 204 drops the fifth.
	all := linksView(t, linksCapPage, 205)
	if len(all.Links) != 5 || all.Truncated || all.Content != "" {
		t.Fatalf("cap 205 must keep all five links unmarked: %d links, truncated %v, content %q", len(all.Links), all.Truncated, all.Content)
	}

	four := linksView(t, linksCapPage, 204)
	if len(four.Links) != 4 || !four.Truncated {
		t.Fatalf("cap 204 must drop the fifth link: %d links, truncated %v", len(four.Links), four.Truncated)
	}
	if four.Content != "… 1 links omitted (41 chars)\n" {
		t.Fatalf("content %q, want the exact one-link marker", four.Content)
	}
}

func TestExtractLinksBaseStripped(t *testing.T) {
	// A credentialed final URL never leaks into resolved link targets
	// (the --links analogue of the M3 content pin).
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Next</title></head>
<body><article><h1>Next</h1>
<p>Continue with the <a href="next">next page</a> for the rest of the
story, plus enough prose around it to keep the paragraph healthy.</p>
</article></body></html>`
	fr := &read.FetchResult{
		FinalURL:    "http://user:pw@example.org/dir/page",
		Status:      200,
		ContentType: "text/html; charset=utf-8",
		Body:        []byte(page),
	}

	doc, err := read.ExtractView("http://user:pw@example.org/dir/page", fr, read.View{Kind: read.ViewLinks}, 0)
	if err != nil {
		t.Fatalf("the links view must succeed: %v", err)
	}
	if len(doc.Links) != 1 {
		t.Fatalf("links %v, want exactly the one relative link", doc.Links)
	}
	if doc.Links[0].URL != "http://example.org/dir/next" {
		t.Fatalf("url %q, want resolution against the stripped base", doc.Links[0].URL)
	}
	if strings.Contains(doc.Links[0].URL, "user:pw") {
		t.Fatal("a credential must never reach a link target")
	}
}

func TestExtractLinksMultilineAnchorText(t *testing.T) {
	// Anchor text spanning lines collapses to single spaces.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Wrap</title></head>
<body><article><h1>Wrap</h1>
<p>Read the <a href="/x">multi
   line</a> anchor for the details, with enough surrounding prose to
keep the paragraph well above every threshold.</p>
</article></body></html>`

	doc := linksView(t, page, 0)
	if len(doc.Links) != 1 || doc.Links[0].Text != "multi line" {
		t.Fatalf("links %v, want the collapsed anchor text", doc.Links)
	}
}

// --- task 1 accepted-finding pin (review 0066, DECISIONS 2026-11-25) ---

func TestExtractLinksMalformedHrefKept(t *testing.T) {
	// An href that cannot be parsed or resolved is emitted as written,
	// not dropped: a malformed-but-http target is data. (Measured:
	// readability keeps both anchors in the article node with their raw
	// hrefs intact.)
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Sale Week</title></head>
<body><article><h1>Deals</h1>
<p>The <a href="http://example.org/50%-off">sale</a> and the <a href="/deal%2">deal</a> run this week with plenty of prose around them to keep the paragraph healthy for the extractor.</p>
</article></body></html>`

	doc := linksView(t, page, 0)
	want := []read.Link{
		{Text: "sale", URL: "http://example.org/50%-off"},
		{Text: "deal", URL: "/deal%2"},
	}
	if len(doc.Links) != len(want) {
		t.Fatalf("links %v, want both malformed-href anchors kept", doc.Links)
	}
	for i, w := range want {
		if doc.Links[i] != w {
			t.Fatalf("links[%d] is %+v, want %+v", i, doc.Links[i], w)
		}
	}
}

// --- fix review 0068 pins ---

func linksViewBody(t *testing.T, body string) []read.Link {
	t.Helper()
	return linksView(t, body, 0).Links
}

func TestExtractLinksUnparseableFTPDropped(t *testing.T) {
	// An unparseable href with a non-http(s) scheme is skipped, not
	// kept verbatim: the verbatim rule serves http(s) targets and clean
	// relatives only.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>FTP Files</title></head>
<body><article><h1>Files</h1>
<p>See <a href="ftp://example.org/%zz">files</a> for the archive, with
enough surrounding prose to keep the paragraph healthy for extraction.</p>
</article></body></html>`

	if links := linksViewBody(t, page); len(links) != 0 {
		t.Fatalf("links %v, want the unparseable ftp anchor dropped", links)
	}
}

func TestExtractLinksControlByteSchemeDropped(t *testing.T) {
	// java&#x09;script: decodes to a tab inside the scheme; browsers
	// strip tab/newline within URLs, so this is a live javascript:
	// target, never data. A control byte before the scheme terminator
	// is a smuggle or corruption marker: dropped.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Tricky</title></head>
<body><article><h1>Tricky</h1>
<p>Click <a href="java&#x09;script:alert(1)">here</a> for the demo, plus
enough surrounding prose to keep the paragraph healthy for extraction.</p>
</article></body></html>`

	if links := linksViewBody(t, page); len(links) != 0 {
		t.Fatalf("links %v, want the control-byte javascript anchor dropped", links)
	}
}

func TestExtractLinksInArticleNavKept(t *testing.T) {
	// A nav inside the article is content by definition (readability
	// removes footer/aside, not nav): its anchors are kept.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Menu Test</title></head>
<body><article><h1>Menus</h1>
<nav><a href="/x">Menu</a></nav>
<p>Follow the menu above for navigation, with enough surrounding prose
to keep the paragraph healthy for the extraction pipeline.</p>
</article></body></html>`

	want := []read.Link{{Text: "Menu", URL: "http://example.org/x"}}
	if links := linksViewBody(t, page); len(links) != 1 || links[0] != want[0] {
		t.Fatalf("links %v, want the in-article nav anchor kept", links)
	}
}

func TestExtractLinksInArticleAsideDropped(t *testing.T) {
	// readability removes aside (and footer) from the article: their
	// anchors never reach the links view.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Aside Test</title></head>
<body><article><h1>Sides</h1>
<aside><a href="/side">Side</a></aside>
<p>The aside is stripped by the extractor, with enough surrounding
prose to keep the paragraph healthy for the extraction pipeline.</p>
</article></body></html>`

	if links := linksViewBody(t, page); len(links) != 0 {
		t.Fatalf("links %v, want the in-article aside anchor dropped", links)
	}
}

func TestExtractLinksUppercaseSchemeKeptAsWritten(t *testing.T) {
	// The verbatim path case-folds the scheme check only: an
	// unparseable HTTP href is kept exactly as written.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Case Test</title></head>
<body><article><h1>Cases</h1>
<p>The <a href="HTTP://example.org/50%-off">sale</a> runs this week,
with enough surrounding prose to keep the paragraph healthy.</p>
</article></body></html>`

	want := []read.Link{{Text: "sale", URL: "HTTP://example.org/50%-off"}}
	if links := linksViewBody(t, page); len(links) != 1 || links[0] != want[0] {
		t.Fatalf("links %v, want the uppercase-scheme anchor kept as written", links)
	}
}

// --- fix review 0070 pins ---

func TestExtractLinksLeadingControlByteDropped(t *testing.T) {
	// A control byte before the scheme terminator: smuggle or
	// corruption, dropped even though the scheme behind it is
	// javascript either way.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Lead</title></head>
<body><article><h1>Lead</h1>
<p>Click <a href="&#1;javascript:alert(1)">here</a> for the demo, plus
enough surrounding prose to keep the paragraph healthy for extraction.</p>
</article></body></html>`

	if links := linksViewBody(t, page); len(links) != 0 {
		t.Fatalf("links %v, want the leading-control-byte anchor dropped", links)
	}
}

func TestExtractLinksTabInHTTPSchemeKeptAsWritten(t *testing.T) {
	// A tab inside an http scheme classifies as http (browsers strip
	// it) and is kept exactly as written, tab included.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Tab HTTP</title></head>
<body><article><h1>Tab HTTP</h1>
<p>The <a href="ht&#9;tp://example.org/50%-off">sale</a> runs this
week, with enough surrounding prose to keep the paragraph healthy.</p>
</article></body></html>`

	want := []read.Link{{Text: "sale", URL: "ht\ttp://example.org/50%-off"}}
	if links := linksViewBody(t, page); len(links) != 1 || links[0] != want[0] {
		t.Fatalf("links %v, want the tab-scheme anchor kept as written", links)
	}
}

func TestExtractLinksLFInMalformedRelativeKept(t *testing.T) {
	// Tab/LF/CR are not "other" controls: a malformed relative href
	// carrying one is data, kept as written.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>LF Deal</title></head>
<body><article><h1>LF Deal</h1>
<p>The <a href="/deal%2&#10;x">deal</a> runs this week, with enough
surrounding prose to keep the paragraph healthy.</p>
</article></body></html>`

	want := []read.Link{{Text: "deal", URL: "/deal%2\nx"}}
	if links := linksViewBody(t, page); len(links) != 1 || links[0] != want[0] {
		t.Fatalf("links %v, want the malformed relative kept as written", links)
	}
}

func TestExtractLinksControlByteAfterSchemeKept(t *testing.T) {
	// A control byte after the scheme terminator does not smuggle a
	// scheme: an http target is kept as written, byte included.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>After</title></head>
<body><article><h1>After</h1>
<p>The <a href="http://example.org/50%-off&#1;">sale</a> runs this
week, with enough surrounding prose to keep the paragraph healthy.</p>
</article></body></html>`

	want := []read.Link{{Text: "sale", URL: "http://example.org/50%-off\x01"}}
	if links := linksViewBody(t, page); len(links) != 1 || links[0] != want[0] {
		t.Fatalf("links %v, want the control-after-scheme anchor kept as written", links)
	}
}

func TestExtractLinksControlByteInParseableFragment(t *testing.T) {
	// The control-byte rule is a verbatim-path rule: a parseable href
	// with a control byte in the fragment resolves and is emitted as
	// the valid escaped URL.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Frag</title></head>
<body><article><h1>Frag</h1>
<p>Jump to <a href="/one#&#1;">one</a> for the details, with enough
surrounding prose to keep the paragraph healthy.</p>
</article></body></html>`

	links := linksViewBody(t, page)
	if len(links) != 1 {
		t.Fatalf("links %v, want the parseable fragment link kept", links)
	}
	if links[0].URL != "http://example.org/one#%01" {
		t.Fatalf("url %q, want the escaped fragment", links[0].URL)
	}
}

// --- comment-fix review 0072 pins (rule compositions) ---

func TestExtractLinksControlByteInMalformedRelativeDropped(t *testing.T) {
	// A scheme-less href with a non-tab/LF/CR control byte: smuggle or
	// corruption, dropped — unlike the LF pin, which is kept.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Ctrl Deal</title></head>
<body><article><h1>Ctrl Deal</h1>
<p>The <a href="/deal%2&#1;">deal</a> runs this week, with enough
surrounding prose to keep the paragraph healthy.</p>
</article></body></html>`

	if links := linksViewBody(t, page); len(links) != 0 {
		t.Fatalf("links %v, want the control-bearing relative dropped", links)
	}
}

func TestExtractLinksUppercaseSchemeWithControlKept(t *testing.T) {
	// Uppercase HTTP and a control byte after the terminator: kept as
	// written, both pinned rules composed.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Both</title></head>
<body><article><h1>Both</h1>
<p>The <a href="HTTP://example.org/50%-off&#1;">sale</a> runs this
week, with enough surrounding prose to keep the paragraph healthy.</p>
</article></body></html>`

	want := []read.Link{{Text: "sale", URL: "HTTP://example.org/50%-off\x01"}}
	if links := linksViewBody(t, page); len(links) != 1 || links[0] != want[0] {
		t.Fatalf("links %v, want the anchor kept as written", links)
	}
}

func TestExtractLinksLeadingTabHTTPResolves(t *testing.T) {
	// A leading tab is padding around a valid http href: the parseable
	// path trims it and resolves normally.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Pad</title></head>
<body><article><h1>Pad</h1>
<p>The <a href="&#9;http://example.org/50%-off">sale</a> runs this
week, with enough surrounding prose to keep the paragraph healthy.</p>
</article></body></html>`

	want := []read.Link{{Text: "sale", URL: "http://example.org/50%-off"}}
	if links := linksViewBody(t, page); len(links) != 1 || links[0] != want[0] {
		t.Fatalf("links %v, want the padded href resolved clean", links)
	}
}

func TestExtractLinksTabSchemeWithControlKept(t *testing.T) {
	// A tab inside the scheme and a control byte after the terminator:
	// classification strips the tab, the http scheme decides alone, and
	// the link is kept as written with both bytes.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Two Bytes</title></head>
<body><article><h1>Two Bytes</h1>
<p>The <a href="ht&#9;tp://example.org/x&#1;">sale</a> runs this week,
with enough surrounding prose to keep the paragraph healthy.</p>
</article></body></html>`

	want := []read.Link{{Text: "sale", URL: "ht\ttp://example.org/x\x01"}}
	if links := linksViewBody(t, page); len(links) != 1 || links[0] != want[0] {
		t.Fatalf("links %v, want the anchor kept as written with both bytes", links)
	}
}

// --- M4 task 2: --section and --for (job 0063) ---

func sectionView(t *testing.T, body string, args []string, maxChars int) *read.Document {
	t.Helper()
	doc, err := read.ExtractView("http://example.org/page", pageResult(body, "text/html; charset=utf-8"), read.View{Kind: read.ViewSection, Sections: args}, maxChars)
	if err != nil {
		t.Fatalf("the section view must succeed on a plain page: %v", err)
	}
	return doc
}

func forView(t *testing.T, body, query string, maxChars int) *read.Document {
	t.Helper()
	doc, err := read.ExtractView("http://example.org/page", pageResult(body, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: query}, maxChars)
	if err != nil {
		t.Fatalf("the for view must succeed on a plain page: %v", err)
	}
	return doc
}

// sectionPage: ids in order are service, setup, service-2,
// service-2-2 (the "service-2" title collides with the suffixed
// duplicate), using-service, using-service-2.
const sectionPage = `<!doctype html>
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
</html>`

func TestExtractSectionByID(t *testing.T) {
	doc := sectionView(t, sectionPage, []string{"service"}, 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "service" {
		t.Fatalf("sections %v, want the service entry", doc.Sections)
	}
	if !strings.HasPrefix(doc.Content, "## Service\n") {
		t.Fatalf("content %q, want the section's own heading line first", doc.Content)
	}
	if !strings.Contains(doc.Content, "handles requests") {
		t.Fatalf("content %q, want the first service section's prose", doc.Content)
	}
	if strings.Contains(doc.Content, "second service section") {
		t.Fatalf("content %q, must not carry the duplicate section", doc.Content)
	}
	if doc.Truncated {
		t.Fatal("a single small section must not be truncated")
	}
}

func TestExtractSectionByTitle(t *testing.T) {
	// "Setup" is not an id (ids are lowercased slugs); it matches the
	// heading text.
	doc := sectionView(t, sectionPage, []string{"Setup"}, 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "setup" {
		t.Fatalf("sections %v, want the setup entry", doc.Sections)
	}
	if !strings.Contains(doc.Content, "follow the steps") {
		t.Fatalf("content %q, want the setup section's prose", doc.Content)
	}
}

func TestExtractSectionIDWinsOverTitleCollision(t *testing.T) {
	// "service-2" is the id of the duplicated Service section and also
	// the literal title of another section: the id address wins.
	doc := sectionView(t, sectionPage, []string{"service-2"}, 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "service-2" {
		t.Fatalf("sections %v, want the id match", doc.Sections)
	}
	if !strings.Contains(doc.Content, "second service section") {
		t.Fatalf("content %q, want the duplicated section's prose", doc.Content)
	}
	if strings.Contains(doc.Content, "literally titled") {
		t.Fatalf("content %q, the title collision must not win", doc.Content)
	}
}

func TestExtractSectionDuplicateTitlesFirstMatch(t *testing.T) {
	// "Using Service" matches two sections by title; the first in
	// document order wins.
	doc := sectionView(t, sectionPage, []string{"Using Service"}, 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "using-service" {
		t.Fatalf("sections %v, want the first duplicate by title", doc.Sections)
	}
	if !strings.Contains(doc.Content, "First using-service") {
		t.Fatalf("content %q, want the first match's prose", doc.Content)
	}
}

func TestExtractSectionDocumentOrder(t *testing.T) {
	// Argument order is irrelevant: matched sections come back in
	// document order.
	doc := sectionView(t, sectionPage, []string{"setup", "service"}, 0)

	if len(doc.Sections) != 2 {
		t.Fatalf("sections %v, want both matches", doc.Sections)
	}
	if doc.Sections[0].ID != "service" || doc.Sections[1].ID != "setup" {
		t.Fatalf("sections %v, want document order service then setup", doc.Sections)
	}
	if !strings.HasPrefix(doc.Content, "## Service\n") || !strings.Contains(doc.Content, "follow the steps") {
		t.Fatalf("content %q, want both sections in document order", doc.Content)
	}
}

func TestExtractSectionMissingAmongSeveral(t *testing.T) {
	// All-or-nothing: one unmatched value fails the URL and the
	// message names every missing one.
	_, err := read.ExtractView("http://example.org/page", pageResult(sectionPage, "text/html; charset=utf-8"), read.View{Kind: read.ViewSection, Sections: []string{"service", "nope", "gone-forever"}}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoSection {
		t.Fatalf("code %q, want no_section", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "nope") || !strings.Contains(rerr.Message, "gone-forever") {
		t.Fatalf("message %q, want every missing value named", rerr.Message)
	}
}

func TestExtractSectionMissingSingle(t *testing.T) {
	_, err := read.ExtractView("http://example.org/page", pageResult(sectionPage, "text/html; charset=utf-8"), read.View{Kind: read.ViewSection, Sections: []string{"missing-section"}}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoSection {
		t.Fatalf("code %q, want no_section", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "missing-section") {
		t.Fatalf("message %q, want the missing value named", rerr.Message)
	}
}

func TestExtractSectionSmallCap(t *testing.T) {
	// The cap drops whole matched sections from the end: service stays
	// (~90 chars), setup is dropped with the marker.
	doc := sectionView(t, sectionPage, []string{"setup", "service"}, 120)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "service" {
		t.Fatalf("sections %v, want only the first match under the cap", doc.Sections)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "## Service\n") || !strings.HasSuffix(doc.Content, " chars)\n") {
		t.Fatalf("content %q, want the kept section and the marker", doc.Content)
	}
	if !strings.Contains(doc.Content, "1 sections omitted (") {
		t.Fatalf("content %q, want the one-dropped marker", doc.Content)
	}
}

// forRankPage: three sections, one paragraph each — three chunks, and
// the containers section is the only one the query can score.
const forRankPage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Systems Overview</title></head>
<body>
<article>
<h2>Containers</h2>
<p>Containers bundle an application with its libraries and runtime into a single image that runs on any host with the engine installed and configured.</p>
<h2>Cooking</h2>
<p>Cooking pasta needs salted water at a rolling boil and timing measured to the second for the best result.</p>
<h2>Gardening</h2>
<p>Spring gardening means turning the soil early and planting seeds only after the last frost has passed the region.</p>
</article>
</body>
</html>`

// forTiesPage: two chunks with the same rune length and one alpha term
// each — an exact BM25 tie — plus a zero-score third.
const forTiesPage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Ties</title></head><body><article>
<h2>First</h2><p>Alpha appears here once in the prose of the first section.</p>
<h2>Second</h2><p>Alpha appears again here once more in the second section.</p>
<h2>Third</h2><p>No relevant term lives in this section at all today.</p>
</article></body></html>`

func TestExtractForRanking(t *testing.T) {
	doc := forView(t, forRankPage, "containers image engine", 0)

	if len(doc.Sections) != 1 {
		t.Fatalf("sections %v, want only the matching passage", doc.Sections)
	}
	s0 := doc.Sections[0]
	if s0.ID != "containers" || s0.Level != 2 || s0.Title != "Containers" || s0.Chars == 0 {
		t.Fatalf("sections[0] is %+v, want the containers passage entry with parent metadata", s0)
	}
	if !strings.HasPrefix(doc.Content, "## Containers\n") {
		t.Fatalf("content %q, want the top passage under its parent heading line", doc.Content)
	}
	if !strings.Contains(doc.Content, "bundle an application") {
		t.Fatalf("content %q, want the containers passage prose", doc.Content)
	}
	if doc.Truncated {
		t.Fatal("a small page must not be truncated")
	}
}

func TestExtractForDeterminism(t *testing.T) {
	a := forView(t, forRankPage, "containers image engine", 0)
	b := forView(t, forRankPage, "containers image engine", 0)

	ab, merr := json.Marshal(a)
	if merr != nil {
		t.Fatal(merr)
	}
	bb, merr := json.Marshal(b)
	if merr != nil {
		t.Fatal(merr)
	}
	if string(ab) != string(bb) {
		t.Fatalf("two identical runs differ:\n%s\n%s", ab, bb)
	}
}

func TestExtractForTiesByDocumentOrder(t *testing.T) {
	doc := forView(t, forTiesPage, "alpha", 0)

	if len(doc.Sections) != 2 {
		t.Fatalf("sections %v, want both matching passages", doc.Sections)
	}
	if doc.Sections[0].ID != "first" || doc.Sections[1].ID != "second" {
		t.Fatalf("sections %v, want the tied pair in document order", doc.Sections)
	}
}

func TestExtractForChunking(t *testing.T) {
	// Three ~400-char paragraphs in one section: greedy chunking packs
	// the first two into one ≤900 passage; a query hitting only the
	// first paragraph's sentinel returns both.
	p1 := "The sentinel-one paragraph opens the section with " + strings.Repeat("filler-text ", 30) + "and ends here."
	p2 := "The second paragraph carries " + strings.Repeat("other-text ", 30) + "inside the same section."
	p3 := "The third paragraph holds " + strings.Repeat("third-text ", 30) + "and closes the page."
	page := `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Chunking</title></head><body><article>
<h2>Long</h2>
<p>` + p1 + `</p>
<p>` + p2 + `</p>
<p>` + p3 + `</p>
</article></body></html>`

	doc := forView(t, page, "sentinel-one", 0)

	if len(doc.Sections) != 1 {
		t.Fatalf("sections %v, want the packed passage as the only match", doc.Sections)
	}
	if !strings.Contains(doc.Content, "sentinel-one") || !strings.Contains(doc.Content, "second paragraph carries") {
		t.Fatalf("content %q, want both packed paragraphs in one passage", doc.Content)
	}
	if strings.Contains(doc.Content, "third paragraph holds") {
		t.Fatalf("content %q, the third paragraph is its own chunk and did not match", doc.Content)
	}
}

func TestExtractForOversizeParagraphWhole(t *testing.T) {
	// A single paragraph over 900 chars is one chunk, never split
	// mid-paragraph.
	long := "The oversize paragraph begins with " + strings.Repeat("wall-text ", 160) + "and never splits."
	page := `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Oversize</title></head><body><article>
<h2>Wall</h2>
<p>` + long + `</p>
</article></body></html>`

	doc := forView(t, page, "oversize", 0)

	if len(doc.Sections) != 1 || doc.Sections[0].Chars <= 900 {
		t.Fatalf("sections %v, want one whole passage over 900 chars", doc.Sections)
	}
}

func TestExtractForPreambleRankable(t *testing.T) {
	// The pre-heading preamble is a heading-less chunk: rankable, with
	// an empty parent and no heading line in the content.
	page := `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Quokkas</title></head><body><article>
<p>The preamble paragraph mentions quokkas uniquely before any heading exists in this document at all.</p>
<h2>Later</h2><p>The later section talks about something entirely different from the start.</p>
</article></body></html>`

	doc := forView(t, page, "quokkas", 0)

	if len(doc.Sections) < 1 || doc.Sections[0].ID != "" || doc.Sections[0].Title != "" || doc.Sections[0].Level != 0 {
		t.Fatalf("sections %v, want the preamble passage with an empty parent", doc.Sections)
	}
	if !strings.Contains(doc.Content, "quokkas") {
		t.Fatalf("content %q, want the preamble passage", doc.Content)
	}
	if strings.Contains(doc.Content, "##") {
		t.Fatalf("content %q, a heading-less passage carries no heading line", doc.Content)
	}
}

func TestExtractForFewerThanThree(t *testing.T) {
	page := `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Two Only</title></head><body><article>
<h2>Alpha</h2><p>The alpha section mentions apples once in its prose.</p>
<h2>Beta</h2><p>The beta section mentions bread once in its prose.</p>
</article></body></html>`

	doc := forView(t, page, "apples bread", 0)

	if len(doc.Sections) != 2 {
		t.Fatalf("sections %v, want both passages of a two-chunk page", doc.Sections)
	}
}

func TestExtractForNoMatch(t *testing.T) {
	// Every chunk scores zero: no results, per search's precedent —
	// never passages that only look ranked.
	_, err := read.ExtractView("http://example.org/page", pageResult(forRankPage, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "xyzzy-unheard-of"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "xyzzy-unheard-of") {
		t.Fatalf("message %q, want the query named", rerr.Message)
	}
}

func TestExtractForSmallCap(t *testing.T) {
	// The cap drops whole passages from the rank tail with the marker.
	// Two tied 68-rune passages against a 120-char cap: one kept, one
	// dropped.
	doc := forView(t, forTiesPage, "alpha", 120)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "first" {
		t.Fatalf("sections %v, want only the top passage under the cap", doc.Sections)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "## First") || !strings.Contains(doc.Content, "1 passages omitted (") {
		t.Fatalf("content %q, want the top passage and the marker", doc.Content)
	}
}

// --- task 2 review 0075 pins (accepted findings + uncovered cases) ---

func TestExtractForFenceNeverSplit(t *testing.T) {
	// A fenced code block is one atomic unit, never split at the blank
	// line inside it (M3's splitSections tracks fences; splitParagraphs
	// must too). The fence is deliberately oversize so greedy packing
	// cannot paper over the split: a mid-fence cut would strand the
	// sentinel half with an unbalanced fence.
	first := "first-half " + strings.Repeat("aaa ", 150)
	second := "sentinelword second-half " + strings.Repeat("bbb ", 150)
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Fences</title></head><body><article>
<h2>Code</h2>
<pre><code>` + first + `

` + second + `</code></pre>
<p>Prose after the block closes the section with ordinary words here.</p>
</article></body></html>`

	doc := forView(t, page, "sentinelword", 0)

	if len(doc.Sections) != 1 {
		t.Fatalf("sections %v, want the one matching passage", doc.Sections)
	}
	if !strings.Contains(doc.Content, "first-half") || !strings.Contains(doc.Content, "second-half") {
		t.Fatalf("content %q, want the whole fence in one passage", doc.Content)
	}
	if strings.Count(doc.Content, "```") != 2 {
		t.Fatalf("content %q, want a balanced fence", doc.Content)
	}
}

func TestExtractForPreamblePacks(t *testing.T) {
	// The preamble packs at paragraph boundaries like any section:
	// two ~380-rune paragraphs become one passage, the third its own.
	p1 := "The sentinel-one paragraph opens with " + strings.Repeat("filler-text ", 30) + "and ends here."
	p2 := "The second paragraph carries " + strings.Repeat("other-text ", 30) + "inside the preamble."
	p3 := "The third paragraph holds " + strings.Repeat("third-text ", 30) + "and closes the preamble."
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Long Preambles</title></head><body><article>
<p>` + p1 + `</p>
<p>` + p2 + `</p>
<p>` + p3 + `</p>
<h2>Later</h2><p>The later section talks about something entirely different from the start.</p>
</article></body></html>`

	doc := forView(t, page, "sentinel-one", 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "" {
		t.Fatalf("sections %v, want the packed preamble passage", doc.Sections)
	}
	if !strings.Contains(doc.Content, "second paragraph carries") {
		t.Fatalf("content %q, want the second paragraph packed with the first", doc.Content)
	}
	if strings.Contains(doc.Content, "third paragraph holds") {
		t.Fatalf("content %q, the third paragraph is its own passage and did not match", doc.Content)
	}
}

func TestExtractSectionCapChargesJoins(t *testing.T) {
	// The cap measures the joined content (M3's assemble rule): 90+79
	// weights fit 170, but the join is 171 — the second match drops.
	doc := sectionView(t, sectionPage, []string{"setup", "service"}, 170)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "service" {
		t.Fatalf("sections %v, want the second match dropped over the join", doc.Sections)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired over the join; truncated must be true")
	}
	if !strings.Contains(doc.Content, "… 1 sections omitted (79 chars)") {
		t.Fatalf("content %q, want the exact one-section marker", doc.Content)
	}
}

func TestExtractSectionFirstItemExceeds(t *testing.T) {
	// The first match alone exceeds the cap: kept whole, the rest
	// dropped with the marker (M3's first-section-exceeds rule).
	doc := sectionView(t, sectionPage, []string{"setup", "service"}, 50)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "service" {
		t.Fatalf("sections %v, want the first match kept whole", doc.Sections)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if !strings.Contains(doc.Content, "… 1 sections omitted (79 chars)") {
		t.Fatalf("content %q, want the marker over the dropped match", doc.Content)
	}
}

func TestExtractSectionRepeatedValueOnce(t *testing.T) {
	// A repeated value names the same section: one entry, the chunk
	// emitted once.
	doc := sectionView(t, sectionPage, []string{"service", "service"}, 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "service" {
		t.Fatalf("sections %v, want the one section once", doc.Sections)
	}
	if strings.Count(doc.Content, "handles requests") != 1 {
		t.Fatalf("content %q, want the chunk emitted once", doc.Content)
	}
}

func TestExtractForUppercaseQuery(t *testing.T) {
	// Terms are lowercased: an uppercase query ranks the same.
	doc := forView(t, forRankPage, "CONTAINERS IMAGE ENGINE", 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "containers" {
		t.Fatalf("sections %v, want the same ranking as the lowercase query", doc.Sections)
	}
}

func TestExtractSectionMarkupTitleMatches(t *testing.T) {
	// A heading carrying inline markup matches by its plain text.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Marked</title></head><body><article>
<h2><a href="http://example.org/x">Docs</a></h2>
<p>The docs section prose fills the page with ordinary words here.</p>
</article></body></html>`

	doc := sectionView(t, page, []string{"Docs"}, 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "docs" {
		t.Fatalf("sections %v, want the plain-text title match", doc.Sections)
	}
}

func TestExtractForQueryWithNoTerms(t *testing.T) {
	// A query that tokenizes to nothing matches nothing: no_match
	// naming the query.
	_, err := read.ExtractView("http://example.org/page", pageResult(forRankPage, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "!!!"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "!!!") {
		t.Fatalf("message %q, want the query named", rerr.Message)
	}
}

func TestExtractForHeadingOnlySectionRankable(t *testing.T) {
	// A section whose chunk is only its heading is still a passage:
	// a query naming it finds it, not no_match.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Empty Sections</title></head><body><article>
<h2>Notes</h2>
<h3>Sub Item</h3><p>The sub item prose fills this section instead of the bare one.</p>
</article></body></html>`

	doc := forView(t, page, "notes", 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "notes" {
		t.Fatalf("sections %v, want the heading-only passage", doc.Sections)
	}
	if !strings.Contains(doc.Content, "## Notes") {
		t.Fatalf("content %q, want the heading-only passage content", doc.Content)
	}
}

func TestExtractForLinkTargetsNeverScore(t *testing.T) {
	// Ranking text is the passage's plain text: link labels score,
	// link destinations never (M3's plainBody precedent).
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Link Scoring</title></head><body><article>
<h2>Guide</h2>
<p>Read the <a href="http://example.org/zebra-target">label text</a> for
details, with enough surrounding prose to keep the paragraph healthy.</p>
</article></body></html>`

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match: a link destination is not prose", rerr.Code)
	}

	doc := forView(t, page, "label", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "guide" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}
}

// --- fix review 0077 pins (follow-ons of the ranking-text rule) ---

func TestExtractForPlainLengthParity(t *testing.T) {
	// The BM25 length unit is the plain text: two passages with
	// identical prose and labels, differing only in link destination
	// length, tie — document order decides.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Parity</title></head><body><article>
<h2>First</h2><p>The shared prose mentions widgets once with a <a href="http://a.io/xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx">link</a> inside it here.</p>
<h2>Second</h2><p>The shared prose mentions widgets once with a <a href="http://a.io/x">link</a> inside it here.</p>
</article></body></html>`

	doc := forView(t, page, "widgets", 0)

	if len(doc.Sections) != 2 {
		t.Fatalf("sections %v, want both matching passages", doc.Sections)
	}
	if doc.Sections[0].ID != "first" || doc.Sections[1].ID != "second" {
		t.Fatalf("sections %v, want the exact tie resolved by document order", doc.Sections)
	}
}

func TestExtractForParenDestinationStripped(t *testing.T) {
	// A parened destination never scores: html2md renders the parens
	// percent-encoded, and the strip removes the destination whole —
	// nothing after it leaks into the ranking tokens.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Parens</title></head><body><article>
<h2>Paren Links</h2>
<p>Read the <a href="https://a.io/Foo_(bar)/zebra">label text</a> with
prose around it to keep the paragraph healthy and long enough.</p>
</article></body></html>`

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match: nothing after a parened destination scores", rerr.Code)
	}

	doc := forView(t, page, "label", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "paren-links" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}
}

func TestExtractForCodeTextScores(t *testing.T) {
	// Text inside a fenced code block is content: call syntax with a
	// ](- shape like handlers[i](request) is not a link target, and
	// its tokens score.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Handlers</title></head><body><article>
<h2>Call Syntax</h2>
<pre><code>handlers[i](request)</code></pre>
<p>Prose about the handler dispatch call follows the block here.</p>
</article></body></html>`

	doc := forView(t, page, "request", 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "call-syntax" {
		t.Fatalf("sections %v, want the code-text match", doc.Sections)
	}
	if !strings.Contains(doc.Content, "handlers[i](request)") {
		t.Fatalf("content %q, want the call syntax in the passage", doc.Content)
	}
}

func TestExtractForJoinChargeBoundary(t *testing.T) {
	// The --for cap charges the joins: two 68-rune passages joined are
	// 139 runes — 139 keeps both unmarked, 138 drops the second.
	all := forView(t, forTiesPage, "alpha", 139)
	if len(all.Sections) != 2 || all.Truncated {
		t.Fatalf("cap 139 must keep both passages unmarked: %v, truncated %v", all.Sections, all.Truncated)
	}

	one := forView(t, forTiesPage, "alpha", 138)
	if len(one.Sections) != 1 || one.Sections[0].ID != "first" {
		t.Fatalf("sections %v, want only the top passage at cap 138", one.Sections)
	}
	if !one.Truncated || !strings.Contains(one.Content, "… 1 passages omitted (68 chars)") {
		t.Fatalf("content %q, truncated %v, want the exact one-passage marker", one.Content, one.Truncated)
	}
}

func TestExtractForOversizeParagraphNotJoined(t *testing.T) {
	// An oversize paragraph stays alone: the short paragraph after it
	// packs with the heading, never with the wall.
	wall := "The wall paragraph runs on with " + strings.Repeat("aaa ", 240) + "before it ends."
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Walls</title></head><body><article>
<h2>Wall</h2>
<p>` + wall + `</p>
<p>The tail-word paragraph closes the section briefly.</p>
</article></body></html>`

	doc := forView(t, page, "tail-word", 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "wall" {
		t.Fatalf("sections %v, want the short passage", doc.Sections)
	}
	if !strings.Contains(doc.Content, "tail-word") {
		t.Fatalf("content %q, want the short paragraph", doc.Content)
	}
	if strings.Contains(doc.Content, "wall paragraph runs") {
		t.Fatalf("content %q, the oversize paragraph must not join it", doc.Content)
	}
}

func TestExtractForPreambleFenceAtomic(t *testing.T) {
	// An oversize fenced block in the preamble is one heading-less
	// passage, balanced, never split at its inner blank line.
	first := "FIRSTHALF " + strings.Repeat("aaa ", 180)
	second := "sentinelword SECONDHALF " + strings.Repeat("bbb ", 180)
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Pre Fences</title></head><body><article>
<pre><code>` + first + `

` + second + `</code></pre>
<h2>Later</h2><p>The later section talks about something entirely different from the start.</p>
</article></body></html>`

	doc := forView(t, page, "sentinelword", 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "" {
		t.Fatalf("sections %v, want the one heading-less passage", doc.Sections)
	}
	if !strings.Contains(doc.Content, "FIRSTHALF") || !strings.Contains(doc.Content, "SECONDHALF") {
		t.Fatalf("content %q, want the whole fence in one passage", doc.Content)
	}
	if strings.Count(doc.Content, "```") != 2 {
		t.Fatalf("content %q, want a balanced fence", doc.Content)
	}
}

func TestExtractForLongFenceAtomic(t *testing.T) {
	// A code block containing ``` renders behind a four-backtick
	// fence: the inner ``` must not end the block, and the passage
	// stays whole.
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Nested</title></head><body><article>\n" +
		"<h2>Nested</h2>\n" +
		"<pre><code>inner line with backticks:\n```\nsentinelword after inner fence\n</code></pre>\n" +
		"<p>Prose closes the section with ordinary words here.</p>\n" +
		"</article></body></html>"

	doc := forView(t, page, "sentinelword", 0)

	if len(doc.Sections) != 1 {
		t.Fatalf("sections %v, want the one matching passage", doc.Sections)
	}
	if !strings.Contains(doc.Content, "inner line with backticks") {
		t.Fatalf("content %q, want the whole fenced block — the inner ``` must not end it", doc.Content)
	}
	if !strings.Contains(doc.Content, "sentinelword after inner fence") {
		t.Fatalf("content %q, want the sentinel line", doc.Content)
	}
}

func TestExtractSectionHeadingOnly(t *testing.T) {
	// --section on a heading-only section: the entry and its bare
	// heading content.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Empty Sections</title></head><body><article>
<h2>Notes</h2>
<h2>Other</h2><p>The other section has prose and the page stays healthy.</p>
</article></body></html>`

	doc := sectionView(t, page, []string{"notes"}, 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "notes" {
		t.Fatalf("sections %v, want the heading-only entry", doc.Sections)
	}
	if doc.Content != "## Notes\n" {
		t.Fatalf("content %q, want the bare heading content", doc.Content)
	}
}

// --- re-split: the complete ranking-text grammar (review 0079) ---

func TestExtractForInlineCodeSpansScore(t *testing.T) {
	// Inline code is code: a ](- shape inside backticks is not a link
	// target, and its tokens score.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Span Syntax</title></head><body><article>
<h2>Spans</h2>
<p>Register with <code>handlers[i](request)</code> before use, with
enough surrounding prose to keep the paragraph healthy here.</p>
</article></body></html>`

	doc := forView(t, page, "request", 0)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "spans" {
		t.Fatalf("sections %v, want the inline-code match", doc.Sections)
	}
	if !strings.Contains(doc.Content, "handlers[i](request)") {
		t.Fatalf("content %q, want the span in the passage", doc.Content)
	}
}

func TestExtractForLongFenceWithBlankLineAtomic(t *testing.T) {
	// A four-backtick block carrying an inner ``` and a blank line is
	// one unit: the fence closes only on a run at least as long as its
	// opener, in the paragraph splitter as much as in the strip.
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Nested Blank</title></head><body><article>\n" +
		"<h2>Nested Blank</h2>\n" +
		"<pre><code>alpha start\n```\n\nbetasentinel words after the inner fence\n</code></pre>\n" +
		"<p>Prose closes the section with ordinary words here.</p>\n" +
		"</article></body></html>"

	doc := forView(t, page, "betasentinel", 0)

	if len(doc.Sections) != 1 {
		t.Fatalf("sections %v, want the one matching passage", doc.Sections)
	}
	if !strings.Contains(doc.Content, "alpha start") {
		t.Fatalf("content %q, want the whole block — the inner ``` must not close it", doc.Content)
	}
	if !strings.Contains(doc.Content, "betasentinel words") {
		t.Fatalf("content %q, want the sentinel line", doc.Content)
	}
}

func TestExtractForLinkedImageLabelsScore(t *testing.T) {
	// A linked image: alt text and labels score; both destinations
	// never do.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Images</title></head><body><article>
<h2>Picture</h2>
<p>See <a href="https://a.io/zebra"><img src="/img.png" alt="alt text"></a> for
the details, with enough surrounding prose to keep it healthy.</p>
</article></body></html>`

	doc := forView(t, page, "alt", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "picture" {
		t.Fatalf("sections %v, want the alt-text match", doc.Sections)
	}

	for _, q := range []string{"zebra", "img"} {
		_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: q}, 0)
		rerr := fetchErr(t, err)
		if rerr.Code != read.CodeNoMatch {
			t.Fatalf("query %q: code %q, want no_match — a destination never scores", q, rerr.Code)
		}
	}
}

func TestExtractForHeadingLinkLabelScores(t *testing.T) {
	// A heading carrying a link: the plain title scores, the
	// destination never does.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Marked</title></head><body><article>
<h2><a href="https://a.io/zebra">Docs</a></h2>
<p>The docs section prose fills the page with ordinary words here.</p>
</article></body></html>`

	doc := forView(t, page, "docs", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "docs" {
		t.Fatalf("sections %v, want the heading-label match", doc.Sections)
	}

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match — the heading destination never scores", rerr.Code)
	}
}

func TestExtractForMultilineLabelScores(t *testing.T) {
	// A link label that was broken across lines in the anchor scores
	// its words (html2md collapses the break to a space in the label);
	// the destination never does.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Anchor Rendering</title></head><body><article>
<h2>Wraps</h2>
<p>Read the <a href="https://a.io/zebra">multi
line</a> label for details, with enough surrounding prose to stay
healthy here.</p>
</article></body></html>`

	doc := forView(t, page, "multi", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "wraps" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match — the destination never scores", rerr.Code)
	}
}

// --- re-split follow-on: escaped backticks are not span delimiters ---

func TestExtractForEscapedBackticksNotSpans(t *testing.T) {
	// html2md escapes a literal prose backtick as \`; two of them with a
	// real link between must not pair into a code span: the link's
	// destination strips and never scores, its label does. Escapes are
	// not delimiters (CommonMark: a backslash-escaped backtick cannot
	// open or close a span).
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Escaping Notes</title></head><body><article>
<h2>Ticks</h2>
<p>Prose tick ` + "`" + ` mark one and <a href="https://a.io/zebra">label</a> tick ` + "`" + ` mark two with enough surrounding words to keep the paragraph healthy and readable.</p>
</article></body></html>`

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match: an escaped backtick pair must not shield a destination", rerr.Code)
	}

	doc := forView(t, page, "label", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "ticks" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}
}

// --- final grammar pins (review 0082) ---

func TestExtractForSpanBodyBackslashCloses(t *testing.T) {
	// A code span body takes no escapes (CommonMark): `C:\` closes on
	// its second tick, and stripping continues after it — the link's
	// destination never scores.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Path Setup</title></head><body><article>
<h2>Paths</h2>
<p>Set <code>C:\</code> as the root directory, then read <a href="https://a.io/zebra">the docs</a> for the remaining setup steps and details.</p>
</article></body></html>`

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match: a span body ending in a backslash must still close", rerr.Code)
	}

	doc := forView(t, page, "docs", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "paths" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}
}

func TestExtractForLineStartSpanIsNotAFence(t *testing.T) {
	// A code span at the start of a line is not a fence: a real fence
	// line carries no backticks after its opening run, and stripping
	// must continue on the line and after it.
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Syntax Notes</title></head><body><article>\n" +
		"<h2>Markup</h2>\n" +
		"<p><code>```</code> opens a fence in markdown, then read <a href=\"https://a.io/zebra\">the docs</a> for the full syntax of every construct.</p>\n" +
		"</article></body></html>"

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match: a line-start span must not disable stripping", rerr.Code)
	}

	doc := forView(t, page, "docs", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "markup" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}
}

func TestExtractForSpanLabelWithCallShape(t *testing.T) {
	// A link whose label is a code span containing ](: the span's
	// content scores verbatim, the outer destination never does.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Registration Flow</title></head><body><article>
<h2>Label Shapes</h2>
<p>Register with <a href="https://a.io/zebra"><code>handlers[i](request)</code></a> before use, with enough prose around to stay healthy.</p>
</article></body></html>`

	doc := forView(t, page, "request", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "label-shapes" {
		t.Fatalf("sections %v, want the span-label match", doc.Sections)
	}

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match: the outer destination never scores", rerr.Code)
	}
}

func TestExtractForSpanWithInnerTick(t *testing.T) {
	// A span holding a single backtick renders behind a double-run
	// delimiter; a following link's destination still strips.
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Markdown Delimiters</title></head><body><article>\n" +
		"<h2>Tick Content</h2>\n" +
		"<p>Type <code>a`b</code> then follow <a href=\"https://a.io/zebra\">the docs</a> for the syntax rules that apply to it here.</p>\n" +
		"</article></body></html>"

	doc := forView(t, page, "docs", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "tick-content" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match after a tick-holding span", rerr.Code)
	}
}

func TestExtractForFourTickSpanMidLine(t *testing.T) {
	// A four-tick span holding a three-tick run mid-line closes only
	// on the four-run; stripping continues after it.
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Fence Syntax Rules</title></head><body><article>\n" +
		"<h2>Delimiter Runs</h2>\n" +
		"<p>Use <code>```</code> fences, then follow <a href=\"https://a.io/zebra\">the docs</a> for every delimiter rule that the syntax carries.</p>\n" +
		"</article></body></html>"

	doc := forView(t, page, "docs", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "delimiter-runs" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match after a mid-line four-tick span", rerr.Code)
	}
}

func TestExtractForBackslashBeforeSpan(t *testing.T) {
	// An escaped backslash before a span does not escape the opening
	// tick: the span's tokens score.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Root Directories</title></head><body><article>
<h2>Drive Letters</h2>
<p>Path C:\ then call <code>handlers[i](request)</code> early, with enough prose around to stay healthy here.</p>
</article></body></html>`

	doc := forView(t, page, "request", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "drive-letters" {
		t.Fatalf("sections %v, want the span match after an escaped backslash", doc.Sections)
	}
}

func TestExtractForHeadingSpanScores(t *testing.T) {
	// A heading carrying a code span: the span's content is part of
	// the passage text and scores.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Call Sites</title></head><body><article>
<h2>Call <code>handlers[i](request)</code></h2>
<p>The call sites section prose fills the page with ordinary words.</p>
</article></body></html>`

	doc := forView(t, page, "request", 0)
	if len(doc.Sections) != 1 {
		t.Fatalf("sections %v, want the heading-span match", doc.Sections)
	}
	if !strings.Contains(doc.Content, "handlers[i](request)") {
		t.Fatalf("content %q, want the span in the passage", doc.Content)
	}
}

// --- grammar boundary pins (review 0084) ---

func TestExtractForStrippingAfterSpanLineCrossesParagraphs(t *testing.T) {
	// A span line disables nothing: stripping continues in the
	// paragraphs that follow it too.
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Syntax Notes</title></head><body><article>\n" +
		"<h2>Markup</h2>\n" +
		"<p><code>```</code> opens a fence in markdown, per the syntax.</p>\n" +
		"<p>Read <a href=\"https://a.io/zebra\">the docs</a> for the full set of constructs and rules that apply here.</p>\n" +
		"</article></body></html>"

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match: stripping stays active after a span line", rerr.Code)
	}

	doc := forView(t, page, "docs", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "markup" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}
}

func TestExtractForLanguageFenceAtomic(t *testing.T) {
	// A language-tagged fence (info string) is a fence: whole,
	// balanced, its code scoring verbatim.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Code Samples</title></head><body><article>
<h2>Samples</h2>
<pre><code class="language-go">handlers[i](request)

sentinelfence line after the inner blank
</code></pre>
<p>Prose about the sample closes the section with ordinary words.</p>
</article></body></html>`

	doc := forView(t, page, "sentinelfence", 0)

	if len(doc.Sections) != 1 {
		t.Fatalf("sections %v, want the one matching passage", doc.Sections)
	}
	if !strings.Contains(doc.Content, "handlers[i](request)") {
		t.Fatalf("content %q, want the code verbatim", doc.Content)
	}
	if strings.Count(doc.Content, "```") < 2 {
		t.Fatalf("content %q, want a balanced fence", doc.Content)
	}
}

func TestExtractForEscapedTicksAtLineStart(t *testing.T) {
	// A prose line of literal ticks arrives escaped (\`\`\`) — it
	// never opens anything, and stripping stays active.
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Literal Marks</title></head><body><article>\n" +
		"<h2>Escaping</h2>\n" +
		"<p>``` opens a fence, then read <a href=\"https://a.io/zebra\">the docs</a> for the escaping rules and their details.</p>\n" +
		"</article></body></html>"

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match: an escaped tick line opens nothing", rerr.Code)
	}

	doc := forView(t, page, "docs", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "escaping" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}
}

func TestExtractForEncodedParensDestination(t *testing.T) {
	// The form html2md actually emits: percent-encoded parens in a
	// destination never score; the label does.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>URL Forms</title></head><body><article>
<h2>Reference Shapes</h2>
<p>See the <a href="https://a.io/Foo_%28bar%29/zebra">label text</a> for the reference forms and their details, with enough prose around.</p>
</article></body></html>`

	_, err := read.ExtractView("http://example.org/page", pageResult(page, "text/html; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "zebra"}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNoMatch {
		t.Fatalf("code %q, want no_match: an encoded-paren destination never scores", rerr.Code)
	}

	doc := forView(t, page, "label", 0)
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "reference-shapes" {
		t.Fatalf("sections %v, want the label match", doc.Sections)
	}
}
