package read_test

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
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

	// The default view emits only its selected data keys.
	requireJSONAbsent(t, doc, "outline", "sections", "links")

	// The section model is observed through the explicit outline view.
	outlineDoc := outlineView(t, simplePage, 0)
	if len(outlineDoc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want 2", len(outlineDoc.Outline))
	}
	s0, s1 := outlineDoc.Outline[0], outlineDoc.Outline[1]
	if s0.ID != "service" || s0.Level != 2 || s0.Title != "Service" || s0.Chars == 0 {
		t.Fatalf("outline[0] is %+v, want id service, level 2, title Service, chars > 0", s0)
	}
	if s1.ID != "usage" || s1.Level != 2 || s1.Title != "Usage" {
		t.Fatalf("outline[1] is %+v, want id usage, level 2, title Usage", s1)
	}
	requireJSONArray(t, outlineDoc, "outline", 2)
	requireJSONAbsent(t, outlineDoc, "content", "chars", "sections", "links")
}

func TestExtractDuplicateHeadingIDs(t *testing.T) {
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Dup</title></head>
<body><article>
<h2>Service</h2><p>First service text.</p>
<h2>Service</h2><p>Second service text.</p>
<h2>Details</h2><p>Detail text.</p>
</article></body></html>`

	doc := outlineView(t, page, 0)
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

// needsJSArticlePage is the needs_js A/B fixture: one complete short
// article whose page carries an analytics script tag or does not. The
// extracted prose is 305 plain runes (measured through Extract), so the old
// discard rule lost the whole page; the contract keys the flag on the tag,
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

func TestExtractNeedsJSReturnsContent(t *testing.T) {
	// A short complete article carrying an analytics script is content, not
	// a discard (DECISIONS 2026-11-28): extraction succeeds with the fixed
	// needs_js key true and the article prose in content.
	doc, err := read.Extract("http://example.org/release", pageResult(needsJSArticlePage(true), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a complete short article with a script tag must extract, got %v", err)
	}
	if !doc.NeedsJS {
		t.Fatal("needs_js must be true on a below-threshold body whose page carries scripts")
	}
	if strings.TrimSpace(doc.Content) == "" {
		t.Fatal("content must carry the extracted article, not be empty")
	}
	if !strings.Contains(doc.Content, "one flaky request no longer clears the cache.") {
		t.Fatalf("content %q must carry the article prose", doc.Content)
	}
}

func TestExtractNeedsJSCleanTwin(t *testing.T) {
	// The same article without the script tag: the same content, needs_js
	// false. The tag is the A/B pages' only difference.
	clean, err := read.Extract("http://example.org/release", pageResult(needsJSArticlePage(false), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("the clean twin must extract: %v", err)
	}
	if clean.NeedsJS {
		t.Fatal("needs_js must be false on a page that carries no script")
	}
	scripted, err := read.Extract("http://example.org/release", pageResult(needsJSArticlePage(true), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("the scripted twin must return the same content, got %v", err)
	}
	if scripted.Content != clean.Content {
		t.Fatalf("content differs with the script tag:\nscripted %q\nclean    %q", scripted.Content, clean.Content)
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

func TestExtractNeedsJSShellPage(t *testing.T) {
	// The placeholder-shell half of the error path: an empty article plus a
	// script src leaves no extracted body at all, so needs_js stays the
	// error. It is the shell guard beside TestExtractNeedsJS's loader
	// fixture (whose clean twin measures 7 plain runes).
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Shell</title><script src="/app.js"></script></head>` +
		`<body><article></article></body></html>`

	_, err := read.Extract("http://example.org/shell", pageResult(page, "text/html; charset=utf-8"), 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNeedsJS {
		t.Fatalf("code %q, want needs_js for an empty extracted body with scripts", rerr.Code)
	}
}

func TestExtractNeedsJSShellMessageHedged(t *testing.T) {
	// The shell branch's message is hedged: this page's extracted body is
	// the placeholder "Waiting for the app." — 20 plain runes, measured from
	// its clean twin (content "Waiting for the app.\n", chars 21) — so blip
	// did extract a body and the message must not claim the content is built
	// by scripts (DECISIONS 2026-11-28, review 0250). Only the empty branch
	// states it unhedged.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Wait</title><script src="/app.js"></script></head>` +
		`<body><article><p>Waiting for the app.</p></article></body></html>`

	_, err := read.Extract("http://example.org/app", pageResult(page, "text/html; charset=utf-8"), 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNeedsJS {
		t.Fatalf("code %q, want needs_js for a scripted placeholder shell", rerr.Code)
	}
	const want = "the page has almost no text; its content is likely built by scripts"
	if rerr.Message != want {
		t.Fatalf("message %q, want the hedged %q for a body blip did extract", rerr.Message, want)
	}
}

func TestExtractNeedsJSShellEmptyMessageUnhedged(t *testing.T) {
	// The empty branch keeps the unhedged message: an empty article plus a
	// script src leaves no extracted body at all (measured), so nothing
	// contradicts the claim that the page's content is built by scripts.
	page := `<!doctype html><html><head><meta charset="utf-8"><title>Shell</title><script src="/app.js"></script></head>` +
		`<body><article></article></body></html>`

	_, err := read.Extract("http://example.org/shell", pageResult(page, "text/html; charset=utf-8"), 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNeedsJS {
		t.Fatalf("code %q, want needs_js for an empty extracted body with scripts", rerr.Code)
	}
	const want = "the page has almost no text; its content is built by scripts"
	if rerr.Message != want {
		t.Fatalf("message %q, want the unhedged %q when no body was extracted", rerr.Message, want)
	}
}

func TestExtractNeedsJSFlagCarriesEveryView(t *testing.T) {
	// The flag belongs to the URL object, not to any one view: the flagged
	// article carries needs_js true under --outline, --links and --section
	// alike, each beside only its selected view payload - the one outline
	// entry (id version-2-4, measured), the links array (empty on a link-free
	// article), and the selected section.
	fr := pageResult(needsJSArticlePage(true), "text/html; charset=utf-8")

	outline, err := read.ExtractView("http://example.org/release", fr, read.View{Kind: read.ViewOutline}, 0)
	if err != nil {
		t.Fatalf("the outline view must return the flagged article: %v", err)
	}
	if !outline.NeedsJS {
		t.Fatal("needs_js must be true on the outline payload of a flagged page")
	}
	if len(outline.Outline) != 1 || outline.Outline[0].ID != "version-2-4" {
		t.Fatalf("outline %+v, want the one measured entry (id version-2-4)", outline.Outline)
	}
	requireJSONArray(t, outline, "outline", 1)
	requireJSONAbsent(t, outline, "content", "chars", "full_chars", "sections", "links")

	links, err := read.ExtractView("http://example.org/release", fr, read.View{Kind: read.ViewLinks}, 0)
	if err != nil {
		t.Fatalf("the links view must return the flagged article: %v", err)
	}
	if !links.NeedsJS {
		t.Fatal("needs_js must be true on the links payload of a flagged page")
	}
	if links.Links == nil {
		t.Fatal("the links list is present as an empty array on a link-free article")
	}
	requireJSONArray(t, links, "links", 0)
	requireJSONAbsent(t, links, "content", "chars", "full_chars", "outline", "sections")

	section, err := read.ExtractView("http://example.org/release", fr, read.View{Kind: read.ViewSection, Sections: []string{"version-2-4"}}, 0)
	if err != nil {
		t.Fatalf("the section view must return the flagged article: %v", err)
	}
	if !section.NeedsJS {
		t.Fatal("needs_js must be true on the section payload of a flagged page")
	}
	if len(section.Sections) != 1 || section.Sections[0].ID != "version-2-4" {
		t.Fatalf("sections %+v, want the one measured match", section.Sections)
	}
	if !strings.HasPrefix(section.Content, "## Version 2.4") {
		t.Fatalf("content %q, want the selected section's markdown", section.Content)
	}
	requireJSONArray(t, section, "sections", 1)
	requireJSONAbsent(t, section, "outline")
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
	outlineDoc := outlineView(t, page, 0)
	if len(outlineDoc.Outline) != 8 {
		t.Fatalf("outline has %d entries, want all 8 (kept and omitted)", len(outlineDoc.Outline))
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
	// bigPage(1, 25000) is one section whose chunk is 25006 runes
	// (measured, probe 0175): the heading line plus one paragraph of one
	// 24999-rune line. Under the 20000 default nothing is droppable above
	// the paragraph, so the section is cut within it - the heading line
	// stays, the paragraph's tail is cut at runes and counted.
	page := bigPage(1, 25000)

	doc, err := read.Extract("http://example.org/huge", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a single oversize section is cut within: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the page exceeds the cap and must be marked truncated")
	}
	if !strings.HasPrefix(doc.Content, "## S1\n\n") {
		t.Fatalf("content %s, want the section's heading line kept first", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "end1") {
		t.Fatal("the paragraph tail must be cut, not kept whole")
	}
	markerMatch(t, reTailCutMarker, doc.Content, "tail-cut marker for the omitted paragraph tail")
	checkCapBound(t, doc, 20000)

	outlineDoc := outlineView(t, page, 0)
	if len(outlineDoc.Outline) != 1 || outlineDoc.Outline[0].Chars != 25006 {
		t.Fatalf("outline %v, want the one measured 25006-rune section", outlineDoc.Outline)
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

	doc := outlineView(t, page, 0)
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

// oversizeFirstSectionPage is the D2 shape at the 20000 default: a
// 200-rune preamble, then a first section ("Big") of three paragraphs
// measured 18005, 18005 and 5005 runes, then one short tail section whose
// chunk is 30 runes (measured, probe 0175). The tail section drops whole,
// then the first section's trailing two paragraphs drop whole, so both
// the section count and the paragraph count are real.
func oversizeFirstSectionPage() string {
	var b strings.Builder
	b.WriteString(`<p>` + strings.Repeat("i", 200) + `</p>`)
	b.WriteString(`<h2>Big</h2>`)
	b.WriteString(`<p>` + strings.Repeat("a", 18000) + " end1</p>")
	b.WriteString(`<p>` + strings.Repeat("b", 18000) + " end2</p>")
	b.WriteString(`<p>` + strings.Repeat("c", 5000) + " end3</p>")
	b.WriteString(`<h2>Tail</h2><p>A short tail section.</p>`)
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Mix</title></head><body><article>` +
		b.String() + `</article></body></html>`
}

func TestExtractOversizeFirstSectionMarker(t *testing.T) {
	// The preamble plus the first section exceed the cap and more
	// sections follow: the tail section drops whole and the first
	// section is cut inside - its trailing two paragraphs drop whole -
	// so the marker is the mixed form counting both.
	doc, err := read.Extract("http://example.org/mix", pageResult(oversizeFirstSectionPage(), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the page exceeds the cap and must be marked truncated")
	}
	if !strings.Contains(doc.Content, "end1") {
		t.Fatalf("content %s, want the first paragraph of the first section kept", shortContent(doc.Content))
	}
	for _, dropped := range []string{"end2", "end3", "## Tail", "A short tail section."} {
		if strings.Contains(doc.Content, dropped) {
			t.Fatalf("content %s must drop %q whole", shortContent(doc.Content), dropped)
		}
	}
	m := markerMatch(t, reMixedMarker, doc.Content, "mixed sections-plus-paragraphs marker")
	if m[1] != "1" || m[2] != "2" {
		t.Fatalf("marker counts %s sections and %s paragraphs, want 1 and 2", m[1], m[2])
	}
	checkCapBound(t, doc, 20000)
	outlineDoc := outlineView(t, oversizeFirstSectionPage(), 0)
	if len(outlineDoc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want 2", len(outlineDoc.Outline))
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

	doc := outlineView(t, page, 0)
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

	doc := outlineView(t, page, 0)
	if len(doc.Outline) == 0 {
		t.Fatal("the heading must produce a section")
	}
	if doc.Outline[0].ID != "日本語-見出し" {
		t.Fatalf("id %q, want the CJK slug 日本語-見出し", doc.Outline[0].ID)
	}
}

func TestExtractHeadinglessOversizePage(t *testing.T) {
	// No headings: no structural boundary sits above the paragraph, so a
	// headingless body rides the same cascade. The body is one paragraph
	// of one 30000-rune line (measured, probe 0175): at the 20000 default
	// the cut lands at runes, exactly at the cap, and the tail 10000
	// runes are counted in the marker.
	body := strings.Repeat("w", 30000)
	page := "<!doctype html><html><head><meta charset=\"utf-8\"><title>Plain</title></head><body><article><p>" +
		body + "</p></article></body></html>"

	doc, err := read.Extract("http://example.org/plain", pageResult(page, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a headingless page must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the body exceeds the cap and must be marked truncated")
	}
	if !strings.HasPrefix(doc.Content, strings.Repeat("w", 20000)) {
		t.Fatalf("content must keep the first 20000 runes of the body: %d runes", len([]rune(doc.Content)))
	}
	if rest := strings.TrimPrefix(doc.Content, strings.Repeat("w", 20000)); !strings.HasPrefix(rest, "\n") {
		t.Fatal("the rune cut must land exactly at the 20000-char cap, never past it")
	}
	if !strings.Contains(doc.Content, "… 10000 chars omitted") {
		t.Fatalf("content %s, want the tail-cut marker for the 10000 omitted runes", shortContent(doc.Content))
	}
	checkCapBound(t, doc, 20000)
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
	// This test used to pin the needs_js error on this page: the page's
	// links inflate the markdown over 500 chars while its prose is short.
	// The 2026-11-28 contract corrects that pin (job 0248, forced by the
	// user decision, not a relaxation): the prose is real content — 311
	// plain runes measured through Extract against 889 markdown runes — so
	// extraction succeeds with needs_js true and the prose present. Only a
	// body that is empty or a shell (at most 20 plain runes) is the error.
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><title>Links</title><script src="/app.js"></script></head><body><article>`)
	for i := 0; i < 12; i++ {
		fmt.Fprintf(&b, `<p><a href="http://example.org/very/long/path/segment/%d">link</a> words in a row here.</p>`, i)
	}
	b.WriteString(`</article></body></html>`)

	doc, err := read.Extract("http://example.org/links", pageResult(b.String(), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a link-heavy short page with scripts must return its prose, got %v", err)
	}
	if !doc.NeedsJS {
		t.Fatal("needs_js must be true: the prose is below the 500-rune threshold on a scripted page")
	}
	if !strings.Contains(doc.Content, "words in a row here.") {
		t.Fatalf("content %q must carry the extracted prose", doc.Content)
	}
}

// Cases pinned by review 0054 (task 2 fix triage).

func TestExtractHeadingInlineMarkupStripped(t *testing.T) {
	// A heading carrying an inline link: the title is the plain text,
	// the slug of that text - never the markdown syntax.
	page := `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Guide</title></head>
<body><article><h2><a href="https://example.org/docs">Docs</a></h2><p>Documentation text with enough words to pass.</p></article></body></html>`

	doc := outlineView(t, page, 0)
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

	doc := outlineView(t, page, 0)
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
	// An oversize preamble (one paragraph of one 25000-rune line,
	// measured) with a real section after it (its chunk is 14 runes):
	// the section drops whole and is counted, and the preamble is cut by
	// the cascade - one line, so at runes, exactly at the 20000 default -
	// with its tail counted too.
	preamble := strings.Repeat("i", 25000)
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Mix</title></head><body><article>" +
		"<p>" + preamble + "</p>" +
		"<h2>Only</h2><p>short</p>" +
		"</article></body></html>"

	// The selected-data-only budget gives the default view the full 20000
	// runes; the retired outline-first budget charged this page's one-entry outline 11
	// runes first (measured, probe 0223), so the old-pipeline equivalent cap
	// for the same cascade is 20011.
	doc, err := read.Extract("http://example.org/pre", pageResult(page, "text/html; charset=utf-8"), 20000)
	if err != nil {
		t.Fatalf("extraction must succeed: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the page exceeds the cap and has sections: truncated is true")
	}
	if !strings.HasPrefix(doc.Content, strings.Repeat("i", 20000)) {
		t.Fatalf("content must keep the first 20000 runes of the preamble: %d runes", len([]rune(doc.Content)))
	}
	if rest := strings.TrimPrefix(doc.Content, strings.Repeat("i", 20000)); !strings.HasPrefix(rest, "\n") {
		t.Fatal("the rune cut must land exactly at the 20000-char cap, never past it")
	}
	if strings.Contains(doc.Content, "## Only") || strings.Contains(doc.Content, "short") {
		t.Fatalf("content %s must drop the short section whole", shortContent(doc.Content))
	}
	if !strings.Contains(doc.Content, "… 1 sections omitted (14 chars)") {
		t.Fatalf("content %s, want the dropped section counted", shortContent(doc.Content))
	}
	if !strings.Contains(doc.Content, "… 5000 chars omitted") {
		t.Fatalf("content %s, want the preamble's omitted 5000 runes counted", shortContent(doc.Content))
	}
	checkCapBound(t, doc, 20000)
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
	doc := outlineView(t, headingPage(title, heading), 0)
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
	doc := outlineView(t, headingPage("Mark", "́"), 0)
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
	return outlineViewType(t, body, "text/html; charset=utf-8", maxChars)
}

func outlineViewType(t *testing.T, body, contentType string, maxChars int) *read.Document {
	t.Helper()
	doc, err := read.ExtractView("http://example.org/page", pageResult(body, contentType), read.View{Kind: read.ViewOutline}, maxChars)
	if err != nil {
		t.Fatalf("the outline view must succeed on %s: %v", contentType, err)
	}
	return doc
}

// documentJSON decodes a payload the way the CLI emits it, so view-key rules
// (an inapplicable key is absent; an applicable empty array is []) are checked
// at the JSON boundary rather than against Go zero values.
func documentJSON(t *testing.T, doc *read.Document) map[string]any {
	t.Helper()
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// documentFullChars reads full_chars from the JSON payload (never from a new
// Go field) and returns its integer value, failing when the key is absent,
// null or fractional.
func documentFullChars(t *testing.T, doc *read.Document) int {
	t.Helper()
	m := documentJSON(t, doc)
	v, ok := m["full_chars"]
	if !ok {
		t.Fatalf("JSON payload is missing full_chars: %v", m)
	}
	f, ok := v.(float64)
	if !ok {
		t.Fatalf("JSON full_chars is %T (%v), want an integer", v, v)
	}
	if f != math.Trunc(f) {
		t.Fatalf("JSON full_chars is %v, want an integer", f)
	}
	return int(f)
}

// requireJSONAbsent asserts that every named key is omitted from the decoded
// payload, never present as null, empty or zero.
func requireJSONAbsent(t *testing.T, doc *read.Document, keys ...string) {
	t.Helper()
	m := documentJSON(t, doc)
	for _, key := range keys {
		if v, ok := m[key]; ok {
			t.Fatalf("JSON carries inapplicable key %q as %v, want it absent", key, v)
		}
	}
}

// requireJSONArray asserts that key is present as a JSON array (never null or
// absent) of the expected length and returns its decoded entries.
func requireJSONArray(t *testing.T, doc *read.Document, key string, want int) []any {
	t.Helper()
	m := documentJSON(t, doc)
	v, ok := m[key]
	if !ok {
		t.Fatalf("JSON is missing applicable array key %q", key)
	}
	arr, ok := v.([]any)
	if !ok {
		t.Fatalf("JSON %s is %T (%v), want an array", key, v, v)
	}
	if len(arr) != want {
		t.Fatalf("JSON %s has %d entries, want %d: %v", key, len(arr), want, arr)
	}
	return arr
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

	if len(doc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want 2", len(doc.Outline))
	}
	s0 := doc.Outline[0]
	if s0.ID != "service" || s0.Level != 2 || s0.Title != "Service" || s0.Chars == 0 {
		t.Fatalf("outline[0] is %+v, want id service, level 2, title Service, chars > 0", s0)
	}
	if doc.Truncated {
		t.Fatal("a small page must not be truncated")
	}
	if doc.Title != "Sample Page" {
		t.Fatalf("title %q, want the page title: views keep the metadata", doc.Title)
	}
	requireJSONArray(t, doc, "outline", 2)
	requireJSONAbsent(t, doc, "content", "chars", "full_chars", "sections", "links")
}

func TestExtractOutlineViewSmallCap(t *testing.T) {
	// Under the outline view's full-budget entry weights (id, title, level,
	// chars) bigPage(8, 300)'s eight entries weigh 8 runes each, 64 in all
	// (measured, probe 0223). A 20-char cap keeps two whole entries (16) and
	// drops the trailing six (48); an array-only view reports that only as
	// truncated, with no marker prose.
	doc := outlineView(t, bigPage(8, 300), 20)

	if len(doc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want 2 under the cap", len(doc.Outline))
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if doc.Outline[0].Chars == 0 || doc.Outline[1].Chars == 0 {
		t.Fatal("kept entries must carry their chars")
	}
	requireJSONArray(t, doc, "outline", 2)
	requireJSONAbsent(t, doc, "content", "chars", "sections", "links")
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
	if doc.Truncated {
		t.Fatal("a small page must not be truncated")
	}
	requireJSONArray(t, doc, "links", 2)
	requireJSONAbsent(t, doc, "content", "chars", "full_chars", "outline", "sections")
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
	// 90-char cap keeps two whole entries (82) and drops three (123).
	doc := linksView(t, linksCapPage, 90)

	if len(doc.Links) != 2 {
		t.Fatalf("links has %d entries, want 2 under the cap", len(doc.Links))
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if doc.Links[0].URL != "http://example.org/l1" || doc.Links[1].URL != "http://example.org/l2" {
		t.Fatalf("links %v, want the leading entries kept", doc.Links)
	}
	requireJSONArray(t, doc, "links", 2)
	requireJSONAbsent(t, doc, "content", "chars", "outline", "sections")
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
	// Outline entries are never cut: bigPage(3, 3000) has three entries
	// weighing 9 runes each - id, title, level and the four digits of the
	// measured 3006 chars (probe 0223) - so under an 8-char cap not even
	// the first entry fits and every entry drops whole, reported as an empty
	// outline array with truncated true and no marker prose.
	doc := outlineView(t, bigPage(3, 3000), 8)

	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want every entry dropped under a cap that fits no entry", doc.Outline)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	requireJSONArray(t, doc, "outline", 0)
	requireJSONAbsent(t, doc, "content", "chars", "sections", "links")
}

func TestExtractLinksViewFirstItemExceeds(t *testing.T) {
	// 41 runes per link (20 text + the 21-rune url, measured, probe 0175)
	// against a 30-char cap: the first link alone exceeds the cap, so no
	// entry fits and the whole prefix is empty. A links array is never
	// clipped and no later entry is skipped ahead to; the empty applicable
	// array is present as [] with truncated true and no marker prose.
	doc := linksView(t, linksCapPage, 30)

	if len(doc.Links) != 0 {
		t.Fatalf("links %v, want every entry dropped whole when the first exceeds the cap", doc.Links)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	requireJSONArray(t, doc, "links", 0)
	requireJSONAbsent(t, doc, "content", "chars", "outline", "sections")

	// linksPage's two entries weigh 41 and 37 runes. At cap 40 the first
	// whole entry does not fit while the second would; the prefix stops at
	// the first non-fitting entry instead of skipping ahead to the cheaper
	// later one.
	skip := linksView(t, linksPage, 40)
	if len(skip.Links) != 0 {
		t.Fatalf("links %v, want []: a later 37-rune entry must never be skipped to when the leading 41-rune entry does not fit", skip.Links)
	}
	if !skip.Truncated {
		t.Fatal("the nonempty list dropped its entries; truncated must be true")
	}
	requireJSONArray(t, skip, "links", 0)
	requireJSONAbsent(t, skip, "content", "chars", "outline", "sections")
}

func TestExtractLinksViewCapBoundary(t *testing.T) {
	// 41 chars per link: 5×41 = 205 fits exactly, 204 drops the fifth.
	all := linksView(t, linksCapPage, 205)
	if len(all.Links) != 5 || all.Truncated {
		t.Fatalf("cap 205 must keep all five links unmarked: %d links, truncated %v", len(all.Links), all.Truncated)
	}
	requireJSONArray(t, all, "links", 5)
	requireJSONAbsent(t, all, "content", "chars", "outline", "sections")

	four := linksView(t, linksCapPage, 204)
	if len(four.Links) != 4 || !four.Truncated {
		t.Fatalf("cap 204 must drop the fifth link: %d links, truncated %v", len(four.Links), four.Truncated)
	}
	requireJSONArray(t, four, "links", 4)
	requireJSONAbsent(t, four, "content", "chars", "outline", "sections")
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

// --- M4 task 2: --section (job 0063) ---

func sectionView(t *testing.T, body string, args []string, maxChars int) *read.Document {
	t.Helper()
	doc, err := read.ExtractView("http://example.org/page", pageResult(body, "text/html; charset=utf-8"), read.View{Kind: read.ViewSection, Sections: args}, maxChars)
	if err != nil {
		t.Fatalf("the section view must succeed on a plain page: %v", err)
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
	requireJSONArray(t, doc, "sections", 1)
	requireJSONAbsent(t, doc, "outline")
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
	// The selected-section metadata draws first and the content cascade
	// uses the remainder: service stays (~90 chars), setup is dropped with
	// the marker. sectionPage's two matched entries weigh 30 runes
	// (measured, probe 0223), so 120 + 30 leaves the content its measured
	// 120. The retired outline-first budget also charged the six-entry outline 132
	// runes first, so its old-pipeline equivalent cap was 282.
	doc := sectionView(t, sectionPage, []string{"setup", "service"}, 150)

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

func TestExtractSectionCapChargesJoins(t *testing.T) {
	// The cap measures the joined content (M3's assemble rule): 90+79
	// weights fit 170, but the join is 171 — the second match drops.
	// Only the two selected section entries draw first (30 runes measured,
	// probe 0223), leaving the content its measured 170: 170 + 30 = 200.
	// The old equivalent cap was 332 after the retired 132-rune outline
	// charge.
	doc := sectionView(t, sectionPage, []string{"setup", "service"}, 200)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "service" {
		t.Fatalf("sections %v, want the second match dropped over the join", doc.Sections)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired over the join; truncated must be true")
	}
	if !strings.Contains(doc.Content, "… 1 sections omitted (79 chars)") {
		t.Fatalf("content %q, want the exact one-section marker", doc.Content)
	}
	if !strings.Contains(doc.Content, "answers politely every single time.") {
		t.Fatalf("content %q, want the first match kept whole with only the second dropped", shortContent(doc.Content))
	}
	if reTailCutMarker.MatchString(doc.Content) {
		t.Fatalf("content %q carries a tail-cut marker: the first section is under the content budget and stays whole", shortContent(doc.Content))
	}
}

func TestExtractSectionFirstItemExceeds(t *testing.T) {
	// The first match in document order, service, is 90 runes alone
	// (measured, probe 0175) against a 50-char cap: its one paragraph is
	// cut within - the heading line stays - never kept whole, while the
	// setup match (79 runes) drops and is counted.
	// The two selected section entries weigh 30 runes (measured, probe
	// 0223), so 50 + 30 = 80 leaves the content its measured 50. The old
	// equivalent cap was 212 after the retired 132-rune outline charge.
	doc := sectionView(t, sectionPage, []string{"setup", "service"}, 80)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "service" {
		t.Fatalf("sections %v, want only the service match", doc.Sections)
	}
	if !strings.Contains(doc.Content, "## Service") {
		t.Fatalf("content %q, want the heading line kept", doc.Content)
	}
	if strings.Contains(doc.Content, "every single time.") {
		t.Fatalf("content %q, the service section must be cut within, never kept whole", doc.Content)
	}
	if !strings.Contains(doc.Content, "… 1 sections omitted (79 chars)") {
		t.Fatalf("content %q, want the dropped setup match counted", doc.Content)
	}
	markerMatch(t, reTailCutMarker, doc.Content, "tail-cut marker for the within-section cut")
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	checkCapBound(t, doc, 50)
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

// --- the absolute cap (job 0175; DESIGN §7 view-payload block, DECISIONS
// 2026-11-27): whole items drop from the tail first, and a single
// remaining item that alone exceeds the cap is cut at its finest internal
// boundary - paragraphs (blank lines, fences atomic), then lines, then
// runes - with the marker counting what was omitted. Every fixture below
// was measured through the real pipeline before pinning; the measured
// sizes sit in each fixture's comment. ---

// The truncation marker forms of DESIGN §7 (2026-11-27).
var (
	reMixedMarker   = regexp.MustCompile(`… (\d+) sections, (\d+) paragraphs omitted \((\d+) chars\)`)
	reItemsMarker   = regexp.MustCompile(`… (\d+) (sections|paragraphs|section entries) omitted \((\d+) chars\)`)
	reTailCutMarker = regexp.MustCompile(`… (\d+) chars omitted`)
)

// markerMatch returns the submatches of the first marker matching re in
// content, failing the test when there is none.
func markerMatch(t *testing.T, re *regexp.Regexp, content, want string) []string {
	t.Helper()
	m := re.FindStringSubmatch(content)
	if m == nil {
		t.Fatalf("content %s carries no %s", shortContent(content), want)
	}
	return m
}

// markerRegion is the truncation marker region of a content payload: the
// trailing lines opening with the ellipsis lead, trimmed and joined, so
// the whole-item marker and the composed whole-item-plus-tail-cut forms
// both count as the marker.
func markerRegion(content string) string {
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	start := len(lines)
	for start > 0 && strings.HasPrefix(strings.TrimSpace(lines[start-1]), "… ") {
		start--
	}
	marker := make([]string, 0, len(lines)-start)
	for _, line := range lines[start:] {
		marker = append(marker, strings.TrimSpace(line))
	}
	return strings.Join(marker, "\n")
}

// checkCapBound pins DESIGN §7's bound: chars never exceeds the cap plus
// the marker's own length (the marker is a bounded overshoot); the joining
// blank line is allowed for, as the M3 pins do.
func checkCapBound(t *testing.T, doc *read.Document, maxChars int) {
	t.Helper()
	marker := markerRegion(doc.Content)
	if marker == "" {
		t.Fatalf("content %s carries no marker to charge against the cap", shortContent(doc.Content))
	}
	if doc.Chars > maxChars+len([]rune(marker))+8 {
		t.Fatalf("chars %d must respect the %d-char cap plus the marker %q", doc.Chars, maxChars, marker)
	}
}

// shortContent trims a payload for a failure message.
func shortContent(s string) string {
	r := []rune(s)
	if len(r) <= 200 {
		return fmt.Sprintf("%q", s)
	}
	return fmt.Sprintf("%q…%q", string(r[:120]), string(r[len(r)-60:]))
}

// headinglessNotesPage is five headingless paragraphs - measured 163, 147,
// 167, 149 and 134 runes, 769 joined (probe 0175). At a 400-char cap the
// first two fit (312 joined) and the trailing three (450) drop whole.
func headinglessNotesPage() string {
	para := func(lead, word, close string) string {
		return `<p>` + lead + strings.Repeat(word, 20) + close + `</p>`
	}
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Plain Notes</title></head><body><article>` +
		para("Alpha opens the notes with ", "words ", "and closes here.") +
		para("Bravo continues the notes with ", "more ", "and closes here.") +
		para("Charlie adds to the notes with ", "again ", "and closes here.") +
		para("Delta keeps the notes going with ", "text ", "and closes here.") +
		para("Echo ends the notes with ", "last ", "and done.") +
		`</article></body></html>`
}

// multiLineParagraphPage is ONE headingless paragraph of six lines, the
// <br> breaks arriving as markdown hard breaks: measured line lengths 68,
// 64, 65, 65, 64 and 61 runes (the first five carry the two-space hard
// break), 392 runes in all (probe 0175). The first three lines are 199
// runes, so a 199-char cap cuts at that line boundary.
func multiLineParagraphPage() string {
	lines := []string{
		"Lorem one carrying the first line of a single long paragraph here.",
		"Lorem two carrying the second line of the very same paragraph.",
		"Lorem three carrying the third line of the very same paragraph.",
		"Lorem four carrying the fourth line of the very same paragraph.",
		"Lorem five carrying the fifth line of the very same paragraph.",
		"Lorem six carrying the sixth line of the very same paragraph.",
	}
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Line Breaks</title></head><body><article>` +
		`<p>` + strings.Join(lines, "<br>") + `</p></article></body></html>`
}

// mixedFirstSectionPage is the D2 shape at a small cap: a 152-rune
// preamble, then "Volume One" (485) of four 116-rune paragraphs tagged
// V1P1 to V1P4, then "Tail Section" (69) and "Last Section" (75) -
// measured, 788 runes joined (probe 0175). At a 450-char cap the two
// later sections drop whole and the first section's V1P3 and V1P4 drop
// whole, leaving the preamble, the heading line and V1P1/V1P2.
func mixedFirstSectionPage() string {
	var b strings.Builder
	b.WriteString(`<p>Preamble carries ` + strings.Repeat("intro ", 20) + `and stops here.</p>`)
	b.WriteString(`<h2>Volume One</h2>`)
	for _, sentinel := range []string{"V1P1", "V1P2", "V1P3", "V1P4"} {
		b.WriteString(`<p>` + sentinel + ` carries ` + strings.Repeat("vol ", 22) + `and stops here.</p>`)
	}
	b.WriteString(`<h2>Tail Section</h2><p>Tailsection body with a distinct sentence inside it.</p>`)
	b.WriteString(`<h2>Last Section</h2><p>Lastsection body with another distinct sentence inside it.</p>`)
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Mixed Report</title></head><body><article>` +
		b.String() + `</article></body></html>`
}

// oversizeHeading is the one section's heading text of
// oversizeHeadingPage; the heading line `## ` + it is 138 runes, measured
// (probe 0175).
var oversizeHeading = "Overflow notice " + strings.Repeat("descriptively ", 8) + "closing"

// oversizeHeadingPage is a page whose one section is that heading line
// alone - no paragraph under it.
func oversizeHeadingPage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Notice Page</title></head><body><article>` +
		`<h2>` + oversizeHeading + `</h2></article></body></html>`
}

// narrowSectionPage: a preamble, then the "Cut Here" section (chunk 276
// runes measured) of three paragraphs - 89, 89 and 81 runes - then
// another section. A 120-char cap keeps the heading line (11) and the
// first paragraph (89, 102 joined) and drops the trailing two.
func narrowSectionPage() string {
	var b strings.Builder
	b.WriteString(`<p>Preamble prose for the narrow page with enough words in it.</p>`)
	b.WriteString(`<h2>Cut Here</h2>`)
	b.WriteString(`<p>NarrowP1 carries ` + strings.Repeat("narrow ", 8) + `and closes here.</p>`)
	b.WriteString(`<p>NarrowP2 carries ` + strings.Repeat("second ", 8) + `and closes here.</p>`)
	b.WriteString(`<p>NarrowP3 carries ` + strings.Repeat("third ", 8) + `and closes here.</p>`)
	b.WriteString(`<h2>Other</h2><p>Otherprose lives here in a separate section of the page.</p>`)
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Lateral Page</title></head><body><article>` +
		b.String() + `</article></body></html>`
}

// longTextLinkPage carries one link whose text alone (60 runes) exceeds a
// 30-char cap, over the 23-rune url http://example.org/kept (measured,
// probe 0175).
func longTextLinkPage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Link Page</title></head><body><article>` +
		`<h2>Pointer</h2><p>Follow the <a href="/kept">` + strings.Repeat("x", 60) +
		`</a> pointer with enough surrounding prose to keep the paragraph healthy and readable.</p></article></body></html>`
}

// exactFitPage is a headingless body of three paragraphs - 63, 69 and 69
// runes - whose joined content is exactly 206 runes, trailing newline
// included (measured, probe 0175).
func exactFitPage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Exact Fit</title></head><body><article>` +
		`<p>First paragraph of the exact fit body carries plain words here.</p>` +
		`<p>Second paragraph of the exact fit body carries more plain words here.</p>` +
		`<p>Third paragraph of the exact fit body carries the closing words here.</p>` +
		`</article></body></html>`
}

func TestExtractHeadinglessMultiParagraphOverCap(t *testing.T) {
	// Case 1: a headingless body of five paragraphs (769 runes joined,
	// measured) under a 400-char cap. No structural boundary sits above
	// the paragraph, so the cascade drops whole trailing paragraphs: the
	// three trailing ones are counted in the marker, the leading two
	// kept.
	doc, err := read.Extract("http://example.org/notes", pageResult(headinglessNotesPage(), "text/html; charset=utf-8"), 400)
	if err != nil {
		t.Fatalf("a headingless over-cap body must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the body exceeds the cap and must be marked truncated")
	}
	for _, kept := range []string{"Alpha opens the notes", "Bravo continues the notes"} {
		if !strings.Contains(doc.Content, kept) {
			t.Fatalf("content %s must keep the leading paragraph %q", shortContent(doc.Content), kept)
		}
	}
	for _, dropped := range []string{"Charlie adds to the notes", "Delta keeps the notes going", "Echo ends the notes"} {
		if strings.Contains(doc.Content, dropped) {
			t.Fatalf("content %s must drop the trailing paragraph %q whole", shortContent(doc.Content), dropped)
		}
	}
	m := markerMatch(t, reItemsMarker, doc.Content, "whole-paragraph marker")
	if m[1] != "3" || m[2] != "paragraphs" {
		t.Fatalf("marker counts %s %s, want 3 paragraphs", m[1], m[2])
	}
	if !strings.HasSuffix(doc.Content, " chars)\n") {
		t.Fatalf("content %s must end with the marker", shortContent(doc.Content))
	}
	checkCapBound(t, doc, 400)
}

func TestExtractHeadinglessSingleParagraphOverCap(t *testing.T) {
	// Case 2: a headingless body of ONE paragraph of six lines (392
	// runes measured) against a 199-char cap: no whole paragraph can
	// drop, so the paragraph is cut at its last line boundary that fits -
	// the first three lines, 199 runes - and the tail is counted.
	doc, err := read.Extract("http://example.org/lines", pageResult(multiLineParagraphPage(), "text/html; charset=utf-8"), 199)
	if err != nil {
		t.Fatalf("a headingless over-cap body must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the paragraph exceeds the cap and must be marked truncated")
	}
	if !strings.Contains(doc.Content, "Lorem three carrying the third line of the very same paragraph.") {
		t.Fatalf("content %s must keep the third line whole: the cut lands at a line boundary", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "Lorem four") {
		t.Fatalf("content %s must cut at the last line boundary that fits, not keep the fourth line", shortContent(doc.Content))
	}
	markerMatch(t, reTailCutMarker, doc.Content, "tail-cut marker for the omitted lines")
	checkCapBound(t, doc, 199)
}

func TestExtractSingleLineOverCap(t *testing.T) {
	// Case 3: a headingless body of one 1500-rune line against a
	// 1000-char cap: the cut descends to runes and lands exactly at the
	// cap, the tail 500 runes counted.
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>One Line</title></head><body><article><p>" +
		strings.Repeat("w", 1500) + "</p></article></body></html>"

	doc, err := read.Extract("http://example.org/line", pageResult(page, "text/html; charset=utf-8"), 1000)
	if err != nil {
		t.Fatalf("a headingless over-cap body must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the body exceeds the cap and must be marked truncated")
	}
	if !strings.HasPrefix(doc.Content, strings.Repeat("w", 1000)) {
		t.Fatalf("content must keep the first 1000 runes of the body: %d runes", len([]rune(doc.Content)))
	}
	if rest := strings.TrimPrefix(doc.Content, strings.Repeat("w", 1000)); !strings.HasPrefix(rest, "\n") {
		t.Fatal("the rune cut must land exactly at the 1000-char cap, never past it")
	}
	if !strings.Contains(doc.Content, "… 500 chars omitted") {
		t.Fatalf("content %s, want the tail-cut marker for the 500 omitted runes", shortContent(doc.Content))
	}
	checkCapBound(t, doc, 1000)
}

func TestExtractOversizeFirstSectionMixed(t *testing.T) {
	// Case 4 (the D2 shape): a 152-rune preamble, a first section of four
	// 116-rune paragraphs (485-rune chunk) and two later sections (69 and
	// 75-rune chunks), all measured. At a 450-char cap the later sections
	// drop whole, then the first section's trailing paragraphs drop
	// whole: the heading line and the first paragraphs stay and the
	// marker is the mixed sections-plus-paragraphs form. Selected-data-only
	// budgeting gives the default view the full 450; the retired outline-first budget
	// also charged the three-entry outline its measured 78 runes
	// (probe 0223), so its equivalent cap was 528.
	doc, err := read.Extract("http://example.org/mixed", pageResult(mixedFirstSectionPage(), "text/html; charset=utf-8"), 450)
	if err != nil {
		t.Fatalf("an over-cap page must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the page exceeds the cap and must be marked truncated")
	}
	for _, kept := range []string{"Preamble carries intro", "## Volume One", "V1P1 carries", "V1P2 carries"} {
		if !strings.Contains(doc.Content, kept) {
			t.Fatalf("content %s must keep %q", shortContent(doc.Content), kept)
		}
	}
	for _, dropped := range []string{"V1P3", "V1P4", "## Tail Section", "## Last Section", "Tailsection body", "Lastsection body"} {
		if strings.Contains(doc.Content, dropped) {
			t.Fatalf("content %s must drop %q whole", shortContent(doc.Content), dropped)
		}
	}
	m := markerMatch(t, reMixedMarker, doc.Content, "mixed sections-plus-paragraphs marker")
	if m[1] != "2" || m[2] != "2" {
		t.Fatalf("marker counts %s sections and %s paragraphs, want 2 and 2", m[1], m[2])
	}
	checkCapBound(t, doc, 450)
	outlineDoc := outlineView(t, mixedFirstSectionPage(), 0)
	if len(outlineDoc.Outline) != 3 {
		t.Fatalf("outline has %d entries, want all three sections listed", len(outlineDoc.Outline))
	}
}

func TestExtractHeadingLineAloneOverCap(t *testing.T) {
	// Case 5: the one section's heading line is 138 runes (measured)
	// against a 50-char cap. A section is never reduced below its heading
	// line, so it drops entirely: the content is just the marker counting
	// it, and the explicit outline view still lists the section. The old
	// outline-first budget charged the long heading's 274-rune outline entry first
	// (measured, probe 0223), so its equivalent cap was 324.
	doc, err := read.Extract("http://example.org/notice", pageResult(oversizeHeadingPage(), "text/html; charset=utf-8"), 50)
	if err != nil {
		t.Fatalf("an over-cap page must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the section exceeds the cap and must be marked truncated")
	}
	if doc.Content != "… 1 sections omitted (138 chars)\n" {
		t.Fatalf("content %q, want just the marker counting the dropped section", doc.Content)
	}
	outlineDoc := outlineView(t, oversizeHeadingPage(), 0)
	if len(outlineDoc.Outline) != 1 || outlineDoc.Outline[0].Title != oversizeHeading || outlineDoc.Outline[0].Chars != 138 {
		t.Fatalf("outline %v, want the dropped section still listed with its 138 runes", outlineDoc.Outline)
	}
}

func TestExtractSectionViewOversizeMatchCut(t *testing.T) {
	// Case 6: --section with exactly one matched section ("Cut Here",
	// 276 runes alone) against a 120-char cap: it is never kept whole -
	// the heading line and the first paragraph (89 runes, 102 joined)
	// stay and the trailing two paragraphs drop, counted.
	// Only the matched section entry draws first (20 runes measured, probe
	// 0223), leaving the content its measured 120: 120 + 20 = 140. The old
	// outline-first budget also charged narrowSectionPage's two-entry outline (33
	// runes), so its equivalent cap was 173.
	doc := sectionView(t, narrowSectionPage(), []string{"cut-here"}, 140)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "cut-here" {
		t.Fatalf("sections %v, want the one matched section", doc.Sections)
	}
	if !strings.Contains(doc.Content, "## Cut Here") || !strings.Contains(doc.Content, "NarrowP1 carries") {
		t.Fatalf("content %s must keep the heading line and the first paragraph", shortContent(doc.Content))
	}
	if !strings.Contains(doc.Content, "and closes here.") {
		t.Fatalf("content %s must keep the first paragraph whole: its closing words survive", shortContent(doc.Content))
	}
	if reTailCutMarker.MatchString(doc.Content) {
		t.Fatalf("content %s carries a tail-cut marker: the first paragraph fits the content budget whole", shortContent(doc.Content))
	}
	for _, dropped := range []string{"NarrowP2", "NarrowP3"} {
		if strings.Contains(doc.Content, dropped) {
			t.Fatalf("content %s must drop the trailing paragraph %q whole", shortContent(doc.Content), dropped)
		}
	}
	m := markerMatch(t, reItemsMarker, doc.Content, "whole-paragraph marker")
	if m[1] != "2" || m[2] != "paragraphs" {
		t.Fatalf("marker counts %s %s, want 2 paragraphs", m[1], m[2])
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	checkCapBound(t, doc, 120)
}

func TestExtractLinksViewSingleLinkOverCap(t *testing.T) {
	// Case 7: --links with one link whose text alone exceeds the cap -
	// 60 text runes over the 23-rune url http://example.org/kept, an
	// 83-rune entry against a 30-char selected-data-only cap. A links view
	// never clips an entry and never skips to a later one; the whole prefix
	// is empty, reported as links: [] with truncated true and no marker
	// prose. The retired outline-first budget also charged the one-entry outline 18
	// runes (probe 0223), and the old links fill clipped the URL; its
	// equivalent cap was 48.
	doc := linksView(t, longTextLinkPage(), 30)

	if len(doc.Links) != 0 {
		t.Fatalf("links %v, want no entry when the first whole link exceeds the cap", doc.Links)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	requireJSONArray(t, doc, "links", 0)
	requireJSONAbsent(t, doc, "content", "chars", "outline", "sections")
}

func TestExtractExactlyAtCap(t *testing.T) {
	// Case 8 (regression): the three-paragraph body's joined content is
	// exactly 206 runes at the measured cap. Nothing was dropped or cut,
	// so truncated is false, the content is whole and no marker appears.
	doc, err := read.Extract("http://example.org/exact", pageResult(exactFitPage(), "text/html; charset=utf-8"), 206)
	if err != nil {
		t.Fatalf("an at-cap body must extract: %v", err)
	}
	if doc.Truncated {
		t.Fatal("the body lands exactly at the cap: nothing was dropped or cut")
	}
	if doc.Chars != 206 {
		t.Fatalf("chars %d, want the measured 206 runes of the whole joined body", doc.Chars)
	}
	if strings.Contains(doc.Content, "…") {
		t.Fatalf("content %s, want no truncation marker at the cap", shortContent(doc.Content))
	}
	for _, para := range []string{
		"First paragraph of the exact fit body carries plain words here.",
		"Second paragraph of the exact fit body carries more plain words here.",
		"Third paragraph of the exact fit body carries the closing words here.",
	} {
		if !strings.Contains(doc.Content, para) {
			t.Fatalf("content %s must carry the whole paragraph %q", shortContent(doc.Content), para)
		}
	}
}

// --- the absolute cap, review pins (job 0178): the four findings and the
// five uncovered corners of job 0177's review, appended to the job-0175
// pins in their idioms. Cases 4, 5, 6, 7 and 8 were measured green against
// their expected outcome and are regression pins; cases 1, 2 and 3 pin
// behaviour the cascade does not have yet and fail for their intended
// reason. Every size in a comment below is measured through the real
// pipeline. ---

// atCapWordPage is a headingless body of exactly 400 runes - one
// paragraph of 400 w runes - whose joined content is 401 runes with the
// body's terminating newline (measured).
func atCapWordPage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Full Width</title></head><body><article><p>` +
		strings.Repeat("w", 400) + `</p></article></body></html>`
}

// oversizeCodeText is the fenced probe body: 30 lines of 60 runes with a
// blank line after every fifth, 1806 runes in all (measured). Between its
// fence lines the markdown block is 1813 runes.
func oversizeCodeText() string {
	var b strings.Builder
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "line-%02d carries placeholder words of the fenced probe body.\n", i)
		if i%5 == 4 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// oversizeFencePage is a headingless body that is ONE fenced code block
// alone: the 1813-rune block, nothing else (measured).
func oversizeFencePage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Fenced Probe</title></head><body><article><pre><code>` +
		oversizeCodeText() + `</code></pre></article></body></html>`
}

// oversizeFenceSectionPage is a 64-rune preamble paragraph, then the
// "Fenced Body" section whose chunk is its 14-rune heading line and that
// one 1813-rune fence - 1829 runes measured.
func oversizeFenceSectionPage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Fenced Report</title></head><body><article>` +
		`<p>Preamble prose for the fenced report with ordinary words in it.</p>` +
		`<h2>Fenced Body</h2><pre><code>` + oversizeCodeText() + `</code></pre></article></body></html>`
}

// fourBacktickCodeText carries an inner ``` pair around a blank line, so
// html2md answers with the longer outer run (the project's AGENTS.md
// fence trap): 1768 runes measured, 1777 between the ```` lines.
func fourBacktickCodeText() string {
	var b strings.Builder
	b.WriteString("outer fence probe opens here.\n\n")
	b.WriteString("```\n")
	b.WriteString("inner-fenced line stays inside the outer block.\n")
	b.WriteString("```\n\n")
	for i := 0; i < 28; i++ {
		fmt.Fprintf(&b, "tail-%02d carries placeholder words of the longer probe body.\n", i)
	}
	return b.String()
}

// fourBacktickFencePage is one section, "Nested Block", whose chunk is its
// 15-rune heading line and a 1777-rune four-backtick fence - 1794 runes
// measured, and the pipeline really emits the ```` run (measured).
func fourBacktickFencePage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Nested Fence</title></head><body><article>` +
		`<h2>Nested Block</h2><pre><code>` + fourBacktickCodeText() + `</code></pre></article></body></html>`
}

// preambleOversizeHeadingPreamble is the 100-rune preamble paragraph of
// preambleOversizeHeadingPage (measured).
var preambleOversizeHeadingPreamble = strings.Repeat("preamble ", 11) + "w"

// preambleOversizeHeadingPage is that 100-rune preamble, then one section
// whose heading line alone is the 138-rune oversizeHeading - preamble and
// heading joined are 240 runes (measured).
func preambleOversizeHeadingPage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Notice Page</title></head><body><article>` +
		`<p>` + preambleOversizeHeadingPreamble + `</p><h2>` + oversizeHeading + `</h2></article></body></html>`
}

// lineCutSectionPage is one section, "Broken Lines": its 15-rune heading
// line, a first paragraph of three hard-broken lines of 63, 64 and 65
// runes (198 with the two hard-break pairs), then a 66-rune second
// paragraph (measured).
func lineCutSectionPage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Cut Lines</title></head><body><article>` +
		`<h2>Broken Lines</h2>` +
		`<p>` + strings.Join([]string{
		"Broken one carries the first hard-broken line of the paragraph.",
		"Broken two carries the second hard-broken line of the paragraph.",
		"Broken three carries the third hard-broken line of the paragraph.",
	}, "<br>") + `</p>` +
		`<p>Trailing paragraph of the broken-line section carries plain words.</p>` +
		`</article></body></html>`
}

func TestExtractExactAtJoinedWidthCap(t *testing.T) {
	// Case 1 (finding: assemble reports truncated whenever the cascade
	// ran). A headingless body of exactly 400 runes against a 400-char
	// cap: its joined content is 401 runes with its terminator, so the
	// cascade runs but nothing is dropped or cut. The one-newline
	// overshoot is the accepted exception - truncated stays false, no
	// marker appears, and the body is emitted whole.
	doc, err := read.Extract("http://example.org/full", pageResult(atCapWordPage(), "text/html; charset=utf-8"), 400)
	if err != nil {
		t.Fatalf("a headingless body of exactly the cap must extract: %v", err)
	}
	if doc.Truncated {
		t.Fatalf("content is %d runes of a %d-char cap: nothing was dropped or cut, truncated must be false", doc.Chars, 400)
	}
	if strings.Contains(doc.Content, "…") {
		t.Fatalf("content %s, want no truncation marker: nothing was dropped or cut", shortContent(doc.Content))
	}
	if !strings.HasPrefix(doc.Content, strings.Repeat("w", 400)) {
		t.Fatalf("content must start with the 400-rune body emitted whole: %d runes", doc.Chars)
	}
	if doc.Chars != 401 {
		t.Fatalf("chars %d, want the measured 401 runes of the body and its terminator", doc.Chars)
	}
}

func TestExtractOversizeFenceAtomic(t *testing.T) {
	// Case 2 (finding: the line/rune cut takes blocks[0] even when it is a
	// fenced block, so an oversize fence is cut inside and emitted without
	// its closing fence). A fence is atomic - never cut inside - so an
	// oversize one drops whole and is counted.
	//
	// Variant 1: a headingless body that is one 1813-rune fence (measured)
	// against a 400-char cap. The whole block drops and the content is
	// just the marker counting it, with no fence line at all.
	doc, err := read.Extract("http://example.org/fence", pageResult(oversizeFencePage(), "text/html; charset=utf-8"), 400)
	if err != nil {
		t.Fatalf("a headingless over-cap fence must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the fence exceeds the cap; truncated must be true")
	}
	if doc.Content != "… 1 paragraphs omitted (1813 chars)\n" {
		t.Fatalf("content %s, want just the marker counting the measured 1813-rune block", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "```") {
		t.Fatalf("content %s carries a fence line: the block is atomic and must never be emitted cut", shortContent(doc.Content))
	}

	// Variant 2: a 64-rune preamble, then a section whose body is that same
	// oversize fence. The preamble and the heading line are kept, the
	// fence drops whole and is counted, and no fence line is emitted.
	doc, err = read.Extract("http://example.org/fenced", pageResult(oversizeFenceSectionPage(), "text/html; charset=utf-8"), 400)
	if err != nil {
		t.Fatalf("a page whose section is one over-cap fence must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the fence exceeds the cap; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "Preamble prose for the fenced report") {
		t.Fatalf("content %s, want the preamble kept whole", shortContent(doc.Content))
	}
	if !strings.Contains(doc.Content, "## Fenced Body") {
		t.Fatalf("content %s, want the section's heading line kept", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "```") {
		t.Fatalf("content %s carries a fence line: the block is atomic and must never be emitted cut", shortContent(doc.Content))
	}
	m := markerMatch(t, reItemsMarker, doc.Content, "whole-fence marker")
	if m[1] != "1" || m[2] != "paragraphs" || m[3] != "1813" {
		t.Fatalf("marker counts %s %s of %s chars, want the one measured 1813-rune fence", m[1], m[2], m[3])
	}
}

func TestExtractFourBacktickFenceAtomic(t *testing.T) {
	// Case 3 (finding: capCutOne takes paragraphs from capBlocks, whose
	// fence toggle must close a four-backtick fence only on a run at least
	// as long, so an inner ``` line and the blank line after it never split
	// the block and leave it unbalanced - the AGENTS.md html2md trap). The
	// whole ````…```` block is one atomic paragraph: the emitted content
	// carries the complete outer fence or none of it, never an unbalanced
	// or split one.
	//
	// Measured: the "Nested Block" chunk is 1794 runes - the 15-rune
	// heading line and a 1777-rune four-backtick fence. At a 400-char cap
	// the fence alone is over the cap, so the atomic block drops whole:
	// none of it survives and the marker counts the one paragraph.
	doc, err := read.Extract("http://example.org/nested", pageResult(fourBacktickFencePage(), "text/html; charset=utf-8"), 400)
	if err != nil {
		t.Fatalf("a page whose section is one over-cap four-backtick fence must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the fence exceeds the cap; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "## Nested Block\n") {
		t.Fatalf("content %s, want the section's heading line kept", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "```") {
		t.Fatalf("content %s carries a partial outer fence: the ````…```` block is atomic, whole or absent", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "tail-27") {
		t.Fatalf("content %s carries the fence's tail: the block is atomic and must never be split", shortContent(doc.Content))
	}
	m := markerMatch(t, reItemsMarker, doc.Content, "whole-fence marker")
	if m[1] != "1" || m[2] != "paragraphs" || m[3] != "1777" {
		t.Fatalf("marker counts %s %s of %s chars, want the one measured 1777-rune fence", m[1], m[2], m[3])
	}
}

func TestExtractLinksURLExactlyAtCap(t *testing.T) {
	// Case 4: --links on linksCapPage (five 41-rune whole entries) with a
	// 21-char cap. Even the URL alone (21 runes) is only part of a 41-rune
	// entry, and a links view never clips or skips ahead: no entry fits, so
	// links is [] with truncated true and no marker prose. The old links
	// fill clipped the entry at its URL boundary instead.
	doc := linksView(t, linksCapPage, 21)

	if len(doc.Links) != 0 {
		t.Fatalf("links %v, want []: a whole 41-rune entry cannot fit a 21-char cap", doc.Links)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	requireJSONArray(t, doc, "links", 0)
	requireJSONAbsent(t, doc, "content", "chars", "outline", "sections")
}

func TestExtractPreambleOversizeHeadingSection(t *testing.T) {
	// Case 5 (regression, measured): the default view with a 100-rune
	// preamble paragraph and one section whose heading line alone is 138
	// runes - 240 joined - at a 200-char cap. The preamble fits and is
	// kept whole; the section is never reduced below its heading line, so
	// it drops whole and is counted, and no bare heading is emitted.
	// Selected-data-only budgeting gives the default view the full 200;
	// the retired outline-first budget charged the 274-rune outline entry first
	// (measured, probe 0223), so its equivalent cap was 474.
	doc, err := read.Extract("http://example.org/notice", pageResult(preambleOversizeHeadingPage(), "text/html; charset=utf-8"), 200)
	if err != nil {
		t.Fatalf("a page with an oversize heading section must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the page exceeds the cap and must be marked truncated")
	}
	if doc.Content != preambleOversizeHeadingPreamble+"\n\n… 1 sections omitted (138 chars)\n" {
		t.Fatalf("content %s, want the 100-rune preamble whole and the dropped section counted", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "## Overflow notice") {
		t.Fatalf("content %s must not emit the bare heading line", shortContent(doc.Content))
	}
	outlineDoc := outlineView(t, preambleOversizeHeadingPage(), 0)
	if len(outlineDoc.Outline) != 1 || outlineDoc.Outline[0].Chars != 138 {
		t.Fatalf("outline %v, want the dropped section still listed with its measured 138 runes", outlineDoc.Outline)
	}
}

func TestExtractSectionViewLineAndParagraphCut(t *testing.T) {
	// Case 6 (regression, measured): --section with the one matched
	// section - heading line, a first paragraph of three hard-broken lines
	// (198 runes), then a 66-rune second paragraph. A 200-char cap admits
	// exactly the heading plus the first two lines (147 joined): the cut
	// stops at that line boundary, the second paragraph drops whole and
	// the third line is the tail cut. The markers are the composed form on
	// separate trailing lines, the whole-item line first.
	// Only the matched section entry draws first (28 runes measured, probe
	// 0223), leaving the content its measured 200: 200 + 28 = 228. The old
	// outline-first budget also charged the one-entry outline (28 runes), so its
	// equivalent cap was 256.
	doc := sectionView(t, lineCutSectionPage(), []string{"broken-lines"}, 228)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "broken-lines" {
		t.Fatalf("sections %v, want the one matched section", doc.Sections)
	}
	if !strings.HasPrefix(doc.Content, "## Broken Lines\n\nBroken one carries the first hard-broken line of the paragraph.  \nBroken two carries the second hard-broken line of the paragraph.\n") {
		t.Fatalf("content %s, want the heading line and the first two hard-broken lines", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "Broken three") {
		t.Fatalf("content %s must cut at the last line boundary that fits, not keep the third line", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "Trailing paragraph") {
		t.Fatalf("content %s must drop the trailing paragraph whole", shortContent(doc.Content))
	}
	whole := markerMatch(t, reItemsMarker, doc.Content, "whole-paragraph marker")
	if whole[1] != "1" || whole[2] != "paragraphs" || whole[3] != "66" {
		t.Fatalf("marker counts %s %s of %s chars, want the measured 66-rune trailing paragraph", whole[1], whole[2], whole[3])
	}
	tail := markerMatch(t, reTailCutMarker, doc.Content, "tail-cut marker for the omitted third line")
	if tail[1] != "68" {
		t.Fatalf("tail marker counts %s chars, want the measured 68-rune cut", tail[1])
	}
	if !strings.HasSuffix(doc.Content, "… 1 paragraphs omitted (66 chars)\n… 68 chars omitted\n") {
		t.Fatalf("content %s, want the composed marker, the whole-item line first", shortContent(doc.Content))
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	checkCapBound(t, doc, 200)
}

func TestExtractLinksURLAloneOverCap(t *testing.T) {
	// Case 8: --links on longTextLinkPage (60-rune text over the 23-rune
	// URL, an 83-rune entry). A 28-char cap admits no whole entry: a link
	// is never clipped at its URL nor skipped ahead, so the array is []
	// with truncated true and no marker prose. The old links fill stole a
	// partial URL from the same cap (after the retired 18-rune outline
	// charge).
	doc := linksView(t, longTextLinkPage(), 28)

	if len(doc.Links) != 0 {
		t.Fatalf("links %v, want no entry when the whole 83-rune link exceeds the cap", doc.Links)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	requireJSONArray(t, doc, "links", 0)
	requireJSONAbsent(t, doc, "content", "chars", "outline", "sections")
}

// --- the absolute cap, second review pins (job 0181): the three
// pin-worthy corners of job 0180's review, in the job-0175/0178 idioms.
// Cases 1 and 2 were measured green against their expected outcome and
// are regression pins; case 3 pins behaviour the cascade does not have
// yet - the one-newline terminator gap of the 0178 pin, one level up in
// the item-fit measure - and fails for that reason. Every size in a
// comment below is measured through the real pipeline. ---

// preambleFenceDefaultPage is a headingless preamble that is ONE 1120-rune
// fenced code block - 21 code lines of 52 runes with their newlines (1113
// runes) between the fence lines - then one "## Tiny" section whose chunk
// is its 7-rune heading line and a 29-rune paragraph, 38 runes measured.
func preambleFenceDefaultPage() string {
	var b strings.Builder
	b.WriteString(`<pre><code>`)
	for i := 0; i < 21; i++ {
		fmt.Fprintf(&b, "pre-%02d carries placeholder words of the fence block.\n", i)
	}
	b.WriteString(`</code></pre><h2>Tiny</h2><p>Tiny section body words here.</p>`)
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Fence Preamble</title></head><body><article>` +
		b.String() + `</article></body></html>`
}

// linesCutFencePage is one "## Tail" section whose first paragraph is three
// hard-broken lines of 64, 65 and 66 runes (201 with the two hard-break
// pairs), then, after a blank line, a small 30-rune fenced code block; the
// chunk is 242 runes measured. A 100-char cap admits the 7-rune heading
// line plus the first line only (73 joined).
func linesCutFencePage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Hard Line Notes</title></head><body><article>` +
		`<h2>Tail</h2><p>` + strings.Join([]string{
		"Tail line one carries the first hard-broken line of the section.",
		"Tail line two carries the second hard-broken line of the section.",
		"Tail line three carries the third hard-broken line of the section.",
	}, "<br>") + `</p><pre><code>short fence line here.</code></pre>` +
		`</article></body></html>`
}

// twoSectionsAtCapPage is two sections with no preamble: "Alpha Section"
// with a 83-rune paragraph (chunk 101 runes) and "Bravo Section" with a
// 91-rune paragraph (chunk 109 runes) - both measured. Their joined content
// is 212 runes (101 + the two-newline join + 109), exactly the cap the test
// sets, and 213 with the body's terminating newline.
func twoSectionsAtCapPage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Two Sections</title></head><body><article>` +
		`<h2>Alpha Section</h2><p>Alpha body carries ` + strings.Repeat("first ", 8) + `and closes here.</p>` +
		`<h2>Bravo Section</h2><p>Bravo body carries ` + strings.Repeat("second ", 8) + `and closes here.</p>` +
		`</article></body></html>`
}

func TestExtractPreambleFenceDefaultView(t *testing.T) {
	// Case 1 (regression, measured): the default view's preamble is one
	// 1120-rune fenced code block, then one short "## Tiny" section (38
	// runes), at a 400-char cap. The fence over the cap drops whole and is
	// counted as a dropped paragraph, the section drops whole behind it:
	// nothing but the mixed sections-plus-paragraphs marker is emitted,
	// counting the 1120-rune fence plus the 38-rune section chunk (1158),
	// with no fence line at all, and the outline still lists the section.
	doc, err := read.Extract("http://example.org/fence-preamble", pageResult(preambleFenceDefaultPage(), "text/html; charset=utf-8"), 400)
	if err != nil {
		t.Fatalf("a page whose preamble is one over-cap fence must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the preamble fence exceeds the cap; truncated must be true")
	}
	if strings.Contains(doc.Content, "```") {
		t.Fatalf("content %s carries a fence line: the block is atomic and must never be emitted cut", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "pre-00") {
		t.Fatalf("content %s carries the preamble's code text: the fence block must drop whole", shortContent(doc.Content))
	}
	if doc.Content != "… 1 sections, 1 paragraphs omitted (1158 chars)\n" {
		t.Fatalf("content %s, want just the mixed marker counting the measured 1120-rune fence and 38-rune section", shortContent(doc.Content))
	}
	m := markerMatch(t, reMixedMarker, doc.Content, "mixed sections-plus-paragraphs marker")
	if m[1] != "1" || m[2] != "1" || m[3] != "1158" {
		t.Fatalf("marker counts %s sections, %s paragraphs of %s chars, want 1, 1 and the measured 1158", m[1], m[2], m[3])
	}
	outlineDoc := outlineView(t, preambleFenceDefaultPage(), 0)
	if len(outlineDoc.Outline) != 1 || outlineDoc.Outline[0].ID != "tiny" || outlineDoc.Outline[0].Title != "Tiny" || outlineDoc.Outline[0].Chars != 38 {
		t.Fatalf("outline %v, want the dropped section still listed with its measured 38 runes", outlineDoc.Outline)
	}
}

func TestExtractLinesCutAndFenceDropped(t *testing.T) {
	// Case 2 (regression, measured): the "## Tail" section's first
	// paragraph is three hard-broken lines (201 runes), then a blank line
	// and a 30-rune fenced code block; cap 100 admits the heading line plus
	// the first line (73 joined) only. The fence block drops whole and is
	// counted, the trailing two lines are cut, and the marker is the
	// composed form on two separate trailing lines - the whole-item line
	// first, counting the measured 30-rune fence, then the 137 cut runes.
	doc, err := read.Extract("http://example.org/tail", pageResult(linesCutFencePage(), "text/html; charset=utf-8"), 100)
	if err != nil {
		t.Fatalf("a page whose section is hard-broken lines and a fence must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the section exceeds the cap; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "## Tail\n\nTail line one carries the first hard-broken line of the section.\n") {
		t.Fatalf("content %s, want the heading line and the first hard-broken line kept whole", shortContent(doc.Content))
	}
	for _, cut := range []string{"Tail line two", "Tail line three"} {
		if strings.Contains(doc.Content, cut) {
			t.Fatalf("content %s must cut at the last line boundary that fits, not keep %q", shortContent(doc.Content), cut)
		}
	}
	for _, dropped := range []string{"short fence line here", "```"} {
		if strings.Contains(doc.Content, dropped) {
			t.Fatalf("content %s must drop the fence block whole, not keep %q", shortContent(doc.Content), dropped)
		}
	}
	whole := markerMatch(t, reItemsMarker, doc.Content, "whole-paragraph marker for the dropped fence")
	if whole[1] != "1" || whole[2] != "paragraphs" || whole[3] != "30" {
		t.Fatalf("marker counts %s %s of %s chars, want the measured 30-rune fence block", whole[1], whole[2], whole[3])
	}
	tail := markerMatch(t, reTailCutMarker, doc.Content, "tail-cut marker for the cut lines")
	if tail[1] != "137" {
		t.Fatalf("tail marker counts %s chars, want the measured 137-rune cut", tail[1])
	}
	if !strings.HasSuffix(doc.Content, "… 1 paragraphs omitted (30 chars)\n… 137 chars omitted\n") {
		t.Fatalf("content %s, want the composed marker as two trailing lines, the whole-item line first", shortContent(doc.Content))
	}
	checkCapBound(t, doc, 100)
}

func TestExtractTwoSectionsExactlyAtCap(t *testing.T) {
	// Case 3 (measured): the item-fit measure charges the content's
	// terminator newline, like the join accounting of the section view.
	// Two sections whose chunks measure 101 and 109 runes - 212 joined
	// (101 + the two-newline join + 109) and 213 with the body's
	// terminating newline, which is the cap that keeps both. One rune
	// less, cap 212, drops the last section whole and counts its 109
	// runes in the marker. Selected-data-only budgeting gives the default
	// view the full cap: 213 and 212. The retired outline-first budget also charged
	// the two-entry outline its measured 60 runes (probe 0223), so its
	// equivalent caps were 273 and 272.
	all, err := read.Extract("http://example.org/two-sections", pageResult(twoSectionsAtCapPage(), "text/html; charset=utf-8"), 213)
	if err != nil {
		t.Fatalf("a page landing at the charged cap must extract: %v", err)
	}
	outlineDoc := outlineView(t, twoSectionsAtCapPage(), 0)
	if len(outlineDoc.Outline) != 2 || outlineDoc.Outline[0].Chars != 101 || outlineDoc.Outline[1].Chars != 109 {
		t.Fatalf("outline %v, want the measured 101- and 109-rune chunks: 101 + 2 + 109 is the 212-rune joined width, 213 with the terminator", outlineDoc.Outline)
	}
	if all.Truncated {
		t.Fatal("the whole content with its terminator lands exactly at the cap: nothing was dropped or cut, truncated must be false")
	}
	if strings.Contains(all.Content, "…") {
		t.Fatalf("content %s, want no truncation marker: nothing was dropped or cut", shortContent(all.Content))
	}
	for _, kept := range []string{"## Alpha Section", "Alpha body carries", "## Bravo Section", "Bravo body carries"} {
		if !strings.Contains(all.Content, kept) {
			t.Fatalf("content %s must keep %q whole", shortContent(all.Content), kept)
		}
	}
	if all.Chars != 213 {
		t.Fatalf("chars %d, want the measured whole content: the 212-rune joined width plus the terminating newline", all.Chars)
	}

	// One rune short of the charged width: the second section drops whole.
	one, err := read.Extract("http://example.org/two-sections", pageResult(twoSectionsAtCapPage(), "text/html; charset=utf-8"), 212)
	if err != nil {
		t.Fatalf("a page one rune over the cap must extract: %v", err)
	}
	if !one.Truncated {
		t.Fatal("the charged content exceeds the 212-rune cap: truncated must be true")
	}
	for _, kept := range []string{"## Alpha Section", "Alpha body carries"} {
		if !strings.Contains(one.Content, kept) {
			t.Fatalf("content %s must keep the first section's %q whole", shortContent(one.Content), kept)
		}
	}
	if strings.Contains(one.Content, "Bravo") {
		t.Fatalf("content %s must drop the second section whole, not keep its text", shortContent(one.Content))
	}
	if !strings.Contains(one.Content, "… 1 sections omitted (109 chars)") {
		t.Fatalf("content %s, want the exact one-section marker counting the measured 109-rune chunk", shortContent(one.Content))
	}
	if one.Chars != 136 {
		t.Fatalf("chars %d, want the measured 136: the 101-rune kept section, the join and the marker line, respecting cap 212 plus the marker", one.Chars)
	}
}

// --- M8 task 2: the content-type branch (DESIGN §7 content-types block,
// DECISIONS 2026-11-27; architect job 0173, task 2). The branch keys on
// the response's declared media type - the Content-Type up to ";",
// trimmed, lowercased. Every fixture below was measured through the real
// pipeline (read.Extract / read.ExtractView on a constructed FetchResult)
// before pinning, and each case comment carries that measurement. Cases 1
// to 6 pin behaviour the branch does not have yet - today every body goes
// through the HTML pipeline - and fail for that reason; the HTML
// regressions (case 7's new explicit branch case), the absent
// Content-Type case (case 8) and the two body-threshold cases pin
// behaviour that exists today and must stay green. Two follow-up pins
// extend the same contract: application/octet-stream joins the refusal
// class, and a header that is not a syntactically valid media type (no
// "/") is unrecognized and keeps the HTML pipeline. ---

// unsupportedTypeCode is the DESIGN §7 taxonomy code for a media type read
// does not extract. It becomes read.CodeUnsupportedType when the writer
// lands that constant in internal/read/model.go; pinning the taxonomy
// string keeps this suite compiling and running, so the refusal cases fail
// on behaviour rather than on a missing identifier. The exit-5 mapping is
// the CLI's and is not pinned here.
const unsupportedTypeCode = "unsupported_type"

// checkBodyVerbatim fails unless content carries exactly the body's lines,
// in order, byte for byte - trailing spaces and blank lines included. The
// one permitted difference is the body's terminating newline, which every
// content payload of the pipeline carries (joinParts): a writer that
// emits the body with or without its own final newline passes either way,
// one that reflows, escapes or trims a line does not.
func checkBodyVerbatim(t *testing.T, doc *read.Document, body string) {
	t.Helper()
	want := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	got := strings.Split(strings.TrimSuffix(doc.Content, "\n"), "\n")
	if len(got) != len(want) {
		t.Fatalf("content has %d lines, want the body's %d verbatim: %s", len(got), len(want), shortContent(doc.Content))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("content line %d is %q, want the body's line verbatim %q", i+1, got[i], want[i])
		}
	}
	if doc.Chars != len([]rune(doc.Content)) {
		t.Fatalf("chars %d, want the rune count of content (%d)", doc.Chars, len([]rune(doc.Content)))
	}
}

// plainHardBreakBody is the case 1 fixture: 196 runes over six lines, with
// hard line breaks, a blank line, a literal "#" line, underscores,
// brackets and braces, trailing spaces and a backslash plus literal ticks.
const plainHardBreakBody = "Release notes for the plain endpoint.\n" +
	"\n" +
	"# not a heading: this line stays literal\n" +
	"config_load takes a[b] and c{d} unchanged\n" +
	"trailing spaces survive here   \n" +
	"last line with a backslash \\ and a `tick`\n"

func TestExtractContentTypePlainVerbatim(t *testing.T) {
	// Case 1: a text/plain body with hard line breaks passes through
	// verbatim. Measured pre-fix through the HTML pipeline, the body is
	// reflowed into one 197-rune line carrying markdown escapes
	// ("config\_load takes a\[b]", "a \`tick\`"); the passthrough branch
	// emits the 196-rune body as written, newlines and escapes untouched,
	// with title and lang empty and the response's Content-Type echoed.
	doc, err := read.Extract("http://example.org/plain", pageResult(plainHardBreakBody, "text/plain; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a text/plain body must extract: %v", err)
	}
	for _, escaped := range []string{"\\#", "\\[", "\\_", "\\`"} {
		if strings.Contains(doc.Content, escaped) {
			t.Fatalf("content %s carries the markdown escape %q: the passthrough branch escapes nothing", shortContent(doc.Content), escaped)
		}
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty: a passthrough body has no document metadata", doc.Title, doc.Lang)
	}
	if doc.ContentType != "text/plain; charset=utf-8" {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
	if doc.Truncated {
		t.Fatalf("a 196-rune body under the 20000 default is not truncated: %d chars", doc.Chars)
	}
	checkBodyVerbatim(t, doc, plainHardBreakBody)
	// Only text/markdown feeds its own ATX headings into the section model,
	// so the literal "#" line above never becomes a section.
	outlineDoc := outlineViewType(t, plainHardBreakBody, "text/plain; charset=utf-8", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a text/plain body's heading-looking lines are not sections", outlineDoc.Outline)
	}
}

// plainCascadeParagraphs is the case 2 fixture's five blank-line separated
// paragraphs, measured 159, 160, 202, 160 and 139 runes; joined with four
// blank-line joins and the terminating newline the body is 829 runes.
func plainCascadeParagraphs() []string {
	return []string{
		"Alfa paragraph carries " + strings.Repeat("alpha ", 20) + "and closes here.",
		"Bravo paragraph carries " + strings.Repeat("bravo ", 20) + "and closes here.",
		"Charlie paragraph carries " + strings.Repeat("charlie ", 20) + "and closes here.",
		"Delta paragraph carries " + strings.Repeat("delta ", 20) + "and closes here.",
		"Echo paragraph carries " + strings.Repeat("echo ", 20) + "and closes here.",
	}
}

// plainCascadeBody is those paragraphs as a text/plain body would carry
// them: paragraph, blank line, paragraph, ..., terminating newline.
func plainCascadeBody() string {
	return strings.Join(plainCascadeParagraphs(), "\n\n") + "\n"
}

func TestExtractContentTypePlainCapCascade(t *testing.T) {
	// Case 2: a text/plain body over --max-chars rides the task-1
	// paragraph cascade. Measured through the pipeline on the same body as
	// a headingless HTML analogue (its markdown is exactly this body), a
	// 400-char cap keeps the leading two paragraphs (159 + 2 + 160 = 321
	// joined), drops the trailing three whole (202 + 160 + 139 = 501
	// runes) and emits 358 runes counting the join and the marker; the
	// measured content is pinned exactly below.
	doc, err := read.Extract("http://example.org/plain-cap", pageResult(plainCascadeBody(), "text/plain; charset=utf-8"), 400)
	if err != nil {
		t.Fatalf("an over-cap text/plain body must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the body exceeds the 400-char cap and must be marked truncated")
	}
	for _, kept := range []string{"Alfa paragraph carries", "Bravo paragraph carries"} {
		if !strings.Contains(doc.Content, kept) {
			t.Fatalf("content %s must keep the leading paragraph %q", shortContent(doc.Content), kept)
		}
	}
	for _, dropped := range []string{"Charlie paragraph carries", "Delta paragraph carries", "Echo paragraph carries"} {
		if strings.Contains(doc.Content, dropped) {
			t.Fatalf("content %s must drop the trailing paragraph %q whole", shortContent(doc.Content), dropped)
		}
	}
	m := markerMatch(t, reItemsMarker, doc.Content, "whole-paragraph marker")
	if m[1] != "3" || m[2] != "paragraphs" || m[3] != "501" {
		t.Fatalf("marker counts %s %s of %s chars, want the 3 omitted paragraphs' 501 runes", m[1], m[2], m[3])
	}
	checkCapBound(t, doc, 400)
	want := strings.Join(plainCascadeParagraphs()[:2], "\n\n") + "\n\n… 3 paragraphs omitted (501 chars)\n"
	if doc.Content != want {
		t.Fatalf("content %s, want the measured cascade output %s", shortContent(doc.Content), shortContent(want))
	}
}

// markdownGuide is the case 3 fixture: ATX headings at two levels, prose
// with inline code, underscores, brackets and parens, and one fenced code
// block with a blank line inside it. 201 runes measured.
const markdownGuide = "# Guide\n\n" +
	"Intro prose for the guide with `inline code` and a_b underscores.\n\n" +
	"## Setup\n\n" +
	"Run handlers[i](request) then pass --max-chars=400 to the tool.\n\n" +
	"## Fences\n\n" +
	"```go\n" +
	"code line one\n" +
	"\n" +
	"code line two\n" +
	"```\n"

// The raw ATX chunks splitSections produces from markdownGuide - each
// heading line through to the next heading line, trimmed (measured 74, 73
// and 49 runes).
const (
	mdGuideChunk  = "# Guide\n\nIntro prose for the guide with `inline code` and a_b underscores."
	mdSetupChunk  = "## Setup\n\nRun handlers[i](request) then pass --max-chars=400 to the tool."
	mdFencesChunk = "## Fences\n\n```go\ncode line one\n\ncode line two\n```"
)

func TestExtractContentTypeMarkdownModel(t *testing.T) {
	// Case 3, first half: text/markdown feeds its own ATX headings into the
	// section model, so the outline is populated from the raw body and the
	// body itself is emitted verbatim, unescaped. Measured pre-fix through
	// the HTML pipeline, the outline is empty and the content is one
	// escaped line ("\# Guide ... \`inline code\` ... a\_b ... ## Setup ...
	// handlers\[i](request) ...").
	doc, err := read.Extract("http://example.org/md", pageResult(markdownGuide, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a text/markdown body must extract: %v", err)
	}
	want := []read.Section{
		{ID: "guide", Level: 1, Title: "Guide", Chars: 74},
		{ID: "setup", Level: 2, Title: "Setup", Chars: 73},
		{ID: "fences", Level: 2, Title: "Fences", Chars: 49},
	}
	// The fence is atomic: its inner blank line splits nothing, both code
	// lines sit inside the one fences chunk, and the body keeps exactly its
	// one opening and one closing run.
	if strings.Count(doc.Content, "```") != 2 {
		t.Fatalf("content %s carries %d fence runs, want the one opening and one closing run", shortContent(doc.Content), strings.Count(doc.Content, "```"))
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
	if doc.Truncated {
		t.Fatalf("a 201-rune body under the default cap is not truncated: %d chars", doc.Chars)
	}
	checkBodyVerbatim(t, doc, markdownGuide)

	outlineDoc := outlineViewType(t, markdownGuide, "text/markdown; charset=utf-8", 0)
	if len(outlineDoc.Outline) != len(want) {
		t.Fatalf("outline %v, want the three raw headings %v", outlineDoc.Outline, want)
	}
	for i := range want {
		if outlineDoc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], want[i])
		}
	}
}

// contentTypedSectionView is sectionView with the fixture's own
// Content-Type: the markdown passthrough branch keys on it.
func contentTypedSectionView(t *testing.T, body, contentType string, args []string, maxChars int) *read.Document {
	t.Helper()
	doc, err := read.ExtractView("http://example.org/page", pageResult(body, contentType), read.View{Kind: read.ViewSection, Sections: args}, maxChars)
	if err != nil {
		t.Fatalf("the section view must succeed on %s: %v", contentType, err)
	}
	return doc
}

func TestExtractContentTypeMarkdownSection(t *testing.T) {
	// Case 3, second half: --section addresses the raw markdown's headings
	// and returns that heading's section text verbatim, unescaped - the
	// fence section whole (its 49-rune chunk plus the payload's newline),
	// its inner blank line and both code lines intact.
	doc := contentTypedSectionView(t, markdownGuide, "text/markdown; charset=utf-8", []string{"fences"}, 0)

	if len(doc.Sections) != 1 || doc.Sections[0] != (read.Section{ID: "fences", Level: 2, Title: "Fences", Chars: 49}) {
		t.Fatalf("sections %v, want the one fences entry with the measured 49-rune chunk", doc.Sections)
	}
	if doc.Content != mdFencesChunk+"\n" {
		t.Fatalf("content %q, want the fence section verbatim %q", doc.Content, mdFencesChunk+"\n")
	}
	if doc.Truncated {
		t.Fatal("a 50-rune section payload is not truncated")
	}

	// The setup section keeps its brackets and parens as written: the
	// passthrough branch runs no html2md escaping.
	setup := contentTypedSectionView(t, markdownGuide, "text/markdown; charset=utf-8", []string{"setup"}, 0)
	if setup.Content != mdSetupChunk+"\n" {
		t.Fatalf("content %q, want the setup section verbatim %q", setup.Content, mdSetupChunk+"\n")
	}
	if strings.Contains(setup.Content, "\\[") || strings.Contains(setup.Content, "\\(") {
		t.Fatalf("content %q carries html2md escapes: the markdown branch emits the body unescaped", setup.Content)
	}

	// The guide chunk is the preamble-free first section, heading included.
	guide := contentTypedSectionView(t, markdownGuide, "text/markdown; charset=utf-8", []string{"guide"}, 0)
	if guide.Content != mdGuideChunk+"\n" {
		t.Fatalf("content %q, want the guide section verbatim %q", guide.Content, mdGuideChunk+"\n")
	}
}

// jsonConfigBody is the case 4 fixture: 128 runes over six lines of
// pretty-printed JSON with underscores, brackets, braces and colons.
const jsonConfigBody = `{
  "config_load": ["alpha", "beta"],
  "max_chars": 400,
  "nested_value": {"inner_key": true},
  "snake_case_name": "a_b_c"
}
`

func TestExtractContentTypeJSONVerbatim(t *testing.T) {
	// Case 4: application/json passes through verbatim. Measured pre-fix
	// through the HTML pipeline, the body is reflowed into one 129-rune line
	// with every key escaped ("config\_load", "\[\"alpha\", \"beta\"]"); the
	// passthrough branch emits the 128-rune body as written, underscores,
	// brackets, braces and newlines untouched.
	doc, err := read.Extract("http://example.org/config.json", pageResult(jsonConfigBody, "application/json"), 0)
	if err != nil {
		t.Fatalf("an application/json body must extract: %v", err)
	}
	for _, line := range []string{
		`  "config_load": ["alpha", "beta"],`,
		`  "nested_value": {"inner_key": true},`,
		`  "snake_case_name": "a_b_c"`,
	} {
		if !strings.Contains(doc.Content, line) {
			t.Fatalf("content %s must carry the line %q verbatim", shortContent(doc.Content), line)
		}
	}
	if strings.Contains(doc.Content, `\_`) || strings.Contains(doc.Content, `\[`) {
		t.Fatalf("content %s carries markdown escapes: JSON keys and arrays are data, not markdown", shortContent(doc.Content))
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
	if doc.ContentType != "application/json" {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
	if doc.Truncated {
		t.Fatalf("a 128-rune body under the default cap is not truncated: %d chars", doc.Chars)
	}
	// The six-line body keeps all six lines: newlines are data here.
	checkBodyVerbatim(t, doc, jsonConfigBody)
}

// pdfBody is the case 5 fixture: a minimal PDF header and objects with a
// sentinel no payload may carry (44 runes).
const pdfBody = "%PDF-1.7\n1 0 obj\n<< /Type /Catalog >>\nendobj\nPDFBODYSENTINEL\n%%EOF\n"

func TestExtractContentTypePDFRefused(t *testing.T) {
	// Case 5: application/pdf is refused with the taxonomy's unsupported_type
	// code (the exit-5 class; the CLI exit map is the writer's). Measured
	// pre-fix, the HTML pipeline extracts the PDF as prose - 79 runes with
	// "&lt;&lt; /Type /Catalog &gt;&gt;" - so today the case fails on the
	// missing refusal, not on a missing identifier.
	doc, err := read.Extract("http://example.org/paper.pdf", pageResult(pdfBody, "application/pdf"), 0)
	if err == nil {
		t.Fatalf("a PDF must be refused, measured payload %s", shortContent(doc.Content))
	}
	rerr := fetchErr(t, err)
	if rerr.Code != unsupportedTypeCode {
		t.Fatalf("code %q, want the unsupported_type taxonomy code", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "application/pdf") {
		t.Fatalf("message %q, want the media type application/pdf named", rerr.Message)
	}
	if doc != nil {
		t.Fatalf("a refused media type yields no payload, got %s", shortContent(doc.Content))
	}
	if strings.Contains(rerr.Message, "PDFBODYSENTINEL") {
		t.Fatalf("message %q carries body bytes: a refusal reports the media type, never the body", rerr.Message)
	}
}

// pngBody is the case 6 fixture: the PNG signature followed by a sentinel
// no payload may carry.
var pngBody = []byte("\x89PNG\r\n\x1a\nPNGBODYSENTINEL")

func TestExtractContentTypeImageRefused(t *testing.T) {
	// Case 6: image/png is refused with the same unsupported_type code.
	// Measured pre-fix, the HTML pipeline hands back the decoded bytes as
	// content ("‰PNG \x1a PNGBODYSENTINEL", 23 runes).
	doc, err := read.Extract("http://example.org/pic.png", &read.FetchResult{
		FinalURL:    "http://example.org/pic.png",
		Status:      200,
		ContentType: "image/png",
		Body:        pngBody,
	}, 0)
	if err == nil {
		t.Fatalf("an image must be refused, measured payload %s", shortContent(doc.Content))
	}
	rerr := fetchErr(t, err)
	if rerr.Code != unsupportedTypeCode {
		t.Fatalf("code %q, want the unsupported_type taxonomy code", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "image/png") {
		t.Fatalf("message %q, want the media type image/png named", rerr.Message)
	}
	if doc != nil {
		t.Fatalf("a refused media type yields no payload, got %s", shortContent(doc.Content))
	}
	if strings.Contains(rerr.Message, "PNGBODYSENTINEL") {
		t.Fatalf("message %q carries body bytes: a refusal reports the media type, never the body", rerr.Message)
	}
}

// octetStreamBody is the follow-up fixture: opaque bytes with a control
// prefix and a sentinel no refusal message may echo.
var octetStreamBody = []byte("\x00\x01\x02OCTETBODYSENTINEL\xff\xfe")

func TestExtractContentTypeOctetStreamRefused(t *testing.T) {
	// Follow-up pin: DESIGN §7's taxonomy row leads unsupported_type with
	// application/pdf and covers images, video and octet-stream, so the
	// generic binary type is in the refusal class even though it is a
	// syntactically valid media type. Measured pre-fix, the HTML pipeline
	// extracts it anyway - 22 runes of decoded bytes
	// ("\x01\x02OCTETBODYSENTINELÿþ") - so today the case fails on the
	// missing refusal, not on a missing identifier.
	doc, err := read.Extract("http://example.org/blob", &read.FetchResult{
		FinalURL:    "http://example.org/blob",
		Status:      200,
		ContentType: "application/octet-stream",
		Body:        octetStreamBody,
	}, 0)
	if err == nil {
		t.Fatalf("an application/octet-stream body must be refused, measured payload %s", shortContent(doc.Content))
	}
	rerr := fetchErr(t, err)
	if rerr.Code != unsupportedTypeCode {
		t.Fatalf("code %q, want the unsupported_type taxonomy code", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "application/octet-stream") {
		t.Fatalf("message %q, want the media type application/octet-stream named", rerr.Message)
	}
	if doc != nil {
		t.Fatalf("a refused media type yields no payload, got %s", shortContent(doc.Content))
	}
	if strings.Contains(rerr.Message, "OCTETBODYSENTINEL") {
		t.Fatalf("message %q carries body bytes: a refusal reports the media type, never the body", rerr.Message)
	}
}

// htmlBranchPage is the case 7 fixture: a heading and a link, so the HTML
// branch's markdown output differs from its verbatim bytes.
const htmlBranchPage = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Parsed Page</title></head>
<body><article><h2>Rendered Heading</h2>
<p>Read the <a href="http://example.org/docs">docs</a> for the whole story and enough prose to pass the threshold measure.</p>
</article></body></html>`

func TestExtractContentTypeHTMLBranchParses(t *testing.T) {
	// Case 7: text/html keeps parsing rather than passing through. Measured
	// through the pipeline, this body's 130-rune content is the markdown
	// rendering - the h2 as an ATX heading and the anchor as an inline link
	// with its resolved target - never the page's verbatim bytes.
	doc, err := read.Extract("http://example.org/html", pageResult(htmlBranchPage, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a text/html body must extract: %v", err)
	}
	want := "## Rendered Heading\n\nRead the [docs](http://example.org/docs) for the whole story and enough prose to pass the threshold measure.\n"
	if doc.Content != want {
		t.Fatalf("content %s, want the HTML branch's markdown rendering %s", shortContent(doc.Content), shortContent(want))
	}
	if strings.Contains(doc.Content, "<h2>") || strings.Contains(doc.Content, "<a href") {
		t.Fatalf("content %s carries raw markup: the HTML branch parses, it does not pass through", shortContent(doc.Content))
	}
	outlineDoc := outlineView(t, htmlBranchPage, 0)
	if len(outlineDoc.Outline) != 1 || outlineDoc.Outline[0] != (read.Section{ID: "rendered-heading", Level: 2, Title: "Rendered Heading", Chars: 129}) {
		t.Fatalf("outline %v, want the parsed heading as a 129-rune section", outlineDoc.Outline)
	}
	if doc.Title != "Parsed Page" || doc.Lang != "en" {
		t.Fatalf("title %q / lang %q, want the parsed document metadata", doc.Title, doc.Lang)
	}
}

func TestExtractContentTypeAbsentKeepsHTML(t *testing.T) {
	// Case 8: no Content-Type header. The absent type keeps today's HTML
	// pipeline: with the echoed header zeroed, the payload is byte-identical
	// to the same page declared text/html.
	withType, err := read.Extract("http://example.org/page", pageResult(simplePage, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("the declared HTML page must extract: %v", err)
	}
	absent, err := read.Extract("http://example.org/page", pageResult(simplePage, ""), 0)
	if err != nil {
		t.Fatalf("a page with no Content-Type must extract: %v", err)
	}
	if absent.ContentType != "" {
		t.Fatalf("content_type %q, want the empty header echoed as absent", absent.ContentType)
	}
	// The one field the two runs cannot share is the echoed header itself.
	a, b := *withType, *absent
	a.ContentType, b.ContentType = "", ""
	ab, merr := json.Marshal(a)
	if merr != nil {
		t.Fatal(merr)
	}
	bb, merr := json.Marshal(b)
	if merr != nil {
		t.Fatal(merr)
	}
	if string(ab) != string(bb) {
		t.Fatalf("the absent type drifted from the HTML pipeline:\n%s\n%s", ab, bb)
	}
	outlineDoc := outlineViewType(t, simplePage, "", 0)
	if len(outlineDoc.Outline) != 2 || outlineDoc.Outline[0].ID != "service" || outlineDoc.Outline[1].ID != "usage" {
		t.Fatalf("outline %v, want the page parsed into its two sections", outlineDoc.Outline)
	}
}

func TestExtractContentTypeUnrecognizedKeepsHTML(t *testing.T) {
	// Follow-up pin: a Content-Type that is not a syntactically valid media
	// type (no "/", so the header cannot be parsed as one) is
	// "unrecognized" in DESIGN §7's sense and keeps today's HTML pipeline
	// rather than refusing. Measured today, the page declared
	// "garbageheader" yields the same 182-rune HTML payload as the same
	// page with no Content-Type - title "Sample Page", lang "en", outline
	// service/usage - differing only in the echoed header.
	garbage, err := read.Extract("http://example.org/page", pageResult(simplePage, "garbageheader"), 0)
	if err != nil {
		t.Fatalf("a page with an invalid Content-Type must extract, not refuse: %v", err)
	}
	absent, err := read.Extract("http://example.org/page", pageResult(simplePage, ""), 0)
	if err != nil {
		t.Fatalf("a page with no Content-Type must extract: %v", err)
	}
	if garbage.ContentType != "garbageheader" {
		t.Fatalf("content_type %q, want the declared header echoed as it arrived", garbage.ContentType)
	}
	// The one field the two runs cannot share is the echoed header itself.
	a, b := *garbage, *absent
	a.ContentType, b.ContentType = "", ""
	ab, merr := json.Marshal(a)
	if merr != nil {
		t.Fatal(merr)
	}
	bb, merr := json.Marshal(b)
	if merr != nil {
		t.Fatal(merr)
	}
	if string(ab) != string(bb) {
		t.Fatalf("the invalid header drifted from the HTML pipeline:\n%s\n%s", ab, bb)
	}
	outlineDoc := outlineViewType(t, simplePage, "garbageheader", 0)
	if len(outlineDoc.Outline) != 2 || outlineDoc.Outline[0].ID != "service" || outlineDoc.Outline[1].ID != "usage" {
		t.Fatalf("outline %v, want the page parsed into its two sections", outlineDoc.Outline)
	}
}

func TestExtractContentTypePlainSkipsBodyThresholds(t *testing.T) {
	// DESIGN §7: the body thresholds do not fire in the passthrough branch -
	// no script can exist there - so a 11-rune text/plain body is prose, not
	// empty, and its title and lang stay empty. (This case passes pre-fix
	// through the HTML pipeline by coincidence of the fixture's shape; it is
	// a regression pin on the contract's threshold sentence.)
	doc, err := read.Extract("http://example.org/short", pageResult("tiny notes\n", "text/plain; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a short text/plain body must not be refused: %v", err)
	}
	if doc.Content != "tiny notes\n" {
		t.Fatalf("content %q, want the short body verbatim", doc.Content)
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
}

func TestExtractContentTypeEmptyBodyRefused(t *testing.T) {
	// DESIGN §7: an empty passthrough body stays empty - there is no text to
	// hand back, and the threshold sentence does not turn it into content.
	_, err := read.Extract("http://example.org/void", pageResult("", "text/plain; charset=utf-8"), 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeEmpty {
		t.Fatalf("code %q, want empty for an empty passthrough body", rerr.Code)
	}
}

// --- M8 content-type follow-up pins (reviewer audit on the landed branch).
// Four corners of the verbatim branch measured through the real
// read.Extract / read.ExtractView: a plain body whose first line opens with
// "# " must stay data through the cap cascade (twice over), the empty
// outline must marshal as [] for the non-markdown types, and a header with
// whitespace, uppercase and a parameter must still select the markdown
// branch. Cases F1-F3 fail on the branch as landed; F4 is a normalization
// pin that already passes. ---

// plainHashLineOverCapBody is the F1 fixture: a text/plain body whose first
// line opens with "# " and is 318 runes long - over the 40-char cap - then
// a blank line and a 23-rune second paragraph.
var plainHashLineOverCapBody = "# PLAINHASHPREFIX " + strings.Repeat("data ", 60) + "\n\nshort closing paragraph\n"

func TestExtractContentTypePlainHashLineOverCap(t *testing.T) {
	// F1: a text/plain first line opening with "# " is data, never a section
	// heading. Measured on the landed branch at a 40-char cap: content "",
	// chars 0, truncated false - the whole body vanishes because the
	// heading line alone exceeds the cap. The contract keeps the first
	// line's leading bytes, marks the payload truncated and counts the
	// omission.
	doc, err := read.Extract("http://example.org/plain-hash", pageResult(plainHashLineOverCapBody, "text/plain; charset=utf-8"), 40)
	if err != nil {
		t.Fatalf("a text/plain body must extract, not refuse: %v", err)
	}
	if doc.Content == "" {
		t.Fatal("content is empty: a plain body's \"# \" line is data, so nothing may vanish")
	}
	if !doc.Truncated {
		t.Fatal("the 318-rune first line exceeds the 40-char cap; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "# PLAINHASHPREFIX") {
		t.Fatalf("content %s must keep the first line's leading bytes: the line is data, not a section heading", shortContent(doc.Content))
	}
	marker := markerRegion(doc.Content)
	if marker == "" {
		t.Fatalf("content %s carries no marker counting the omitted chars", shortContent(doc.Content))
	}
	if !regexp.MustCompile(`\d+ chars`).MatchString(marker) {
		t.Fatalf("marker %q carries no omitted-char count", marker)
	}
	checkCapBound(t, doc, 40)
}

// plainHashSingleNewlineBody is the F2 fixture: a text/plain body of three
// single-newline lines whose first line opens with "# ". The first line is
// 20 runes, the second 17 and the third 16; the 40-char cap admits the
// first two joined at their own newline (38 runes).
const plainHashSingleNewlineBody = "# plain heading line\nsecond plain line\nthird plain line\n"

func TestExtractContentTypePlainHashSingleNewlineCap(t *testing.T) {
	// F2: the line cut must keep the body's own lines byte for byte. Measured
	// on the landed branch at a 40-char cap:
	// "# plain heading line\n\nsecond plain line\n\n… 17 chars omitted\n" -
	// a blank line is inserted after the "# " line (treated as a heading)
	// and the following line no longer sits where the body put it. The
	// contract keeps the first two lines adjacent and counts the omitted
	// tail.
	doc, err := read.Extract("http://example.org/plain-single", pageResult(plainHashSingleNewlineBody, "text/plain; charset=utf-8"), 40)
	if err != nil {
		t.Fatalf("a text/plain body must extract: %v", err)
	}
	bodyLines := strings.Split(strings.TrimSuffix(plainHashSingleNewlineBody, "\n"), "\n")
	gotLines := strings.Split(strings.TrimSuffix(doc.Content, "\n"), "\n")
	if len(gotLines) < 2 {
		t.Fatalf("content %s carries fewer than the body's first two lines", shortContent(doc.Content))
	}
	for i := 0; i < 2; i++ {
		if gotLines[i] != bodyLines[i] {
			t.Fatalf("content line %d is %q, want the body's own line %q: no blank line may be inserted after a \"# \" line", i+1, gotLines[i], bodyLines[i])
		}
	}
	if !doc.Truncated {
		t.Fatal("the body exceeds the 40-char cap; truncated must be true")
	}
	m := markerMatch(t, reTailCutMarker, doc.Content, "tail-cut marker for the omitted third line")
	// Omitted are the third line's 16 runes plus (by the cascade's line-tail
	// measure) the newline before it; either accounting counts the tail.
	lineOnly := fmt.Sprint(len([]rune(bodyLines[2])))
	withJoin := fmt.Sprint(len([]rune(strings.TrimSuffix(plainHashSingleNewlineBody, "\n"))) - len([]rune(bodyLines[0]+"\n"+bodyLines[1])))
	if m[1] != lineOnly && m[1] != withJoin {
		t.Fatalf("tail marker counts %s chars, want the omitted third line's %s (or %s with its separator)", m[1], lineOnly, withJoin)
	}
	checkCapBound(t, doc, 40)
}

func TestExtractContentTypeOutlineAlwaysArray(t *testing.T) {
	// The applicability rule at the JSON boundary: a default view omits all
	// three arrays (inapplicable keys are absent, never null/empty); the
	// outline view on a headingless body emits outline as [] (applicable,
	// empty, present); the links view on a link-free body emits links as [].
	// Neither array-only view emits content, chars or the other arrays.
	jsonDoc, err := read.Extract("http://example.org/config.json", pageResult(jsonConfigBody, "application/json"), 0)
	if err != nil {
		t.Fatalf("an application/json body must extract: %v", err)
	}
	plainDoc, err := read.Extract("http://example.org/plain", pageResult(plainHardBreakBody, "text/plain; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a text/plain body must extract: %v", err)
	}
	plainOutline, err := read.ExtractView("http://example.org/plain", pageResult(plainHardBreakBody, "text/plain; charset=utf-8"), read.View{Kind: read.ViewOutline}, 0)
	if err != nil {
		t.Fatalf("the outline view must succeed on a text/plain body: %v", err)
	}
	plainLinks, err := read.ExtractView("http://example.org/plain", pageResult(plainHardBreakBody, "text/plain; charset=utf-8"), read.View{Kind: read.ViewLinks}, 0)
	if err != nil {
		t.Fatalf("the links view must succeed on a text/plain body: %v", err)
	}

	for _, tc := range []struct {
		name string
		doc  *read.Document
	}{
		{"json default", jsonDoc},
		{"plain default", plainDoc},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requireJSONAbsent(t, tc.doc, "outline", "sections", "links")
			m := documentJSON(t, tc.doc)
			if _, ok := m["content"].(string); !ok {
				t.Fatalf("default payload content is %v, want a string", m["content"])
			}
			if _, ok := m["chars"].(float64); !ok {
				t.Fatalf("default payload chars is %v, want a number", m["chars"])
			}
		})
	}
	t.Run("plain outline view", func(t *testing.T) {
		requireJSONArray(t, plainOutline, "outline", 0)
		requireJSONAbsent(t, plainOutline, "content", "chars", "sections", "links")
		if plainOutline.Truncated {
			t.Fatal("a headingless document has an empty applicable outline; nothing was dropped, truncated must be false")
		}
	})
	t.Run("plain links view", func(t *testing.T) {
		requireJSONArray(t, plainLinks, "links", 0)
		requireJSONAbsent(t, plainLinks, "content", "chars", "outline", "sections")
		if plainLinks.Truncated {
			t.Fatal("a link-free page omitted nothing; truncated must be false")
		}
	})
}
func TestExtractContentTypeWhitespaceUppercaseParameter(t *testing.T) {
	// F4: the branch keys on the trimmed, lowercased media type, so a header
	// with surrounding whitespace, uppercase and a parameter still selects
	// text/markdown and feeds its ATX headings into the outline. The echoed
	// content_type keeps the raw header as it arrived. Measured on the
	// landed branch this already holds: outline guide/setup/fences at 74, 73
	// and 49 runes, content the 201-rune body verbatim.
	const header = "  TEXT/Markdown ;charset=utf-8  "
	doc, err := read.Extract("http://example.org/md-normalized", pageResult(markdownGuide, header), 0)
	if err != nil {
		t.Fatalf("a text/markdown body must extract: %v", err)
	}
	if doc.ContentType != header {
		t.Fatalf("content_type %q, want the raw header echoed as it arrived", doc.ContentType)
	}
	checkBodyVerbatim(t, doc, markdownGuide)
	want := []read.Section{
		{ID: "guide", Level: 1, Title: "Guide", Chars: 74},
		{ID: "setup", Level: 2, Title: "Setup", Chars: 73},
		{ID: "fences", Level: 2, Title: "Fences", Chars: 49},
	}
	outlineDoc := outlineViewType(t, markdownGuide, header, 0)
	if len(outlineDoc.Outline) != len(want) {
		t.Fatalf("outline %v, want the markdown branch's three headings %v", outlineDoc.Outline, want)
	}
	for i := range want {
		if outlineDoc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], want[i])
		}
	}
}

// --- M8 content-type follow-up pins, second review slice: the --section
// composition. Each fixture is measured through the real read.ExtractView on
// a constructed FetchResult before it is pinned. ---

// markdownHeadingOverCapBody: a text/markdown body whose matched
// section heading line (61 runes) alone exceeds the 40-char cap, with a
// 92-rune section chunk. The heading's slug repeats all ten "big" words:
// measured "big-big-big-big-big-big-big-big-big-big-title-heading-line" (the
// job's shorthand "big-title-heading-line" is not the measured slug, so the
// measured id selects the section).
var markdownHeadingOverCapBody = "# Guide\n" +
	"Intro prose under the guide heading.\n\n" +
	"## " + strings.Repeat("big ", 10) + "title heading line\n" +
	"Body prose of the big section.\n"

const markdownHeadingOverCapID = "big-big-big-big-big-big-big-big-big-big-title-heading-line"

func TestExtractContentTypeMarkdownSectionHeadingOverCap(t *testing.T) {
	// Case 3: the composition of the already-pinned --section rules. The
	// matched section's heading line alone exceeds the cap, so the section
	// drops whole: sections is empty, content is marker-only and counts the
	// dropped chunk's 92 chars, truncated is true, and the heading is never
	// cut. Only the matched section entry draws first (119 runes measured,
	// probe 0223), leaving the content its measured 40: 40 + 119 = 159.
	// The retired outline-first budget also charged the two-entry outline (132 runes),
	// so its equivalent cap was 291.
	doc, err := read.ExtractView("http://example.org/md-heading-over-cap", pageResult(markdownHeadingOverCapBody, "text/markdown; charset=utf-8"), read.View{Kind: read.ViewSection, Sections: []string{markdownHeadingOverCapID}}, 159)
	if err != nil {
		t.Fatalf("the --section view must match %q: %v", markdownHeadingOverCapID, err)
	}
	if !doc.Truncated {
		t.Fatal("the 61-rune heading alone exceeds the 40-char cap; truncated must be true")
	}
	if len(doc.Sections) != 0 {
		t.Fatalf("sections %v, want empty: the oversize section drops whole, never cut below its heading", doc.Sections)
	}
	if marker := markerRegion(doc.Content); marker != strings.TrimSpace(doc.Content) {
		t.Fatalf("content %s is not marker-only: the dropped section leaves no body text", shortContent(doc.Content))
	}
	m := markerMatch(t, reItemsMarker, doc.Content, "whole-section marker for the dropped section")
	if m[1] != "1" || m[2] != "sections" || m[3] != "92" {
		t.Fatalf("marker %q, want \"… 1 sections omitted (92 chars)\": it counts the dropped chunk's chars", markerRegion(doc.Content))
	}
	if strings.Contains(doc.Content, "big") {
		t.Fatalf("content %s carries heading text: an oversize heading drops with its section, never cut", shortContent(doc.Content))
	}
}

// --- M9 passthrough truths (drafter job 0231, runner 0230; architect 0221
// task 2; DESIGN §7 content-types block, revised 2026-11-28). The verbatim
// branch owed four truths the 2026-11-28 verification runs measured missing:
// a text/plain body shaped like a raw markdown file (the GitHub-raw class)
// reaches the section model through a conservative sniff, the passthrough
// decode honours the declared charset parameter only - no HTML meta prescan,
// no windows-1252 fallback, a leading BOM stripped - and a Content-Type that
// is not one `type/subtype` token is unrecognized and keeps the HTML
// pipeline. Every fixture was measured through the real read.Extract /
// read.ExtractView before pinning: the pre-fix measurement sits on each
// case, the post-fix numbers on each pin. ---

// githubRawMarkdownBody is case 1's fixture: a rootless.md-shaped release
// note served text/plain - three ATX headings at two levels, prose under
// each, and one fenced shell block whose own first line opens with "# " and
// is not a heading. 477 runes measured. Served as text/markdown the same
// body measures outline [release-checklist 1 136, preparing-the-branch 2
// 224, publishing-the-notes 2 112], and the publishing section's chunk 112
// runes (113 with the payload's newline). Pre-fix, read through the verbatim
// branch, text/plain emits the same 477 runes of content with outline [].
const githubRawMarkdownBody = "# Release checklist\n\n" +
	"The checklist below covers the short release of the read command and the checks an operator runs before tagging it.\n\n" +
	"## Preparing the branch\n\n" +
	"Tag from the branch tip after the gate passes, and record the commit hash in the release note.\n\n" +
	"```sh\n" +
	"# this comment line sits inside the fence and is not a heading\n" +
	"go build ./... && go vet ./...\n" +
	"```\n\n" +
	"## Publishing the notes\n\n" +
	"Publish the notes from the same commit and link the measurement table the run produced.\n"

// githubRawPublishingChunk is the publishing section's chunk as splitSections
// produces it - the heading line through to the body's end, trimmed - and the
// chunk plus the payload's newline is the section view's whole content.
const githubRawPublishingChunk = "## Publishing the notes\n\nPublish the notes from the same commit and link the measurement table the run produced."

func TestExtractContentTypePlainMarkdownSniff(t *testing.T) {
	// Case 1: a text/plain body that passes the conservative markdown sniff -
	// ATX headings plus a fence - feeds the markdown branch, so the
	// GitHub-raw class carries a section model. Measured pre-fix, the same
	// body yields outline [] (the verbatim branch), which is the empty
	// outline PLAN M8's acceptance line contradicted.
	doc, err := read.Extract("http://example.org/notes.md", pageResult(githubRawMarkdownBody, "text/plain; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a sniffed text/plain body must extract: %v", err)
	}
	// The "# " line inside the fence is not a fourth heading: the fence is
	// atomic, so exactly the body's three real headings reach the outline.
	want := []read.Section{
		{ID: "release-checklist", Level: 1, Title: "Release checklist", Chars: 136},
		{ID: "preparing-the-branch", Level: 2, Title: "Preparing the branch", Chars: 224},
		{ID: "publishing-the-notes", Level: 2, Title: "Publishing the notes", Chars: 112},
	}
	outlineDoc := outlineViewType(t, githubRawMarkdownBody, "text/plain; charset=utf-8", 0)
	if len(outlineDoc.Outline) != len(want) {
		t.Fatalf("outline %v, want the body's three ATX headings %v: a sniffed text/plain body carries the markdown section model", outlineDoc.Outline, want)
	}
	for i := range want {
		if outlineDoc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], want[i])
		}
	}
	if doc.ContentType != "text/plain; charset=utf-8" {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty: a passthrough body has no document metadata", doc.Title, doc.Lang)
	}
	checkBodyVerbatim(t, doc, githubRawMarkdownBody)

	// --section addresses a sniffed heading id and returns that section's
	// prose verbatim, unescaped - the markdown branch's own output.
	sec := contentTypedSectionView(t, githubRawMarkdownBody, "text/plain; charset=utf-8", []string{"publishing-the-notes"}, 0)
	if len(sec.Sections) != 1 || sec.Sections[0] != want[2] {
		t.Fatalf("sections %v, want the one publishing-the-notes entry with the measured 112-rune chunk", sec.Sections)
	}
	if sec.Content != githubRawPublishingChunk+"\n" {
		t.Fatalf("content %q, want the publishing section verbatim %q", sec.Content, githubRawPublishingChunk+"\n")
	}

}

// plainSingleHashBody is case 2's fixture: three prose lines whose first
// opens with "# ", no fence and no second heading, 153 runes measured.
const plainSingleHashBody = "# plain opening line stays data\n" +
	"Second line of prose names the endpoint and the flag it takes.\n" +
	"Third line closes the note with a pointer to the runbook.\n"

func TestExtractContentTypePlainSingleHashVerbatim(t *testing.T) {
	// Case 2: the conservative sniff's negative. One ATX heading line with no
	// fence and no second heading stays verbatim passthrough - the body's
	// "# " line is data, the outline is empty, and the title and lang stay
	// empty. Measured green on the untouched tree (the verbatim branch emits
	// it as written) and green under the contract, which refuses to sniff it.
	if !strings.HasPrefix(plainSingleHashBody, "# ") {
		t.Fatalf("fixture %q must open with the one \"# \" line the case names", shortContent(plainSingleHashBody))
	}
	if strings.Contains(plainSingleHashBody, "```") || strings.Contains(plainSingleHashBody, "~~~") {
		t.Fatalf("fixture %q carries a fence: the negative case must have none", shortContent(plainSingleHashBody))
	}
	if strings.Count(plainSingleHashBody, "\n# ") != 0 {
		t.Fatalf("fixture %q carries a second \"# \" line: the negative case has exactly one", shortContent(plainSingleHashBody))
	}
	doc, err := read.Extract("http://example.org/note", pageResult(plainSingleHashBody, "text/plain; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a text/plain prose body must extract: %v", err)
	}
	checkBodyVerbatim(t, doc, plainSingleHashBody)
	outlineDoc := outlineViewType(t, plainSingleHashBody, "text/plain; charset=utf-8", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: prose with one leading \"# \" line and no fence is not markdown", outlineDoc.Outline)
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
	if doc.ContentType != "text/plain; charset=utf-8" {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
}

// markdownMetaCharsetBody is case 3's fixture: a text/markdown body served
// with NO charset parameter (Content-Type exactly "text/markdown") whose prose
// carries é, ï and a CJK run (日本語) and whose fenced html sample carries a
// <meta charset="windows-1252"> declaration. Measured pre-fix, with no
// parameter the decode runs the HTML meta prescan: the fence's declaration
// wins and the body arrives mojibaked - "cafÃ©", "naÃ¯ve", "æ—¥æœ¬èªž",
// 186 runes, the encoding-notes chunk 106 runes - which is the F2 defect this
// case pins. Post-fix (UTF-8 strict, no prescan) the same body is 178 runes
// with outline [encoding-notes 1 98, a-sample-that-looks-like-markup 2 77].
// The declared-parameter variant ("text/markdown; charset=utf-8") is green
// on both sides: the parameter decides the decode, the prescan is never
// reached.
const markdownMetaCharsetBody = "# Encoding notes\n\n" +
	"The page keeps its accented prose intact: café, naïve and 日本語 all stay readable.\n\n" +
	"## A sample that looks like markup\n\n" +
	"```html\n" +
	"<meta charset=\"windows-1252\">\n" +
	"```\n"

func TestExtractContentTypeMarkdownMetaCharset(t *testing.T) {
	// Case 3: no HTML charset semantics - meta prescan, windows-1252
	// fallback - ever run on a passthrough body. With no charset parameter
	// the decode is UTF-8 strict, so a meta declaration inside a code sample
	// is data; a declared parameter is honoured and decides the decode.
	// Measured pre-fix, the undeclared header runs the prescan and yields the
	// mojibake (186 runes) - the red half; the declared header already wins
	// today through charset.NewReader and stays green under the contract's
	// charset.NewReaderLabel. Both subtests pin the contract's outcome.
	cases := []struct {
		name        string
		contentType string
	}{
		{name: "undeclared", contentType: "text/markdown"},
		{name: "declared parameter", contentType: "text/markdown; charset=utf-8"},
	}
	want := []read.Section{
		{ID: "encoding-notes", Level: 1, Title: "Encoding notes", Chars: 98},
		{ID: "a-sample-that-looks-like-markup", Level: 2, Title: "A sample that looks like markup", Chars: 77},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := read.Extract("http://example.org/md-meta", pageResult(markdownMetaCharsetBody, tc.contentType), 0)
			if err != nil {
				t.Fatalf("a text/markdown body must extract: %v", err)
			}
			for _, mojibake := range []string{"Ã©", "Ã¯", "æ—¥", "ã"} {
				if strings.Contains(doc.Content, mojibake) {
					t.Fatalf("content %s carries the mojibake %q: no HTML charset semantics may run on a passthrough body, the fence's <meta> is data", shortContent(doc.Content), mojibake)
				}
			}
			for _, prose := range []string{"café", "naïve", "日本語"} {
				if !strings.Contains(doc.Content, prose) {
					t.Fatalf("content %s must carry the prose %q decoded", shortContent(doc.Content), prose)
				}
			}
			checkBodyVerbatim(t, doc, markdownMetaCharsetBody)
			outlineDoc := outlineViewType(t, markdownMetaCharsetBody, tc.contentType, 0)
			if len(outlineDoc.Outline) != len(want) {
				t.Fatalf("outline %v, want the two ATX headings %v with their UTF-8 titles", outlineDoc.Outline, want)
			}
			for i := range want {
				if outlineDoc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], want[i])
				}
			}
		})
	}
}

// jsonMetaCharsetBody is case 4's fixture: an application/json body whose
// "note" value carries a <meta charset='windows-1252'> string, with non-ASCII
// elsewhere ("Zürich", "café"). 131 runes decoded. The tag is written in the
// single-quoted HTML attribute form on purpose: a JSON string cannot carry an
// unescaped double quote, and the escaped form (charset=\"windows-1252\") is
// not a declaration the prescan reads - measured, that variant stays green on
// the untouched tree. In the single-quoted form the prescan does read it:
// measured pre-fix, the body decodes as windows-1252 and both values arrive
// mojibaked ("ZÃ¼rich", "cafÃ©", 133 runes).
const jsonMetaCharsetBody = "{\n" +
	"  \"note\": \"a <meta charset='windows-1252'> string inside a JSON value\",\n" +
	"  \"city\": \"Zürich\",\n" +
	"  \"greeting\": \"café\",\n" +
	"  \"count\": 3\n" +
	"}\n"

func TestExtractContentTypeJSONMetaCharset(t *testing.T) {
	// Case 4: no HTML prescan runs on application/json, so a meta declaration
	// inside a JSON string is data like the rest of the body and the decode
	// is UTF-8 strict (no declared parameter). Measured pre-fix, the prescan
	// reads the tag and decodes the whole body as windows-1252.
	doc, err := read.Extract("http://example.org/doc.json", pageResult(jsonMetaCharsetBody, "application/json"), 0)
	if err != nil {
		t.Fatalf("an application/json body must extract: %v", err)
	}
	for _, mojibake := range []string{"Ã¼", "Ã©", "Ã"} {
		if strings.Contains(doc.Content, mojibake) {
			t.Fatalf("content %s carries the mojibake %q: a JSON string is data, never a meta declaration to prescan", shortContent(doc.Content), mojibake)
		}
	}
	for _, value := range []string{"Zürich", "café", "<meta charset='windows-1252'>"} {
		if !strings.Contains(doc.Content, value) {
			t.Fatalf("content %s must carry %q verbatim", shortContent(doc.Content), value)
		}
	}
	checkBodyVerbatim(t, doc, jsonMetaCharsetBody)
	outlineDoc := outlineViewType(t, jsonMetaCharsetBody, "application/json", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: JSON feeds no headings into the section model", outlineDoc.Outline)
	}
	if doc.ContentType != "application/json" {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
}

// lateMarkdownBody is case 5's markdown fixture: 1270 bytes whose first 1024
// - the charset preview window - are pure ASCII, the first non-ASCII byte at
// offset 1231, one ATX heading and prose, the rune café after the window and
// no declaration anywhere. Measured pre-fix through the fallback: "cafÃ©",
// 1270 runes; decoded as UTF-8 it is 1269 runes with the heading's chunk at
// 1268.
func lateMarkdownBody() string {
	var b strings.Builder
	b.WriteString("# Late rune note\n\n")
	for i := 0; i < 24; i++ {
		b.WriteString("ASCII filler line before the late non-ASCII rune.\n")
	}
	b.WriteString("\nThe word café arrives after the first 1024 bytes.\n")
	return b.String()
}

// lateJSONBody is case 5's JSON fixture: 1380 bytes, ASCII throughout the
// preview window, the first non-ASCII byte at offset 1360, no declaration.
// Measured pre-fix: "cafÃ©", 1380 runes; decoded as UTF-8, 1379 runes.
func lateJSONBody() string {
	var b strings.Builder
	b.WriteString("{\n")
	for i := 0; i < 24; i++ {
		fmt.Fprintf(&b, "  \"filler_%02d\": \"ascii value for the late rune fixture\",\n", i)
	}
	b.WriteString("  \"city\": \"café\",\n  \"count\": 3\n}\n")
	return b.String()
}

func TestExtractContentTypeLateNonASCII(t *testing.T) {
	// Case 5: with no declaration anywhere, the decode is UTF-8 strict - the
	// 1024-byte preview window never decides the charset. Measured pre-fix,
	// the windows-1252 fallback corrupts both bodies' late rune while the
	// ASCII preview decodes cleanly, so only the tail arrives mojibaked.
	cases := []struct {
		name        string
		body        string
		contentType string
		wantOutline []read.Section
	}{
		{
			name:        "markdown",
			body:        lateMarkdownBody(),
			contentType: "text/markdown",
			wantOutline: []read.Section{{ID: "late-rune-note", Level: 1, Title: "Late rune note", Chars: 1268}},
		},
		{
			name:        "json",
			body:        lateJSONBody(),
			contentType: "application/json",
			wantOutline: []read.Section{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			idx := strings.IndexFunc(tc.body, func(r rune) bool { return r > 127 })
			if idx < 0 {
				t.Fatalf("fixture carries no non-ASCII rune to place after the window")
			}
			if off := len(tc.body[:idx]); off <= 1024 {
				t.Fatalf("first non-ASCII byte at offset %d, want beyond the 1024-byte preview window", off)
			}
			doc, err := read.Extract("http://example.org/late", pageResult(tc.body, tc.contentType), 0)
			if err != nil {
				t.Fatalf("a %s body must extract: %v", tc.contentType, err)
			}
			if strings.Contains(doc.Content, "Ã©") {
				t.Fatalf("content %s carries the mojibake \"Ã©\": an undeclared body decodes as UTF-8, never windows-1252", shortContent(doc.Content))
			}
			if !strings.Contains(doc.Content, "café") {
				t.Fatalf("content %s must carry the non-ASCII rune decoded", shortContent(doc.Content))
			}
			checkBodyVerbatim(t, doc, tc.body)
			outlineDoc := outlineViewType(t, tc.body, tc.contentType, 0)
			if len(outlineDoc.Outline) != len(tc.wantOutline) {
				t.Fatalf("outline %v, want %v", outlineDoc.Outline, tc.wantOutline)
			}
			for i := range tc.wantOutline {
				if outlineDoc.Outline[i] != tc.wantOutline[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], tc.wantOutline[i])
				}
			}
			if doc.Title != "" || doc.Lang != "" {
				t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
			}
		})
	}
}

// plainWindows1252Body is case 6's fixture: a text/plain body declaring
// charset=windows-1252 with one raw 0xE9 byte, which is not valid UTF-8 - 52
// bytes, 52 runes decoded.
var plainWindows1252Body = []byte("Caf\xe9 notes for the operator: the label is honoured.\n")

func TestExtractContentTypeDeclaredLabel(t *testing.T) {
	// Case 6: a charset label charset.Lookup decodes is honoured, so the raw
	// 0xE9 byte arrives as é. Measured green on the untouched tree (the
	// parameter precedes any prescan in charset.NewReader) and green under
	// the contract, which honours the same label through
	// charset.NewReaderLabel.
	const want = "Café notes for the operator: the label is honoured.\n"
	if !strings.Contains(string(plainWindows1252Body), "\xe9") {
		t.Fatalf("fixture %q carries no raw 0xE9 byte", plainWindows1252Body)
	}
	doc, err := read.Extract("http://example.org/w1252", &read.FetchResult{
		FinalURL:    "http://example.org/w1252",
		Status:      200,
		ContentType: "text/plain; charset=windows-1252",
		Body:        plainWindows1252Body,
	}, 0)
	if err != nil {
		t.Fatalf("a declared-charset text/plain body must extract: %v", err)
	}
	if doc.Content != want {
		t.Fatalf("content %q, want the declared label's decoding %q", doc.Content, want)
	}
	if doc.Chars != 52 {
		t.Fatalf("chars %d, want the decoded body's 52 runes", doc.Chars)
	}
	outlineDoc := outlineViewType(t, string(plainWindows1252Body), "text/plain; charset=windows-1252", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: single-line prose carries no heading", outlineDoc.Outline)
	}
	if doc.ContentType != "text/plain; charset=windows-1252" {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
}

// markdownBOMBody is case 7's fixture: a UTF-8 BOM, then a first ATX heading
// and its prose, then a second heading and its prose - 131 runes with the
// BOM, 130 without. Measured pre-fix as text/markdown: outline holds only
// [second-section 2 47] and content carries the U+FEFF ahead of "# First
// section", so the BOM ate the first section. Post-fix numbers are the
// BOM-stripped body's own: outline [first-section-after-the-bom 1 80,
// second-section 2 47], 130 runes.
const markdownBOMBody = "\ufeff# First section after the BOM\n\n" +
	"Prose of the first section, long enough to count.\n\n" +
	"## Second section\n\n" +
	"Prose of the second section.\n"

func TestExtractContentTypeBOMStripped(t *testing.T) {
	// Case 7: a leading U+FEFF is stripped after the decode, before any
	// sniff or split, on the markdown media type and on a text/plain body
	// that passes the sniff. Measured pre-fix, both carry the BOM into
	// content and lose the first section - and the text/plain variant, which
	// never reaches the splitter at all today, has no outline to lose it
	// from.
	want := []read.Section{
		{ID: "first-section-after-the-bom", Level: 1, Title: "First section after the BOM", Chars: 80},
		{ID: "second-section", Level: 2, Title: "Second section", Chars: 47},
	}
	bomless := strings.TrimPrefix(markdownBOMBody, "\ufeff")
	if bomless == markdownBOMBody {
		t.Fatalf("fixture does not open with the UTF-8 BOM")
	}
	for _, contentType := range []string{"text/markdown; charset=utf-8", "text/plain; charset=utf-8"} {
		t.Run(contentType, func(t *testing.T) {
			doc, err := read.Extract("http://example.org/bom.md", pageResult(markdownBOMBody, contentType), 0)
			if err != nil {
				t.Fatalf("a BOM-led %s body must extract: %v", contentType, err)
			}
			outlineDoc := outlineViewType(t, markdownBOMBody, contentType, 0)
			if len(outlineDoc.Outline) != len(want) {
				t.Fatalf("outline %v, want both headings %v: a stripped BOM leaves the first section in place", outlineDoc.Outline, want)
			}
			for i := range want {
				if outlineDoc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v: the section's chars count the chunk without the BOM", i, outlineDoc.Outline[i], want[i])
				}
			}
			if strings.ContainsRune(doc.Content, '\ufeff') {
				t.Fatalf("content %s carries the U+FEFF: the BOM is stripped before any content is emitted", shortContent(doc.Content))
			}
			// The content is the BOM-stripped body verbatim: 130 runes, the
			// first section's heading line included.
			checkBodyVerbatim(t, doc, bomless)
			if doc.ContentType != contentType {
				t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
			}
		})
	}
}

func TestExtractContentTypeCommaListKeepsHTML(t *testing.T) {
	// Case 8: "text/html, text/plain" is not one type/subtype token (a comma
	// is no token character), so the declared type is unrecognized and keeps
	// the HTML pipeline. Measured pre-fix, the comma list slips into the
	// verbatim branch: the 491-rune raw source is dumped as content with
	// outline []. Measured on the HTML pipeline, the same page yields the
	// 182-rune markdown rendering, title "Sample Page", lang "en" and the two
	// parsed h2 sections.
	const header = "text/html, text/plain"
	doc, err := read.Extract("http://example.org/page", pageResult(simplePage, header), 0)
	if err != nil {
		t.Fatalf("a comma-list Content-Type must keep the HTML pipeline, not refuse: %v", err)
	}
	want := "## Service\n\n" +
		"The service handles requests with care and answers politely every time it is called.\n\n" +
		"## Usage\n\n" +
		"Run the tool once, then read the output it printed on stdout for details.\n"
	if doc.Content != want {
		t.Fatalf("content %s, want the HTML branch's markdown rendering %s", shortContent(doc.Content), shortContent(want))
	}
	for _, raw := range []string{"<!doctype", "<html", "<title>", "<h2>", "<p>"} {
		if strings.Contains(doc.Content, raw) {
			t.Fatalf("content %s carries the raw markup %q: the HTML pipeline parses the document", shortContent(doc.Content), raw)
		}
	}
	if doc.Title != "Sample Page" || doc.Lang != "en" {
		t.Fatalf("title %q / lang %q, want the parsed document metadata", doc.Title, doc.Lang)
	}
	wantOutline := []read.Section{
		{ID: "service", Level: 2, Title: "Service", Chars: 96},
		{ID: "usage", Level: 2, Title: "Usage", Chars: 83},
	}
	outlineDoc := outlineViewType(t, simplePage, header, 0)
	if len(outlineDoc.Outline) != len(wantOutline) {
		t.Fatalf("outline %v, want the page's two h2 sections %v", outlineDoc.Outline, wantOutline)
	}
	for i := range wantOutline {
		if outlineDoc.Outline[i] != wantOutline[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], wantOutline[i])
		}
	}
	if doc.ContentType != header {
		t.Fatalf("content_type %q, want the raw header echoed as it arrived", doc.ContentType)
	}
}

// --- M9 passthrough truths, review pins (drafter job 0234; reviewer job
// 0233 on runner 0230's task-2 patch; DESIGN §7 content-types block,
// revised 2026-11-28). The reviewer's five uncovered cases, each measured
// through the real read.Extract on HEAD e84e93b before pinning: the
// comma-in-parameter cases are red for finding 1's reason (the pre-";" cut
// hides the comma, so a malformed header classifies as one media type) and
// the span case is red for finding 2's reason (the sniff accepts a code span
// as a fence); the fenced-heading, quoted-label, case-twin and BOM-only
// cases measure green and are regression pins. ---

// commaParamPageHeader is case 1's first header: one valid media type before
// the ";", the comma only in the parameter section, so the media type the
// pre-";" cut reads is text/plain while the raw header carries a comma
// anywhere.
const commaParamPageHeader = "text/plain; charset=utf-8, text/html"

func TestExtractContentTypeCommaInParameterKeepsHTML(t *testing.T) {
	// Case 1, first half: "text/plain; charset=utf-8, text/html" is malformed
	// by the same measure as a bare comma list - the raw header carries a
	// comma, so a comma in a parameter value is no valid header either - and
	// the header is therefore unrecognized and keeps the HTML pipeline over
	// this real document (title, two h2 sections, prose). Measured on HEAD,
	// the ";" cut hides the comma: the body rides the passthrough branch, the
	// 491-rune raw source is dumped as content with outline [], title "" and
	// lang "" - red for the finding-1 reason. Under the contract the same
	// page measures the HTML branch's payload (the numbers the frozen
	// comma-list case pins for this page): title "Sample Page", lang "en",
	// outline service 96 / usage 83, the 182-rune markdown rendering.
	doc, err := read.Extract("http://example.org/page", pageResult(simplePage, commaParamPageHeader), 0)
	if err != nil {
		t.Fatalf("a comma-bearing Content-Type must keep the HTML pipeline, not refuse: %v", err)
	}
	want := "## Service\n\n" +
		"The service handles requests with care and answers politely every time it is called.\n\n" +
		"## Usage\n\n" +
		"Run the tool once, then read the output it printed on stdout for details.\n"
	if doc.Content != want {
		t.Fatalf("content %s, want the HTML branch's markdown rendering %s", shortContent(doc.Content), shortContent(want))
	}
	for _, raw := range []string{"<!doctype", "<html", "<title>", "<h2>", "<p>"} {
		if strings.Contains(doc.Content, raw) {
			t.Fatalf("content %s carries the raw markup %q: the header is unrecognized, so the HTML pipeline parses the document", shortContent(doc.Content), raw)
		}
	}
	if doc.Title != "Sample Page" || doc.Lang != "en" {
		t.Fatalf("title %q / lang %q, want the parsed document metadata", doc.Title, doc.Lang)
	}
	wantOutline := []read.Section{
		{ID: "service", Level: 2, Title: "Service", Chars: 96},
		{ID: "usage", Level: 2, Title: "Usage", Chars: 83},
	}
	outlineDoc := outlineViewType(t, simplePage, commaParamPageHeader, 0)
	if len(outlineDoc.Outline) != len(wantOutline) {
		t.Fatalf("outline %v, want the page's two h2 sections %v", outlineDoc.Outline, wantOutline)
	}
	for i := range wantOutline {
		if outlineDoc.Outline[i] != wantOutline[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], wantOutline[i])
		}
	}
	if doc.ContentType != commaParamPageHeader {
		t.Fatalf("content_type %q, want the raw header echoed as it arrived", doc.ContentType)
	}
}

// imageCommaHeader is case 1's second header: a refusal-class media type
// before the ";", the comma only in the parameter section.
const imageCommaHeader = "image/png; x, text/html"

func TestExtractContentTypeImageCommaKeepsHTML(t *testing.T) {
	// Case 1, second half: the same unrecognized rule applies whatever the
	// pre-";" token reads, so "image/png; x, text/html" keeps the HTML
	// pipeline instead of joining the refusal class. Measured on HEAD, the
	// header is refused - unsupported_type, "read does not extract the media
	// type \"image/png\"" - red for the finding-1 reason. Under the contract
	// the HTML page measures the same payload as the same page served with no
	// Content-Type at all.
	doc, err := read.Extract("http://example.org/page", pageResult(simplePage, imageCommaHeader), 0)
	if err != nil {
		t.Fatalf("a comma-bearing Content-Type must keep the HTML pipeline, not refuse: %v", err)
	}
	absent, err := read.Extract("http://example.org/page", pageResult(simplePage, ""), 0)
	if err != nil {
		t.Fatalf("the same page with no Content-Type must extract: %v", err)
	}
	if doc.Title != "Sample Page" || doc.Lang != "en" {
		t.Fatalf("title %q / lang %q, want the parsed document metadata", doc.Title, doc.Lang)
	}
	if doc.Content != absent.Content {
		t.Fatalf("content %s, want the HTML pipeline's content %s", shortContent(doc.Content), shortContent(absent.Content))
	}
	outlineDoc := outlineViewType(t, simplePage, imageCommaHeader, 0)
	absentOutline := outlineViewType(t, simplePage, "", 0)
	if len(outlineDoc.Outline) != 2 || outlineDoc.Outline[0].ID != "service" || outlineDoc.Outline[1].ID != "usage" {
		t.Fatalf("outline %v, want the page parsed into its two sections", outlineDoc.Outline)
	}
	for i := range absentOutline.Outline {
		if i >= len(outlineDoc.Outline) || outlineDoc.Outline[i] != absentOutline.Outline[i] {
			t.Fatalf("outline[%d] drifted from the HTML pipeline's %+v", i, absentOutline.Outline[i])
		}
	}
	if doc.ContentType != imageCommaHeader {
		t.Fatalf("content_type %q, want the raw header echoed as it arrived", doc.ContentType)
	}
}

// plainSpanNotFenceBody is case 2's fixture: one "# Setup" heading line and
// one prose line carrying an inline code span, no fence and no second
// heading. 40 runes measured.
const plainSpanNotFenceBody = "# Setup\n\n```npm install``` installs it.\n"

func TestExtractContentTypeSpanNotFence(t *testing.T) {
	// Case 2: a line-start run of three backticks whose remainder carries a
	// backtick does not open a fence - a backtick fence's info string may hold
	// no backtick - so the body carries no fence and no second heading, the
	// sniff refuses it, and it stays verbatim passthrough with outline [].
	// Measured on HEAD, the sniff accepts the span as a fence and the body
	// rides the markdown branch: outline [{setup 1 Setup 39}], content the
	// 40-rune body (byte-identical to the verbatim branch's output here,
	// because the span line's own ``` toggle leaves the one heading chunk
	// whole) - red for the finding-2 reason, on the outline.
	doc, err := read.Extract("http://example.org/span", pageResult(plainSpanNotFenceBody, "text/plain; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a text/plain body with no fence must extract: %v", err)
	}
	checkBodyVerbatim(t, doc, plainSpanNotFenceBody)
	if strings.Count(doc.Content, "```") != 2 {
		t.Fatalf("content %s carries %d backtick runs, want the inline span's one opening and one closing run", shortContent(doc.Content), strings.Count(doc.Content, "```"))
	}
	outlineDoc := outlineViewType(t, plainSpanNotFenceBody, "text/plain; charset=utf-8", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a code span is not a fence, so the body is not markdown", outlineDoc.Outline)
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
	if doc.ContentType != "text/plain; charset=utf-8" {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
}

// plainFencedHeadingOnlyBody is case 3's fixture: one fenced block whose only
// content is a "#" line, then tail prose, with no heading outside the fence.
// 36 runes measured.
const plainFencedHeadingOnlyBody = "```\n# not a heading\n```\n\ntail prose\n"

func TestExtractContentTypeFencedHeadingOnly(t *testing.T) {
	// Case 3: a "#" line inside a fence is not the sniff's heading, so this
	// body fails the sniff and stays verbatim passthrough with outline [].
	// Measured on HEAD, that outcome already holds: the fenced line passes
	// the sniff, the body rides the markdown branch, and splitSections skips
	// the fenced line, so the body arrives as the headingless preamble -
	// content the 36-rune body verbatim, outline [], title "" and lang "",
	// chars 36, truncated false. Pinned green as the contract's shape; the
	// span case above pins the sniff fence rule the shape depends on.
	doc, err := read.Extract("http://example.org/fenced-only", pageResult(plainFencedHeadingOnlyBody, "text/plain; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a text/plain body of one fenced block must extract: %v", err)
	}
	checkBodyVerbatim(t, doc, plainFencedHeadingOnlyBody)
	outlineDoc := outlineViewType(t, plainFencedHeadingOnlyBody, "text/plain; charset=utf-8", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a \"#\" line inside a fence is not a heading", outlineDoc.Outline)
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
	if doc.ContentType != "text/plain; charset=utf-8" {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
}

// plainQuotedLabelBody is case 4's fixture: one raw 0xE9 byte that is not
// valid UTF-8, with the charset label in its quoted form - 42 bytes, 42 runes
// decoded.
var plainQuotedLabelBody = []byte("Caf\xe9 notes: the quoted label is honoured.\n")

func TestExtractContentTypeQuotedCharsetLabel(t *testing.T) {
	// Case 4: the declared charset parameter's surrounding double quotes are
	// stripped, so charset="windows-1252" decodes exactly as the unquoted
	// label does. Measured on HEAD, this already holds: content "Café notes:
	// the quoted label is honoured.\n", chars 42, outline [], title "" and
	// lang "", the raw header echoed as it arrived.
	const contentType = `text/plain; charset="windows-1252"`
	const want = "Café notes: the quoted label is honoured.\n"
	if !strings.Contains(string(plainQuotedLabelBody), "\xe9") {
		t.Fatalf("fixture %q carries no raw 0xE9 byte", plainQuotedLabelBody)
	}
	doc, err := read.Extract("http://example.org/w1252-quoted", &read.FetchResult{
		FinalURL:    "http://example.org/w1252-quoted",
		Status:      200,
		ContentType: contentType,
		Body:        plainQuotedLabelBody,
	}, 0)
	if err != nil {
		t.Fatalf("a quoted-label text/plain body must extract: %v", err)
	}
	if doc.Content != want {
		t.Fatalf("content %q, want the quoted label's decoding %q", doc.Content, want)
	}
	if doc.Chars != 42 {
		t.Fatalf("chars %d, want the decoded body's 42 runes", doc.Chars)
	}
	outlineDoc := outlineViewType(t, string(plainQuotedLabelBody), contentType, 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: single-line prose carries no heading", outlineDoc.Outline)
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
	if doc.ContentType != contentType {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
}

// plainTwoHeadingBody is case 5's fixture: two ATX headings at level 1 with
// one prose line each and no fence - 62 runes measured, outline alpha 29 /
// bravo 30.
const plainTwoHeadingBody = "# Alpha\n\nFirst section prose.\n\n# Bravo\n\nSecond section prose.\n"

func TestExtractContentTypePlainCaseAndXPlain(t *testing.T) {
	// Case 5, first half: the media type is case-folded, so "TEXT/PLAIN" is
	// text/plain, and the sniff covers text/x-plain as well; a two-heading
	// body therefore feeds the markdown branch with its outline populated.
	// Measured on HEAD, both headers already hold: outline [{alpha 1 Alpha
	// 29} {bravo 1 Bravo 30}], content the 62-rune body verbatim, title "" and
	// lang "", the raw header echoed.
	want := []read.Section{
		{ID: "alpha", Level: 1, Title: "Alpha", Chars: 29},
		{ID: "bravo", Level: 1, Title: "Bravo", Chars: 30},
	}
	for _, contentType := range []string{"TEXT/PLAIN; charset=utf-8", "text/x-plain; charset=utf-8"} {
		t.Run(contentType, func(t *testing.T) {
			doc, err := read.Extract("http://example.org/two-headings", pageResult(plainTwoHeadingBody, contentType), 0)
			if err != nil {
				t.Fatalf("a %s body must extract: %v", contentType, err)
			}
			checkBodyVerbatim(t, doc, plainTwoHeadingBody)
			outlineDoc := outlineViewType(t, plainTwoHeadingBody, contentType, 0)
			if len(outlineDoc.Outline) != len(want) {
				t.Fatalf("outline %v, want both headings %v: the sniff covers the case-folded and the x-plain type", outlineDoc.Outline, want)
			}
			for i := range want {
				if outlineDoc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], want[i])
				}
			}
			if doc.Title != "" || doc.Lang != "" {
				t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
			}
			if doc.ContentType != contentType {
				t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
			}
		})
	}
}

func TestExtractContentTypeBOMOnlyEmpty(t *testing.T) {
	// Case 5, second half: a text/plain body that is only the UTF-8 BOM is
	// empty - the BOM is stripped after the decode, before the empty check,
	// so nothing is left to hand back. Measured on HEAD, this already holds:
	// the empty code, message "nothing extractable on the page".
	_, err := read.Extract("http://example.org/bom-only", pageResult("\xEF\xBB\xBF", "text/plain; charset=utf-8"), 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeEmpty {
		t.Fatalf("code %q, want empty: a BOM-only body carries no text once the BOM is stripped", rerr.Code)
	}
}

// --- M9 passthrough truths, sniff/comma fix pins (drafter job 0237;
// reviewer job 0236 on runner 0230's fix 6b80b31..271767b; DESIGN §7
// content-types block, revised 2026-11-28). The reviewer's four uncovered
// cases, each measured through the real read.Extract on HEAD 271767b before
// pinning. All four measure to the contract's shape there - the sniff's
// fence-close rule (same character, a run at least as long, a closer at most
// three spaces in) and the comma rule's reach into a quoted parameter value
// both already hold - so all four are green regression pins, not reds. ---

// plainTildeFenceBody is case 1's fixture: a tilde fence holding a
// three-backtick line between two "#" lines, closed by its own tilde run. 20
// runes measured.
const plainTildeFenceBody = "~~~\n# A\n```\n# B\n~~~\n"

func TestExtractContentTypeFenceCloserSameCharacter(t *testing.T) {
	// Case 1: the sniff's fence closes only on a run of the same character, so
	// the ``` line does not end the ~~~ fence: both "#" lines are fence
	// content, no heading survives outside, the sniff refuses the body and it
	// stays verbatim passthrough with outline []. Measured on HEAD, this
	// holds: content the 20-rune body byte for byte, chars 20, outline [],
	// title "" and lang "", the raw header echoed as it arrived.
	const contentType = "text/plain; charset=utf-8"
	doc, err := read.Extract("http://example.org/tilde-fence", pageResult(plainTildeFenceBody, contentType), 0)
	if err != nil {
		t.Fatalf("a text/plain body of a tilde fence must extract: %v", err)
	}
	checkBodyVerbatim(t, doc, plainTildeFenceBody)
	if doc.Chars != 20 {
		t.Fatalf("chars %d, want the body's 20 runes", doc.Chars)
	}
	outlineDoc := outlineViewType(t, plainTildeFenceBody, contentType, 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a backtick run does not close a tilde fence, so no heading survives outside it", outlineDoc.Outline)
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
	if doc.ContentType != contentType {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
}

// plainShortRunFenceBody is case 2's fixture: a four-backtick fence with a
// three-backtick line and a "#" line on each side of it. 40 runes measured.
const plainShortRunFenceBody = "````text\n# Inner\n```\n# Still inner\n````\n"

func TestExtractContentTypeFenceCloserShorterRun(t *testing.T) {
	// Case 2: the closing run must be at least as long as the opening run, so
	// the three-backtick line does not close the four-backtick fence: both "#"
	// lines are fence content, the sniff refuses the body and it stays
	// verbatim passthrough with outline []. Measured on HEAD, this holds:
	// content the 40-rune body byte for byte, chars 40, outline [], title ""
	// and lang "", the raw header echoed as it arrived.
	const contentType = "text/plain; charset=utf-8"
	doc, err := read.Extract("http://example.org/short-run-fence", pageResult(plainShortRunFenceBody, contentType), 0)
	if err != nil {
		t.Fatalf("a text/plain body of a four-backtick fence must extract: %v", err)
	}
	checkBodyVerbatim(t, doc, plainShortRunFenceBody)
	if doc.Chars != 40 {
		t.Fatalf("chars %d, want the body's 40 runes", doc.Chars)
	}
	outlineDoc := outlineViewType(t, plainShortRunFenceBody, contentType, 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a shorter run does not close the four-backtick fence, so no heading survives outside it", outlineDoc.Outline)
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
	if doc.ContentType != contentType {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
}

// plainIndentedCloserBody is case 3's fixture: a three-backtick fence whose
// would-be closer sits four spaces in, with a "#" line after it. 20 runes
// measured.
const plainIndentedCloserBody = "```\n# A\n    ```\n# B\n"

func TestExtractContentTypeFenceIndentedCloser(t *testing.T) {
	// Case 3: a closing fence carries at most three leading spaces, so the
	// four-space line is not a closer and "# B" stays fenced: the sniff
	// refuses the body and it stays verbatim passthrough with outline [].
	// Measured on HEAD, this holds: content the 20-rune body byte for byte,
	// chars 20, outline [], title "" and lang "", the raw header echoed as it
	// arrived.
	const contentType = "text/plain; charset=utf-8"
	doc, err := read.Extract("http://example.org/indented-closer", pageResult(plainIndentedCloserBody, contentType), 0)
	if err != nil {
		t.Fatalf("a text/plain body of an indented closer must extract: %v", err)
	}
	checkBodyVerbatim(t, doc, plainIndentedCloserBody)
	if doc.Chars != 20 {
		t.Fatalf("chars %d, want the body's 20 runes", doc.Chars)
	}
	outlineDoc := outlineViewType(t, plainIndentedCloserBody, contentType, 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a four-space line is no closer, so \"# B\" stays fenced", outlineDoc.Outline)
	}
	if doc.Title != "" || doc.Lang != "" {
		t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
	}
	if doc.ContentType != contentType {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
}

// plainQuotedCommaBody is case 4's fixture: two lines of plain prose with a
// soft wrap and no blank line, no heading and no fence. 131 runes measured.
// No markdown-special character on purpose: the body is one that only the
// HTML render changes, so the branch is observable.
const plainQuotedCommaBody = "The flow of the plain prose body starts a sentence on this line and\n" +
	"continues on the next line with no blank line between the two.\n"

func TestExtractContentTypeCommaInQuotedParameterKeepsHTML(t *testing.T) {
	// Case 4: the comma rule reads the raw Content-Type header, so a comma
	// inside a quoted parameter value - malformed by the same measure as a
	// bare comma list - makes text/plain; format="flowed, x" unrecognized and
	// the body keeps the HTML pipeline instead of the verbatim passthrough.
	// Measured on HEAD, this holds: the HTML branch renders the soft-wrapped
	// prose as one 131-rune line (the wrap becomes a space), title "" and
	// lang "" from the headingless page, outline [], truncated false, the raw
	// header echoed as it arrived - never the byte-identical two-line body.
	const contentType = `text/plain; format="flowed, x"`
	const want = "The flow of the plain prose body starts a sentence on this line and continues on the next line with no blank line between the two.\n"
	doc, err := read.Extract("http://example.org/quoted-comma", pageResult(plainQuotedCommaBody, contentType), 0)
	if err != nil {
		t.Fatalf("a quoted-comma Content-Type must keep the HTML pipeline, not refuse: %v", err)
	}
	if doc.Content == plainQuotedCommaBody {
		t.Fatalf("content is the byte-identical body: a quoted comma leaves the header unrecognized, so the body rides the HTML pipeline, not the passthrough")
	}
	if doc.Content != want {
		t.Fatalf("content %s, want the HTML branch's rendering %s", shortContent(doc.Content), shortContent(want))
	}
	// The same body with no Content-Type at all keeps the HTML pipeline, so
	// its payload is the reference the quoted-comma header must match.
	absent, err := read.Extract("http://example.org/quoted-comma", pageResult(plainQuotedCommaBody, ""), 0)
	if err != nil {
		t.Fatalf("the same body with no Content-Type must extract: %v", err)
	}
	if doc.Content != absent.Content {
		t.Fatalf("content %s, want the HTML pipeline's content %s", shortContent(doc.Content), shortContent(absent.Content))
	}
	if doc.Chars != 131 {
		t.Fatalf("chars %d, want the rendered body's 131 runes", doc.Chars)
	}
	if doc.Truncated {
		t.Fatalf("truncated true, want false: the body sits far inside the default cap")
	}
	outlineDoc := outlineViewType(t, plainQuotedCommaBody, contentType, 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: the plain-prose body carries no heading", outlineDoc.Outline)
	}
	if doc.Title != absent.Title || doc.Lang != absent.Lang {
		t.Fatalf("title %q / lang %q, want the HTML pipeline's %q / %q", doc.Title, doc.Lang, absent.Title, absent.Lang)
	}
	if doc.ContentType != contentType {
		t.Fatalf("content_type %q, want the raw header echoed as it arrived", doc.ContentType)
	}
}

// --- D3 heading-wrapper unwrap (job 0173 task 3; DESIGN §7 extraction
// notes, DECISIONS 2026-11-27): before readability, a div or section whose
// element children are exactly one h1-h6 plus zero or more a elements, and
// whose direct text children are all whitespace, is replaced by its
// children. The transform is generic - no class names, no site list. Every
// fixture below was measured through the real pipeline before pinning; the
// measured sizes sit on each fixture and on each case. ---

// The prose of the config-page fixtures, shared so the wrapped and the bare
// pages differ in exactly one thing - the heading wrappers.
const (
	configLoaderProse = "The loader reads every setting from the configuration file at start up and applies the defaults it finds there, then logs the effective values so an operator can compare them with what the deployment manifest claims to set."
	configEnvProse    = "Environment variables take precedence over the file for the handful of keys the service documents as overridable, and the precedence order is stable across restarts so a rollout never changes behaviour by accident."
	configDaemonProse = "A restart picks up the new values within one health poll, and the daemon drains in flight requests first so no caller observes a half applied configuration while the new process starts."
	configLinksProse  = `See the <a href="https://example.org/docs/config-reference">configuration reference</a> for the full key list and the <a href="https://example.org/docs/runbook">runbook</a> for the restart procedure.`
	// nestedKeptOuterNoteProse is the kept outer div's own paragraph in the
	// nestedKeptOuter fixture. It is distinct from the shared prose so the
	// content pin shows the kept div's paragraph on its own.
	nestedKeptOuterNoteProse = "The note paragraph sits outside the heading shape, so the outer div is not a wrapper and keeps its paragraph in the body."
)

// githubHeadingWrapper renders GitHub's div.markdown-heading shape: a div
// whose element children are exactly one h2 and one fragment anchor, the
// anchor carrying only an svg permalink icon and no text, with whitespace
// text children between the elements as the pretty-printed page carries
// them.
func githubHeadingWrapper(heading, slug string) string {
	return `<div class="markdown-heading">` + "\n" +
		`<h2 class="heading-element">` + heading + `</h2>` + "\n" +
		`<a id="user-content-` + slug + `" class="anchor" aria-label="Permalink: ` + heading + `" href="#` + slug + `">` +
		`<svg class="octicon octicon-link" viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="m7.775 3.275 1.25-1.25a3.5 3.5 0 1 1 4.95 4.95"></path></svg>` +
		`</a>` + "\n" +
		`</div>`
}

// bareHeadingAnchor is the same heading and permalink anchor with the
// wrapper already gone: the post-unwrap shape the transform must produce,
// written out by hand. Measured through today's pipeline it keeps its
// heading, and its textless svg anchor renders as an empty link in content
// but never reaches the links list: no text, so no link.
func bareHeadingAnchor(heading, slug string) string {
	return `<h2>` + heading + `</h2>` + "\n" +
		`<a class="anchor" aria-label="Permalink: ` + heading + `" href="#` + slug + `">` +
		`<svg class="octicon octicon-link" viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="m7.775 3.275 1.25-1.25"></path></svg>` +
		`</a>`
}

// pageShell wraps a body in the minimal page the fixtures share; title is
// deliberately dissimilar to every heading text (go-readability strips
// headings similar to the page title).
func pageShell(title, body string) string {
	return `<!doctype html>` + "\n" +
		`<html lang="en">` + "\n" +
		`<head><meta charset="utf-8"><title>` + title + `</title></head>` + "\n" +
		`<body>` + "\n" +
		`<article>` + "\n" + body + "\n" +
		`</article>` + "\n" +
		`</body>` + "\n" +
		`</html>`
}

// headingWrapperPage is case 1's measured GitHub shape: three sections, each
// a div.markdown-heading wrapper round its h2 and fragment anchor, each
// followed by prose, with two real content links at the end. Measured
// through today's pipeline: outline empty, headings absent from the content
// (806 runes), only the two real links collected.
func headingWrapperPage() string {
	body := githubHeadingWrapper("Loading the configuration", "loading-the-configuration") + "\n" +
		`<p>` + configLoaderProse + `</p>` + "\n" +
		githubHeadingWrapper("Setting the environment", "setting-the-environment") + "\n" +
		`<p>` + configEnvProse + `</p>` + "\n" +
		githubHeadingWrapper("Restarting the daemon", "restarting-the-daemon") + "\n" +
		`<p>` + configDaemonProse + `</p>` + "\n" +
		`<p>` + configLinksProse + `</p>`
	return pageShell("Config notes for the service", body)
}

// bareHeadingsPage is case 2's regression fixture: the same page with the
// headings already bare children of the article, no wrappers anywhere.
// Measured through today's pipeline: outline 3 entries (253, 242 and 390
// runes) and 890 runes of content - the frozen expectation below.
func bareHeadingsPage() string {
	body := `<h2>Loading the configuration</h2>` + "\n" +
		`<p>` + configLoaderProse + `</p>` + "\n" +
		`<h2>Setting the environment</h2>` + "\n" +
		`<p>` + configEnvProse + `</p>` + "\n" +
		`<h2>Restarting the daemon</h2>` + "\n" +
		`<p>` + configDaemonProse + `</p>` + "\n" +
		`<p>` + configLinksProse + `</p>`
	return pageShell("Config notes for the service", body)
}

// proseChildPage is case 3's fixture: a div wrapping a heading and prose
// paragraphs - element children beyond the one heading, so the transform's
// shape does not match and the div is untouched. Measured through today's
// pipeline: outline 2 entries and content carrying both paragraphs and
// both heading lines.
func proseChildPage() string {
	body := `<div class="markdown-heading">` + "\n" +
		`<h2>Loading the configuration</h2>` + "\n" +
		`<p>` + configLoaderProse + `</p>` + "\n" +
		`<p>` + configEnvProse + `</p>` + "\n" +
		`</div>` + "\n" +
		`<div class="markdown-heading">` + "\n" +
		`<h2>Restarting the daemon</h2>` + "\n" +
		`<p>` + configDaemonProse + `</p>` + "\n" +
		`<p>` + configLinksProse + `</p>` + "\n" +
		`</div>`
	return pageShell("Config notes for the service", body)
}

// githubShapeLinksPage is case 4's fixture: the GitHub shape (one wrapped
// section) plus one section already carrying the post-unwrap shape (a bare
// h2, then the textless svg permalink anchor), a fragment anchor with text
// in the prose, and the two real content links. Measured through today's
// pipeline: the links list is exactly the two real links - the textless svg
// anchor is dropped for having no text, the text fragment anchor by the
// fragment-only skip, and the wrapped section's anchor dies with its div.
// The unwrap must not add any of them back.
func githubShapeLinksPage() string {
	body := bareHeadingAnchor("Loading the configuration", "loading-the-configuration") + "\n" +
		`<p>` + configLoaderProse + `</p>` + "\n" +
		githubHeadingWrapper("Setting the environment", "setting-the-environment") + "\n" +
		`<p>` + configEnvProse + `</p>` + "\n" +
		`<p>` + configLinksProse + `</p>` + "\n" +
		`<p>Jump to the <a href="#fragment-with-text">earlier step</a> for the short version, and this paragraph keeps the body over the threshold on its own.</p>`
	return pageShell("Config notes for the service", body)
}

// bareHeadingsContent is case 2's frozen expectation: the exact output
// measured through today's pipeline for bareHeadingsPage() - 890 runes, no
// marker, no truncation. Nothing wraps a heading on that page, so the
// unwrap is a no-op and the output must not move a byte.
const bareHeadingsContent = `## Loading the configuration

The loader reads every setting from the configuration file at start up and applies the defaults it finds there, then logs the effective values so an operator can compare them with what the deployment manifest claims to set.

## Setting the environment

Environment variables take precedence over the file for the handful of keys the service documents as overridable, and the precedence order is stable across restarts so a rollout never changes behaviour by accident.

## Restarting the daemon

A restart picks up the new values within one health poll, and the daemon drains in flight requests first so no caller observes a half applied configuration while the new process starts.

See the [configuration reference](https://example.org/docs/config-reference) for the full key list and the [runbook](https://example.org/docs/runbook) for the restart procedure.
`

// proseChildContent is case 3's frozen expectation: the exact output
// measured through today's pipeline for proseChildPage() - 862 runes. The
// divs carry prose children, so the unwrap's shape does not match them:
// both heading lines and both paragraphs of the first div stay, unchanged.
const proseChildContent = `## Loading the configuration

The loader reads every setting from the configuration file at start up and applies the defaults it finds there, then logs the effective values so an operator can compare them with what the deployment manifest claims to set.

Environment variables take precedence over the file for the handful of keys the service documents as overridable, and the precedence order is stable across restarts so a rollout never changes behaviour by accident.

## Restarting the daemon

A restart picks up the new values within one health poll, and the daemon drains in flight requests first so no caller observes a half applied configuration while the new process starts.

See the [configuration reference](https://example.org/docs/config-reference) for the full key list and the [runbook](https://example.org/docs/runbook) for the restart procedure.
`

// setupPermalinkAnchor is the fragment-anchor half of the GitHub shape the
// nested and comment fixtures share: an a carrying only the svg permalink
// icon and no text, its raw href left as written.
func setupPermalinkAnchor() string {
	return `<a id="user-content-setup" class="anchor" aria-label="Permalink: Setup" href="#setup">` +
		`<svg class="octicon octicon-link" viewBox="0 0 16 16" width="16" height="16" aria-hidden="true"><path d="m7.775 3.275 1.25-1.25"></path></svg>` +
		`</a>`
}

// setupProse is the prose body the unwrap corner fixtures share. Measured
// through today's pipeline it renders 627 runes of plain paragraphs, so each
// fixture clears the 500-rune body threshold on its own.
func setupProse() string {
	return `<p>` + configLoaderProse + `</p>` + "\n" +
		`<p>` + configEnvProse + `</p>` + "\n" +
		`<p>` + configDaemonProse + `</p>`
}

// linkDenseList is ten short anchors in a ul: the extra element child that
// keeps a heading div out of the unwrap's shape.
func linkDenseList() string {
	return `<ul>` +
		`<li><a href="https://example.org/a">alpha</a></li>` +
		`<li><a href="https://example.org/b">bravo</a></li>` +
		`<li><a href="https://example.org/c">charlie</a></li>` +
		`<li><a href="https://example.org/d">delta</a></li>` +
		`<li><a href="https://example.org/e">echo</a></li>` +
		`<li><a href="https://example.org/f">foxtrot</a></li>` +
		`<li><a href="https://example.org/g">golf</a></li>` +
		`<li><a href="https://example.org/h">hotel</a></li>` +
		`<li><a href="https://example.org/i">india</a></li>` +
		`<li><a href="https://example.org/j">juliet</a></li>` +
		`</ul>`
}

// nestedWrapperPage is the nested-wrapper corner: an outer div whose only
// element child is the GitHub-shape inner wrapper, followed by the shared
// prose. Measured through today's pipeline: outline empty and the heading
// absent from the 627-rune content - the outer div is judged before the inner
// splice and never re-judged, so readability drops it with its heading. The
// same page with both wrappers gone measures outline setup level 2 and 649
// runes, the fixpoint reading's output.
func nestedWrapperPage() string {
	body := `<div>` + "\n" +
		githubHeadingWrapper("Setup", "setup") + "\n" +
		`</div>` + "\n" +
		setupProse()
	return pageShell("Config notes for the service", body)
}

// nestedSectionChainPage is the mixed-wrapper corner: a section round a div
// round the GitHub-shape heading and its fragment anchor, followed by the
// shared prose. Both wrappers match the shape once the inner splice has
// hoisted the heading and the anchor into the section.
func nestedSectionChainPage() string {
	body := `<section>` + "\n" +
		`<div>` + "\n" +
		`<h2>Setup</h2>` + "\n" +
		setupPermalinkAnchor() + "\n" +
		`</div>` + "\n" +
		`</section>` + "\n" +
		setupProse()
	return pageShell("Config notes for the service", body)
}

// deepChainPage is the three-deep corner: three nested divs round the same
// heading and anchor, followed by the shared prose.
func deepChainPage() string {
	body := `<div>` + "\n" +
		`<div>` + "\n" +
		`<div>` + "\n" +
		`<h2>Setup</h2>` + "\n" +
		setupPermalinkAnchor() + "\n" +
		`</div>` + "\n" +
		`</div>` + "\n" +
		`</div>` + "\n" +
		setupProse()
	return pageShell("Config notes for the service", body)
}

// nestedKeptOuterPage is the kept-outer corner: an inner wrapper round the
// heading and its anchor, and an outer div that also carries a note
// paragraph. The outer div keeps an element child outside the shape, so only
// the inner div is spliced.
func nestedKeptOuterPage() string {
	body := `<div>` + "\n" +
		`<div>` + "\n" +
		`<h2>Setup</h2>` + "\n" +
		setupPermalinkAnchor() + "\n" +
		`</div>` + "\n" +
		`<p>` + nestedKeptOuterNoteProse + `</p>` + "\n" +
		`</div>` + "\n" +
		setupProse()
	return pageShell("Config notes for the service", body)
}

// scriptInAnchorPage is the script-in-anchor corner: a wrapper whose fragment
// anchor carries a script, with no prose anywhere on the page.
func scriptInAnchorPage() string {
	body := `<div>` + "\n" +
		`<h2>Setup</h2>` + "\n" +
		`<a href="#s"><script src="/app.js"></script></a>` + "\n" +
		`</div>`
	return pageShell("Config notes for the service", body)
}

// wrapperInMovedAnchorPage is the moved-subtree corner: a wrapper div inside
// the anchor of an outer wrapper. The inner div is visited while it is still
// a descendant, so it is spliced before the outer splice moves the anchor.
// The inner wrapper carries no anchor of its own: two nested a elements are
// not representable in the parsed tree (the parser closes the outer one), and
// an inner a would leave the div without a direct heading child, so the
// corner would not be measured at all.
func wrapperInMovedAnchorPage() string {
	body := `<div>` + "\n" +
		`<h2>Setup</h2>` + "\n" +
		`<a href="#setup"><div><h3>Deep</h3></div></a>` + "\n" +
		`</div>` + "\n" +
		setupProse()
	return pageShell("Config notes for the service", body)
}

// commentIgnoredPage is the comment-ignored corner: a div with a comment
// between the h2 and its anchor. Measured through today's pipeline: unwrapped,
// outline setup level 2 at 648 runes of chunk, content 649 runes carrying the
// heading line - a comment is neither an element nor a text child, so it does
// not disqualify the wrapper.
func commentIgnoredPage() string {
	body := `<div>` + "\n" +
		`<!-- permalink -->` + "\n" +
		`<h2>Setup</h2>` + "\n" +
		setupPermalinkAnchor() + "\n" +
		`</div>` + "\n" +
		setupProse()
	return pageShell("Config notes for the service", body)
}

// textChildGuardPage is the direct-text corner: a div carrying non-whitespace
// text ("Intro") beside its h2. Measured through today's pipeline: the div is
// kept, outline setup level 2 at 636 runes of chunk, content 644 runes opening
// with the bare Intro line and then the heading line.
func textChildGuardPage() string {
	body := `<div>Intro<h2>Setup</h2></div>` + "\n" + setupProse()
	return pageShell("Config notes for the service", body)
}

// sectionNoAnchorPage is the section corner: a section wrapping one heading
// and no anchor at all. Measured through today's pipeline: unwrapped, outline
// setup level 2 at 636 runes of chunk, content 637 runes carrying the heading
// line.
func sectionNoAnchorPage() string {
	body := `<section>` + "\n" +
		`<h2>Setup</h2>` + "\n" +
		`</section>` + "\n" +
		setupProse()
	return pageShell("Config notes for the service", body)
}

// linkDenseGuardPage is the link-dense corner: a div wrapping one h2 and a ul
// of ten short anchors. Measured through today's pipeline: the ul is an
// element child beyond the heading, so the div is kept and readability then
// drops it whole - outline empty, content 627 runes of prose only, no heading
// and none of the ten anchors.
func linkDenseGuardPage() string {
	body := `<div>` + "\n" +
		`<h2>Setup</h2>` + "\n" +
		linkDenseList() + "\n" +
		`</div>` + "\n" +
		setupProse()
	return pageShell("Config notes for the service", body)
}

func TestExtractHeadingWrapperUnwrap(t *testing.T) {
	// Case 1's wrapped headings, in document order, as the outline must
	// carry them once the wrappers are gone.
	wrappedHeadings := []struct {
		id    string
		title string
	}{
		{"loading-the-configuration", "Loading the configuration"},
		{"setting-the-environment", "Setting the environment"},
		{"restarting-the-daemon", "Restarting the daemon"},
	}

	// The page's real content links, in document order: both survive every
	// view of every fixture below.
	realLinks := []read.Link{
		{Text: "configuration reference", URL: "https://example.org/docs/config-reference"},
		{Text: "runbook", URL: "https://example.org/docs/runbook"},
	}

	cases := []struct {
		name  string
		page  string
		view  read.View
		check func(t *testing.T, doc, outline *read.Document)
	}{
		{
			// Case 1: the measured GitHub shape. go-readability's
			// cleanConditionally drops a div whose only text sits inside a
			// heading, so today the three wrappers die with their headings:
			// measured outline empty, no heading line in the 806-rune
			// content. The unwrap runs before ParseDocument, so the
			// headings reach readability and the outline carries them.
			name: "githubWrapper",
			page: headingWrapperPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				if len(outline.Outline) != len(wrappedHeadings) {
					t.Fatalf("outline %+v, want the %d wrapped headings: the wrapper div must be unwrapped before readability, or the headings die with it", outline.Outline, len(wrappedHeadings))
				}
				for i, want := range wrappedHeadings {
					s := outline.Outline[i]
					if s.ID != want.id || s.Level != 2 || s.Title != want.title {
						t.Fatalf("outline[%d] is %+v, want id %q, level 2, title %q", i, s, want.id, want.title)
					}
					heading := "## " + want.title
					if !strings.Contains(doc.Content, heading) {
						t.Fatalf("content %s must carry the heading line %q", shortContent(doc.Content), heading)
					}
				}
				if doc.Truncated {
					t.Fatal("a page this small is not truncated: the headings must come back, not a cap marker")
				}
			},
		},
		{
			// Case 2: the regression page, headings already bare children of
			// the article. Measured through today's pipeline: outline
			// loading-the-configuration / setting-the-environment /
			// restarting-the-daemon at 253, 242 and 390 runes, content 890
			// runes. The unwrap has nothing to match here, so every number
			// and the exact content stay as measured.
			name: "noWrapperRegression",
			page: bareHeadingsPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				wantOutline := []read.Section{
					{ID: "loading-the-configuration", Level: 2, Title: "Loading the configuration", Chars: 253},
					{ID: "setting-the-environment", Level: 2, Title: "Setting the environment", Chars: 242},
					{ID: "restarting-the-daemon", Level: 2, Title: "Restarting the daemon", Chars: 390},
				}
				if len(outline.Outline) != len(wantOutline) {
					t.Fatalf("outline %+v, want today's %d entries unchanged", outline.Outline, len(wantOutline))
				}
				for i, want := range wantOutline {
					if outline.Outline[i] != want {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged", i, outline.Outline[i], want)
					}
				}
				if doc.Content != bareHeadingsContent {
					t.Fatalf("content %s, want today's measured output byte for byte %s: the unwrap is a no-op on a page without wrappers", shortContent(doc.Content), shortContent(bareHeadingsContent))
				}
				if doc.Chars != 890 {
					t.Fatalf("chars %d, want today's measured 890", doc.Chars)
				}
				if doc.Truncated {
					t.Fatal("the page is under the cap and unmarked today; the unwrap must not change that")
				}
			},
		},
		{
			// Case 3: the prose-child guard. Each div wraps a heading AND
			// prose paragraphs, so its element children are neither one
			// heading plus a anchors nor anything else the transform
			// matches. Measured through today's pipeline: outline 469 and 390
			// runes, content 862 runes carrying both heading lines, both
			// paragraphs of the first div and the shared closing paragraph.
			name: "proseChildGuard",
			page: proseChildPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				wantOutline := []read.Section{
					{ID: "loading-the-configuration", Level: 2, Title: "Loading the configuration", Chars: 469},
					{ID: "restarting-the-daemon", Level: 2, Title: "Restarting the daemon", Chars: 390},
				}
				if len(outline.Outline) != len(wantOutline) {
					t.Fatalf("outline %+v, want today's %d entries unchanged", outline.Outline, len(wantOutline))
				}
				for i, want := range wantOutline {
					if outline.Outline[i] != want {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged", i, outline.Outline[i], want)
					}
				}
				if doc.Content != proseChildContent {
					t.Fatalf("content %s, want today's measured output byte for byte %s: a div carrying prose is untouched", shortContent(doc.Content), shortContent(proseChildContent))
				}
				if doc.Chars != 862 {
					t.Fatalf("chars %d, want today's measured 862", doc.Chars)
				}
				for _, kept := range []string{configLoaderProse, configEnvProse} {
					if !strings.Contains(doc.Content, kept) {
						t.Fatalf("content %s must keep the prose paragraph %s: the wrapping div is left alone", shortContent(doc.Content), shortContent(kept))
					}
				}
				if !strings.Contains(doc.Content, "## Loading the configuration") || !strings.Contains(doc.Content, "## Restarting the daemon") {
					t.Fatalf("content %s must keep both heading lines", shortContent(doc.Content))
				}
			},
		},
		{
			// Case 4: the links view on the GitHub shape. Measured through
			// today's pipeline: exactly the two real content links. The
			// textless svg permalink anchor (the a>svg the unwrap will hoist
			// into the article) is dropped for having no text, the text
			// fragment anchor by the fragment-only skip on the raw href, and
			// the wrapped section's anchor dies with its div.
			name: "linksFragmentSkip",
			page: githubShapeLinksPage(),
			view: read.View{Kind: read.ViewLinks},
			check: func(t *testing.T, doc, outline *read.Document) {
				if len(doc.Links) != len(realLinks) {
					t.Fatalf("links %+v, want exactly the %d real content links", doc.Links, len(realLinks))
				}
				for i, want := range realLinks {
					if doc.Links[i] != want {
						t.Fatalf("links[%d] is %+v, want the real content link %+v", i, doc.Links[i], want)
					}
				}
				for _, l := range doc.Links {
					if strings.HasPrefix(l.URL, "#") || strings.Contains(l.URL, "#fragment-with-text") {
						t.Fatalf("links %+v carry the fragment-only anchor %+v: fragment anchors are skipped, they never become links", doc.Links, l)
					}
					if strings.TrimSpace(l.Text) == "" {
						t.Fatalf("links %+v carry the textless svg permalink anchor %+v: it was dropped for having no text today, and the unwrap must not add it back", doc.Links, l)
					}
				}
			},
		},
		{
			// Nested wrapper: an outer div whose only element child is the
			// GitHub-shape inner wrapper. Measured through today's pipeline:
			// outline empty, content 627 runes with no heading line - the
			// outer div is judged before the inner splice and never re-judged,
			// so readability drops it with its heading. Under the fixpoint
			// reading both wrappers are spliced and the same page with the
			// wrappers gone measures outline setup level 2 and 649 runes.
			name: "nestedWrapper",
			page: nestedWrapperPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				if len(outline.Outline) != 1 {
					t.Fatalf("outline %+v, want the one setup heading: the outer wrapper must be unwrapped after the inner splice, or the heading dies with it", outline.Outline)
				}
				s := outline.Outline[0]
				if s.ID != "setup" || s.Level != 2 || s.Title != "Setup" {
					t.Fatalf("outline[0] is %+v, want id %q, level 2, title %q", s, "setup", "Setup")
				}
				if !strings.Contains(doc.Content, "## Setup") {
					t.Fatalf("content %s must carry the heading line %q: the nested wrapper must not cost it", shortContent(doc.Content), "## Setup")
				}
			},
		},
		{
			// Case 1 of the five composed corners: a section round a div round
			// the heading and its anchor. The post-order walk splices the div
			// first, which leaves the section carrying exactly one h2 and one
			// a, so the section is spliced too. Measured through today's
			// pipeline: outline setup level 2 at 648 runes of chunk, content
			// 649 runes opening with the heading line and the hoisted anchor
			// ([](#setup)), then the shared prose.
			name: "nestedSectionChain",
			page: nestedSectionChainPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 648}}
				if len(outline.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", outline.Outline, len(want))
				}
				for i, w := range want {
					if outline.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: the section and the div must both be spliced, not dropped with the heading", i, outline.Outline[i], w)
					}
				}
				if doc.Chars != 649 {
					t.Fatalf("chars %d, want today's measured 649", doc.Chars)
				}
				if !strings.HasPrefix(doc.Content, "## Setup\n\n[](#setup)\n\n") {
					t.Fatalf("content %s must open with the heading line and the hoisted anchor line: both wrappers are gone", shortContent(doc.Content))
				}
				if doc.Truncated {
					t.Fatal("a page this small is not truncated")
				}
			},
		},
		{
			// Case 2 of the five composed corners: three nested divs round the
			// heading and its anchor. Each splice hands the next level the
			// shape it judges, so the chain unwraps through. Measured through
			// today's pipeline: outline setup level 2 at 648 runes of chunk,
			// content 649 runes opening with the heading line and the hoisted
			// anchor line.
			name: "deepChain",
			page: deepChainPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 648}}
				if len(outline.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", outline.Outline, len(want))
				}
				for i, w := range want {
					if outline.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: three levels of wrapper must unwrap through", i, outline.Outline[i], w)
					}
				}
				if doc.Chars != 649 {
					t.Fatalf("chars %d, want today's measured 649", doc.Chars)
				}
				if !strings.HasPrefix(doc.Content, "## Setup\n\n[](#setup)\n\n") {
					t.Fatalf("content %s must open with the heading line and the hoisted anchor line: all three divs are gone", shortContent(doc.Content))
				}
				if doc.Truncated {
					t.Fatal("a page this small is not truncated")
				}
			},
		},
		{
			// Case 3 of the five composed corners: the inner wrapper is spliced,
			// and the outer div keeps its note paragraph - an element child
			// outside the shape - so the outer is left alone. Measured through
			// today's pipeline: outline setup level 2 at 759 runes of chunk,
			// content 760 runes carrying the heading line, the outer div's note
			// paragraph and the shared prose.
			name: "nestedKeptOuter",
			page: nestedKeptOuterPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 759}}
				if len(outline.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", outline.Outline, len(want))
				}
				for i, w := range want {
					if outline.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: the inner wrapper is spliced and the outer kept", i, outline.Outline[i], w)
					}
				}
				if doc.Chars != 760 {
					t.Fatalf("chars %d, want today's measured 760", doc.Chars)
				}
				wantOpen := "## Setup\n\n" + nestedKeptOuterNoteProse + "\n\n"
				if !strings.HasPrefix(doc.Content, wantOpen) {
					t.Fatalf("content %s must open with the heading line and then the outer div's kept note paragraph %s", shortContent(doc.Content), shortContent(nestedKeptOuterNoteProse))
				}
				for _, kept := range []string{configLoaderProse, configEnvProse, configDaemonProse} {
					if !strings.Contains(doc.Content, kept) {
						t.Fatalf("content %s must keep the prose paragraph %s", shortContent(doc.Content), shortContent(kept))
					}
				}
			},
		},
		{
			// Case 5 of the five composed corners: a wrapper div inside the
			// anchor of an outer wrapper. The inner div was visited while it
			// was still a descendant, so it is spliced out of the anchor
			// before the outer splice moves the anchor up. Measured through
			// today's pipeline: outline setup level 2 (8 runes) then deep
			// level 3 (646 runes), content 657 runes; a heading inside an
			// anchor renders as a heading whose text is a link to the enclosing
			// anchor's raw href - "### [Deep](#setup)".
			name: "wrapperInMovedAnchor",
			page: wrapperInMovedAnchorPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				want := []read.Section{
					{ID: "setup", Level: 2, Title: "Setup", Chars: 8},
					{ID: "deep", Level: 3, Title: "Deep", Chars: 646},
				}
				if len(outline.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entries unchanged", outline.Outline, len(want))
				}
				for i, w := range want {
					if outline.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: the wrapper inside the moved anchor is spliced too", i, outline.Outline[i], w)
					}
				}
				if doc.Chars != 657 {
					t.Fatalf("chars %d, want today's measured 657", doc.Chars)
				}
				if !strings.HasPrefix(doc.Content, "## Setup\n\n### [Deep](#setup)\n\n") {
					t.Fatalf("content %s must open with both heading lines and the moved heading rendered as a link to the outer anchor's href", shortContent(doc.Content))
				}
			},
		},
		{
			// Comment between the heading and the anchor: comments are
			// neither element nor text children, so the wrapper still matches.
			// Measured through today's pipeline: unwrapped, outline setup
			// level 2 at 648 runes of chunk, content 649 runes carrying the
			// heading line.
			name: "commentIgnored",
			page: commentIgnoredPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 648}}
				if len(outline.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", outline.Outline, len(want))
				}
				for i, w := range want {
					if outline.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: a comment between the heading and its anchor does not disqualify the wrapper", i, outline.Outline[i], w)
					}
				}
				if doc.Chars != 649 {
					t.Fatalf("chars %d, want today's measured 649", doc.Chars)
				}
				if !strings.Contains(doc.Content, "## Setup") {
					t.Fatalf("content %s must carry the heading line %q: the wrapper is unwrapped despite the comment", shortContent(doc.Content), "## Setup")
				}
			},
		},
		{
			// Direct non-whitespace text beside the heading: the wrapper's
			// text rule keeps the div. Measured through today's pipeline: the
			// div is kept, outline setup level 2 at 636 runes of chunk, content
			// 644 runes opening with the bare Intro line and then the heading
			// line.
			name: "textChildGuard",
			page: textChildGuardPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 636}}
				if len(outline.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", outline.Outline, len(want))
				}
				for i, w := range want {
					if outline.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: a direct text child keeps the div", i, outline.Outline[i], w)
					}
				}
				if doc.Chars != 644 {
					t.Fatalf("chars %d, want today's measured 644", doc.Chars)
				}
				if !strings.HasPrefix(doc.Content, "Intro\n\n## Setup") {
					t.Fatalf("content %s must open with the kept div's Intro line and then its heading line", shortContent(doc.Content))
				}
			},
		},
		{
			// A section, no anchor at all: the shape accepts zero anchors.
			// Measured through today's pipeline: unwrapped, outline setup
			// level 2 at 636 runes of chunk, content 637 runes carrying the
			// heading line.
			name: "sectionNoAnchor",
			page: sectionNoAnchorPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 636}}
				if len(outline.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", outline.Outline, len(want))
				}
				for i, w := range want {
					if outline.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: a section with one heading and no anchor is a wrapper", i, outline.Outline[i], w)
					}
				}
				if doc.Chars != 637 {
					t.Fatalf("chars %d, want today's measured 637", doc.Chars)
				}
				if !strings.HasPrefix(doc.Content, "## Setup\n") {
					t.Fatalf("content %s must carry the heading line %q", shortContent(doc.Content), "## Setup")
				}
			},
		},
		{
			// Link-dense element child: the ul keeps the div out of the shape.
			// Measured through today's pipeline: outline empty and 627 runes of
			// prose only - readability drops the kept div whole. A guard-free
			// mutant that ignored the ul and spliced the div measures outline
			// setup level 2, 971 runes and the ten anchors, so the pin
			// discriminates.
			name: "linkDenseGuard",
			page: linkDenseGuardPage(),
			view: read.View{Kind: read.ViewDefault},
			check: func(t *testing.T, doc, outline *read.Document) {
				if len(outline.Outline) != 0 {
					t.Fatalf("outline %+v, want today's empty outline: a div carrying a ul is not a wrapper, and readability drops it with its heading", outline.Outline)
				}
				wantContent := configLoaderProse + "\n\n" + configEnvProse + "\n\n" + configDaemonProse + "\n"
				if doc.Content != wantContent {
					t.Fatalf("content %s, want today's measured prose-only output %s: the div is kept and dies whole", shortContent(doc.Content), shortContent(wantContent))
				}
				if doc.Chars != 627 {
					t.Fatalf("chars %d, want today's measured 627", doc.Chars)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := read.ExtractView("http://example.org/page", pageResult(tc.page, "text/html; charset=utf-8"), tc.view, 0)
			if err != nil {
				t.Fatalf("the %s fixture must extract: %v", tc.name, err)
			}
			// Model assertions belong to the explicit outline view; the
			// selected view above carries its own independent assertions.
			outline := outlineView(t, tc.page, 0)
			tc.check(t, doc, outline)
		})
	}
}

// TestExtractHeadingWrapperScriptInAnchor pins case 4 of the five composed
// corners: a wrapper's anchor carrying a script and no prose anywhere on the
// page. readPageMeta walks the whole tree after the unwrap, so the script the
// splice hoists with the anchor still counts: the page is needs_js, never
// empty. Measured through today's pipeline: needs_js.
func TestExtractHeadingWrapperScriptInAnchor(t *testing.T) {
	_, err := read.ExtractView("http://example.org/page", pageResult(scriptInAnchorPage(), "text/html; charset=utf-8"), read.View{Kind: read.ViewDefault}, 0)
	rerr := fetchErr(t, err)
	if rerr.Code != read.CodeNeedsJS {
		t.Fatalf("code %q, want needs_js: the wrapper's anchor carries the script and the splice must keep it, or the page falls to empty", rerr.Code)
	}
}

// --- 0201: GFM tables (DESIGN §7 extraction notes, DECISIONS 2026-11-27
// row 41, defect D6) ---
//
// The article converter renders tables through the stock plugin/table of the
// html-to-markdown module at CellPaddingBehaviorMinimal. Every fixture below
// was measured through the real pipeline; the expected GFM shape is the
// stock plugin's minimal-padding render of the same readability article.

// tableContentLines returns the content's GFM table lines: the lines whose
// first non-space character is a pipe.
func tableContentLines(content string) []string {
	var out []string
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "|") {
			out = append(out, line)
		}
	}
	return out
}

// tableContentLine finds the one table line carrying every cell, so a row is
// pinned as one line with its cells separated rather than as loose texts.
func tableContentLine(content string, cells ...string) (string, bool) {
	for _, line := range tableContentLines(content) {
		whole := true
		for _, cell := range cells {
			if !strings.Contains(line, cell) {
				whole = false
				break
			}
		}
		if whole {
			return line, true
		}
	}
	return "", false
}

// isTableDelimiterRow reports whether a table line is the GFM delimiter row:
// every cell a run of at least three dashes, optionally alignment-coloned.
func isTableDelimiterRow(line string) bool {
	cells := strings.Split(strings.Trim(line, "|"), "|")
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		cell = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(cell), ":"), ":")
		if len(cell) < 3 || strings.Trim(cell, "-") != "" {
			return false
		}
	}
	return true
}

// unescapedPipes counts the pipes on a table line that carry no escaping
// backslash: a cell's literal bar is rendered \| and is not a column edge.
func unescapedPipes(line string) int {
	n := 0
	for i := 0; i < len(line); i++ {
		if line[i] != '|' {
			continue
		}
		if i > 0 && line[i-1] == '\\' {
			continue
		}
		n++
	}
	return n
}

// tableLayoutPage is the HN-style layout table: one heading, one intro
// paragraph and a table of three rows of three plain <td> cells, no <th>.
// Measured through today's pipeline: 492 runes in 4 lines, the whole table
// collapsed into one 264-rune line ("Invoice 1001settled on the first...")
// with no pipe anywhere. With the stock plugin at minimal padding the same
// article measures 547 runes: an empty header row, the delimiter row, then
// one line per body row.
func tableLayoutPage() string {
	return `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Ledger Layouts</title></head>
<body><article>
<h2>Invoices</h2>
<p>Every invoice the service issues is listed below, with its amount and the working day it fell due on in the ledger.</p>
<table>
<tr><td>Invoice 1001</td><td>settled on the first working day of the month</td><td>the annual support contract in full</td></tr>
<tr><td>Invoice 1002</td><td>settled late after a reminder was sent twice</td><td>the storage overage measured in July</td></tr>
<tr><td>Invoice 1003</td><td>still open and waiting for approval</td><td>the extra seats added in August</td></tr>
</table>
<p>The ledger closes at the end of every quarter and the totals go to the finance team for review.</p>
</article></body></html>`
}

// tableDataPage is the Wikipedia-style data table: a thead of three <th>
// cells and four body rows. Measured through today's pipeline: 348 runes,
// the table one line of concatenated cells. With the stock plugin at
// minimal padding the same article measures 412 runes in 6 table lines:
// the header row "| Language | Paradigm | Released |", the delimiter row
// "|---|---|---|" and one line per body row.
func tableDataPage() string {
	return `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Language Survey</title></head>
<body><article>
<h2>Languages</h2>
<p>The survey compares the compiled languages in wide use, by their paradigm and the year the first release appeared.</p>
<table>
<thead><tr><th>Language</th><th>Paradigm</th><th>Released</th></tr></thead>
<tbody>
<tr><td>Go</td><td>compiled and concurrent</td><td>2009</td></tr>
<tr><td>Rust</td><td>compiled and safe</td><td>2010</td></tr>
<tr><td>Erlang</td><td>functional and concurrent</td><td>1986</td></tr>
<tr><td>Haskell</td><td>purely functional</td><td>1990</td></tr>
</tbody>
</table>
<p>The release year is the first public release the survey could confirm.</p>
</article></body></html>`
}

// tableProsePage carries prose and a fenced block and no table at all.
// Measured through today's pipeline: 249 runes, exactly the string pinned
// in TestExtractTableNoTableProseUnchanged. The table plugin must not touch
// this output.
func tableProsePage() string {
	return `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Release Notes</title></head>
<body><article>
<h2>Build</h2>
<p>Run the installer once and read the output it prints on the console before you continue with the next step.</p>
<pre><code>blip build --release
blip test ./...</code></pre>
<p>The build is reproducible and the archive is written beside the binary it packages.</p>
</article></body></html>`
}

// tablePipePage carries a literal vertical bar in table cells, written raw
// and as a character reference. Measured through today's pipeline: 330
// runes, the table one line carrying the raw bars ("choose alpha | beta").
// With the stock plugin at minimal padding the same article measures 377
// runes in 4 table lines: empty header row, delimiter row, then the two
// rows with each bar rendered as \|.
func tablePipePage() string {
	return `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Pipe Names</title></head>
<body><article>
<h2>Choices</h2>
<p>The table below names the two pipe forms the parser accepts, so an operator can pick one without guessing.</p>
<table>
<tr><td>form raw</td><td>choose alpha | beta</td><td>the raw bar sits in the cell text</td></tr>
<tr><td>form entity</td><td>choose gamma &#124; delta</td><td>the entity decodes to the same bar</td></tr>
</table>
<p>Both forms reach the renderer as one bar and must stay inside their own row line.</p>
</article></body></html>`
}

// TestExtractTableMultiline pins case 1: an HN-style layout table renders
// multi-line, one row per line with its cells separated, not as one line.
func TestExtractTableMultiline(t *testing.T) {
	doc, err := read.Extract("http://example.org/page", pageResult(tableLayoutPage(), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("the layout-table fixture must extract: %v", err)
	}

	// Three body rows plus the delimiter row fit at four GFM table lines;
	// today the table is one line and there is none.
	if lines := tableContentLines(doc.Content); len(lines) < 4 {
		t.Fatalf("content %s carries %d GFM table lines, want one per row plus the delimiter row: today the layout table collapses to one line", shortContent(doc.Content), len(lines))
	}
	for _, row := range [][]string{
		{"Invoice 1001", "settled on the first working day of the month", "the annual support contract in full"},
		{"Invoice 1002", "settled late after a reminder was sent twice", "the storage overage measured in July"},
		{"Invoice 1003", "still open and waiting for approval", "the extra seats added in August"},
	} {
		line, ok := tableContentLine(doc.Content, row...)
		if !ok {
			t.Fatalf("content %s has no single table line carrying the row %q: each row must render as one line with its cells separated", shortContent(doc.Content), row)
		}
		if !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") {
			t.Fatalf("row line %q, want it to open and close on a pipe", line)
		}
	}
	if strings.Contains(doc.Content, "<table") {
		t.Fatalf("content %s carries <table markup, want the GFM render", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "Invoice 1001settled") {
		t.Fatalf("content %s still carries the collapsed cell run: the cells of a row were concatenated", shortContent(doc.Content))
	}
}

// TestExtractTableGFM pins case 3: a thead/th data table renders as a GFM
// table - a delimiter row between pipes, one row per line.
func TestExtractTableGFM(t *testing.T) {
	doc, err := read.Extract("http://example.org/page", pageResult(tableDataPage(), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("the data-table fixture must extract: %v", err)
	}

	lines := tableContentLines(doc.Content)
	if len(lines) != 6 {
		t.Fatalf("content %s carries %d GFM table lines, want the stock six: header row, delimiter row and four body rows", shortContent(doc.Content), len(lines))
	}
	delimiters := 0
	for _, line := range lines {
		if isTableDelimiterRow(line) {
			delimiters++
		}
	}
	if delimiters != 1 {
		t.Fatalf("content %s carries %d GFM delimiter rows, want exactly one", shortContent(doc.Content), delimiters)
	}
	// The measured minimal-padding render: the header row, the delimiter
	// row and one line per body row.
	for _, want := range []string{
		"| Language | Paradigm | Released |",
		"|---|---|---|",
		"| Go | compiled and concurrent | 2009 |",
		"| Rust | compiled and safe | 2010 |",
		"| Erlang | functional and concurrent | 1986 |",
		"| Haskell | purely functional | 1990 |",
	} {
		found := false
		for _, line := range lines {
			if line == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("content %s carries no table line %q", shortContent(doc.Content), want)
		}
	}
}

// TestExtractTableNoTableProseUnchanged pins case 4: the table plugin must
// not touch non-table output. The prose and fenced-block fixture is pinned
// byte for byte to today's measured 249-rune content.
func TestExtractTableNoTableProseUnchanged(t *testing.T) {
	doc, err := read.Extract("http://example.org/page", pageResult(tableProsePage(), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("the prose-and-code fixture must extract: %v", err)
	}

	want := "## Build\n\n" +
		"Run the installer once and read the output it prints on the console before you continue with the next step.\n\n" +
		"```\nblip build --release\nblip test ./...\n```\n\n" +
		"The build is reproducible and the archive is written beside the binary it packages.\n"
	if doc.Content != want {
		t.Fatalf("content %s, want today's measured prose-and-code output %s unchanged: the table plugin must be a no-op without a table", shortContent(doc.Content), shortContent(want))
	}
	if doc.Chars != 249 {
		t.Fatalf("chars %d, want today's measured 249", doc.Chars)
	}
}

// TestExtractTableEscapedPipeRow pins case 5: a cell carrying a literal bar
// renders the bar escaped (\|), and the row-line detection keeps the row on
// one line - the escaped bar is not a column edge.
func TestExtractTableEscapedPipeRow(t *testing.T) {
	doc, err := read.Extract("http://example.org/page", pageResult(tablePipePage(), "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("the pipe-cell fixture must extract: %v", err)
	}

	lines := tableContentLines(doc.Content)
	if len(lines) != 4 {
		t.Fatalf("content %s carries %d GFM table lines, want the stock four: empty header row, delimiter row and the two rows", shortContent(doc.Content), len(lines))
	}
	for _, tc := range []struct{ label, escaped string }{
		{"form raw", `choose alpha \| beta`},
		{"form entity", `choose gamma \| delta`},
	} {
		line, ok := tableContentLine(doc.Content, tc.label, tc.escaped)
		if !ok {
			t.Fatalf("content %s has no single row line carrying %q: a literal bar must render escaped as %q inside its own row", shortContent(doc.Content), tc.label, tc.escaped)
		}
		if !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") {
			t.Fatalf("row line %q, want it whole, opening and closing on a pipe", line)
		}
		if got := unescapedPipes(line); got != 4 {
			t.Fatalf("row line %q carries %d unescaped pipes, want the four column edges of a three-cell row: the literal bar split the row", line, got)
		}
	}
}

// --- budgets: selected-data-only output under the per-URL cap (probe 0223) ---
//
// Each view carries only its selected data under the cap: the default view
// gives the full budget to the body cascade; --outline gives it to whole
// outline entries weighed by their own serialized runes (id, title, level,
// chars); --section draws only selected-section metadata entries first and
// gives the content cascade the remainder; --links gives the whole budget to
// the longest document-order prefix of whole entries weighed by label plus
// URL runes. Historical old-pipeline equivalent caps below add the retired
// outline weight only to isolate the same cascade outcome; every figure was
// measured through the real pipeline (probe 0223).

// asyncioTitles are the 60 headings of the asyncio-shaped fixture: real
// task-reference headings, prose under each.
var asyncioTitles = []string{
	"Coroutines", "Awaitables", "Running an asyncio Program", "Creating Tasks",
	"Task Cancellation", "Task Groups", "Sleeping", "Running Tasks Concurrently",
	"Shielding From Cancellation", "Timeouts", "Waiting Primitives",
	"Running in Threads", "Scheduling From Other Threads", "Introspection",
	"Task Object", "Coroutine Object", "Queues", "Locks", "Events",
	"Conditions", "Semaphores", "Subprocesses", "Streams", "Synchronization Primitives",
	"Low-level API Index", "Event Loop", "Loop Methods", "Callbacks", "Transports",
	"Protocols", "StreamReader", "StreamWriter", "Task Factories", "Exception Handling",
	"Cancellation Semantics", "Async Generators", "Async Context Managers",
	"Async Iterators", "Async Comprehensions", "Running Blocking Code",
	"Signals", "Child Watchers", "Server Objects", "Client Sessions",
	"Debug Mode", "Development Mode", "Policy Objects", "Platform Support",
	"Windows Specifics", "Unix Signals", "Thread Safety", "Context Variables",
	"Exception Groups", "Structured Concurrency", "Graceful Shutdown",
	"Reliable Cancellation", "Backpressure", "Buffering", "Flow Control",
	"Performance Notes",
}

const asyncioProse = "The call returns when the coroutine finishes, and the loop keeps its bookkeeping in order while the caller waits. "

// asyncioPage builds the 60-section asyncio-shaped page: each heading with
// one paragraph of 33 prose repetitions under it. Section chunks measure
// 3776-3792 runes (measured, probe 0223) and the 60 outline entry weights sum
// to asyncioOutlineWeight.
func asyncioPage() string {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>asyncio Task Reference</title></head><body><article>")
	for _, title := range asyncioTitles {
		b.WriteString("<h2>" + title + "</h2><p>" + strings.Repeat(asyncioProse, 33) + "</p>")
	}
	b.WriteString("</article></body></html>")
	return b.String()
}

// The asyncio fixture's measured budget facts (probe 0223): the 60 entry
// weights sum to 2052 runes, and the widest section chunk is 3795 runes - the
// cascade never leaves more than one whole section idle, so content drawn from
// a remainder R lands within R - asyncioWidestSection.
const (
	asyncioOutlineWeight = 2052
	asyncioWidestSection = 3795
)

// outlineWeight is the contract's entry weight: an entry's own serialized
// runes, id and title and the decimal digits of level and chars.
func outlineWeight(s read.Section) int {
	return len([]rune(s.ID)) + len([]rune(s.Title)) + len([]rune(fmt.Sprint(s.Level))) + len([]rune(fmt.Sprint(s.Chars)))
}

// outlineWeightSum is the charge a whole outline list takes from the cap.
func outlineWeightSum(entries []read.Section) int {
	sum := 0
	for _, s := range entries {
		sum += outlineWeight(s)
	}
	return sum
}

func TestExtractOutlineViewEntryWeightsAllEntries(t *testing.T) {
	// --outline's payload is the outline alone under its own full budget.
	// The 60 entries weigh 2052 runes in all (measured, probe 0223), far
	// under the 20000 default: every entry stays and nothing is dropped or
	// cut. The array is present as outline, with no marker prose and no
	// content or chars key.
	doc := outlineView(t, asyncioPage(), 20000)

	if len(doc.Outline) != 60 {
		t.Fatalf("outline has %d entries, want all 60 under the outline budget", len(doc.Outline))
	}
	if doc.Truncated {
		t.Fatal("2052 runes of entries fit a 20000-char cap: nothing was dropped or cut")
	}
	if got := outlineWeightSum(doc.Outline); got != asyncioOutlineWeight {
		t.Fatalf("the outline weighs %d runes, want the measured %d", got, asyncioOutlineWeight)
	}
	if doc.Outline[0].ID != "coroutines" || doc.Outline[59].ID != "performance-notes" {
		t.Fatalf("outline runs %q..%q, want the document order coroutines..performance-notes", doc.Outline[0].ID, doc.Outline[59].ID)
	}
	requireJSONArray(t, doc, "outline", 60)
	requireJSONAbsent(t, doc, "content", "chars", "sections", "links")
}

func TestExtractOutlineViewEntryWeightsTrailingDrop(t *testing.T) {
	// --outline at 1000 keeps every entry that fits by the weight formula
	// and drops whole trailing entries: 30 entries weigh 976 and fit, the
	// remaining 30 weigh 1076 and are dropped (measured, probe 0223). An
	// array-only view reports the cut only through truncated; the outline
	// array is present and there is no marker prose, content or chars key.
	doc := outlineView(t, asyncioPage(), 1000)

	if len(doc.Outline) != 30 {
		t.Fatalf("outline has %d entries, want the 30 that fit by the weight formula", len(doc.Outline))
	}
	if got := outlineWeightSum(doc.Outline); got != 976 {
		t.Fatalf("the kept entries weigh %d runes, want the measured 976 (the 31st does not fit)", got)
	}
	if !doc.Truncated {
		t.Fatal("entries were dropped; truncated must be true")
	}
	requireJSONArray(t, doc, "outline", 30)
	requireJSONAbsent(t, doc, "content", "chars", "sections", "links")
}

func TestExtractDefaultViewAsyncioSelectedDataOnly(t *testing.T) {
	// The default view draws no outline: the full 20000 cap goes to the
	// body cascade. Five sections fit (18954 runes including the marker)
	// and the trailing 55 drop whole (207929 chars); Task Cancellation is
	// returned. The retired outline-first budget also charged the 60-entry outline
	// 2052 runes first, leaving 17948 for four sections (chars 15169) - the
	// old-pipeline equivalent cap for the same selected-data outcome is
	// 20000 + 2052 = 22052.
	doc, err := read.Extract("http://example.org/asyncio", pageResult(asyncioPage(), "text/html; charset=utf-8"), 20000)
	if err != nil {
		t.Fatalf("the asyncio-shaped page must extract: %v", err)
	}
	if strings.Contains(doc.Content, "outline entries omitted") {
		t.Fatalf("content %s carries an outline marker: the default view selects only content", shortContent(doc.Content))
	}
	for _, kept := range []string{"## Coroutines", "## Awaitables", "## Running an asyncio Program", "## Creating Tasks", "## Task Cancellation"} {
		if !strings.Contains(doc.Content, kept) {
			t.Fatalf("content %s must keep %q: five sections fit the full selected-data budget", shortContent(doc.Content), kept)
		}
	}
	if strings.Contains(doc.Content, "## Task Groups") {
		t.Fatalf("content %s keeps the sixth section: the full budget admits five", shortContent(doc.Content))
	}
	if !strings.Contains(doc.Content, "… 55 sections omitted (207929 chars)") {
		t.Fatalf("content %s, want the marker counting the 55 dropped sections", shortContent(doc.Content))
	}
	if !doc.Truncated {
		t.Fatal("sections were dropped; truncated must be true")
	}
	if doc.Chars != 18954 {
		t.Fatalf("chars %d, want the measured 18954", doc.Chars)
	}
	checkCapBound(t, doc, 20000)
	// The budget is drawn, not left idle: the cascade idles at most one
	// whole section of the credited budget.
	if floor := 20000 - asyncioWidestSection; doc.Chars < floor {
		t.Fatalf("chars %d, want at least %d: content must take the selected-data budget", doc.Chars, floor)
	}
	requireJSONAbsent(t, doc, "outline", "sections", "links")
}

func TestExtractDefaultViewFarmCapOne(t *testing.T) {
	// The default view on the 5000-heading fixture at cap 1: no outline is
	// drawn or emitted, so the body cascade alone drops all 5000 sections
	// (357786 chunk runes, measured) and the content is just that marker.
	// Selected-data-only caps: the retired outline-first budget also dropped all 5000
	// outline entries (62786 runes, measured probe 0223) into a second
	// marker; its old-pipeline equivalent cap for this same content
	// outcome is 1 + 62786 = 62787.
	doc, err := read.Extract("http://example.org/farm", pageResult(bigPage(5000, 60), "text/html; charset=utf-8"), 1)
	if err != nil {
		t.Fatalf("an over-cap heading farm must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the content dropped; truncated must be true")
	}
	if want := "… 5000 sections omitted (357786 chars)\n"; doc.Content != want {
		t.Fatalf("content %q, want exactly the body cascade marker %q with no outline marker", doc.Content, want)
	}
	if doc.Chars != 39 {
		t.Fatalf("chars %d, want the marker's measured 39 runes", doc.Chars)
	}
	requireJSONAbsent(t, doc, "outline", "sections", "links")
}

func TestExtractDefaultViewHeadingFarmPressure(t *testing.T) {
	// At cap 500 the default view draws no outline and gives the body
	// cascade the whole budget: seven sections fit whole (chars 515) and
	// the trailing 4993 drop with their own marker. The explicit outline
	// view at 500 is independent: its own weight formula fits 57 entries
	// (495 runes) and drops the trailing 4943 (62291 runes) through
	// truncated alone, with no marker prose.
	page := bigPage(5000, 60)
	doc, err := read.Extract("http://example.org/farm", pageResult(page, "text/html; charset=utf-8"), 500)
	if err != nil {
		t.Fatalf("an over-cap heading farm must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("sections were dropped; truncated must be true")
	}
	if strings.Contains(doc.Content, "outline entries omitted") {
		t.Fatalf("content %s carries an outline marker: no outline is drawn or emitted", shortContent(doc.Content))
	}
	for _, kept := range []string{"## S1", "end1", "## S7", "end7"} {
		if !strings.Contains(doc.Content, kept) {
			t.Fatalf("content %s must keep %q whole under the full 500-rune budget", shortContent(doc.Content), kept)
		}
	}
	if strings.Contains(doc.Content, "## S8") {
		t.Fatal("content carries S8: seven whole sections fill the 500-rune budget")
	}
	if !strings.Contains(doc.Content, "… 4993 sections omitted (357324 chars)") {
		t.Fatalf("content %s, want the body marker counting the trailing 4993 sections", shortContent(doc.Content))
	}
	if doc.Chars != 515 {
		t.Fatalf("chars %d, want the measured 515", doc.Chars)
	}
	requireJSONAbsent(t, doc, "outline", "sections", "links")

	outlineDoc := outlineView(t, page, 500)
	if len(outlineDoc.Outline) != 57 {
		t.Fatalf("outline has %d entries, want the 57 the weight formula fits in 500", len(outlineDoc.Outline))
	}
	if got := outlineWeightSum(outlineDoc.Outline); got != 495 {
		t.Fatalf("the kept entries weigh %d runes, want the measured 495", got)
	}
	if !outlineDoc.Truncated {
		t.Fatal("entries were dropped from the outline; truncated must be true")
	}
	requireJSONArray(t, outlineDoc, "outline", 57)
	requireJSONAbsent(t, outlineDoc, "content", "chars", "sections", "links")
}

func TestExtractLinksViewWholeEntryBoundary(t *testing.T) {
	// longTextLinkPage's one link weighs 83 runes (60 text + the 23-rune
	// url, measured, probe 0223). Selected-data-only links budget: at
	// cap 83 the whole entry fits and nothing is cut; at 82 the first
	// whole entry exceeds the cap and a links view never clips or skips
	// ahead, so the array is [] with truncated true and no marker prose.
	// The retired outline-first budget charged the one-entry outline 18 runes and the
	// old fill clipped at the boundaries; its equivalent caps were 101
	// (all) and 100 (cut).
	all := linksView(t, longTextLinkPage(), 83)
	if len(all.Links) != 1 || all.Links[0].URL != "http://example.org/kept" {
		t.Fatalf("links %v, want the one whole link at the measured 83-rune entry boundary", all.Links)
	}
	if all.Links[0].Text != strings.Repeat("x", 60) {
		t.Fatalf("text %q, want all 60 text runes: the whole 83-rune entry fits", all.Links[0].Text)
	}
	if all.Truncated {
		t.Fatal("the entry lands exactly on the cap: nothing was dropped or cut")
	}
	requireJSONArray(t, all, "links", 1)
	requireJSONAbsent(t, all, "content", "chars", "outline", "sections")

	cut := linksView(t, longTextLinkPage(), 82)
	if len(cut.Links) != 0 {
		t.Fatalf("links %v, want [] when the whole 83-rune entry exceeds cap 82: a link is never clipped", cut.Links)
	}
	if !cut.Truncated {
		t.Fatal("the cap dropped the whole entry; truncated must be true")
	}
	requireJSONArray(t, cut, "links", 0)
	requireJSONAbsent(t, cut, "content", "chars", "outline", "sections")
}

// zeroRemainderPage carries two headings and one link: top-level weight 34
// (entries 15 and 19) and the link's 7-rune text over the 26-rune resolved
// url /phantom, 33 in all (measured, probe 0226). At cap 15 the first entry
// exactly fills the cap.
func zeroRemainderPage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Zero Remainder Notes</title></head><body><article>` +
		`<h2>Cutoff</h2><p>Read the <a href="/phantom">phantom</a> link before the cut lands here.</p>` +
		`<h2>Trailing</h2><p>This trailing section sits past the cutoff of the budget entirely.</p>` +
		`</article></body></html>`
}

func TestExtractLinksViewNoFitNoPhantomEntry(t *testing.T) {
	// zeroRemainderPage's link weighs 33 runes (7 text over the 26-rune
	// resolved url, measured, probe 0226). The links view draws no outline
	// and emits no marker prose: at cap 32 no whole entry fits, so the
	// honest payload is an empty links array (never a phantom empty
	// text+url entry) with truncated true and no content or chars key.
	// The old links view also charged the page's two-entry outline (34
	// runes, probe 0226), clipped the first link into a partial URL, and
	// wrote outline and links markers into content.
	doc := linksView(t, zeroRemainderPage(), 32)

	if doc.Links == nil {
		t.Fatal("links is null, want an empty array: nothing fit the cap")
	}
	if len(doc.Links) != 0 {
		t.Fatalf("links %v, want an empty array: no whole entry fits and no phantom entry is emitted", doc.Links)
	}
	if !doc.Truncated {
		t.Fatal("the nonempty link list dropped its entry; truncated must be true")
	}
	requireJSONArray(t, doc, "links", 0)
	requireJSONAbsent(t, doc, "content", "chars", "outline", "sections")
}

// noAnchorRemainderPage carries two headings and no anchors: the outline
// entries weigh 15 (cutoff) and 19 (trailing), 34 in all, both measured
// (probe 0229). It is the zero-remainder shape with nothing to drop: the
// page has no link for a links marker to count.
func noAnchorRemainderPage() string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Quiet Budget Notes</title></head><body><article>` +
		`<h2>Cutoff</h2><p>Read the plain prose before the cut lands here, with nothing anchored to drop.</p>` +
		`<h2>Trailing</h2><p>This trailing section sits past the cutoff of the budget entirely.</p>` +
		`</article></body></html>`
}

func TestExtractLinksViewEmptyListNoMarker(t *testing.T) {
	// noAnchorRemainderPage has headings but no anchors. The links view
	// draws no outline and its cache of links is empty, so even at cap 1
	// the applicable array is [] present, nothing was omitted and
	// truncated stays false; there is no marker prose, content or chars
	// key and no outline is drawn or emitted.
	doc := linksView(t, noAnchorRemainderPage(), 1)

	if doc.Links == nil {
		t.Fatal("links is null, want an empty array: the page has no anchors")
	}
	if len(doc.Links) != 0 {
		t.Fatalf("links %v, want an empty array: the page has no anchors", doc.Links)
	}
	if doc.Truncated {
		t.Fatal("an empty list omits nothing; truncated must be false even at cap 1")
	}
	requireJSONArray(t, doc, "links", 0)
	requireJSONAbsent(t, doc, "content", "chars", "outline", "sections")
}

func TestExtractSectionViewEntryMarkerOnly(t *testing.T) {
	// The matched section's metadata entry alone over the selected-only
	// budget. The service entry weighs 17 runes - id "service" 7, title
	// "Service" 7, the level digit 1 and the 2 digits of its 90 chars -
	// measured probe 0226. At cap 16 the entry draw drops it whole and
	// reports the section-entries marker; the candidate list the content
	// cascade would take is empty, so no chunk is emitted, sections is
	// empty and no outline is drawn or emitted. The retired outline-first budget
	// charged sectionPage's six-entry outline (132 runes) first, so its
	// old-pipeline equivalent cap was 148 (132 + 16).
	doc := sectionView(t, sectionPage, []string{"service"}, 16)

	if len(doc.Sections) != 0 {
		t.Fatalf("sections %v, want empty: the entry itself does not fit the cap", doc.Sections)
	}
	if doc.Content != "… 1 section entries omitted (17 chars)\n" {
		t.Fatalf("content %s, want exactly the section-entries marker over the one dropped entry", shortContent(doc.Content))
	}
	if doc.Chars != len([]rune(doc.Content)) {
		t.Fatalf("chars %d, want the marker's own rune count: chars measures content alone", doc.Chars)
	}
	if !doc.Truncated {
		t.Fatal("the matched entry was dropped; truncated must be true")
	}
	requireJSONArray(t, doc, "sections", 0)
	requireJSONAbsent(t, doc, "outline")
}

// --- M9 task 3 (job 0239; architect 0221, runner 0238): section splitter
// truths. The splitter's fence tracking takes its CommonMark shape (DESIGN §7
// extraction notes, revised 2026-11-28; DECISIONS 2026-11-28 splitter row): a
// fence opens only on a line-start run of 3+ backticks or tildes with at most
// three leading spaces and nothing but whitespace after the run, and closes
// only on a run of the same character at least as long; a line-start code span
// is never a fence; a heading line carries at most three leading spaces,
// deeper indentation is code; chunk trimming drops blank lines only; the id
// sink assigns ids linearly with assigned ids unchanged. Every fixture below
// was measured through the real read.Extract on the untouched tree before
// pinning - the red cases carry their measured pre-fix output in the comment. ---

// fencePage is case 1's fixture: an article whose two real <h2> headings
// (Before, After) bracket a <pre> holding a triple-backtick fence, so html2md
// answers with a four-backtick block around the heading-shaped line and the
// inner ``` line. Measured on the untouched tree through read.Extract: content
// 257 runes carrying "````\n```\n\n## fake heading inside code\nsome code
// line\n```\n````" intact, and outline [before 2 Before 109, fake-heading-
// inside-code 2 "fake heading inside code" 51, after 2 After 92] - the middle
// entry is case 1's red. With the fake entry gone the block cannot sit outside
// a section - a chunk runs to the next heading - so it joins before: the
// boundary is before 109 + 2 separator + 51 = 162 runes, after still 92 and the
// content still 257 runes.
const fencePage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Fence Sample Page</title></head>
<body><article>
<h2>Before</h2>
<p>The before section carries ordinary prose the reader can follow without any code at all.</p>
<pre><code>` + "```\n\n## fake heading inside code\nsome code line\n```" + `</code></pre>
<h2>After</h2>
<p>The after section also carries ordinary prose that closes the page in plain words.</p>
</article></body></html>`

func TestExtractFenceFourBacktickHTMLNoFakeEntry(t *testing.T) {
	// Case 1: a four-backtick block's contents are code, never outline
	// entries, and the block is intact in content. The model is observed
	// through the explicit outline view; the default view carries the
	// content assertion.
	doc, err := read.Extract("http://example.org/page", pageResult(fencePage, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a page with a fenced code block must extract: %v", err)
	}
	outlineDoc := outlineView(t, fencePage, 0)
	want := []read.Section{
		{ID: "before", Level: 2, Title: "Before", Chars: 162},
		{ID: "after", Level: 2, Title: "After", Chars: 92},
	}
	if len(outlineDoc.Outline) != len(want) {
		t.Fatalf("outline %v, want exactly the two real headings %v: the fenced block's heading-shaped line is code", outlineDoc.Outline, want)
	}
	for i := range want {
		if outlineDoc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], want[i])
		}
	}
	for _, sec := range outlineDoc.Outline {
		if sec.ID == "fake-heading-inside-code" {
			t.Fatalf("outline %v carries the fake entry %q from inside the code block, want no entry for a fenced line", outlineDoc.Outline, sec.ID)
		}
	}
	const block = "````\n" +
		"```\n" +
		"\n" +
		"## fake heading inside code\n" +
		"some code line\n" +
		"```\n" +
		"````"
	if !strings.Contains(doc.Content, block) {
		t.Fatalf("content %s carries no intact four-backtick block %s", shortContent(doc.Content), shortContent(block))
	}
	if got := strings.Count(doc.Content, "````"); got != 2 {
		t.Fatalf("content %s carries %d four-backtick delimiter lines, want the opening and the closing one", shortContent(doc.Content), got)
	}
}

// fenceFourMarkdownBody is case 2's fixture: the case 1 shape on the
// passthrough path - two real "## " headings bracket a four-backtick block
// holding a heading-shaped line and an inner ``` line. Measured on the
// untouched tree, both text/markdown and the sniff-passing text/plain variant
// emit the 257-rune body verbatim and outline [before 2 Before 109,
// fake-heading-inside-code 2 "fake heading inside code" 51, after 2 After 92]:
// the fake entry is the red here too. With the fake entry gone the block joins
// before - a chunk runs to the next heading - so before is 109 + 2 separator +
// 51 = 162 runes, after still 92 and the body still 257 runes.
const fenceFourMarkdownBody = "## Before\n\n" +
	"The before section carries ordinary prose the reader can follow without any code at all.\n\n" +
	"````\n" +
	"```\n" +
	"\n" +
	"## fake heading inside code\n" +
	"some code line\n" +
	"```\n" +
	"````\n\n" +
	"## After\n\n" +
	"The after section also carries ordinary prose that closes the page in plain words.\n"

func TestExtractFenceFourBacktickMarkdownNoFakeEntry(t *testing.T) {
	// Case 2: the same assertions on the raw markdown path, served
	// text/markdown and as the sniff-passing text/plain variant. Measured on
	// the untouched tree, the fake entry is present on both - case 2's red.
	want := []read.Section{
		{ID: "before", Level: 2, Title: "Before", Chars: 162},
		{ID: "after", Level: 2, Title: "After", Chars: 92},
	}
	const block = "````\n" +
		"```\n" +
		"\n" +
		"## fake heading inside code\n" +
		"some code line\n" +
		"```\n" +
		"````"
	for _, contentType := range []string{"text/markdown; charset=utf-8", "text/plain; charset=utf-8"} {
		t.Run(contentType, func(t *testing.T) {
			doc, err := read.Extract("http://example.org/page", pageResult(fenceFourMarkdownBody, contentType), 0)
			if err != nil {
				t.Fatalf("a %s body with a fenced block must extract: %v", contentType, err)
			}
			checkBodyVerbatim(t, doc, fenceFourMarkdownBody)
			outlineDoc := outlineViewType(t, fenceFourMarkdownBody, contentType, 0)
			if len(outlineDoc.Outline) != len(want) {
				t.Fatalf("outline %v, want exactly the two real headings %v: the fenced block's heading-shaped line is code", outlineDoc.Outline, want)
			}
			for i := range want {
				if outlineDoc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], want[i])
				}
			}
			if !strings.Contains(doc.Content, block) {
				t.Fatalf("content %s carries no intact four-backtick block %s", shortContent(doc.Content), shortContent(block))
			}
			if got := strings.Count(doc.Content, "````"); got != 2 {
				t.Fatalf("content %s carries %d four-backtick delimiter lines, want the opening and the closing one", shortContent(doc.Content), got)
			}
			if doc.Title != "" || doc.Lang != "" {
				t.Fatalf("title %q / lang %q, want both empty for a passthrough body", doc.Title, doc.Lang)
			}
			if doc.ContentType != contentType {
				t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
			}
		})
	}
}

// spanMarkdownBody is case 3's fixture: a markdown body whose first content
// line is a line-start ```code``` code span, then two real "## " headings with
// prose. Measured on the untouched tree: the span line toggles the fence state,
// every later heading vanishes (outline empty) and --section finds nothing,
// while content is the 145-rune body - case 3's red, on the outline.
const spanMarkdownBody = "```code```\n\n" +
	"## First\n\n" +
	"First section prose with enough words to be a passage.\n\n" +
	"## Second\n\n" +
	"Second section prose with enough words to be a passage.\n"

func TestExtractMarkdownLineStartSpanNotAFence(t *testing.T) {
	// Case 3: a line-start code span is never a fence, so every real heading
	// after it stays in the outline and is selectable through --section.
	doc := outlineViewType(t, spanMarkdownBody, "text/markdown; charset=utf-8", 0)
	want := []read.Section{
		{ID: "first", Level: 2, Title: "First", Chars: 64},
		{ID: "second", Level: 2, Title: "Second", Chars: 66},
	}
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want both real headings %v: a code span is not a fence and hides nothing", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
		}
	}
	for _, tc := range []struct{ id, prose string }{
		{"first", "First section prose"},
		{"second", "Second section prose"},
	} {
		sec := contentTypedSectionView(t, spanMarkdownBody, "text/markdown; charset=utf-8", []string{tc.id}, 0)
		if len(sec.Sections) != 1 || sec.Sections[0].ID != tc.id {
			t.Fatalf("--section %q returned %v, want the one %s entry: the hidden heading must be selectable", tc.id, sec.Sections, tc.id)
		}
		if !strings.Contains(sec.Content, tc.prose) {
			t.Fatalf("--section %q content %s, want its prose %q", tc.id, shortContent(sec.Content), tc.prose)
		}
	}
	if doc.ContentType != "text/markdown; charset=utf-8" {
		t.Fatalf("content_type %q, want the response's own header echoed", doc.ContentType)
	}
}

// indentMarkdownBody is case 4's fixture: a four-space-indented
// "    ## indented code" line and its second code line between two real
// headings. Measured on the untouched tree: the indented line is a heading -
// outline [before 2 Before 66, indented-code 2 "indented code" 39, after 2
// After 64] - and chunk trimming strips its indentation ("## indented
// code\n    more indented code") - case 4's red, on the outline and the
// indentation alike.
const indentMarkdownBody = "## Before\n\n" +
	"Before section prose with enough words to be a passage.\n\n" +
	"    ## indented code\n" +
	"    more indented code\n\n" +
	"## After\n\n" +
	"After section prose with enough words to be a passage.\n"

func TestExtractMarkdownIndentedHeadingIsCode(t *testing.T) {
	// Case 4: a heading line carries at most three leading spaces, so the
	// four-space line is code - no section for it - and the previous
	// section's content keeps it with its indentation.
	doc, err := read.Extract("http://example.org/indented", pageResult(indentMarkdownBody, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a markdown body with indented code must extract: %v", err)
	}
	outlineDoc := outlineViewType(t, indentMarkdownBody, "text/markdown; charset=utf-8", 0)
	want := []read.Section{
		{ID: "before", Level: 2, Title: "Before", Chars: 111},
		{ID: "after", Level: 2, Title: "After", Chars: 64},
	}
	if len(outlineDoc.Outline) != len(want) {
		t.Fatalf("outline %v, want only the two real headings %v: four-space indentation is code, not a heading", outlineDoc.Outline, want)
	}
	for i := range want {
		if outlineDoc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], want[i])
		}
	}
	for _, s := range outlineDoc.Outline {
		if s.ID == "indented-code" {
			t.Fatalf("outline %v carries the indented line as the section %q, want no section for code", outlineDoc.Outline, s.ID)
		}
	}
	const code = "    ## indented code\n    more indented code"
	if !strings.Contains(doc.Content, code) {
		t.Fatalf("content %s keeps no %q in the previous section, want the code line with its indentation", shortContent(doc.Content), code)
	}
	if strings.Contains(doc.Content, "\n## indented code") {
		t.Fatalf("content %s carries the indented line without its four spaces: chunk trimming must never strip a code line's indentation", shortContent(doc.Content))
	}
}

// leadMarkdownBody is case 5's fixture: a preamble whose first line carries
// three leading spaces, then one real heading. Measured on the untouched tree:
// TrimSpace eats the indent and the content opens "Indented preamble first
// line." - case 5's red, on the preamble's first line.
const leadMarkdownBody = "   Indented preamble first line.\n\n" +
	"## Section\n\n" +
	"Section prose with enough words to be a passage.\n"

func TestExtractMarkdownPreambleIndentKept(t *testing.T) {
	// Case 5: trimming drops blank lines only, so the preamble's first-line
	// indentation survives into content.
	doc, err := read.Extract("http://example.org/lead", pageResult(leadMarkdownBody, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a markdown body with an indented preamble must extract: %v", err)
	}
	const wantContent = "   Indented preamble first line.\n\n" +
		"## Section\n\n" +
		"Section prose with enough words to be a passage.\n"
	if doc.Content != wantContent {
		t.Fatalf("content %q, want the preamble's three-space indent kept %q", doc.Content, wantContent)
	}
	outlineDoc := outlineViewType(t, leadMarkdownBody, "text/markdown; charset=utf-8", 0)
	want := []read.Section{
		{ID: "section", Level: 2, Title: "Section", Chars: 60},
	}
	if len(outlineDoc.Outline) != len(want) {
		t.Fatalf("outline %v, want the one real heading %v", outlineDoc.Outline, want)
	}
	for i := range want {
		if outlineDoc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, outlineDoc.Outline[i], want[i])
		}
	}
}

// duplicateFarmBody is case 6's fixture: 20 000 repeated "## same" headings,
// each with a one-line prose chunk - measured 600 000 runes. On the untouched
// tree the O(n²) rescan loop assigns same, same-2, ... same-20000 in document
// order and burns ~19.4 s of wall time (measured, one run of this test); the
// ids are already right, only the cost is not. The pin asserts the ids and the
// count, not a wall-clock bound.
func duplicateFarmBody() string {
	var b strings.Builder
	for i := 1; i <= 20000; i++ {
		b.WriteString("## same\n\nSection prose line.\n\n")
	}
	return b.String()
}

func TestExtractDuplicateHeadingFarmIDs(t *testing.T) {
	// Case 6: the linear id sink assigns the same ids the rescan loop did -
	// same, same-2, same-3, ... same-20000 in document order - with all
	// 20 000 entries in the explicit outline view under a 1 000 000-char
	// cap (the outline weighs well under that cap). The pin asserts the ids
	// and the count, not a wall-clock bound.
	doc := outlineViewType(t, duplicateFarmBody(), "text/markdown; charset=utf-8", 1000000)
	if len(doc.Outline) != 20000 {
		t.Fatalf("outline has %d entries, want all 20 000", len(doc.Outline))
	}
	want := []struct {
		at  int
		sec read.Section
	}{
		{0, read.Section{ID: "same", Level: 2, Title: "same", Chars: 28}},
		{1, read.Section{ID: "same-2", Level: 2, Title: "same", Chars: 28}},
		{2, read.Section{ID: "same-3", Level: 2, Title: "same", Chars: 28}},
		{19999, read.Section{ID: "same-20000", Level: 2, Title: "same", Chars: 28}},
	}
	for _, w := range want {
		if doc.Outline[w.at] != w.sec {
			t.Fatalf("outline[%d] is %+v, want %+v: the ids are unchanged, in document order", w.at, doc.Outline[w.at], w.sec)
		}
	}
}

// --- Review of the splitter truths (work/0242 review): one finding and the
// five uncovered cases it composed, each measured through the real pipeline
// on this tree before pinning. Case 1 is red for its intended reason today
// (a CRLF closer never closes); cases 2-6 are green regression guards. ---

// crlfFenceBody is case 1's fixture: a CRLF body - "## Top", prose, a
// three-backtick fence holding a heading-shaped line, the closer "```\r"
// carrying the line's CR, then "## After" and its prose. 66 runes measured.
const crlfFenceBody = "## Top\r\n\r\nprose\r\n\r\n```\r\n## hidden inside\r\n```\r\n## After\r\n\r\nprose\r\n"

func TestExtractMarkdownCRLFCloser(t *testing.T) {
	// Case 1: the CRLF ending survives into splitSections, and the closer's
	// "\r" is neither a space nor a tab, so splitFenceEnds refuses the close,
	// the fence runs to the end of the body and every later heading is
	// swallowed. Measured on this tree, on both content types (the text/plain
	// body passes markdownSniff, which strips the "\r" per line): outline
	// [top 2 Top 65] only - "## hidden inside" and "## After" alike hidden,
	// content the 66-rune body verbatim. Red for that reason: a CRLF closer is
	// a closer, so the outline is [top, after] and both are selectable through
	// --section. The green chunk sizes are not pinned: they depend on how the
	// fix treats the closer's CR, and no green measurement exists yet.
	want := []struct{ id, title string }{
		{id: "top", title: "Top"},
		{id: "after", title: "After"},
	}
	for _, contentType := range []string{"text/markdown; charset=utf-8", "text/plain; charset=utf-8"} {
		t.Run(contentType, func(t *testing.T) {
			doc := outlineViewType(t, crlfFenceBody, contentType, 0)
			if len(doc.Outline) != len(want) {
				t.Fatalf("outline %v, want exactly %v: a CRLF closer ends the fence, so \"## After\" is a heading", doc.Outline, want)
			}
			for i, w := range want {
				if got := doc.Outline[i]; got.ID != w.id || got.Level != 2 || got.Title != w.title {
					t.Fatalf("outline[%d] is %+v, want id %q, level 2, title %q", i, got, w.id, w.title)
				}
			}
			for _, w := range want {
				sec := contentTypedSectionView(t, crlfFenceBody, contentType, []string{w.id}, 0)
				if len(sec.Sections) != 1 || sec.Sections[0].ID != w.id {
					t.Fatalf("--section %q returned %v, want the one %s entry: a CRLF closer hides no heading", w.id, sec.Sections, w.id)
				}
			}
		})
	}
}

// --- CRLF seam guards (work/0246): the three composed corners from the fix
// review of TestExtractMarkdownCRLFCloser that discriminate the closer's CR
// handling, each measured through the real pipeline on this tree before
// pinning. All three are green on this tree: regression guards for the fix. ---

// crlfOpenLFCloseBody is guard 1's fixture: a mixed body whose fence opener
// is a CRLF "```" line and whose closer is a bare LF "```" line, holding a
// heading-shaped line, with "## After" and its prose after the closer. 45
// runes measured.
const crlfOpenLFCloseBody = "## Top\r\n\r\n```\r\n## hidden\n```\n## After\n\nprose\n"

func TestExtractMarkdownCRLFOpenLFClose(t *testing.T) {
	// Guard 1: a mixed body - CRLF opener, LF closer - closes the fence on the
	// LF line, so "## hidden" is no entry, "## After" is, and both real
	// headings answer --section. Measured on this tree, identically on both
	// content types (the text/plain body passes markdownSniff): outline
	// [top 2 Top 28, after 2 After 15], section top the 28-rune chunk verbatim
	// and section after the 15-rune chunk verbatim, "hidden" no_section. The
	// content is not pinned: splitting rejoins the chunks blank-line
	// separated, so it measures 46 runes against the body's 45.
	want := []read.Section{
		{ID: "top", Level: 2, Title: "Top", Chars: 28},
		{ID: "after", Level: 2, Title: "After", Chars: 15},
	}
	for _, contentType := range []string{"text/markdown; charset=utf-8", "text/plain; charset=utf-8"} {
		t.Run(contentType, func(t *testing.T) {
			doc := outlineViewType(t, crlfOpenLFCloseBody, contentType, 0)
			if len(doc.Outline) != len(want) {
				t.Fatalf("outline %v, want exactly %v: an LF closer ends a fence a CRLF line opened", doc.Outline, want)
			}
			for i := range want {
				if doc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
				}
			}
			for _, s := range doc.Outline {
				if s.ID == "hidden" {
					t.Fatalf("outline %v carries the entry %q from inside the fence, want no entry for fenced code", doc.Outline, s.ID)
				}
			}
			for _, w := range want {
				sec := contentTypedSectionView(t, crlfOpenLFCloseBody, contentType, []string{w.ID}, 0)
				if len(sec.Sections) != 1 || sec.Sections[0] != w {
					t.Fatalf("--section %q returned %v, want the one %+v entry: the fence hides no heading", w.ID, sec.Sections, w)
				}
			}
		})
	}
}

// crlfSpacedCloserBody is guard 2's fixture: a CRLF closer carrying three
// spaces before its CR, with "## hidden" inside the fence and "## After"
// after it. 44 runes measured.
const crlfSpacedCloserBody = "## Top\r\n\r\n```\r\n## hidden\r\n```   \r\n## After\r\n"

func TestExtractMarkdownCRLFSpacedCloser(t *testing.T) {
	// Guard 2: the closer's tail trims empty - three spaces and the CR are
	// whitespace - so the fence closes and "## After" is a heading. Measured
	// on this tree, identically on both content types (the text/plain body
	// passes markdownSniff): outline [top 2 Top 33, after 2 After 9], no
	// "hidden" entry. The content is not pinned: it measures 45 runes against
	// the body's 44.
	want := []read.Section{
		{ID: "top", Level: 2, Title: "Top", Chars: 33},
		{ID: "after", Level: 2, Title: "After", Chars: 9},
	}
	for _, contentType := range []string{"text/markdown; charset=utf-8", "text/plain; charset=utf-8"} {
		t.Run(contentType, func(t *testing.T) {
			doc := outlineViewType(t, crlfSpacedCloserBody, contentType, 0)
			if len(doc.Outline) != len(want) {
				t.Fatalf("outline %v, want exactly %v: spaces and a CR after the closer's run are whitespace, so the fence closes", doc.Outline, want)
			}
			for i := range want {
				if doc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
				}
			}
			for _, s := range doc.Outline {
				if s.ID == "hidden" {
					t.Fatalf("outline %v carries the entry %q from inside the fence, want no entry for fenced code", doc.Outline, s.ID)
				}
			}
		})
	}
}

// crlfTextTailBody is guard 3's fixture: a closer-shaped line carrying the
// text " x" after its run and before its CR, "## still hidden" after that
// line inside the fence, and "## After" after the real closer. 65 runes
// measured.
const crlfTextTailBody = "## Top\r\n\r\n```\r\n## hidden\r\n``` x\r\n## still hidden\r\n```\r\n## After\r\n"

func TestExtractMarkdownCRLFCloserTextTail(t *testing.T) {
	// Guard 3: a trailing CR is whitespace but text is not, so "``` x\r" is
	// content inside the block - the fence stays open to the real closer and
	// "## still hidden" is no heading either. Measured on this tree,
	// identically on both content types (the text/plain body passes
	// markdownSniff): outline [top 2 Top 54, after 2 After 9], neither
	// "hidden" nor "still-hidden" an entry. The content is not pinned: it
	// measures 66 runes against the body's 65.
	want := []read.Section{
		{ID: "top", Level: 2, Title: "Top", Chars: 54},
		{ID: "after", Level: 2, Title: "After", Chars: 9},
	}
	for _, contentType := range []string{"text/markdown; charset=utf-8", "text/plain; charset=utf-8"} {
		t.Run(contentType, func(t *testing.T) {
			doc := outlineViewType(t, crlfTextTailBody, contentType, 0)
			if len(doc.Outline) != len(want) {
				t.Fatalf("outline %v, want exactly %v: trailing text keeps the fence open, so only the real closer ends it", doc.Outline, want)
			}
			for i := range want {
				if doc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
				}
			}
			for _, s := range doc.Outline {
				if s.ID == "hidden" || s.ID == "still-hidden" {
					t.Fatalf("outline %v carries the entry %q from inside the fence, want no entry for fenced code", doc.Outline, s.ID)
				}
			}
		})
	}
}

// longCloserBody is case 2's fixture: a three-backtick fence closed by a
// five-backtick run, a "## hidden" line inside it and "## Shown" after.
// 52 runes measured.
const longCloserBody = "## Top\n\nprose\n\n```\n## hidden\n`````\n\n## Shown\n\nprose\n"

func TestExtractMarkdownFenceLongerCloser(t *testing.T) {
	// Case 2: a close run may be longer than the opener. Measured on this
	// tree (green): outline [top 2 Top 34, shown 2 Shown 15], "## hidden" no
	// entry, content the 52-rune body verbatim.
	want := []read.Section{
		{ID: "top", Level: 2, Title: "Top", Chars: 34},
		{ID: "shown", Level: 2, Title: "Shown", Chars: 15},
	}
	doc := outlineViewType(t, longCloserBody, "text/markdown; charset=utf-8", 0)
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want exactly %v: a five-backtick run closes the three-backtick fence", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
		}
	}
	for _, s := range doc.Outline {
		if s.ID == "hidden" {
			t.Fatalf("outline %v carries the entry %q from inside the fence, want no entry for fenced code", doc.Outline, s.ID)
		}
	}
}

// indentEdgesBody is case 3's fixture: a three-space-indented opener, a
// four-space line inside (neither closer nor heading), a three-space closer,
// a "## hidden" and a "## still hidden" line inside the fence, and a
// lowercase "## shown" after it. 80 runes measured.
const indentEdgesBody = "## Top\n\nprose\n\n   ```\n## hidden\n    ```\n## still hidden\n   ```\n\n## shown\n\nprose\n"

func TestExtractMarkdownFenceIndentEdges(t *testing.T) {
	// Case 3: the three-space opener opens the fence, the four-space line is
	// no closer, and the three-space line closes it, so "## shown" is the next
	// heading. Measured on this tree (green): outline [top 2 Top 62,
	// shown 2 shown 15] - the title is the raw lowercase heading text, and its
	// id is the slugged "shown" - content the 80-rune body verbatim.
	want := []read.Section{
		{ID: "top", Level: 2, Title: "Top", Chars: 62},
		{ID: "shown", Level: 2, Title: "shown", Chars: 15},
	}
	doc := outlineViewType(t, indentEdgesBody, "text/markdown; charset=utf-8", 0)
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want exactly %v: the four-space line is no closer, the three-space line is", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
		}
	}
	for _, s := range doc.Outline {
		if s.ID == "hidden" || s.ID == "still-hidden" {
			t.Fatalf("outline %v carries the entry %q from inside the fence, want no entry for fenced code", doc.Outline, s.ID)
		}
	}
}

// crossBaseIDBody is case 4's fixture: the headings "## A", "## A", "## A-2",
// "## A" in that order. 37 runes measured.
const crossBaseIDBody = "## A\n\nx\n\n## A\n\nx\n\n## A-2\n\nx\n\n## A\n\nx\n"

func TestExtractMarkdownDuplicateHeadingCrossBaseIDs(t *testing.T) {
	// Case 4: ids a, a-2, a-2-2, a-3 in document order - the "## A-2" heading's
	// own base collides with the suffixed form a's repeat already took and
	// advances past it, and the last "## A" resumes at a-3 without reusing an
	// assigned id. Measured on this tree (green): four entries, chars 7, 7, 9,
	// 7, content the 37-rune body verbatim.
	want := []read.Section{
		{ID: "a", Level: 2, Title: "A", Chars: 7},
		{ID: "a-2", Level: 2, Title: "A", Chars: 7},
		{ID: "a-2-2", Level: 2, Title: "A-2", Chars: 9},
		{ID: "a-3", Level: 2, Title: "A", Chars: 7},
	}
	doc := outlineViewType(t, crossBaseIDBody, "text/markdown; charset=utf-8", 0)
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want exactly %v: a suffixed collision advances the counter, never reusing an assigned id", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
		}
	}
}

// tabFenceBody is case 5's fixture: "## Top", prose, a tab-indented
// "```" line, "## Real", a second tab-indented "```" line, then "## After"
// and its prose. 50 runes measured.
const tabFenceBody = "## Top\n\nprose\n\n\t```\n## Real\n\t```\n\n## After\n\nprose\n"

func TestExtractMarkdownTabIndentedFenceNoOpener(t *testing.T) {
	// Case 5: CommonMark counts a tab as four columns, so a tab-indented
	// backtick run is neither an opener nor a closer and "## Real" between the
	// two lines is a heading. Measured on this tree (green): outline
	// [top 2 Top 19, real 2 Real 12, after 2 After 15]. The content is not
	// pinned here: splitting rejoins the chunks blank-line separated, so it
	// measures 51 runes against the body's 50.
	want := []read.Section{
		{ID: "top", Level: 2, Title: "Top", Chars: 19},
		{ID: "real", Level: 2, Title: "Real", Chars: 12},
		{ID: "after", Level: 2, Title: "After", Chars: 15},
	}
	doc := outlineViewType(t, tabFenceBody, "text/markdown; charset=utf-8", 0)
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want exactly %v: a tab-indented run is indented code, not a fence", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
		}
	}
}

// headlessIndentedBody is case 6's fixture: no heading at all, and a
// four-space-indented first line. 30 runes measured.
const headlessIndentedBody = "    x := 1\n\nplain prose line.\n"

func TestExtractMarkdownHeadinglessIndentedBody(t *testing.T) {
	// Case 6: a body with no heading has no outline entry, and its content is
	// the body verbatim with the four-space first-line indent kept. Measured
	// on this tree (green): outline [] and content the 30-rune body, chars 30.
	doc, err := read.Extract("http://example.org/headless-indent", pageResult(headlessIndentedBody, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a headingless markdown body must extract: %v", err)
	}
	outlineDoc := outlineViewType(t, headlessIndentedBody, "text/markdown; charset=utf-8", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a body with no heading line has no entry", outlineDoc.Outline)
	}
	if doc.Content != headlessIndentedBody {
		t.Fatalf("content %q, want the body verbatim %q: the first line's four-space indent is kept", doc.Content, headlessIndentedBody)
	}
	checkBodyVerbatim(t, doc, headlessIndentedBody)
}

// --- task 1 (job 0310): linear prefix-cap pins ---

// linearCapParagraph is the repeated paragraph of the first public
// extraction case: 32 000 copies of it, capped at 16 chars, keep exactly
// the first paragraph and count the rest.
const linearCapParagraph = "abc def ghi\n\n"

func TestExtractLinearCapKeepsWholeParagraph(t *testing.T) {
	// Case 1: the prefix fit is linear and changes no behaviour. Measured
	// through the real pipeline: the 11-rune first paragraph and the blank
	// line fit the 16-char cap, the other 31 999 paragraphs drop whole and
	// are counted (351 989 chars), the outline is empty and the payload is
	// truncated.
	body := strings.Repeat(linearCapParagraph, 32000)
	doc, err := read.Extract("http://example.org/linear-cap-paragraphs", pageResult(body, "text/markdown; charset=utf-8"), 16)
	if err != nil {
		t.Fatalf("a repeated-paragraph body must extract: %v", err)
	}
	const want = "abc def ghi\n\n… 31999 paragraphs omitted (351989 chars)\n"
	if doc.Content != want {
		t.Fatalf("content %q, want exactly %q", doc.Content, want)
	}
	if doc.Chars != 55 {
		t.Fatalf("chars %d, want the measured 55", doc.Chars)
	}
	outlineDoc := outlineViewType(t, body, "text/markdown; charset=utf-8", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: the body has no heading", outlineDoc.Outline)
	}
	if !doc.Truncated {
		t.Fatal("the body exceeds the cap; truncated must be true")
	}
}

// linearCapSectionsBody is the second public extraction case: 12 000
// sections "## Topic i" with one 12-word paragraph each, in document
// order from Topic 0.
func linearCapSectionsBody() string {
	var b strings.Builder
	for i := 0; i < 12000; i++ {
		fmt.Fprintf(&b, "## Topic %d\n\n", i)
		for j := 0; j < 12; j++ {
			b.WriteString("content ")
		}
		b.WriteString("\n\n")
	}
	return b.String()
}

func TestExtractLinearCapKeepsWholeSections(t *testing.T) {
	// Case 2 (selected-data-only budget): at the 1 500 000-char cap the
	// default view gives the whole budget to the body cascade. The whole
	// 12 000-section content measures 1 356 890 runes and fits, so nothing
	// is dropped or cut: all 12 000 ordered headings are emitted whole and
	// truncated is false. The explicit outline view carries all 12 000
	// entries (outline weight 289 780 runes, both measured through the real
	// pipeline). The retired outline-first budget charged the outline 289 780 runes
	// first, leaving 1 210 220 and dropping the trailing 1287 sections
	// (144 144 chars, chars 1 210 211), so its equivalent cap for this
	// whole-content outcome was 1 789 780.
	body := linearCapSectionsBody()
	doc, err := read.Extract("http://example.org/linear-cap-sections", pageResult(body, "text/markdown; charset=utf-8"), 1500000)
	if err != nil {
		t.Fatalf("a 12 000-section body must extract: %v", err)
	}
	if doc.Truncated {
		t.Fatal("the whole 1 356 890-rune content fits 1 500 000: truncated must be false")
	}
	if strings.Contains(doc.Content, "…") {
		t.Fatalf("content %s carries a marker: nothing was dropped or cut", shortContent(doc.Content))
	}
	if doc.Chars != 1356890 {
		t.Fatalf("chars %d, want the measured 1 356 890 runes of the whole content", doc.Chars)
	}
	var gotHeadings []string
	for _, line := range strings.Split(doc.Content, "\n") {
		if strings.HasPrefix(line, "## Topic ") {
			gotHeadings = append(gotHeadings, line)
		}
	}
	wantHeadings := make([]string, 0, 12000)
	for i := 0; i < 12000; i++ {
		wantHeadings = append(wantHeadings, fmt.Sprintf("## Topic %d", i))
	}
	if !slices.Equal(gotHeadings, wantHeadings) {
		for i := range wantHeadings {
			if i >= len(gotHeadings) {
				t.Fatalf("content has %d section headings, want %d: Topic %d onward is missing", len(gotHeadings), len(wantHeadings), i)
			}
			if gotHeadings[i] != wantHeadings[i] {
				t.Fatalf("content heading %d is %q, want %q: the kept heading sequence is document-ordered", i, gotHeadings[i], wantHeadings[i])
			}
		}
		t.Fatalf("content has %d section headings, want %d: a section past Topic 11999 was kept", len(gotHeadings), len(wantHeadings))
	}

	outlineDoc := outlineViewType(t, body, "text/markdown; charset=utf-8", 1500000)
	if len(outlineDoc.Outline) != 12000 {
		t.Fatalf("outline has %d entries, want all 12 000", len(outlineDoc.Outline))
	}
	if got := outlineWeightSum(outlineDoc.Outline); got != 289780 {
		t.Fatalf("the outline weighs %d runes, want the measured 289 780", got)
	}
	wantTitles := make([]string, 12000)
	for i := range wantTitles {
		wantTitles[i] = fmt.Sprintf("Topic %d", i)
	}
	gotTitles := make([]string, len(outlineDoc.Outline))
	for i, sec := range outlineDoc.Outline {
		gotTitles[i] = sec.Title
	}
	if !slices.Equal(gotTitles, wantTitles) {
		for i := range wantTitles {
			if gotTitles[i] != wantTitles[i] {
				t.Fatalf("outline[%d] title %q, want %q: every outline title stays, in document order", i, gotTitles[i], wantTitles[i])
			}
		}
	}
}

// --- task 1 (job 0313): linear prefix-cap boundary pins ---

const (
	linearCapBoundaryPreamble     = "Opening notes for the record before any section starts."
	linearCapBoundaryAlphaHeading = "## Alpha Details"
	linearCapBoundaryAlphaFirst   = "Alpha first paragraph carries the opening detail and ends here."
	linearCapBoundaryAlphaSecond  = "Alpha second paragraph adds a distinct width with café notes and closes here."
	linearCapBoundaryAlphaThird   = "Alpha third paragraph is deliberately a different width again and stops."
	linearCapBoundaryOmegaHeading = "## Omega Wrap"
	linearCapBoundaryOmegaPara    = "Omega closing paragraph records the final note."
)

// linearCapBoundaryBody is the one UTF-8 markdown fixture for the four
// boundary caps: a 55-rune preamble, "Alpha Details" (234-rune chunk:
// heading 16, paragraphs 63, 77 and 72 - the 77-rune paragraph carries
// café) and "Omega Wrap" (62-rune chunk: heading 13, paragraph 47).
// Measured through the real pipeline, its whole content is 356 runes
// including the final LF, and its two outline entries weigh 30 and 23
// runes (53 in all).
const linearCapBoundaryBody = linearCapBoundaryPreamble + "\n\n" +
	linearCapBoundaryAlphaHeading + "\n\n" +
	linearCapBoundaryAlphaFirst + "\n\n" +
	linearCapBoundaryAlphaSecond + "\n\n" +
	linearCapBoundaryAlphaThird + "\n\n" +
	linearCapBoundaryOmegaHeading + "\n\n" +
	linearCapBoundaryOmegaPara + "\n"

// linearCapBoundaryOpening is the preamble, the first heading and the
// first paragraph joined: 138 runes, measured, without a final LF.
const linearCapBoundaryOpening = linearCapBoundaryPreamble + "\n\n" +
	linearCapBoundaryAlphaHeading + "\n\n" +
	linearCapBoundaryAlphaFirst

func TestExtractLinearCapBoundary(t *testing.T) {
	// Four caps measured from the selected-data-only default pipeline:
	// the default view charges no outline, so the full cap goes to the
	// body. 356 = the whole content (final LF included); 355 is one under.
	// 138 = the preamble-plus-heading-plus-first-paragraph inner width
	// (final LF excluded); 137 is one under that inner width. The old
	// outline-first budget charged the two-entry outline 53 runes first, so its
	// equivalent caps were 409, 408, 191 and 190.
	body := linearCapBoundaryBody
	cases := []struct {
		name          string
		maxChars      int
		wantContent   string
		wantChars     int
		wantTruncated bool
	}{
		{
			name:          "exact whole-content width keeps everything",
			maxChars:      356,
			wantContent:   linearCapBoundaryBody,
			wantChars:     356,
			wantTruncated: false,
		},
		{
			name:     "one under drops the trailing section whole",
			maxChars: 355,
			wantContent: linearCapBoundaryOpening + "\n\n" +
				linearCapBoundaryAlphaSecond + "\n\n" +
				linearCapBoundaryAlphaThird + "\n\n… 1 sections omitted (62 chars)\n",
			wantChars:     325,
			wantTruncated: true,
		},
		{
			name:          "exact inner width keeps the first paragraph only",
			maxChars:      138,
			wantContent:   linearCapBoundaryOpening + "\n\n… 1 sections, 2 paragraphs omitted (211 chars)\n",
			wantChars:     187,
			wantTruncated: true,
		},
		{
			name:     "one under cuts the first paragraph and counts its tail",
			maxChars: 137,
			wantContent: linearCapBoundaryPreamble + "\n\n" +
				linearCapBoundaryAlphaHeading + "\n\n" +
				"Alpha first paragraph carries the opening detail and ends here\n\n" +
				"… 1 sections, 2 paragraphs omitted (211 chars)\n… 1 chars omitted\n",
			wantChars:     204,
			wantTruncated: true,
		},
	}
	outlineDoc := outlineViewType(t, body, "text/markdown; charset=utf-8", 53)
	if len(outlineDoc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want the two kept entries", len(outlineDoc.Outline))
	}
	if got := outlineWeightSum(outlineDoc.Outline); got != 53 {
		t.Fatalf("the outline weighs %d runes, want the measured 53", got)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := read.Extract("http://example.org/linear-cap-boundary", pageResult(body, "text/markdown; charset=utf-8"), tc.maxChars)
			if err != nil {
				t.Fatalf("the markdown boundary fixture must extract: %v", err)
			}
			if doc.Content != tc.wantContent {
				t.Fatalf("content %q, want exactly %q", doc.Content, tc.wantContent)
			}
			if doc.Chars != tc.wantChars {
				t.Fatalf("chars %d, want the measured %d", doc.Chars, tc.wantChars)
			}
			if doc.Truncated != tc.wantTruncated {
				t.Fatalf("truncated %v, want %v", doc.Truncated, tc.wantTruncated)
			}
			if doc.NeedsJS {
				t.Fatal("needs_js must be false: the fixture carries no script")
			}
		})
	}
}

// --- job 0316: one raw-line fence rule, public pins. Every fixture was
// measured through read.Extract/read.ExtractView on base 7ad9369 before
// pinning: the markdown and text/plain outline pins fail on the invented
// "not-a-section" entry and the missing "closing" one, and the cap pin fails
// because an indented opener is read as a fence and drops the prose with it. ---

// rawLineFenceMarkdownBody is case 1's fixture. The closer carries a tab
// before its CR in the CRLF form; the body itself is never required to
// normalize its line endings.
func rawLineFenceMarkdownBody(crlf bool) string {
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

func TestExtractRawLineFenceMarkdownViews(t *testing.T) {
	// Case 1: a tilde opener whose info string carries backticks is a fence,
	// so the "## Not a section" line is block content, not an outline entry,
	// and the closer's trailing tab (before its CR in the CRLF form) is
	// whitespace. Both views report opening and closing only; the default
	// view still carries the hidden heading in the block. Measured on base:
	// outline [opening, not-a-section] for both line endings, with closing
	// missing.
	for _, tc := range []struct {
		name string
		body string
	}{
		{name: "LF", body: rawLineFenceMarkdownBody(false)},
		{name: "CRLF", body: rawLineFenceMarkdownBody(true)},
	} {
		t.Run(tc.name+" default", func(t *testing.T) {
			doc, err := read.Extract("http://example.org/page", pageResult(tc.body, "text/markdown; charset=utf-8"), 0)
			if err != nil {
				t.Fatalf("a text/markdown fence fixture must extract: %v", err)
			}
			outlineDoc := outlineViewType(t, tc.body, "text/markdown; charset=utf-8", 0)
			ids := make([]string, len(outlineDoc.Outline))
			for i, sec := range outlineDoc.Outline {
				ids[i] = sec.ID
			}
			if !slices.Equal(ids, []string{"opening", "closing"}) {
				t.Fatalf("outline ids %v, want opening and closing only: the fenced heading is content and the real closing heading survives", ids)
			}
			open := strings.Index(doc.Content, "~~~ demo `sample`")
			hidden := strings.Index(doc.Content, "## Not a section")
			close := strings.Index(doc.Content, "~~~~")
			if open < 0 || hidden <= open || close <= hidden {
				t.Fatalf("content %s, want the hidden heading retained inside the fenced block between its delimiter lines", shortContent(doc.Content))
			}
			// The fenced heading is not a section either: --section by its
			// would-be id answers no_section, while the real headings resolve.
			_, err = read.ExtractView("http://example.org/page", pageResult(tc.body, "text/markdown; charset=utf-8"), read.View{Kind: read.ViewSection, Sections: []string{"not-a-section"}}, 0)
			if rerr := fetchErr(t, err); rerr.Code != read.CodeNoSection {
				t.Fatalf("code %q, want no_section: the fenced heading is content, not a selectable section", rerr.Code)
			}
			for _, id := range []string{"opening", "closing"} {
				sec, serr := read.ExtractView("http://example.org/page", pageResult(tc.body, "text/markdown; charset=utf-8"), read.View{Kind: read.ViewSection, Sections: []string{id}}, 0)
				if serr != nil || len(sec.Sections) != 1 || sec.Sections[0].ID != id {
					t.Fatalf("--section %q = %v, %v; want the one real heading", id, sec, serr)
				}
			}
		})

		t.Run(tc.name+" outline", func(t *testing.T) {
			doc, err := read.ExtractView("http://example.org/page", pageResult(tc.body, "text/markdown; charset=utf-8"), read.View{Kind: read.ViewOutline}, 0)
			if err != nil {
				t.Fatalf("the outline view must succeed on a text/markdown fence fixture: %v", err)
			}
			ids := make([]string, len(doc.Outline))
			for i, s := range doc.Outline {
				ids[i] = s.ID
			}
			if !slices.Equal(ids, []string{"opening", "closing"}) {
				t.Fatalf("outline ids %v, want opening and closing only: the fenced heading is content and the real closing heading survives", ids)
			}
		})
	}
}

func TestExtractRawLineFencePlainSniff(t *testing.T) {
	// Case 2: the same LF fixture cut off immediately after its closer. The
	// Markdown sniff admits this text/plain body (one heading plus one fence),
	// and after the fence is shared the splitter invents no second heading:
	// opening is the only entry. Measured on base: outline [opening,
	// not-a-section].
	const body = "## Opening\n\n~~~ demo `sample`\n## Not a section\n\nslot[key](fencedtoken)\n~~~~\n"

	t.Run("default", func(t *testing.T) {
		doc, err := read.Extract("http://example.org/page", pageResult(body, "text/plain; charset=utf-8"), 0)
		if err != nil {
			t.Fatalf("a text/plain body with one heading and one fence must extract: %v", err)
		}
		if !strings.Contains(doc.Content, "## Not a section") || !strings.Contains(doc.Content, "slot[key](fencedtoken)") {
			t.Fatalf("content %s, want the sniffed body's heading and fenced token verbatim", shortContent(doc.Content))
		}
	})

	t.Run("outline", func(t *testing.T) {
		doc := outlineViewType(t, body, "text/plain; charset=utf-8", 0)
		if len(doc.Outline) != 1 || doc.Outline[0].ID != "opening" {
			t.Fatalf("outline %v, want only opening: the fenced heading is content", doc.Outline)
		}
	})
}

func TestExtractRawLineFenceIndentedMarkerCap(t *testing.T) {
	// Case 4: at cap 50 a four-space (or tab) indented backtick run is
	// indented code, not a fence. The default view keeps that literal line
	// and the opening paragraph, drops the tail whole with the one-paragraph
	// marker, has an empty outline and is truncated. Measured on base: the
	// indented line opens a fence, the whole body drops, and content is only
	// "… 1 paragraphs omitted (334 chars)\n".
	for _, tc := range []struct {
		name string
		line string
	}{
		{name: "four spaces", line: "    ```"},
		{name: "leading tab", line: "\t```"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := tc.line + "\n\nKeep this opening paragraph.\n\n" + strings.Repeat("Tail text ", 30) + "\n"
			doc, err := read.Extract("http://example.org/page", pageResult(body, "text/markdown; charset=utf-8"), 50)
			if err != nil {
				t.Fatalf("a headingless text/markdown body must extract: %v", err)
			}
			outlineDoc := outlineViewType(t, body, "text/markdown; charset=utf-8", 0)
			if len(outlineDoc.Outline) != 0 {
				t.Fatalf("outline %v, want empty: the body has no heading", outlineDoc.Outline)
			}
			if !doc.Truncated {
				t.Fatal("the body exceeds the 50-char cap; truncated must be true")
			}
			prefix := tc.line + "\n\nKeep this opening paragraph.\n\n… 1 paragraphs omitted ("
			if !strings.HasPrefix(doc.Content, prefix) {
				t.Fatalf("content %s, want the indented line kept literal, then the opening paragraph and the one-paragraph marker", shortContent(doc.Content))
			}
			if strings.Contains(doc.Content, "Tail text") {
				t.Fatalf("content %s carries the tail: it must drop whole", shortContent(doc.Content))
			}
			m := markerMatch(t, reItemsMarker, doc.Content, "one-paragraph marker for the dropped tail")
			if m[1] != "1" || m[2] != "paragraphs" {
				t.Fatalf("marker counts %s %s, want the one dropped tail paragraph", m[1], m[2])
			}
		})
	}
}

// --- job 0319: review-edge pins for the one raw-line fence rule. Every
// literal was measured through read.Extract/read.ExtractView on the real
// pipeline before pinning; the default view carries content and the explicit
// outline view carries the section model. ---

func TestExtractRawLineFenceCRLFPlainSniff(t *testing.T) {
	// Case 1: a CRLF text/plain body with a bare "#" heading sniffs as
	// markdown on base, which ignores the line-ending CR for classification:
	// the empty-title heading takes the section fallback id and "## B" its
	// own. The candidate passes the CR-bearing line to the ATX test, the body
	// stays verbatim and the outline is empty (measured).
	const body = "#\r\n## B\r\nbody\r\n"

	doc := outlineViewType(t, body, "text/plain; charset=utf-8", 0)
	ids := make([]string, len(doc.Outline))
	for i, s := range doc.Outline {
		ids[i] = s.ID
	}
	if !slices.Equal(ids, []string{"section", "b"}) {
		t.Fatalf("outline ids %v, want section and b: the CR is a line ending, not part of the heading line", ids)
	}
}

func TestExtractRawLineFenceIndentedProseCap(t *testing.T) {
	// Case 3a: four leading spaces are indented code, not a fence. At cap 30
	// the default view keeps the opening paragraph whole and drops the tail
	// with the one-paragraph marker, exactly as base does (measured). The
	// candidate keeps the indent on the opening line, cuts it at the cap and
	// adds a tail-cut marker (measured).
	body := "    Keep this opening paragraph.\n\n" + strings.Repeat("Tail text ", 30) + "\n"

	doc, err := read.Extract("http://example.org/page", pageResult(body, "text/markdown; charset=utf-8"), 30)
	if err != nil {
		t.Fatalf("a text/markdown body with an indented non-fence must extract: %v", err)
	}
	if doc.Content != "Keep this opening paragraph.\n\n… 1 paragraphs omitted (299 chars)\n" {
		t.Fatalf("content %s, want the opening paragraph kept whole and the lone one-paragraph marker", shortContent(doc.Content))
	}
	outlineDoc := outlineViewType(t, body, "text/markdown; charset=utf-8", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: the body has no heading", outlineDoc.Outline)
	}
	if !doc.Truncated {
		t.Fatal("the body exceeds the 30-char cap; truncated must be true")
	}
}

func TestExtractRawLineFenceIndentedCloserInside(t *testing.T) {
	// Case 4: a four-space "    ```" inside a real fence is indented code and
	// content, never a closer. The hidden "## B", the internal blank line and
	// the token stay inside a's one section; the explicit outline view
	// reports one entry and the default view carries the body verbatim.
	const body = "## A\n\n```go\n    ```\n## B\n\nslot[key](fencedtoken)\n"

	doc, err := read.Extract("http://example.org/page", pageResult(body, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a text/markdown body with an indented run inside a fence must extract: %v", err)
	}
	checkBodyVerbatim(t, doc, body)

	outlineDoc := outlineViewType(t, body, "text/markdown; charset=utf-8", 0)
	if len(outlineDoc.Outline) != 1 || outlineDoc.Outline[0].ID != "a" {
		t.Fatalf("outline %v, want only a: the hidden heading is fence content", outlineDoc.Outline)
	}
}
func TestExtractRawLineFenceIndentedFenceCap(t *testing.T) {
	// Case 5: a two-space-indented fence is a valid fence, atomic even over
	// the budget. At cap 50 the default view keeps the opening paragraph and
	// drops the fence whole with the one-paragraph marker; the measured 92
	// chars are the block as stored, both two-space indents included, so no
	// part of the fence is shown. Empty outline, truncated.
	body := "Keep this.\n\n  ```go\n" + strings.Repeat("alpha ", 12) + "\n\nbeta\n  ```\n"

	doc, err := read.Extract("http://example.org/page", pageResult(body, "text/markdown; charset=utf-8"), 50)
	if err != nil {
		t.Fatalf("a text/markdown body with an indented valid fence must extract: %v", err)
	}
	if doc.Content != "Keep this.\n\n… 1 paragraphs omitted (92 chars)\n" {
		t.Fatalf("content %s, want Keep this. and the lone one-paragraph marker for the whole dropped fence", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "```") || strings.Contains(doc.Content, "alpha") {
		t.Fatalf("content %s carries part of the fence: it must drop whole", shortContent(doc.Content))
	}
	outlineDoc := outlineViewType(t, body, "text/markdown; charset=utf-8", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: the body has no heading", outlineDoc.Outline)
	}
	if !doc.Truncated {
		t.Fatal("the fence exceeds the 50-char cap; truncated must be true")
	}
}

func BenchmarkExtractLinearCapParagraph(b *testing.B) {
	body := strings.Repeat(linearCapParagraph, 32000)
	fr := pageResult(body, "text/markdown; charset=utf-8")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := read.Extract("http://example.org/linear-cap-paragraphs", fr, 16); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExtractLinearCapSections(b *testing.B) {
	body := linearCapSectionsBody()
	fr := pageResult(body, "text/markdown; charset=utf-8")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := read.Extract("http://example.org/linear-cap-sections", fr, 1500000); err != nil {
			b.Fatal(err)
		}
	}
}

// --- job 0322: fence trim composition at the public boundary. The fixture
// was measured through read.Extract/read.ExtractView on the real pipeline
// before pinning: the four literal spaces before the triple backticks are
// kept, never stripped into a synthesized fence. ---

func TestExtractCapIndentedInlineSpanKeepsIndent(t *testing.T) {
	// Case B: one line of four spaces, a triple-backtick run, "long inline
	// text " eight times, a closing triple-backtick run, then LF (147
	// runes measured). The four-space indent makes the line indented code,
	// not a fence, and a cap of 15 cuts it within at the rune level.
	// Measured on this candidate (red): content "```long inline\n\n… 128
	// chars omitted\n", empty outline and truncated true. Delivery keeps
	// the four literal spaces, so the kept prefix is the fixture's own
	// first 15 runes.
	body := "    ```" + strings.Repeat("long inline text ", 8) + "```\n"

	doc, err := read.Extract("http://example.org/page", pageResult(body, "text/markdown; charset=utf-8"), 15)
	if err != nil {
		t.Fatalf("a text/markdown body with an indented inline span must extract: %v", err)
	}
	outlineDoc := outlineViewType(t, body, "text/markdown; charset=utf-8", 0)
	if len(outlineDoc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: the body has no heading", outlineDoc.Outline)
	}
	if !doc.Truncated {
		t.Fatal("the line exceeds the 15-char cap; truncated must be true")
	}
	first, _, _ := strings.Cut(doc.Content, "\n")
	if want := string([]rune(body)[:15]); first != want {
		t.Fatalf("content first line %q, want the rune-cut prefix %q: the four literal spaces and the triple backticks are kept, never stripped into a synthesized fence", first, want)
	}
	markerMatch(t, reTailCutMarker, doc.Content, "within-item tail-cut marker")
}

// --- Task 3 freeze (work/0530-pin-read-body-size.writer): exact decoded
// passthrough text, full_chars on successful body views, whitespace-loss
// truncation and the reported-size HTML rerun. Every fixture below was
// measured through the real read.Extract/read.ExtractView pipeline on the
// baseline before pinning; the pre-fix measurement sits on each case. ---

// TestExtractPassthroughExactCapTable pins the exact-decoded rule at the cap
// equal to each body's own rune count. Baseline measurements: the markdown
// bodies gain a seam newline or drop blank edges; plainBlanks loses its final
// newline (14 runes), jsonNoLF gains a terminator (8 runes), crlf gains a seam
// newline; all lack full_chars.
func TestExtractPassthroughExactCapTable(t *testing.T) {
	cases := []struct {
		name        string
		body        string
		contentType string
	}{
		{name: "markdown seam newlines", body: "# A\ntext\n# B\nmore\n", contentType: "text/markdown; charset=utf-8"},
		{name: "markdown blank edges and excess seams", body: "\n\n# A\n\n\nseam text\n\n\n\n# B\n\nmore\n\n\n", contentType: "text/markdown; charset=utf-8"},
		{name: "sniffed text/plain markdown", body: "# A\ntext\n\n# B\nmore\n", contentType: "text/plain; charset=utf-8"},
		{name: "plain excess newlines", body: "line1\n\n\nline2\n\n", contentType: "text/plain; charset=utf-8"},
		{name: "json without terminal newline", body: `{"a":1}`, contentType: "application/json"},
		{name: "markdown CRLF unicode", body: "# Café\r\ntext 日本\r\n# B\r\nmore\r\n", contentType: "text/markdown; charset=utf-8"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantRunes := len([]rune(tc.body))
			doc, err := read.Extract("http://example.org/page", pageResult(tc.body, tc.contentType), wantRunes)
			if err != nil {
				t.Fatalf("a %s body at its exact rune cap must extract: %v", tc.contentType, err)
			}
			if doc.Content != tc.body {
				t.Fatalf("content %q, want the exact decoded body %q at cap %d", doc.Content, tc.body, wantRunes)
			}
			if doc.Chars != wantRunes {
				t.Fatalf("chars %d, want the decoded rune count %d", doc.Chars, wantRunes)
			}
			if doc.Truncated {
				t.Fatal("the exact decoded body fits the decoded rune cap: truncated must be false")
			}
			if got := documentFullChars(t, doc); got != wantRunes {
				t.Fatalf("full_chars %d, want the decoded rune count %d", got, wantRunes)
			}
		})
	}
}

// TestExtractPassthroughSmallCapAndFullChars pins the bounded preview, the
// whitespace-only omission flag, reruns at full_chars and the final-terminator
// exception. Measurements on baseline: mdBody is 18 runes and cap 10 yields
// the 41-rune preview with the one-section marker; blankBody is 33 runes with
// a 27-rune normalized preview that baseline reports truncated=false; lineBody
// is 12 runes and cap 11 returns it whole with only its final LF over the cap.
func TestExtractPassthroughSmallCapAndFullChars(t *testing.T) {
	const (
		contentType = "text/markdown; charset=utf-8"
		rerunType   = "text/plain; charset=utf-8"
	)
	t.Run("small raw cap cascade", func(t *testing.T) {
		const body = "# A\ntext\n# B\nmore\n" // 18 runes
		const preview = "# A\ntext\n\n… 1 sections omitted (8 chars)\n"
		doc, err := read.Extract("http://example.org/page", pageResult(body, contentType), 10)
		if err != nil {
			t.Fatalf("a raw markdown body over a small cap must extract: %v", err)
		}
		if doc.Content != preview {
			t.Fatalf("content %q, want the bounded cascade preview %q", doc.Content, preview)
		}
		if doc.Chars != 41 {
			t.Fatalf("chars %d, want the measured 41 including the marker", doc.Chars)
		}
		if !doc.Truncated {
			t.Fatal("the small cap dropped a section; truncated must be true")
		}
		checkCapBound(t, doc, 10)
		markerMatch(t, reItemsMarker, doc.Content, "section omission marker")
		fullChars := documentFullChars(t, doc)
		if fullChars != 18 {
			t.Fatalf("full_chars %d, want the original 18 runes", fullChars)
		}

		rerun, err := read.Extract("http://example.org/page", pageResult(body, contentType), fullChars)
		if err != nil {
			t.Fatalf("the full_chars rerun must extract: %v", err)
		}
		if rerun.Content != body {
			t.Fatalf("rerun content %q, want the exact body %q", rerun.Content, body)
		}
		if rerun.Chars != 18 || rerun.Truncated {
			t.Fatalf("rerun chars %d truncated %v, want 18 and false", rerun.Chars, rerun.Truncated)
		}
		if got := documentFullChars(t, rerun); got != 18 {
			t.Fatalf("rerun full_chars %d, want 18", got)
		}
	})
	t.Run("normalized whitespace preview is truncated", func(t *testing.T) {
		const body = "\n\n# A\n\n\nseam text\n\n\n\n# B\n\nmore\n\n\n" // 33 runes
		const normalized = "# A\n\n\nseam text\n\n# B\n\nmore\n"       // 27 runes
		doc, err := read.Extract("http://example.org/page", pageResult(body, contentType), 27)
		if err != nil {
			t.Fatalf("a raw markdown body with whitespace-only excess must extract: %v", err)
		}
		if doc.Content != normalized {
			t.Fatalf("content %q, want the normalized preview %q", doc.Content, normalized)
		}
		if doc.Chars != 27 {
			t.Fatalf("chars %d, want the normalized preview's measured 27", doc.Chars)
		}
		if !doc.Truncated {
			t.Fatal("the preview dropped original whitespace even though the normalized preview fits: truncated must be true")
		}
		fullChars := documentFullChars(t, doc)
		if fullChars != 33 {
			t.Fatalf("full_chars %d, want the original 33 runes, not the normalized preview's 27", fullChars)
		}

		rerun, err := read.Extract("http://example.org/page", pageResult(body, contentType), fullChars)
		if err != nil {
			t.Fatalf("the full_chars rerun must extract: %v", err)
		}
		if rerun.Content != body {
			t.Fatalf("rerun content %q, want the exact decoded body %q", rerun.Content, body)
		}
		if rerun.Chars != 33 || rerun.Truncated {
			t.Fatalf("rerun chars %d truncated %v, want 33 and false", rerun.Chars, rerun.Truncated)
		}
		if got := documentFullChars(t, rerun); got != 33 {
			t.Fatalf("rerun full_chars %d, want 33", got)
		}
	})
	t.Run("existing final-terminator exception", func(t *testing.T) {
		const body = "line1\nline2\n" // 12 runes
		doc, err := read.Extract("http://example.org/page", pageResult(body, rerunType), 11)
		if err != nil {
			t.Fatalf("a headingless plain body at the terminator cap must extract: %v", err)
		}
		if doc.Content != body {
			t.Fatalf("content %q, want the original body %q with only its final LF over the 11-rune cap", doc.Content, body)
		}
		if doc.Chars != 12 || doc.Truncated {
			t.Fatalf("chars %d truncated %v, want 12 and false for the final-terminator exception", doc.Chars, doc.Truncated)
		}
		if got := documentFullChars(t, doc); got != 12 {
			t.Fatalf("full_chars %d, want the original 12 runes", got)
		}
	})
}

// TestExtractUnicodeHTMLSmallCapAndFullChars pins a measured Unicode HTML
// article with a preamble and two headings: at cap 60 the emitted preview is
// 84 runes including the two-section marker; the roomy rendering is 178 runes
// including separators and its final newline, and the full_chars rerun
// reproduces it exactly.
func TestExtractUnicodeHTMLSmallCapAndFullChars(t *testing.T) {
	const html = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Unicode Mémo</title></head><body><article>
<p>Préambule with café and 日本語 notes for the reader.</p>
<h2>Premier</h2><p>Le premier passage contient des accents: é, ü, 日本語.</p>
<h2>Deuxième</h2><p>Le second passage termine le document avec soin.</p>
</article></body></html>`
	const roomy = "Préambule with café and 日本語 notes for the reader.\n\n## Premier\n\nLe premier passage contient des accents: é, ü, 日本語.\n\n## Deuxième\n\nLe second passage termine le document avec soin.\n"
	const roomChars = 178
	const smallPreview = "Préambule with café and 日本語 notes for the reader.\n\n… 2 sections omitted (124 chars)\n"
	const smallChars = 84
	const contentType = "text/html; charset=utf-8"

	small, err := read.Extract("http://example.org/page", pageResult(html, contentType), 60)
	if err != nil {
		t.Fatalf("the Unicode HTML fixture at cap 60 must extract: %v", err)
	}
	if small.Content != smallPreview {
		t.Fatalf("small content %q, want the measured preview %q", small.Content, smallPreview)
	}
	if small.Chars != smallChars {
		t.Fatalf("small chars %d, want the measured %d including markers", small.Chars, smallChars)
	}
	if !small.Truncated {
		t.Fatal("the 60-rune cap dropped the two headings; truncated must be true")
	}
	fullChars := documentFullChars(t, small)
	if fullChars != roomChars {
		t.Fatalf("small full_chars %d, want the full rendered body's %d runes", fullChars, roomChars)
	}

	roomyDoc, err := read.Extract("http://example.org/page", pageResult(html, contentType), fullChars)
	if err != nil {
		t.Fatalf("the full_chars rerun must extract: %v", err)
	}
	if roomyDoc.Content != roomy {
		t.Fatalf("rerun content %q, want the measured roomy rendering %q", roomyDoc.Content, roomy)
	}
	if roomyDoc.Chars != fullChars || roomyDoc.Truncated {
		t.Fatalf("rerun chars %d truncated %v, want %d and false", roomyDoc.Chars, roomyDoc.Truncated, fullChars)
	}
	if got := documentFullChars(t, roomyDoc); got != fullChars {
		t.Fatalf("rerun full_chars %d, want %d", got, fullChars)
	}
}
