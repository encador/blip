package read_test

import (
	"encoding/json"
	"fmt"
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
	// The flag belongs to the URL object, not to the default view: the
	// flagged article (305 plain runes measured through Extract) carries
	// needs_js true under --outline, --links and --section alike, each beside
	// its own view payload — the one outline entry (id version-2-4, measured),
	// the always-present links list, the selected section.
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
	if outline.Content != "" {
		t.Fatalf("content %q, want empty for the outline view", outline.Content)
	}

	links, err := read.ExtractView("http://example.org/release", fr, read.View{Kind: read.ViewLinks}, 0)
	if err != nil {
		t.Fatalf("the links view must return the flagged article: %v", err)
	}
	if !links.NeedsJS {
		t.Fatal("needs_js must be true on the links payload of a flagged page")
	}
	if links.Links == nil {
		t.Fatal("the links list is always present, empty on a link-free article")
	}
	if links.Content != "" {
		t.Fatalf("content %q, want empty for the links view", links.Content)
	}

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
	if len(doc.Outline) != 1 || doc.Outline[0].Chars != 25006 {
		t.Fatalf("outline %v, want the one measured 25006-rune section", doc.Outline)
	}
	if !strings.HasPrefix(doc.Content, "## S1\n\n") {
		t.Fatalf("content %s, want the section's heading line kept first", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "end1") {
		t.Fatal("the paragraph tail must be cut, not kept whole")
	}
	markerMatch(t, reTailCutMarker, doc.Content, "tail-cut marker for the omitted paragraph tail")
	checkCapBound(t, doc, 20000)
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
	if len(doc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want 2", len(doc.Outline))
	}
	checkCapBound(t, doc, 20000)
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

	// The shared budget charges the page's one-entry outline (11 runes,
	// measured, probe 0223) first: 20000 + 11 leaves the preamble its
	// measured 20000.
	doc, err := read.Extract("http://example.org/pre", pageResult(page, "text/html; charset=utf-8"), 20011)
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
	// Under the shared budget an outline entry weighs its own serialized
	// runes - id, title, level, chars - not the body it points at:
	// bigPage(8, 300)'s eight entries weigh 8 runes each, 64 in all
	// (measured, probe 0223). A 20-char cap keeps two whole entries (16)
	// and drops the trailing six (48).
	doc := outlineView(t, bigPage(8, 300), 20)

	if len(doc.Outline) != 2 {
		t.Fatalf("outline has %d entries, want 2 under the cap", len(doc.Outline))
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if !strings.HasPrefix(doc.Content, "… 6 outline entries omitted (48 chars)") || !strings.HasSuffix(doc.Content, "\n") {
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
	// Outline entries are never cut: bigPage(3, 3000) has three entries
	// weighing 9 runes each - id, title, level and the four digits of the
	// measured 3006 chars (probe 0223) - so under an 8-char cap not even
	// the first entry fits and every entry drops whole, all three counted
	// in the marker.
	doc := outlineView(t, bigPage(3, 3000), 8)

	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want every entry dropped under a cap that fits no entry", doc.Outline)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if doc.Content != "… 3 outline entries omitted (27 chars)\n" {
		t.Fatalf("content %q, want the exact whole-entry marker over all three entries", doc.Content)
	}
}

func TestExtractLinksViewFirstItemExceeds(t *testing.T) {
	// 41 runes per link (20 text + the 21-rune url, measured, probe
	// 0175) against a 30-char cap: the first link alone exceeds the cap,
	// so it is cut within - the text first, the URL kept whole - to
	// 9 + 21 = 30 runes, and the other four drop whole.
	doc := linksView(t, linksCapPage, 30)

	if len(doc.Links) != 1 || doc.Links[0].URL != "http://example.org/l1" {
		t.Fatalf("links %v, want only the first link with its URL intact", doc.Links)
	}
	if doc.Links[0].Text != "bbbbbbbbb" {
		t.Fatalf("text %q, want the first 9 of the measured 20 text runes (9 + 21 = the 30-char cap)", doc.Links[0].Text)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if !strings.Contains(doc.Content, "… 4 links omitted (164 chars)") {
		t.Fatalf("content %q, want the marker over the four dropped links", doc.Content)
	}
	if !strings.Contains(doc.Content, "… 11 chars omitted") {
		t.Fatalf("content %q, want the tail-cut marker for the 11 cut text runes", doc.Content)
	}
	checkCapBound(t, doc, 30)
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
	// sectionPage's six-entry outline weighs 132 runes and the two matched
	// entries 30 (measured, probe 0223): 120 + 132 + 30 leaves the
	// content its measured 120.
	doc := sectionView(t, sectionPage, []string{"setup", "service"}, 282)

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
	// The shared budget charges the outline (132) and the two section
	// entries (30) first (measured, probe 0223): 170 + 162 leaves the
	// content the measured 170 whose join is the point.
	doc := sectionView(t, sectionPage, []string{"setup", "service"}, 332)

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
	// The first match in document order, service, is 90 runes alone
	// (measured, probe 0175) against a 50-char cap: its one paragraph is
	// cut within - the heading line stays - never kept whole, while the
	// setup match (79 runes) drops and is counted.
	// The shared budget charges the outline (132) and the two section
	// entries (30) first (measured, probe 0223): 50 + 162 leaves the
	// content its measured 50.
	doc := sectionView(t, sectionPage, []string{"setup", "service"}, 212)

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
	// The shared budget charges the outline (41) and the two section
	// entries (28) first (measured, probe 0223): 139 + 69 keeps both
	// passages unmarked.
	all := forView(t, forTiesPage, "alpha", 208)
	if len(all.Sections) != 2 || all.Truncated {
		t.Fatalf("cap 139 must keep both passages unmarked: %v, truncated %v", all.Sections, all.Truncated)
	}

	// One rune less of the same content budget: 138 + 69.
	one := forView(t, forTiesPage, "alpha", 207)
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
	reItemsMarker   = regexp.MustCompile(`… (\d+) (sections|paragraphs|links|passages|outline entries|section entries) omitted \((\d+) chars\)`)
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
	// marker is the mixed sections-plus-paragraphs form.
	// The shared budget charges the fixture's three-entry outline first:
	// 78 runes (measured, probe 0223), so the cap is 450 + 78 to leave
	// the content its measured 450.
	doc, err := read.Extract("http://example.org/mixed", pageResult(mixedFirstSectionPage(), "text/html; charset=utf-8"), 528)
	if err != nil {
		t.Fatalf("an over-cap page must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the page exceeds the cap and must be marked truncated")
	}
	if len(doc.Outline) != 3 {
		t.Fatalf("outline has %d entries, want all three sections listed", len(doc.Outline))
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
}

func TestExtractHeadingLineAloneOverCap(t *testing.T) {
	// Case 5: the one section's heading line is 138 runes (measured)
	// against a 50-char cap. A section is never reduced below its
	// heading line, so it drops entirely: the content is just the marker
	// counting it, and the outline still lists the section.
	// The outline entry is the long heading itself and weighs 274 runes
	// (measured, probe 0223): the shared budget needs 50 + 274 for the
	// content to keep its measured 50.
	doc, err := read.Extract("http://example.org/notice", pageResult(oversizeHeadingPage(), "text/html; charset=utf-8"), 324)
	if err != nil {
		t.Fatalf("an over-cap page must extract: %v", err)
	}
	if !doc.Truncated {
		t.Fatal("the section exceeds the cap and must be marked truncated")
	}
	if doc.Content != "… 1 sections omitted (138 chars)\n" {
		t.Fatalf("content %q, want just the marker counting the dropped section", doc.Content)
	}
	if len(doc.Outline) != 1 || doc.Outline[0].Title != oversizeHeading || doc.Outline[0].Chars != 138 {
		t.Fatalf("outline %v, want the dropped section still listed with its 138 runes", doc.Outline)
	}
}

func TestExtractSectionViewOversizeMatchCut(t *testing.T) {
	// Case 6: --section with exactly one matched section ("Cut Here",
	// 276 runes alone) against a 120-char cap: it is never kept whole -
	// the heading line and the first paragraph (89 runes, 102 joined)
	// stay and the trailing two paragraphs drop, counted.
	// The shared budget charges narrowSectionPage's two-entry outline (33
	// runes) and the matched section entry (20 runes) first (measured,
	// probe 0223): 120 + 33 + 20 leaves the content its measured 120.
	doc := sectionView(t, narrowSectionPage(), []string{"cut-here"}, 173)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "cut-here" {
		t.Fatalf("sections %v, want the one matched section", doc.Sections)
	}
	if !strings.Contains(doc.Content, "## Cut Here") || !strings.Contains(doc.Content, "NarrowP1 carries") {
		t.Fatalf("content %s must keep the heading line and the first paragraph", shortContent(doc.Content))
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
	// 60 text runes over the 23-rune url http://example.org/kept, cap 30.
	// The URL survives whole and the text is rune-cut to 7, so the kept
	// entry's text+url is exactly the cap; the 53 cut runes are counted.
	// The outline draws first: the one entry weighs 18 runes (measured,
	// probe 0223), so 18 + 30 leaves the links their measured 30.
	doc := linksView(t, longTextLinkPage(), 48)

	if len(doc.Links) != 1 {
		t.Fatalf("links %v, want the one link", doc.Links)
	}
	link := doc.Links[0]
	if link.URL != "http://example.org/kept" {
		t.Fatalf("url %q, want the URL kept whole", link.URL)
	}
	if link.Text != "xxxxxxx" {
		t.Fatalf("text %q, want the first 7 of the measured 60 text runes", link.Text)
	}
	if n := len([]rune(link.Text)) + len([]rune(link.URL)); n != 30 {
		t.Fatalf("entry is %d runes, want the 30-char cap", n)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
	if doc.Content != "… 53 chars omitted\n" {
		t.Fatalf("content %q, want the tail-cut marker counting the 53 cut runes", doc.Content)
	}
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
	// Case 3 (finding: capCutOne takes paragraphs from splitParagraphs,
	// whose fence toggle closes a four-backtick fence at an inner ```
	// line, so a blank line after it splits the block and the cascade can
	// drop the block's tail and leave it unbalanced - the AGENTS.md
	// html2md trap). The whole ````…```` block is one atomic paragraph:
	// the emitted content carries the complete outer fence or none of it,
	// never an unbalanced or split one.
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
	// Case 4 (regression, measured): --links on linksCapPage (five 41-rune
	// links) with cap 21. The first link's URL is exactly 21 runes, so its
	// 20 text runes cannot fit: one entry with empty text and the whole
	// URL, then the marker for the four dropped links and the tail-cut
	// marker for the 20 cut text runes.
	doc := linksView(t, linksCapPage, 21)

	if len(doc.Links) != 1 {
		t.Fatalf("links %v, want the one entry cut at the URL", doc.Links)
	}
	link := doc.Links[0]
	if link.Text != "" {
		t.Fatalf("text %q, want it emptied: the 21-rune URL alone fills the cap", link.Text)
	}
	if link.URL != "http://example.org/l1" {
		t.Fatalf("url %q, want the first link's 21-rune URL whole", link.URL)
	}
	if doc.Content != "… 4 links omitted (164 chars)\n… 20 chars omitted\n" {
		t.Fatalf("content %q, want the two measured marker lines", doc.Content)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
}

func TestExtractPreambleOversizeHeadingSection(t *testing.T) {
	// Case 5 (regression, measured): the default view with a 100-rune
	// preamble paragraph and one section whose heading line alone is 138
	// runes - 240 joined - at a 200-char cap. The preamble fits and is
	// kept whole; the section is never reduced below its heading line, so
	// it drops whole and is counted, and no bare heading is emitted.
	// The outline entry weighs 274 runes (measured, probe 0223), so the
	// shared budget needs 200 + 274 for the content's measured 200.
	doc, err := read.Extract("http://example.org/notice", pageResult(preambleOversizeHeadingPage(), "text/html; charset=utf-8"), 474)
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
	if len(doc.Outline) != 1 || doc.Outline[0].Chars != 138 {
		t.Fatalf("outline %v, want the dropped section still listed with its measured 138 runes", doc.Outline)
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
	// The shared budget charges the one-entry outline (28 runes) and the
	// matched section entry (28) first (measured, probe 0223):
	// 200 + 28 + 28 leaves the content its measured 200.
	doc := sectionView(t, lineCutSectionPage(), []string{"broken-lines"}, 256)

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

func TestExtractForViewOversizePassageCut(t *testing.T) {
	// Case 7 (regression, measured): --for on forTiesPage with cap 40. The
	// top passage is 68 runes, exactly the cap of the dropped tied passage
	// of the 0175 pin's neighbourhood: it is cut within, never kept whole
	// - the heading line plus 30 runes of prose is 40 runes, the passage's
	// own chars. The second tied passage drops whole and is counted; the
	// cut tail is counted separately.
	// The shared budget charges forTiesPage's three-entry outline (41
	// runes) and the two passages' section entries (13 + 15) first
	// (measured, probe 0223): 40 + 41 + 28 leaves the passages their
	// measured 40.
	doc := forView(t, forTiesPage, "alpha", 109)

	if len(doc.Sections) != 1 || doc.Sections[0].ID != "first" {
		t.Fatalf("sections %v, want only the top passage under the cap", doc.Sections)
	}
	if doc.Sections[0].Chars != 40 {
		t.Fatalf("sections[0] chars %d, want the measured 40-rune cut length", doc.Sections[0].Chars)
	}
	if strings.Contains(doc.Content, "prose of the first section") {
		t.Fatalf("content %s, the top passage must be cut within, never kept whole", shortContent(doc.Content))
	}
	if !strings.HasPrefix(doc.Content, "## First\n\nAlpha appears here once in the\n") {
		t.Fatalf("content %s, want the heading line plus the measured cut runes", shortContent(doc.Content))
	}
	if !strings.HasSuffix(doc.Content, "… 1 passages omitted (68 chars)\n… 28 chars omitted\n") {
		t.Fatalf("content %s, want the dropped passage and the 28-rune tail cut", shortContent(doc.Content))
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
}

func TestExtractLinksURLAloneOverCap(t *testing.T) {
	// Case 8 (regression, measured): --links on longTextLinkPage (60-rune
	// text over the 23-rune URL). The outline draws first: the one entry
	// weighs 18 runes (measured, probe 0223), so 18 + 10 leaves the links
	// their 10. The URL alone exceeds that remainder: the entry keeps an
	// empty text and the URL rune-cut at the remainder - its first 10 runes -
	// and the content is just the tail-cut marker counting the remaining 73.
	doc := linksView(t, longTextLinkPage(), 28)

	if len(doc.Links) != 1 {
		t.Fatalf("links %v, want the one entry cut at the URL", doc.Links)
	}
	link := doc.Links[0]
	if link.Text != "" {
		t.Fatalf("text %q, want it emptied: the URL alone exceeds the cap", link.Text)
	}
	if link.URL != "http://exa" {
		t.Fatalf("url %q, want the first 10 of the measured 23 url runes", link.URL)
	}
	if n := len([]rune(link.URL)); n != 10 {
		t.Fatalf("url is %d runes, want the 10-char cap", n)
	}
	if doc.Content != "… 73 chars omitted\n" {
		t.Fatalf("content %q, want just the tail-cut marker counting the 73 cut runes", doc.Content)
	}
	if !doc.Truncated {
		t.Fatal("the cap fired; truncated must be true")
	}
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
	if len(doc.Outline) != 1 || doc.Outline[0].ID != "tiny" || doc.Outline[0].Title != "Tiny" || doc.Outline[0].Chars != 38 {
		t.Fatalf("outline %v, want the dropped section still listed with its measured 38 runes", doc.Outline)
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
	// terminator newline, like TestExtractForJoinChargeBoundary's joins.
	// Two sections whose chunks measure 101 and 109 runes - 212 joined
	// (101 + the two-newline join + 109) and 213 with the body's
	// terminating newline, which is the cap that keeps both. One rune
	// less, cap 212, drops the last section whole and counts its 109
	// runes in the marker.
	// The shared budget charges the two-entry outline first: 60 runes
	// measured (probe 0223), so 213 + 60 and 212 + 60 leave the content
	// the measured 213 and 212.
	all, err := read.Extract("http://example.org/two-sections", pageResult(twoSectionsAtCapPage(), "text/html; charset=utf-8"), 273)
	if err != nil {
		t.Fatalf("a page landing at the charged cap must extract: %v", err)
	}
	if len(all.Outline) != 2 || all.Outline[0].Chars != 101 || all.Outline[1].Chars != 109 {
		t.Fatalf("outline %v, want the measured 101- and 109-rune chunks: 101 + 2 + 109 is the 212-rune joined width, 213 with the terminator", all.Outline)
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
	one, err := read.Extract("http://example.org/two-sections", pageResult(twoSectionsAtCapPage(), "text/html; charset=utf-8"), 272)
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
	// Only text/markdown feeds its own ATX headings into the section model,
	// so the literal "#" line above never becomes a section.
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a text/plain body's heading-looking lines are not sections", doc.Outline)
	}
	checkBodyVerbatim(t, doc, plainHardBreakBody)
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
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want the three raw headings %v", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
		}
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
	if len(doc.Outline) != 1 || doc.Outline[0] != (read.Section{ID: "rendered-heading", Level: 2, Title: "Rendered Heading", Chars: 129}) {
		t.Fatalf("outline %v, want the parsed heading as a 129-rune section", doc.Outline)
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
	if len(absent.Outline) != 2 || absent.Outline[0].ID != "service" || absent.Outline[1].ID != "usage" {
		t.Fatalf("outline %v, want the page parsed into its two sections", absent.Outline)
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
	if len(garbage.Outline) != 2 || garbage.Outline[0].ID != "service" || garbage.Outline[1].ID != "usage" {
		t.Fatalf("outline %v, want the page parsed into its two sections", garbage.Outline)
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
	// F3: the outline is an always-present list, empty by default - for the
	// non-markdown passthrough types too. Measured on the landed branch, all
	// three payloads below marshal "outline":null instead of [].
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
		t.Fatalf("the --outline view must succeed on a text/plain body: %v", err)
	}

	cases := []struct {
		name string
		doc  *read.Document
	}{
		{"json default", jsonDoc},
		{"plain default", plainDoc},
		{"plain outline view", plainOutline},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, merr := json.Marshal(tc.doc)
			if merr != nil {
				t.Fatal(merr)
			}
			if strings.Contains(string(b), `"outline":null`) {
				t.Fatalf("outline marshals as null, want the always-present empty array: %s", b)
			}
			var m map[string]any
			if uerr := json.Unmarshal(b, &m); uerr != nil {
				t.Fatal(uerr)
			}
			out, ok := m["outline"].([]any)
			if !ok {
				t.Fatalf("outline is %v, want []: the list is always emitted and empty by default", m["outline"])
			}
			if len(out) != 0 {
				t.Fatalf("outline %v, want empty: neither type feeds headings into the section model", out)
			}
		})
	}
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
	want := []read.Section{
		{ID: "guide", Level: 1, Title: "Guide", Chars: 74},
		{ID: "setup", Level: 2, Title: "Setup", Chars: 73},
		{ID: "fences", Level: 2, Title: "Fences", Chars: 49},
	}
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want the markdown branch's three headings %v", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
		}
	}
	checkBodyVerbatim(t, doc, markdownGuide)
}

// --- M8 content-type follow-up pins, second review slice: the heading guard
// on the --for view and its --section composition. Each fixture is measured
// through the real read.ExtractView (read.ViewFor / read.ViewSection on a
// constructed FetchResult) before it is pinned. Cases 1 and 3 pass on the
// branch as it stands; case 2 was corrected (see its comment) because the
// branch's fill is the per-view cut variant the task-1 cascade refuses. ---

// plainForHashLineOverCapBody is case 1: a 99-rune text/plain body over two
// lines whose first line opens with "# " and is 82 runes long (nine "match "
// repetitions then the query target text), followed without a blank line by
// "alpha beta gamma". The query "match" ranks the single headingless
// passage first; at a 40-char cap that passage's first line alone exceeds the
// cap. Measured on the branch: the for view drops the passage whole and
// emits only "… 1 passages omitted (99 chars)\n" (chars 32, sections []).
var plainForHashLineOverCapBody = "# " + strings.Repeat("match ", 9) + "the query target line here\n" +
	"alpha beta gamma"

func TestExtractContentTypePlainForHeadlessHashLineOverCap(t *testing.T) {
	// Case 1: the --for view's passage is headless, so its "# " first line is
	// data, never a section heading. The passage must be cut within at its
	// paragraph, line or rune boundaries, keeping the first line's leading
	// bytes and counting the omitted tail - not dropped whole. The cut
	// passage's parent entry (the empty parent of a headingless passage)
	// stays reported.
	doc, err := read.ExtractView("http://example.org/plain-for-hash", pageResult(plainForHashLineOverCapBody, "text/plain; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "match"}, 40)
	if err != nil {
		t.Fatalf("a text/plain --for view must succeed, not refuse: %v", err)
	}
	if doc.Content == "" {
		t.Fatal("content is empty: a headless passage's \"# \" line is data, so the passage may be cut but not vanish")
	}
	if !strings.HasPrefix(doc.Content, "# match ") {
		t.Fatalf("content %s must start with the \"# \" line's leading bytes: the passage is headless, its first line is not a heading", shortContent(doc.Content))
	}
	if !doc.Truncated {
		t.Fatal("the 99-rune passage exceeds the 40-char cap; truncated must be true")
	}
	cut := strings.LastIndex(doc.Content, "\n\n… ")
	if cut < 0 {
		t.Fatalf("content %s carries no within-passage tail marker: the passage is cut, not dropped whole", shortContent(doc.Content))
	}
	kept := doc.Content[:cut]
	m := markerMatch(t, reTailCutMarker, doc.Content, "tail marker for the omitted passage tail")
	bodyRunes := len([]rune(plainForHashLineOverCapBody))
	wantOmitted := fmt.Sprint(bodyRunes - len([]rune(kept)))
	if m[1] != wantOmitted {
		t.Fatalf("tail marker counts %s chars, want the %s omitted from the %d-rune passage", m[1], wantOmitted, bodyRunes)
	}
	if len(doc.Sections) != 1 {
		t.Fatalf("sections %v, want the cut passage's parent entry still reported", doc.Sections)
	}
	if s := doc.Sections[0]; s.ID != "" || s.Title != "" || s.Level != 0 {
		t.Fatalf("sections[0] is %+v, want the headless passage's empty parent entry", s)
	}
	checkCapBound(t, doc, 40)
}

// plainForHashSingleNewlineBody is case 2: a 97-rune text/plain body whose
// first line is the short "# note" (6 runes) and whose second line is 90
// runes of prose, joined by one newline. The query "bravo" ranks the single
// headingless passage first; at a 40-char cap the whole body does not fit
// while the first line fits alone, so the cut stops at that line boundary.
// Measured on the branch as it stands (the fill has landed): content
// "# note\nbravo bravo bravo bravo bravo br\n\n… 57 chars omitted\n", chars
// 61 - the cut continues 33 runes inside the second line.
var plainForHashSingleNewlineBody = "# note\n" + strings.Repeat("bravo ", 10) + "passage text over the cap mark"

func TestExtractContentTypePlainForHeadlessHashSingleNewlineCap(t *testing.T) {
	// Case 2, corrected: the cut rides the one frozen task-1 cascade -
	// paragraphs, then whole lines, then runes, the rune level only when
	// not even one whole line fits - for every view. An earlier round of
	// this pin froze a fill instead: the cut continuing inside the next
	// line at runes when the whole lines left room. That fill is a per-view
	// cap variant keyed on --for, which the contract refuses: the default
	// view's headingless body stops at a line boundary (the F2 pin) and the
	// --for view rides the same cascade, so removing the fill is the
	// correction.
	//
	// Uniform-rule output for this fixture, measured with the fill removed
	// (the real pipeline's identical no-fill cut of the same 97-rune body -
	// the default view's headingless preamble at cap 40 - is
	// "# note\n\n… 91 chars omitted\n", chars 27; the --for view joins its
	// cut the same way): content "# note\n\n… 91 chars omitted\n" - the
	// first line kept whole at the body's own newline, the whole 90-rune
	// second line omitted and counted, no partial second line. The marker's
	// 91 is the cascade's with-newline tail measure, the 97-rune body minus
	// the 6-rune kept line - the form the F2 pin accepts as its withJoin
	// accounting; the uniform rule yields that one, not the 90 line-only
	// count. The blank line ahead of the marker is capResult.content's
	// separator between the kept part and the marker (the same separator
	// the frozen multi-paragraph output carries), not an inserted body line.
	//
	// Against the branch as landed the cut fills into the second line, so
	// this corrected pin is red there for the uniform-rule reason.
	doc, err := read.ExtractView("http://example.org/plain-for-single", pageResult(plainForHashSingleNewlineBody, "text/plain; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "bravo"}, 40)
	if err != nil {
		t.Fatalf("a text/plain --for view must succeed: %v", err)
	}
	bodyLines := strings.Split(plainForHashSingleNewlineBody, "\n")
	if doc.Content == "" {
		t.Fatal("content is empty: the headless passage's first line fits the cap, so it is kept, not dropped")
	}
	want := bodyLines[0] + "\n\n… 91 chars omitted\n"
	if doc.Content != want {
		t.Fatalf("content %s, want %s: the cut stops at the body's own first-line boundary and counts the omitted second line", shortContent(doc.Content), shortContent(want))
	}
	if !strings.HasPrefix(doc.Content, bodyLines[0]+"\n") {
		t.Fatalf("content %s must keep the body's first line whole at its own newline", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "bravo") {
		t.Fatalf("content %s carries part of the body's second line: at the line boundary that whole line is omitted, never cut into runes", shortContent(doc.Content))
	}
	if !doc.Truncated {
		t.Fatal("the 97-rune body exceeds the 40-char cap; truncated must be true")
	}
	m := markerMatch(t, reTailCutMarker, doc.Content, "tail marker for the omitted second line")
	withNewline := fmt.Sprint(len([]rune(plainForHashSingleNewlineBody)) - len([]rune(bodyLines[0])))
	if m[1] != withNewline {
		t.Fatalf("tail marker counts %s chars, want the omitted second line's %s (the %d-rune body minus the %d-rune kept line)", m[1], withNewline, len([]rune(plainForHashSingleNewlineBody)), len([]rune(bodyLines[0])))
	}
	if len(doc.Sections) != 1 {
		t.Fatalf("sections %v, want the cut passage's parent entry still reported", doc.Sections)
	}
	if s := doc.Sections[0]; s.ID != "" || s.Title != "" || s.Level != 0 {
		t.Fatalf("sections[0] is %+v, want the headless passage's empty parent entry", s)
	}
	checkCapBound(t, doc, 40)
}

// markdownHeadingOverCapBody is case 3: a text/markdown body whose matched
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
	// cut. Measured on the branch, this already holds: content
	// "… 1 sections omitted (92 chars)\n" (chars 32).
	// Case 3: the composition of the already-pinned --section rules. The
	// matched section's heading line alone exceeds the cap, so the section
	// drops whole: sections is empty, content is marker-only and counts the
	// dropped chunk's 92 chars, truncated is true, and the heading is never
	// cut. The shared budget charges this markdown page's two-entry outline
	// (132 runes) and the matched section entry (119) first (measured, probe
	// 0223): 40 + 132 + 119 leaves the content its 40.
	doc, err := read.ExtractView("http://example.org/md-heading-over-cap", pageResult(markdownHeadingOverCapBody, "text/markdown; charset=utf-8"), read.View{Kind: read.ViewSection, Sections: []string{markdownHeadingOverCapID}}, 291)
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
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want the body's three ATX headings %v: a sniffed text/plain body carries the markdown section model", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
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

	// --for answers from the same section model, its passage reported under
	// the section entry it sits in.
	forDoc, err := read.ExtractView("http://example.org/notes.md", pageResult(githubRawMarkdownBody, "text/plain; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "measurement table"}, 0)
	if err != nil {
		t.Fatalf("a sniffed text/plain body must answer --for: %v", err)
	}
	if len(forDoc.Sections) != 1 || forDoc.Sections[0] != want[2] {
		t.Fatalf("sections %v, want the matched passage's publishing-the-notes parent entry", forDoc.Sections)
	}
	if forDoc.Content != githubRawPublishingChunk+"\n" {
		t.Fatalf("content %q, want the passage carrying its heading line %q", forDoc.Content, githubRawPublishingChunk+"\n")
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: prose with one leading \"# \" line and no fence is not markdown", doc.Outline)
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
			if len(doc.Outline) != len(want) {
				t.Fatalf("outline %v, want the two ATX headings %v with their UTF-8 titles", doc.Outline, want)
			}
			for i := range want {
				if doc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
				}
			}
			checkBodyVerbatim(t, doc, markdownMetaCharsetBody)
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: JSON feeds no headings into the section model", doc.Outline)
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
			if len(doc.Outline) != len(tc.wantOutline) {
				t.Fatalf("outline %v, want %v", doc.Outline, tc.wantOutline)
			}
			for i := range tc.wantOutline {
				if doc.Outline[i] != tc.wantOutline[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], tc.wantOutline[i])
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: single-line prose carries no heading", doc.Outline)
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
			if len(doc.Outline) != len(want) {
				t.Fatalf("outline %v, want both headings %v: a stripped BOM leaves the first section in place", doc.Outline, want)
			}
			for i := range want {
				if doc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v: the section's chars count the chunk without the BOM", i, doc.Outline[i], want[i])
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
	if len(doc.Outline) != len(wantOutline) {
		t.Fatalf("outline %v, want the page's two h2 sections %v", doc.Outline, wantOutline)
	}
	for i := range wantOutline {
		if doc.Outline[i] != wantOutline[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], wantOutline[i])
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
	if len(doc.Outline) != len(wantOutline) {
		t.Fatalf("outline %v, want the page's two h2 sections %v", doc.Outline, wantOutline)
	}
	for i := range wantOutline {
		if doc.Outline[i] != wantOutline[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], wantOutline[i])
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
	if len(doc.Outline) != 2 || doc.Outline[0].ID != "service" || doc.Outline[1].ID != "usage" {
		t.Fatalf("outline %v, want the page parsed into its two sections", doc.Outline)
	}
	for i := range absent.Outline {
		if i >= len(doc.Outline) || doc.Outline[i] != absent.Outline[i] {
			t.Fatalf("outline[%d] drifted from the HTML pipeline's %+v", i, absent.Outline[i])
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a code span is not a fence, so the body is not markdown", doc.Outline)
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a \"#\" line inside a fence is not a heading", doc.Outline)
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: single-line prose carries no heading", doc.Outline)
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
			if len(doc.Outline) != len(want) {
				t.Fatalf("outline %v, want both headings %v: the sniff covers the case-folded and the x-plain type", doc.Outline, want)
			}
			for i := range want {
				if doc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
				}
			}
			checkBodyVerbatim(t, doc, plainTwoHeadingBody)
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a backtick run does not close a tilde fence, so no heading survives outside it", doc.Outline)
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a shorter run does not close the four-backtick fence, so no heading survives outside it", doc.Outline)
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a four-space line is no closer, so \"# B\" stays fenced", doc.Outline)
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: the plain-prose body carries no heading", doc.Outline)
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
		check func(t *testing.T, doc *read.Document)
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
			check: func(t *testing.T, doc *read.Document) {
				if len(doc.Outline) != len(wrappedHeadings) {
					t.Fatalf("outline %+v, want the %d wrapped headings: the wrapper div must be unwrapped before readability, or the headings die with it", doc.Outline, len(wrappedHeadings))
				}
				for i, want := range wrappedHeadings {
					s := doc.Outline[i]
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
			check: func(t *testing.T, doc *read.Document) {
				wantOutline := []read.Section{
					{ID: "loading-the-configuration", Level: 2, Title: "Loading the configuration", Chars: 253},
					{ID: "setting-the-environment", Level: 2, Title: "Setting the environment", Chars: 242},
					{ID: "restarting-the-daemon", Level: 2, Title: "Restarting the daemon", Chars: 390},
				}
				if len(doc.Outline) != len(wantOutline) {
					t.Fatalf("outline %+v, want today's %d entries unchanged", doc.Outline, len(wantOutline))
				}
				for i, want := range wantOutline {
					if doc.Outline[i] != want {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged", i, doc.Outline[i], want)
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
			check: func(t *testing.T, doc *read.Document) {
				wantOutline := []read.Section{
					{ID: "loading-the-configuration", Level: 2, Title: "Loading the configuration", Chars: 469},
					{ID: "restarting-the-daemon", Level: 2, Title: "Restarting the daemon", Chars: 390},
				}
				if len(doc.Outline) != len(wantOutline) {
					t.Fatalf("outline %+v, want today's %d entries unchanged", doc.Outline, len(wantOutline))
				}
				for i, want := range wantOutline {
					if doc.Outline[i] != want {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged", i, doc.Outline[i], want)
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
			check: func(t *testing.T, doc *read.Document) {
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
			check: func(t *testing.T, doc *read.Document) {
				if len(doc.Outline) != 1 {
					t.Fatalf("outline %+v, want the one setup heading: the outer wrapper must be unwrapped after the inner splice, or the heading dies with it", doc.Outline)
				}
				s := doc.Outline[0]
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
			check: func(t *testing.T, doc *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 648}}
				if len(doc.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", doc.Outline, len(want))
				}
				for i, w := range want {
					if doc.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: the section and the div must both be spliced, not dropped with the heading", i, doc.Outline[i], w)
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
			check: func(t *testing.T, doc *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 648}}
				if len(doc.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", doc.Outline, len(want))
				}
				for i, w := range want {
					if doc.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: three levels of wrapper must unwrap through", i, doc.Outline[i], w)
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
			check: func(t *testing.T, doc *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 759}}
				if len(doc.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", doc.Outline, len(want))
				}
				for i, w := range want {
					if doc.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: the inner wrapper is spliced and the outer kept", i, doc.Outline[i], w)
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
			check: func(t *testing.T, doc *read.Document) {
				want := []read.Section{
					{ID: "setup", Level: 2, Title: "Setup", Chars: 8},
					{ID: "deep", Level: 3, Title: "Deep", Chars: 646},
				}
				if len(doc.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entries unchanged", doc.Outline, len(want))
				}
				for i, w := range want {
					if doc.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: the wrapper inside the moved anchor is spliced too", i, doc.Outline[i], w)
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
			check: func(t *testing.T, doc *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 648}}
				if len(doc.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", doc.Outline, len(want))
				}
				for i, w := range want {
					if doc.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: a comment between the heading and its anchor does not disqualify the wrapper", i, doc.Outline[i], w)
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
			check: func(t *testing.T, doc *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 636}}
				if len(doc.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", doc.Outline, len(want))
				}
				for i, w := range want {
					if doc.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: a direct text child keeps the div", i, doc.Outline[i], w)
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
			check: func(t *testing.T, doc *read.Document) {
				want := []read.Section{{ID: "setup", Level: 2, Title: "Setup", Chars: 636}}
				if len(doc.Outline) != len(want) {
					t.Fatalf("outline %+v, want today's %d entry unchanged", doc.Outline, len(want))
				}
				for i, w := range want {
					if doc.Outline[i] != w {
						t.Fatalf("outline[%d] is %+v, want today's %+v unchanged: a section with one heading and no anchor is a wrapper", i, doc.Outline[i], w)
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
			check: func(t *testing.T, doc *read.Document) {
				if len(doc.Outline) != 0 {
					t.Fatalf("outline %+v, want today's empty outline: a div carrying a ul is not a wrapper, and readability drops it with its heading", doc.Outline)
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
			tc.check(t, doc)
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

// --- 0201: GFM tables and row chunking (DESIGN §7 extraction notes,
// DECISIONS 2026-11-27 row 41, defect D6) ---
//
// The article converter renders tables through the stock plugin/table of the
// html-to-markdown module at CellPaddingBehaviorMinimal, and --for treats
// every row line of a table block as its own split unit, packed greedily
// under passageRunes (900) and never cut mid-line. Every fixture below was
// measured through the real pipeline; the pre-fix measurement is recorded on
// the fixture, and the expected GFM shape is the stock plugin's
// minimal-padding render of the same readability article.

// tableContentLines returns the content's GFM table lines: the lines whose
// first non-space character is a pipe, which is the row-block shape the
// --for splitter sees.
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

// tableLongRowsPage is the layout shape with eight long body rows, so the
// rows cannot pack into one 900-rune passage. Measured through today's
// pipeline: content 1600 runes, the table one 1399-rune line; --for returns
// three passages of 1411, 89 and 119 runes. The cells carry commas on
// purpose: measured with shorter comma-less cells, readability promotes the
// intro paragraph, renames the table to a div and the plugin never sees it
// (a table that is only a sibling of the top candidate is renamed). With
// the stock plugin at minimal padding this fixture's article measures 1705
// runes in 10 table lines (empty header row, delimiter row, eight 184-rune
// rows), and row packing measures two passages of 884 and 817 runes, all
// eight rows whole.
func tableLongRowsPage() string {
	var b strings.Builder
	b.WriteString(`<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Ticket Queue Shapes</title></head>
<body><article>
<h2>Entries</h2>
<p>Each widget row below lists one queue entry with its owner, its state and the note the operator left on it.</p>
<table>
`)
	for i := 1; i <= 8; i++ {
		fmt.Fprintf(&b, "<tr><td>widget entry %02d</td><td>owner team %d keeps the widget moving, reviews it carefully, and files the note</td><td>the widget note records day %02d of the run, the hours it took, and the checks made</td></tr>\n", i, i, i)
	}
	b.WriteString(`</table>
<p>The queue drains overnight and the widget totals are published every morning.</p>
</article></body></html>`)
	return b.String()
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

// TestExtractTableForRowsChunked pins case 2: --for on the same layout shape
// with eight long rows returns row-group passages, each at most passageRunes
// (900), never the whole table as one passage and never a row cut mid-line.
func TestExtractTableForRowsChunked(t *testing.T) {
	doc := forView(t, tableLongRowsPage(), "widget", 0)

	if len(doc.Sections) < 2 {
		t.Fatalf("--for returned %d passage(s) for the eight-row table page, want several row-group passages, never the whole page as one", len(doc.Sections))
	}
	for i, s := range doc.Sections {
		if s.Chars > 900 {
			t.Fatalf("passage %d is %d runes, want it packed under the 900-rune passage cap: today the whole table is one split unit", i, s.Chars)
		}
	}
	// Every row is its own split unit: all eight row lines survive whole,
	// each opening and closing on a pipe.
	for i := 1; i <= 8; i++ {
		cell := fmt.Sprintf("widget entry %02d", i)
		line, ok := tableContentLine(doc.Content, cell)
		if !ok {
			t.Fatalf("content %s carries no whole table line with %q: a row is never split mid-line", shortContent(doc.Content), cell)
		}
		if !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") {
			t.Fatalf("row line %q, want it whole, opening and closing on a pipe", line)
		}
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

// --- 0202: a four-backtick fence is one --for split unit (rank.go's
// splitParagraphs counts fence runs by length, the way the strip does) ---
//
// A block opened by ```` closes only on a run at least as long, so its inner
// ``` line and the blank line after it are content, never paragraph
// boundaries. The fixture is one heading-less chunk (a heading is carried by
// every passage its section starts) whose code renders clean as a
// four-backtick fence, measured 1548 runes, and whose trailing paragraph
// carries the query term as well as the fence's second half does. Measured
// pre-fix: --for returns one 806-rune passage,
// "sentinelword SECONDHALF ...\n````\n\nThe trailing prose ...", which opens
// on the fence's inner tail with only the closing delimiter line left.
func TestExtractForFourBacktickFenceAtomic(t *testing.T) {
	first := "FIRSTHALF " + strings.Repeat("aaa ", 180)
	second := "sentinelword SECONDHALF " + strings.Repeat("bbb ", 180)
	trailing := "The trailing prose mentions sentinelword once, briefly."
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Fence Sample</title></head><body><article>\n" +
		"<pre><code>" + first + "\n```\n\n" + second + "\n</code></pre>\n" +
		"<p>" + trailing + "</p>\n" +
		"</article></body></html>"

	doc := forView(t, page, "sentinelword", 0)

	// A passage never opens mid-fence: today the split at the inner ``` and
	// the blank line returns a passage whose first line is the fence's inner
	// tail, with no opening delimiter above it.
	firstLine := strings.SplitN(doc.Content, "\n", 2)[0]
	if strings.HasPrefix(firstLine, "FIRSTHALF ") || strings.HasPrefix(firstLine, "sentinelword SECONDHALF ") {
		t.Fatalf("the result opens on the fence-body line %s, want the fence's opening delimiter first: today the four-backtick block is split at its inner ``` and its blank line", shortContent(firstLine))
	}

	// The fence stays one unit even over the 900-rune cap: its opening and
	// closing delimiter lines, the inert inner ``` line and both halves.
	if !strings.Contains(doc.Content, "````\nFIRSTHALF ") {
		t.Fatalf("content %s carries no opening ```` line on the fence body, want the block whole: today the passage keeps only the closing fence and the inner tail", shortContent(doc.Content))
	}
	if got := strings.Count(doc.Content, "````"); got != 2 {
		t.Fatalf("content %s carries %d four-backtick delimiter lines, want the opening and the closing one", shortContent(doc.Content), got)
	}
	if !strings.Contains(doc.Content, "```\n\nsentinelword SECONDHALF ") {
		t.Fatalf("content %s, want the inner ``` line, the blank line and the tail inside the same passage: the inner run is inert, not a close", shortContent(doc.Content))
	}
	if got := strings.Count(doc.Content, "```"); got != 3 {
		t.Fatalf("content %s carries %d backtick runs, want the measured three: the opening ````, the inner ``` and the closing ````", shortContent(doc.Content), got)
	}

	// The trailing paragraph is its own passage, never packed with the fence:
	// two passages, the short paragraph and the over-cap fence.
	if len(doc.Sections) != 2 {
		t.Fatalf("--for returned %d passage(s), want the fence and the trailing paragraph as two: today the paragraph is packed after the fence's inner tail", len(doc.Sections))
	}
	small, large := doc.Sections[0].Chars, doc.Sections[1].Chars
	if small > large {
		small, large = large, small
	}
	if want := len([]rune(trailing)); small != want {
		t.Fatalf("the shorter passage is %d runes, want the trailing paragraph's measured %d alone: it stays separate from the fence", small, want)
	}
	if large <= 900 {
		t.Fatalf("the fence passage is %d runes, want the whole fence in one passage even over the 900-rune cap: a fence is atomic", large)
	}
}

// --- 0205: the fence check is ordered before the row rule (0204-reviewer
// finding) - a pipe line inside a fenced block is content, never a row ---
//
// splitParagraphs tracks a fence before it tests the row shape, so the row
// rule can never open or close a fence and a `| a | b |` line inside one is
// body text. Measured through today's pipeline: the article is one section,
// its fence block 932 runes (over the 900-rune cap, so without the fence
// rule its twelve row units would pack into several passages and no passage
// would carry both delimiter lines), and --for returns two passages of 954
// (heading line plus the whole block) and 101 (heading line plus the
// trailing paragraph), 1058 runes joined.
func TestExtractForPipeRowsInsideFence(t *testing.T) {
	var fence strings.Builder
	for i := 1; i <= 12; i++ {
		if i == 7 {
			fence.WriteString("\n") // the blank line among the pipe lines
		}
		fmt.Fprintf(&fence, "| widget row %02d | the sentinelword note records day %02d and the checks made |\n", i, i)
	}
	trailing := "The trailing prose mentions sentinelword once, briefly, and closes the section."
	page := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><title>Fence Sample Policy</title></head><body><article>\n" +
		"<h2>Pipe Rows In Code</h2>\n" +
		"<pre><code>" + fence.String() + "</code></pre>\n" +
		"<p>" + trailing + "</p>\n" +
		"</article></body></html>"

	doc := forView(t, page, "sentinelword", 0)

	// The whole fence is one unit: the opening delimiter line, then the
	// first pipe line, the last pipe line, then the closing delimiter.
	if !strings.Contains(doc.Content, "\n```\n| widget row 01 | the sentinelword note records day 01 and the checks made |\n") {
		t.Fatalf("content %s carries no opening delimiter line on the first pipe line, want the fence whole: a pipe line inside a fence must never be split out as a row unit", shortContent(doc.Content))
	}
	if !strings.Contains(doc.Content, "| widget row 12 | the sentinelword note records day 12 and the checks made |\n```\n") {
		t.Fatalf("content %s carries no closing delimiter line after the last pipe line, want the fence whole: the closing delimiter and the body stay in one passage", shortContent(doc.Content))
	}
	if got := strings.Count(doc.Content, "```"); got != 2 {
		t.Fatalf("content %s carries %d delimiter lines, want the opening and the closing one only: a row line never opens or closes a fence", shortContent(doc.Content), got)
	}

	// The blank line among the pipe lines is content, inside the same block.
	if !strings.Contains(doc.Content, "| widget row 06 | the sentinelword note records day 06 and the checks made |\n\n| widget row 07 |") {
		t.Fatalf("content %s carries no blank line between the sixth and seventh pipe lines: inside a fence the blank line is content, never a paragraph boundary", shortContent(doc.Content))
	}

	// Every pipe line survives whole, exactly once: none is returned as a row
	// unit, and none is cut mid-line.
	for i := 1; i <= 12; i++ {
		want := fmt.Sprintf("| widget row %02d | the sentinelword note records day %02d and the checks made |", i, i)
		if got := strings.Count(doc.Content, want); got != 1 {
			t.Fatalf("content %s carries the pipe line %q %d times, want it once and whole inside the fence", shortContent(doc.Content), want, got)
		}
	}

	// No pipe line sits outside a fence: scan the lines with the fence state,
	// so a pipe line split out as a row unit shows up as a pipe outside.
	inside := false
	pipeLines := 0
	for _, line := range strings.Split(doc.Content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inside = !inside
			continue
		}
		if !strings.HasPrefix(trimmed, "|") {
			continue
		}
		pipeLines++
		if !inside {
			t.Fatalf("content %s carries the pipe line %q outside the fence, want it as body content: a pipe line inside a fence is never returned as a row unit", shortContent(doc.Content), line)
		}
	}
	if pipeLines != 12 {
		t.Fatalf("content %s carries %d pipe lines, want all twelve inside the fence", shortContent(doc.Content), pipeLines)
	}

	// No passage opens on a pipe line or carries one as its first line: a
	// section passage opens with its heading line, then a paragraph or the
	// fence's opening delimiter, never a row line.
	if firstLine := strings.SplitN(doc.Content, "\n", 2)[0]; strings.HasPrefix(strings.TrimSpace(firstLine), "|") {
		t.Fatalf("the result opens on the pipe line %s, want a passage opening on its heading line or a delimiter: a row line never starts a passage", shortContent(firstLine))
	}
	if strings.Contains(doc.Content, "## Pipe Rows In Code\n\n|") {
		t.Fatalf("content %s carries a passage whose first body line is a pipe line, want the heading line followed by prose or the fence's opening delimiter", shortContent(doc.Content))
	}

	// The trailing paragraph is its own passage: two passages, the whole
	// 932-rune fence with its heading line as the oversize one and the
	// heading line plus the trailing prose as the short one.
	if len(doc.Sections) != 2 {
		t.Fatalf("--for returned %d passage(s), want the fence and the trailing paragraph as two", len(doc.Sections))
	}
	if got := len([]rune(doc.Content)); got != 1058 {
		t.Fatalf("chars %d, want the measured 1058 for the two passages joined", got)
	}
	small, large := doc.Sections[0].Chars, doc.Sections[1].Chars
	if small > large {
		small, large = large, small
	}
	if small != 101 {
		t.Fatalf("the shorter passage is %d runes, want the measured 101: the heading line plus the 79-rune trailing paragraph alone", small)
	}
	if large != 954 {
		t.Fatalf("the fence passage is %d runes, want the measured 954: the heading line, the two delimiter lines, all twelve pipe lines and the blank line as one unit", large)
	}
	if large <= 900 {
		t.Fatalf("the fence passage is %d runes, want the whole fence in one passage even over the 900-rune cap: a fence is atomic", large)
	}
	if !strings.HasSuffix(doc.Content, "\n\n## Pipe Rows In Code\n\n"+trailing+"\n") {
		t.Fatalf("content %s does not close with the trailing paragraph as its own passage: want the measured heading line plus the paragraph, packed with no fence body", shortContent(doc.Content))
	}
}

// --- M9 task 1 (job 0223): the shared output budget ---
//
// The cap bounds the whole returned payload (DESIGN §7, 2026-11-28) and the
// allocation is navigation-first: the outline draws first, entries weighed by
// their own serialized runes (id, title, level, chars), then the view's
// sections metadata entries, then the main field from the remainder. Every
// pre-budget figure below was measured on the untouched tree; every
// post-budget figure is the contract's formula applied to that same
// measurement (probe 0223).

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

func TestExtractOutlineViewSharedBudgetAllEntries(t *testing.T) {
	// Case 3: --outline's payload is the outline alone, so it draws the
	// whole cap. The 60 entries weigh 2052 runes in all (measured, probe
	// 0223), far under the 20000 default: every entry stays and nothing is
	// dropped or cut. Before the shared budget the cap charged each entry's
	// referenced body chars instead, so the same page at the same cap kept 5
	// of 60 with "… 55 sections omitted (207929 chars)" (measured).
	doc := outlineView(t, asyncioPage(), 20000)

	if len(doc.Outline) != 60 {
		t.Fatalf("outline has %d entries, want all 60 under the shared budget", len(doc.Outline))
	}
	if doc.Truncated {
		t.Fatal("2052 runes of entries fit a 20000-char cap: nothing was dropped or cut")
	}
	if doc.Content != "" {
		t.Fatalf("content %q, want empty: the whole outline fit, so no marker", doc.Content)
	}
	if doc.Chars != 0 {
		t.Fatalf("chars %d, want 0: the content is empty", doc.Chars)
	}
	if got := outlineWeightSum(doc.Outline); got != asyncioOutlineWeight {
		t.Fatalf("the outline weighs %d runes, want the measured %d", got, asyncioOutlineWeight)
	}
	if doc.Outline[0].ID != "coroutines" || doc.Outline[59].ID != "performance-notes" {
		t.Fatalf("outline runs %q..%q, want the document order coroutines..performance-notes", doc.Outline[0].ID, doc.Outline[59].ID)
	}
}

func TestExtractOutlineViewSharedBudgetTrailingDrop(t *testing.T) {
	// Case 4: --outline at 1000 keeps every entry that fits by the weight
	// formula and drops whole trailing entries: 30 entries weigh 976 and
	// fit, the remaining 30 weigh 1076 and are counted (measured, probe
	// 0223). A document with headings never returns an empty outline without
	// a marker.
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
	if doc.Content != "… 30 outline entries omitted (1076 chars)\n" {
		t.Fatalf("content %q, want the exact outline-entry marker over the dropped 30", doc.Content)
	}
	if doc.Chars != len([]rune(doc.Content)) {
		t.Fatalf("chars %d, want the marker's own rune count: chars measures content alone", doc.Chars)
	}
}

func TestExtractDefaultViewAsyncioOutlineCharged(t *testing.T) {
	// Case 5: the default view charges the 60-entry outline before the
	// content, leaving a 20000 - 2052 = 17948 remainder. Four sections
	// joined are 15130 runes and fit; the fifth (18915) does not, so the
	// trailing 56 drop whole and are counted (211712 runes). Before the
	// shared budget the outline rode free and the same cap kept five
	// sections (chars 18954, measured) - Task Cancellation was returned.
	doc, err := read.Extract("http://example.org/asyncio", pageResult(asyncioPage(), "text/html; charset=utf-8"), 20000)
	if err != nil {
		t.Fatalf("the asyncio-shaped page must extract: %v", err)
	}
	if len(doc.Outline) != 60 {
		t.Fatalf("outline has %d entries, want all 60: the outline fits", len(doc.Outline))
	}
	if strings.Contains(doc.Content, "outline entries omitted") {
		t.Fatalf("content %s carries an outline marker: the whole outline fits", shortContent(doc.Content))
	}
	for _, kept := range []string{"## Coroutines", "## Awaitables", "## Running an asyncio Program", "## Creating Tasks"} {
		if !strings.Contains(doc.Content, kept) {
			t.Fatalf("content %s must keep %q: four sections fit the remainder", shortContent(doc.Content), kept)
		}
	}
	if strings.Contains(doc.Content, "## Task Cancellation") {
		t.Fatalf("content %s keeps the fifth section: the outline charge leaves the content its 17948, not the whole cap", shortContent(doc.Content))
	}
	if !strings.Contains(doc.Content, "… 56 sections omitted (211712 chars)") {
		t.Fatalf("content %s, want the marker counting the 56 dropped sections", shortContent(doc.Content))
	}
	if !doc.Truncated {
		t.Fatal("sections were dropped; truncated must be true")
	}
	checkCapBound(t, doc, 20000)
	// The remainder is drawn, not left idle: the cascade idles at most one
	// whole section of the credited budget.
	if floor := 20000 - asyncioOutlineWeight - asyncioWidestSection; doc.Chars < floor {
		t.Fatalf("chars %d, want at least %d: content must take the remainder after the outline", doc.Chars, floor)
	}
}

func TestExtractDefaultViewFarmCapOne(t *testing.T) {
	// Case 2: the default view on the 5000-heading fixture at cap 1. The
	// outline weighs 62786 runes (measured, probe 0223), so no entry fits
	// and all 5000 drop to the outline marker; the content cascade, left
	// with nothing, drops all 5000 sections (357786 chunk runes, measured)
	// and reports that in the same content.
	doc, err := read.Extract("http://example.org/farm", pageResult(bigPage(5000, 60), "text/html; charset=utf-8"), 1)
	if err != nil {
		t.Fatalf("an over-cap heading farm must extract: %v", err)
	}
	if len(doc.Outline) != 0 {
		t.Fatalf("outline has %d entries, want every entry dropped under a 1-char cap", len(doc.Outline))
	}
	if !doc.Truncated {
		t.Fatal("both the outline and the content dropped; truncated must be true")
	}
	if !strings.Contains(doc.Content, "… 5000 sections omitted (357786 chars)") {
		t.Fatalf("content %s, want the content-side marker counting all 5000 dropped sections", shortContent(doc.Content))
	}
	// The outline's own marker is the field marker: appended after the
	// cascade's content, never in place of it.
	if !strings.HasSuffix(doc.Content, "… 5000 outline entries omitted (62786 chars)\n") {
		t.Fatalf("content %s, want the outline-entry marker appended after the cascade marker", shortContent(doc.Content))
	}
	if doc.Chars < 60 || doc.Chars > 200 {
		t.Fatalf("chars %d, want just the two marker lines: nothing else fits a 1-char cap", doc.Chars)
	}
}

func TestExtractDefaultViewHeadingFarmPressure(t *testing.T) {
	// Case 6: the outline alone over the cap. At 500 the 62786-rune outline
	// fits 57 entries (495) and drops the trailing 4943 (62291 runes); the
	// 5-rune remainder admits only the first section's heading line, so the
	// content reports both omissions and carries no section body.
	doc, err := read.Extract("http://example.org/farm", pageResult(bigPage(5000, 60), "text/html; charset=utf-8"), 500)
	if err != nil {
		t.Fatalf("an over-cap heading farm must extract: %v", err)
	}
	if len(doc.Outline) != 57 {
		t.Fatalf("outline has %d entries, want the 57 the weight formula fits in 500", len(doc.Outline))
	}
	if !doc.Truncated {
		t.Fatal("entries were dropped from the outline; truncated must be true")
	}
	if !strings.Contains(doc.Content, "… 4943 outline entries omitted (62291 chars)") {
		t.Fatalf("content %s, want the outline-entry marker counting the trailing 4943", shortContent(doc.Content))
	}
	if !strings.Contains(doc.Content, "## S1") {
		t.Fatalf("content %s, want the first section's heading line: it is the only thing the 5-rune remainder fits", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "end1") {
		t.Fatalf("content %s carries a section body: the remainder is 5 runes", shortContent(doc.Content))
	}
	m := markerMatch(t, reItemsMarker, doc.Content, "content-side sections marker")
	if m[2] != "sections" {
		t.Fatalf("the first marker is over %q, want the content-side sections marker before the field marker", m[2])
	}
	if doc.Chars > 700 {
		t.Fatalf("chars %d, want a bounded payload: the cap is 500 plus the markers", doc.Chars)
	}
}

func TestExtractLinksViewRemainderAfterOutline(t *testing.T) {
	// Case 7: --links takes the remainder after the outline.
	// longTextLinkPage's one entry weighs 18 runes and its link 83 (60 text
	// runes over the 23-rune url), both measured (probe 0223). At 18 + 83 =
	// 101 the link is whole and unmarked; at 100 the remainder is one rune
	// short, so the single link is cut within it - its text loses exactly
	// the last rune, the URL stays whole.
	all := linksView(t, longTextLinkPage(), 101)
	if len(all.Links) != 1 || all.Links[0].URL != "http://example.org/kept" {
		t.Fatalf("links %v, want the one link kept whole at the measured 101-char remainder boundary", all.Links)
	}
	if all.Links[0].Text != strings.Repeat("x", 60) {
		t.Fatalf("text %q, want all 60 text runes: the whole 83-rune entry fits the remainder", all.Links[0].Text)
	}
	if all.Truncated || all.Content != "" {
		t.Fatalf("truncated %v, content %q: the entry lands exactly on the remainder, nothing was dropped or cut", all.Truncated, all.Content)
	}

	cut := linksView(t, longTextLinkPage(), 100)
	if len(cut.Links) != 1 || cut.Links[0].URL != "http://example.org/kept" {
		t.Fatalf("links %v, want the one link cut within the remainder with its URL intact", cut.Links)
	}
	if cut.Links[0].Text != strings.Repeat("x", 59) {
		t.Fatalf("text %q, want the first 59 of the 60 text runes: one over the remainder cuts one rune", cut.Links[0].Text)
	}
	if cut.Content != "… 1 chars omitted\n" {
		t.Fatalf("content %q, want the tail-cut marker counting the one cut rune", cut.Content)
	}
	if !cut.Truncated {
		t.Fatal("the link was cut; truncated must be true")
	}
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

func TestExtractLinksViewZeroRemainderNoPhantomEntry(t *testing.T) {
	// Reviewer 0225 finding: the zero-remainder phantom link. The two-heading
	// page's outline weighs 34 runes (entries 15 and 19) and its one link 33
	// (7-rune text over the 26-rune url), both measured (probe 0226). At cap
	// 15 the first entry exactly fills the cap, the second drops whole with
	// its outline marker, and the links draw gets remainder 0. Nothing was
	// produced, so the honest payload is an empty links array - no phantom
	// empty text+url entry - with the whole-links marker counting the 33
	// dropped runes. Both fragments are asserted by containment: the
	// emission order between a field marker and a nothing-produced main
	// field is not contract-pinned.
	doc := linksView(t, zeroRemainderPage(), 15)

	if len(doc.Outline) != 1 || doc.Outline[0].ID != "cutoff" {
		t.Fatalf("outline %v, want only the cutoff entry: its 15 runes exactly fill the cap", doc.Outline)
	}
	if got := outlineWeight(doc.Outline[0]); got != 15 {
		t.Fatalf("the kept entry weighs %d runes, want the measured 15", got)
	}
	if doc.Links == nil {
		t.Fatal("links is null, want an empty array: nothing fit the zero remainder")
	}
	if len(doc.Links) != 0 {
		t.Fatalf("links %v, want an empty array: the zero remainder produces no link, not a phantom empty text+url entry", doc.Links)
	}
	if !strings.Contains(doc.Content, "… 1 outline entries omitted (19 chars)") {
		t.Fatalf("content %s, want the outline-entry marker counting the dropped second entry's 19 runes", shortContent(doc.Content))
	}
	if !strings.Contains(doc.Content, "… 1 links omitted (33 chars)") {
		t.Fatalf("content %s, want the whole-links marker counting the dropped 33 runes", shortContent(doc.Content))
	}
	if !doc.Truncated {
		t.Fatal("the second entry and the link dropped; truncated must be true")
	}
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

func TestExtractLinksViewZeroRemainderNothingToDrop(t *testing.T) {
	// Reviewer 0228 uncovered case 4: the silent zero remainder. The page has
	// headings and no anchors, so its outline weighs 34 runes (15 + 19) and
	// its link list is empty, all measured (probe 0229). At cap 34 the
	// outline draws whole and leaves a zero remainder with nothing to drop:
	// the len(links) < len(ex.links) guard keeps the zero path silent, so
	// links is an empty non-nil array, no links-omitted marker is emitted,
	// content is empty and nothing is truncated. At 33 the second entry drops
	// and its outline marker is emitted (measured, probe 0229): 34 is the
	// boundary this pin sits on.
	doc := linksView(t, noAnchorRemainderPage(), 34)

	if len(doc.Outline) != 2 || doc.Outline[0].ID != "cutoff" || doc.Outline[1].ID != "trailing" {
		t.Fatalf("outline %v, want both entries cutoff and trailing: the 34-rune outline exactly fills the cap", doc.Outline)
	}
	if got := outlineWeightSum(doc.Outline); got != 34 {
		t.Fatalf("the outline weighs %d runes, want the measured 34 (entries 15 and 19)", got)
	}
	if strings.Contains(doc.Content, "outline entries omitted") {
		t.Fatalf("content %s carries an outline marker: the whole outline fit the cap", shortContent(doc.Content))
	}
	if doc.Links == nil {
		t.Fatal("links is null, want an empty array: the page has no anchors, so there is nothing to drop")
	}
	if len(doc.Links) != 0 {
		t.Fatalf("links %v, want an empty array: the page has no anchors", doc.Links)
	}
	if doc.Content != "" {
		t.Fatalf("content %q, want empty: nothing drew over the cap, so no marker anywhere", doc.Content)
	}
	if doc.Chars != 0 {
		t.Fatalf("chars %d, want 0: the content is empty", doc.Chars)
	}
	if doc.Truncated {
		t.Fatal("nothing was dropped and nothing was cut; truncated must be false")
	}
}

func TestExtractSectionViewEntryMarkerOnly(t *testing.T) {
	// Reviewer 0225 uncovered #3: the matched section's sections-metadata
	// entry alone over the post-outline remainder. sectionPage's six-entry
	// outline weighs 132 runes and the service entry 17 - id "service" 7,
	// title "Service" 7, the level digit 1 and the 2 digits of its 90
	// chars - both measured (probe 0226). At 132 + 17 - 1 = 148 the outline
	// draws whole and the 16-rune remainder cannot hold the entry: the entry
	// draw drops it whole and reports the section-entries marker, and the
	// candidate list the content cascade would take is empty, so no chunk is
	// emitted and sections is empty.
	doc := sectionView(t, sectionPage, []string{"service"}, 148)

	if len(doc.Outline) != 6 {
		t.Fatalf("outline has %d entries, want all 6: the 132-rune outline fits 148", len(doc.Outline))
	}
	if got := outlineWeightSum(doc.Outline); got != 132 {
		t.Fatalf("the outline weighs %d runes, want the measured 132", got)
	}
	if len(doc.Sections) != 0 {
		t.Fatalf("sections %v, want empty: the entry itself does not fit the remainder", doc.Sections)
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
}

func TestExtractForViewEntryDrawEmptyPath(t *testing.T) {
	// Reviewer 0225 uncovered #5: the for view's entry draw empty path.
	// forTiesPage's three-entry outline weighs 41 runes and the two tied
	// passage entries weigh 13 (first) and 15 (second) - their own ids and
	// titles plus the 2 digits of the 68-rune passage chars - both measured
	// (probe 0226). At 41 + 13 - 1 = 53 the outline draws whole and the
	// 12-rune remainder fits neither entry: both drop whole and are counted,
	// the passages their entries addressed never reach the cascade, so no
	// passage text is emitted. The query ranked (no no_match); the budget
	// dropped the passage.
	doc := forView(t, forTiesPage, "alpha", 53)

	if len(doc.Outline) != 3 {
		t.Fatalf("outline has %d entries, want all 3: the 41-rune outline fits 53", len(doc.Outline))
	}
	if got := outlineWeightSum(doc.Outline); got != 41 {
		t.Fatalf("the outline weighs %d runes, want the measured 41", got)
	}
	if got := outlineWeightSum(doc.Outline[:2]); got != 28 {
		t.Fatalf("the two ranked passages' parent entries weigh %d runes, want the measured 28", got)
	}
	if len(doc.Sections) != 0 {
		t.Fatalf("sections %v, want empty: no parent entry fits the remainder", doc.Sections)
	}
	if doc.Content != "… 2 section entries omitted (28 chars)\n" {
		t.Fatalf("content %s, want exactly the section-entries marker over the two dropped entries", shortContent(doc.Content))
	}
	if strings.Contains(doc.Content, "Alpha") {
		t.Fatalf("content %s carries passage text: the entry draw dropped the passage before the cascade", shortContent(doc.Content))
	}
	if doc.Chars != len([]rune(doc.Content)) {
		t.Fatalf("chars %d, want the marker's own rune count: chars measures content alone", doc.Chars)
	}
	if !doc.Truncated {
		t.Fatal("the ranked passage was dropped by the budget; truncated must be true")
	}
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
	// entries, and the block is intact in content. Measured on the untouched
	// tree, the block renders as four backticks and its heading-shaped line
	// becomes the selectable entry fake-heading-inside-code (the multi.json
	// fence fixture's precedent) - case 1's red, on the outline.
	doc, err := read.Extract("http://example.org/page", pageResult(fencePage, "text/html; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a page with a fenced code block must extract: %v", err)
	}
	want := []read.Section{
		{ID: "before", Level: 2, Title: "Before", Chars: 162},
		{ID: "after", Level: 2, Title: "After", Chars: 92},
	}
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want exactly the two real headings %v: the fenced block's heading-shaped line is code", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
		}
	}
	for _, s := range doc.Outline {
		if s.ID == "fake-heading-inside-code" {
			t.Fatalf("outline %v carries the fake entry %q from inside the code block, want no entry for a fenced line", doc.Outline, s.ID)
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
			if len(doc.Outline) != len(want) {
				t.Fatalf("outline %v, want exactly the two real headings %v: the fenced block's heading-shaped line is code", doc.Outline, want)
			}
			for i := range want {
				if doc.Outline[i] != want[i] {
					t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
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
	doc, err := read.Extract("http://example.org/span", pageResult(spanMarkdownBody, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a markdown body opening with a code span must extract: %v", err)
	}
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
	want := []read.Section{
		{ID: "before", Level: 2, Title: "Before", Chars: 111},
		{ID: "after", Level: 2, Title: "After", Chars: 64},
	}
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want only the two real headings %v: four-space indentation is code, not a heading", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
		}
	}
	for _, s := range doc.Outline {
		if s.ID == "indented-code" {
			t.Fatalf("outline %v carries the indented line as the section %q, want no section for code", doc.Outline, s.ID)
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
	want := []read.Section{
		{ID: "section", Level: 2, Title: "Section", Chars: 60},
	}
	if len(doc.Outline) != len(want) {
		t.Fatalf("outline %v, want the one real heading %v", doc.Outline, want)
	}
	for i := range want {
		if doc.Outline[i] != want[i] {
			t.Fatalf("outline[%d] is %+v, want %+v", i, doc.Outline[i], want[i])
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
	// 20 000 entries in the outline. Measured on the untouched tree with a
	// 1 000 000-char cap (enough for the whole outline and the 599 999-rune
	// content): outline 20 000, entries {same 2 same 28}, {same-2 2 same 28},
	// {same-3 2 same 28} and {same-20000 2 same 28}, truncated false, 19.4 s.
	doc, err := read.Extract("http://example.org/farm", pageResult(duplicateFarmBody(), "text/markdown; charset=utf-8"), 1000000)
	if err != nil {
		t.Fatalf("a 20 000-heading body must extract: %v", err)
	}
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
			doc, err := read.Extract("http://example.org/crlf", pageResult(crlfFenceBody, contentType), 0)
			if err != nil {
				t.Fatalf("a CRLF %s body with a fenced block must extract: %v", contentType, err)
			}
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
			doc, err := read.Extract("http://example.org/crlf-mixed", pageResult(crlfOpenLFCloseBody, contentType), 0)
			if err != nil {
				t.Fatalf("a mixed CRLF/LF %s body with a fenced block must extract: %v", contentType, err)
			}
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
			doc, err := read.Extract("http://example.org/crlf-spaced-closer", pageResult(crlfSpacedCloserBody, contentType), 0)
			if err != nil {
				t.Fatalf("a %s body whose closer has spaces before its CR must extract: %v", contentType, err)
			}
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
			doc, err := read.Extract("http://example.org/crlf-text-tail", pageResult(crlfTextTailBody, contentType), 0)
			if err != nil {
				t.Fatalf("a %s body with text after a closer-shaped run must extract: %v", contentType, err)
			}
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
	doc, err := read.Extract("http://example.org/long-closer", pageResult(longCloserBody, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a markdown body whose fence closes on a longer run must extract: %v", err)
	}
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
	doc, err := read.Extract("http://example.org/indent-edges", pageResult(indentEdgesBody, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a markdown body with a three-space fence must extract: %v", err)
	}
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
	doc, err := read.Extract("http://example.org/cross-base", pageResult(crossBaseIDBody, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a markdown body with cross-base heading collisions must extract: %v", err)
	}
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
	doc, err := read.Extract("http://example.org/tab-fence", pageResult(tabFenceBody, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a markdown body with tab-indented fence lines must extract: %v", err)
	}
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: a body with no heading line has no entry", doc.Outline)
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: the body has no heading", doc.Outline)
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
	// Case 2: at the 1 500 000-char cap the outline keeps all 12 000
	// entries and the content keeps Topic 0 through Topic 10712, dropping
	// the trailing 1 287 sections whole (144 144 chars). Measured through
	// the real pipeline: chars 1 210 211 and truncated true.
	body := linearCapSectionsBody()
	doc, err := read.Extract("http://example.org/linear-cap-sections", pageResult(body, "text/markdown; charset=utf-8"), 1500000)
	if err != nil {
		t.Fatalf("a 12 000-section body must extract: %v", err)
	}
	if len(doc.Outline) != 12000 {
		t.Fatalf("outline has %d entries, want all 12 000", len(doc.Outline))
	}
	// The outline keeps every title, in document order, not just its count
	// and endpoints.
	wantTitles := make([]string, 12000)
	for i := range wantTitles {
		wantTitles[i] = fmt.Sprintf("Topic %d", i)
	}
	gotTitles := make([]string, len(doc.Outline))
	for i, s := range doc.Outline {
		gotTitles[i] = s.Title
	}
	if !slices.Equal(gotTitles, wantTitles) {
		for i := range wantTitles {
			if gotTitles[i] != wantTitles[i] {
				t.Fatalf("outline[%d] title %q, want %q: every outline title stays, in document order", i, gotTitles[i], wantTitles[i])
			}
		}
	}
	// The content keeps the whole ordered heading sequence Topic 0 through
	// Topic 10712, each section whole, and nothing after it.
	var gotHeadings []string
	for _, line := range strings.Split(doc.Content, "\n") {
		if strings.HasPrefix(line, "## Topic ") {
			gotHeadings = append(gotHeadings, line)
		}
	}
	wantHeadings := make([]string, 0, 10713)
	for i := 0; i <= 10712; i++ {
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
		t.Fatalf("content has %d section headings, want %d: Topic 10713 or later was kept", len(gotHeadings), len(wantHeadings))
	}
	const tail = "… 1287 sections omitted (144144 chars)\n"
	if !strings.HasSuffix(doc.Content, tail) {
		t.Fatalf("content %s, want the exact tail %q", shortContent(doc.Content), tail)
	}
	if doc.Chars != 1210211 {
		t.Fatalf("chars %d, want the measured 1 210 211", doc.Chars)
	}
	if !doc.Truncated {
		t.Fatal("sections were dropped; truncated must be true")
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
	// Four caps measured from the default pipeline with both outline
	// entries kept: the outline charges its 53 runes first, leaving the
	// body the balance. 409 = 53 + the 356-rune whole content (final LF
	// included); 408 is one under. 191 = 53 + the 138-rune
	// preamble-plus-heading-plus-first-paragraph inner width (final LF
	// excluded); 190 is one under that inner width.
	cases := []struct {
		name          string
		maxChars      int
		wantContent   string
		wantChars     int
		wantTruncated bool
		wantOutline   int
	}{
		{
			name:          "exact whole-content width keeps everything",
			maxChars:      409,
			wantContent:   linearCapBoundaryBody,
			wantChars:     356,
			wantTruncated: false,
			wantOutline:   2,
		},
		{
			name:     "one under drops the trailing section whole",
			maxChars: 408,
			wantContent: linearCapBoundaryOpening + "\n\n" +
				linearCapBoundaryAlphaSecond + "\n\n" +
				linearCapBoundaryAlphaThird + "\n\n… 1 sections omitted (62 chars)\n",
			wantChars:     325,
			wantTruncated: true,
			wantOutline:   2,
		},
		{
			name:          "exact inner width keeps the first paragraph only",
			maxChars:      191,
			wantContent:   linearCapBoundaryOpening + "\n\n… 1 sections, 2 paragraphs omitted (211 chars)\n",
			wantChars:     187,
			wantTruncated: true,
			wantOutline:   2,
		},
		{
			name:     "one under cuts the first paragraph and counts its tail",
			maxChars: 190,
			wantContent: linearCapBoundaryPreamble + "\n\n" +
				linearCapBoundaryAlphaHeading + "\n\n" +
				"Alpha first paragraph carries the opening detail and ends here\n\n" +
				"… 1 sections, 2 paragraphs omitted (211 chars)\n… 1 chars omitted\n",
			wantChars:     204,
			wantTruncated: true,
			wantOutline:   2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := read.Extract("http://example.org/linear-cap-boundary", pageResult(linearCapBoundaryBody, "text/markdown; charset=utf-8"), tc.maxChars)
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
			if len(doc.Outline) != tc.wantOutline {
				t.Fatalf("outline has %d entries, want the %d kept entries", len(doc.Outline), tc.wantOutline)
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
			ids := make([]string, len(doc.Outline))
			for i, s := range doc.Outline {
				ids[i] = s.ID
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
		if len(doc.Outline) != 1 || doc.Outline[0].ID != "opening" {
			t.Fatalf("outline %v, want only opening: the fenced heading is content", doc.Outline)
		}
	})

	t.Run("outline", func(t *testing.T) {
		doc, err := read.ExtractView("http://example.org/page", pageResult(body, "text/plain; charset=utf-8"), read.View{Kind: read.ViewOutline}, 0)
		if err != nil {
			t.Fatalf("the outline view must succeed on a text/plain fence fixture: %v", err)
		}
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
			if len(doc.Outline) != 0 {
				t.Fatalf("outline %v, want empty: the body has no heading", doc.Outline)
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
// literal was measured through read.Extract/read.ExtractView on the candidate
// and on original base 7ad9369 before pinning. Cases 1 and 3 are red on the
// candidate and green on base; case 2 is red on the candidate (base is red
// too: neither keeps the disqualifying CR pair on the passage's last line);
// cases 4 and 5 are the green representatives on the candidate. ---

func TestExtractRawLineFenceCRLFPlainSniff(t *testing.T) {
	// Case 1: a CRLF text/plain body with a bare "#" heading sniffs as
	// markdown on base, which ignores the line-ending CR for classification:
	// the empty-title heading takes the section fallback id and "## B" its
	// own. The candidate passes the CR-bearing line to the ATX test, the body
	// stays verbatim and the outline is empty (measured).
	const body = "#\r\n## B\r\nbody\r\n"

	doc, err := read.Extract("http://example.org/page", pageResult(body, "text/plain; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a CRLF text/plain body must extract: %v", err)
	}
	ids := make([]string, len(doc.Outline))
	for i, s := range doc.Outline {
		ids[i] = s.ID
	}
	if !slices.Equal(ids, []string{"section", "b"}) {
		t.Fatalf("outline ids %v, want section and b: the CR is a line ending, not part of the heading line", ids)
	}
}

func TestExtractRawLineFenceCRLFCloserFor(t *testing.T) {
	// Case 2: the closer line carries two CRs before its LF. One CR is the
	// line ending; the remaining CR is non-whitespace, so the line does not
	// close the fence and the retained passage's last line still carries
	// both CRs before the LF. The candidate emits bare backticks before the
	// LF (measured), trimming the disqualifying suffix. The assembled
	// heading's own terminator is deliberately not pinned.
	const body = "## A\r\n\r\n```go\r\nslot[key](fencedtoken)\r\n```\r\r\n"

	doc, err := read.ExtractView("http://example.org/page", pageResult(body, "text/markdown; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "fencedtoken"}, 0)
	if err != nil {
		t.Fatalf("the --for view must find the fenced token: %v", err)
	}
	if len(doc.Sections) != 1 || doc.Sections[0].ID != "a" {
		t.Fatalf("sections %v, want one matching passage under a", doc.Sections)
	}
	if !strings.Contains(doc.Content, "slot[key](fencedtoken)") {
		t.Fatalf("content %s, want the matching passage's token", shortContent(doc.Content))
	}
	if !strings.HasSuffix(doc.Content, "```\r\r\n") {
		t.Fatalf("content %s, want the last line to remain ``` followed by both CRs and the LF: one remaining CR is non-whitespace", shortContent(doc.Content))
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: the body has no heading", doc.Outline)
	}
	if !doc.Truncated {
		t.Fatal("the body exceeds the 30-char cap; truncated must be true")
	}
}

func TestExtractRawLineFenceIndentedProseFor(t *testing.T) {
	// Case 3b: the same four-space first line through --for. Base keeps the
	// paragraph content without the first-line indent (measured); the
	// candidate adds the indent (measured).
	const body = "    Keep this opening paragraph.\n\nTail text\n"

	doc, err := read.ExtractView("http://example.org/page", pageResult(body, "text/markdown; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "opening"}, 0)
	if err != nil {
		t.Fatalf("the --for view must find the opening paragraph: %v", err)
	}
	if doc.Content != "Keep this opening paragraph.\n\nTail text\n" {
		t.Fatalf("content %s, want the paragraph text without the first-line indent", shortContent(doc.Content))
	}
}

func TestExtractRawLineFenceIndentedCloserInside(t *testing.T) {
	// Case 4: a four-space "    ```" inside a real fence is indented code and
	// content, never a closer. The hidden "## B", the internal blank line and
	// the token stay inside a's one passage; the default view reports one
	// outline entry. Measured green on the candidate; base's --for sees the
	// indented run as a fence and answers no_match.
	const body = "## A\n\n```go\n    ```\n## B\n\nslot[key](fencedtoken)\n"

	doc, err := read.Extract("http://example.org/page", pageResult(body, "text/markdown; charset=utf-8"), 0)
	if err != nil {
		t.Fatalf("a text/markdown body with an indented run inside a fence must extract: %v", err)
	}
	if len(doc.Outline) != 1 || doc.Outline[0].ID != "a" {
		t.Fatalf("outline %v, want only a: the hidden heading is fence content", doc.Outline)
	}

	forDoc, err := read.ExtractView("http://example.org/page", pageResult(body, "text/markdown; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "fencedtoken"}, 0)
	if err != nil {
		t.Fatalf("the --for view must find the fenced token: %v", err)
	}
	if len(forDoc.Sections) != 1 || forDoc.Sections[0].ID != "a" {
		t.Fatalf("sections %v, want one ranked passage under a", forDoc.Sections)
	}
	if forDoc.Content != body {
		t.Fatalf("content %s, want the whole passage including the indented run, hidden heading, internal blank and token", shortContent(forDoc.Content))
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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: the body has no heading", doc.Outline)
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

// --- job 0322: fence trim compositions at the public boundary. Both
// fixtures were measured through read.Extract/read.ExtractView on this
// candidate before pinning: case A keeps the first prose line's four-space
// indent, and case B strips the four literal spaces before its triple
// backticks. Base trims case A's ordinary first prose line; the delivery
// fix keeps case B's indentation. Both pins are red on the candidate. ---

func TestExtractForFenceMarkerProseTrim(t *testing.T) {
	// Case A: a four-space-indented ordinary prose line, then the same
	// four spaces before a refusable ``` marker line, then the tail. The
	// marker line is indented code, not a fence, so it stays literal in the
	// block; the ordinary first prose line is still trimmed. Measured on
	// this candidate (red): content
	// "    Keep this opening paragraph.\n    ```\n\nTail text\n", one
	// ranked passage and an empty outline. Base drops only the prose line's
	// leading four spaces, leaving the marker line and the tail as stored.
	const body = "    Keep this opening paragraph.\n    ```\n\nTail text\n"

	doc, err := read.ExtractView("http://example.org/page", pageResult(body, "text/markdown; charset=utf-8"), read.View{Kind: read.ViewFor, ForQuery: "opening"}, 0)
	if err != nil {
		t.Fatalf("the --for view must find the opening paragraph: %v", err)
	}
	if len(doc.Sections) != 1 {
		t.Fatalf("sections %v, want exactly the one ranked passage", doc.Sections)
	}
	const want = "Keep this opening paragraph.\n    ```\n\nTail text\n"
	if doc.Content != want {
		t.Fatalf("content %s, want exactly %q: the ordinary first prose line is trimmed while the four literal spaces ahead of the marker line and the tail stay as stored", shortContent(doc.Content), want)
	}
}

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
	if len(doc.Outline) != 0 {
		t.Fatalf("outline %v, want empty: the body has no heading", doc.Outline)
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
