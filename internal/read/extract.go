// Extraction: the document model and markdown body (DESIGN §7).
package read

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"strings"

	readability "codeberg.org/readeck/go-readability/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// Limits and thresholds for extraction (DESIGN §7, job 0050).
const (
	defaultMaxChars = 20000
	maxStartTags    = 50000
	bodyThreshold   = 500
)

// Extract builds the document model and markdown body from one fetched
// page. maxChars of 0 means the default 20000; the cap is absolute by the
// shared cascade: whole sections drop from the tail, then the first kept
// section is cut within at its paragraph, line or rune boundary, its
// heading line never cut, with the marker counting what was omitted.
func Extract(rawURL string, fr *FetchResult, maxChars int) (*Document, error) {
	if maxChars == 0 {
		maxChars = defaultMaxChars
	}

	ex, err := buildExtraction(fr)
	if err != nil {
		return nil, err
	}

	content, truncated := assemble(ex.preamble, ex.sections, maxChars)

	doc := ex.document(rawURL, fr)
	doc.Content = content
	doc.Chars = runeCount(content)
	doc.Truncated = truncated
	return doc, nil
}

// extraction is the artifact the views share: the front matter, the
// section chunks with their model entries, and the main-content links.
// Extracting once is the whole pipeline, so the failure taxonomy fires
// here, before any view shapes the payload.
type extraction struct {
	meta     pageInfo
	preamble string
	sections []mdSection
	outline  []Section
	links    []Link
}

// buildExtraction runs the fetch-to-model pipeline. The branch keys on the
// response's declared media type before any HTML work (DESIGN §7):
// text/html, application/xhtml+xml and absent or unrecognized values keep
// the HTML pipeline below, the remaining text/* types and application/json
// take the verbatim passthrough, and every other media type is refused.
func buildExtraction(fr *FetchResult) (*extraction, error) {
	mediaType := declaredMediaType(fr.ContentType)
	if !htmlMediaType(mediaType) {
		if passthroughMediaType(mediaType) {
			return buildPassthrough(fr, mediaType)
		}
		return nil, &Error{
			Code:    CodeUnsupportedType,
			Message: fmt.Sprintf("read does not extract the media type %q", mediaType),
		}
	}

	decoded := decodeBody(fr)

	// Hostile-page pre-scan: too many start tags is too_large before any
	// tree is built.
	if err := guardStartTags(decoded); err != nil {
		return nil, err
	}

	doc, err := html.Parse(bytes.NewReader(decoded))
	if err != nil {
		return nil, extractionFailure(pageInfo{}, "extraction: the page could not be parsed")
	}

	// Heading-wrapper unwrap (DESIGN §7 extraction notes): a generic DOM
	// pass before readability. It runs ahead of readPageMeta because the
	// transform only hoists nodes out of a wrapper - it drops no element
	// and edits none - so every meta fact reads identically either way:
	// readPageMeta walks the whole tree, and the splice keeps preorder, so
	// the same nodes are visited in the same order. The shape rule is not
	// the reason a title, meta or script survives: an a accepts any
	// content, so a wrapper's anchor can carry a script like any subtree.
	unwrapHeadingWrappers(doc)

	meta := readPageMeta(doc)

	// Readability resolves relative hrefs against this base, so the base
	// is the final URL with any credentials stripped: a userinfo-bearing
	// named URL never leaks into resolved link targets.
	pageURL := baseURL(fr.FinalURL)
	parser := readability.NewParser()
	article, err := parser.ParseDocument(doc, pageURL)
	if err != nil {
		return nil, extractionFailure(meta, "extraction: no main content could be extracted")
	}

	markdown, err := articleMarkdown(article)
	if err != nil {
		return nil, extractionFailure(meta, "extraction: the main content could not be rendered")
	}

	// Body thresholds: a body below the threshold is needs_js when the
	// page carries a script src, and empty when nothing extractable is
	// left. The threshold measures the extracted prose, not the raw
	// markdown: link targets and syntax carry no text.
	if plainBody(markdown) < bodyThreshold {
		if meta.hasScriptSrc {
			return nil, &Error{Code: CodeNeedsJS, Message: "the page has almost no text; its content is built by scripts"}
		}
		if strings.TrimSpace(markdown) == "" {
			return nil, &Error{Code: CodeEmpty, Message: "nothing extractable on the page"}
		}
	}

	preamble, raw := splitSections(markdown)
	sections := sectionModel(raw)

	return &extraction{
		meta:     meta,
		preamble: preamble,
		sections: raw,
		outline:  sections,
		links:    articleLinks(article.Node, pageURL),
	}, nil
}

// unwrapHeadingWrappers replaces every heading-wrapper element in the tree
// with its children (DESIGN §7 extraction notes, DECISIONS 2026-11-27).
// go-readability's cleanConditionally removes any div whose only text sits
// inside a heading, so GitHub's div.markdown-heading (an h2 plus a
// fragment-anchor a) dies with its heading; hoisting the heading to the
// wrapper's level lets it reach readability. The shape is generic - no
// class name, no site list, no per-view variant: a div or section whose
// element children are exactly one h1-h6 plus zero or more a elements and
// whose direct text children are all whitespace. Any other element child
// (prose, an svg wrapper outside an a, a list) is no match. Comments and
// doctype nodes are neither element nor text children, so they are ignored
// rather than disqualifying - the contract names elements and text only.
// The walk covers the whole tree and is not one-per-document; sibling
// iteration uses a snapshot because splicing rewrites the child list.
//
// The traversal is post-order: every child subtree is transformed before
// its parent is judged, and the judgment sees the child list as the
// splices left it. One pass is enough to reach the fixpoint, with no
// re-judging step: a node is judged only after all of its descendants, so
// the shape it is judged on is final, and a splice moves out children
// that were already transformed themselves. That also reaches a wrapper
// nested inside a moved subtree - it was visited while it was still a
// descendant, before the move.
func unwrapHeadingWrappers(doc *html.Node) {
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		kids := make([]*html.Node, 0, 4)
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			kids = append(kids, c)
		}
		for _, c := range kids {
			visit(c)
		}
		// Judge n last, on the children its descendants' splices left: a
		// wrapper whose only non-matching child was another wrapper now
		// carries just that wrapper's children, so the shape matches and
		// the outer wrapper is spliced too rather than dying with its
		// heading in readability.
		if isHeadingWrapper(n) {
			spliceChildren(n)
		}
	}
	visit(doc)
}

// isHeadingWrapper reports whether n carries the heading-wrapper shape: a
// div or section whose element children are exactly one h1-h6 plus zero or
// more a elements, with every direct text child whitespace. Anchors are
// accepted uncounted - the GitHub shape carries one, a page may carry none.
func isHeadingWrapper(n *html.Node) bool {
	if n.Type != html.ElementNode || (n.Data != "div" && n.Data != "section") {
		return false
	}
	headings := 0
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch c.Type {
		case html.ElementNode:
			switch c.Data {
			case "h1", "h2", "h3", "h4", "h5", "h6":
				headings++
			case "a":
			default:
				return false
			}
		case html.TextNode:
			if strings.TrimSpace(c.Data) != "" {
				return false
			}
		}
	}
	return headings == 1
}

// spliceChildren replaces n with its children in n's parent, keeping their
// order, then detaches n. A node with no parent is left alone.
func spliceChildren(n *html.Node) {
	parent := n.Parent
	if parent == nil {
		return
	}
	first := n.FirstChild
	n.FirstChild = nil
	n.LastChild = nil
	for c := first; c != nil; {
		next := c.NextSibling
		c.Parent = nil
		c.PrevSibling = nil
		c.NextSibling = nil
		insertBefore(parent, c, n)
		c = next
	}
	removeNode(n)
}

// insertBefore links newChild into parent's child list immediately before
// ref.
func insertBefore(parent, newChild, ref *html.Node) {
	newChild.Parent = parent
	newChild.PrevSibling = ref.PrevSibling
	newChild.NextSibling = ref
	if ref.PrevSibling != nil {
		ref.PrevSibling.NextSibling = newChild
	} else {
		parent.FirstChild = newChild
	}
	ref.PrevSibling = newChild
}

// removeNode unlinks n from its parent and clears its sibling pointers.
func removeNode(n *html.Node) {
	if n.PrevSibling != nil {
		n.PrevSibling.NextSibling = n.NextSibling
	} else if n.Parent != nil {
		n.Parent.FirstChild = n.NextSibling
	}
	if n.NextSibling != nil {
		n.NextSibling.PrevSibling = n.PrevSibling
	} else if n.Parent != nil {
		n.Parent.LastChild = n.PrevSibling
	}
	n.Parent = nil
	n.PrevSibling = nil
	n.NextSibling = nil
}

// declaredMediaType returns the media type the response declares: the
// Content-Type up to its first parameter separator, trimmed and lowercased
// (DESIGN §7). A header that is not a media type at all is returned as-is
// and classified unrecognized by htmlMediaType.
func declaredMediaType(contentType string) string {
	if i := strings.IndexByte(contentType, ';'); i >= 0 {
		contentType = contentType[:i]
	}
	return strings.ToLower(strings.TrimSpace(contentType))
}

// htmlMediaType reports whether the declared media type keeps the HTML
// pipeline: text/html, application/xhtml+xml, an absent header, and an
// unrecognized value - one that carries no "/" and so is not a media type
// (DESIGN §7).
func htmlMediaType(mediaType string) bool {
	switch mediaType {
	case "", "text/html", "application/xhtml+xml":
		return true
	}
	return !strings.Contains(mediaType, "/")
}

// passthroughMediaType reports whether a media type read emits verbatim:
// every other text/* type plus application/json (DESIGN §7). Only called
// with a type htmlMediaType already excluded, so text/html never lands
// here.
func passthroughMediaType(mediaType string) bool {
	return strings.HasPrefix(mediaType, "text/") || mediaType == "application/json"
}

// buildPassthrough is the verbatim branch (DESIGN §7): the body is
// charset-decoded and emitted as it arrived - no start-tag guard, no HTML
// parse, no readability, no html2md escaping - with empty front matter and
// no links. text/markdown (and text/x-markdown) additionally feeds its own
// ATX headings into the section model, so --outline and --section work on
// raw markdown. The body thresholds do not fire here: no script can exist
// in a non-HTML body, so only a body with no text at all is empty.
func buildPassthrough(fr *FetchResult, mediaType string) (*extraction, error) {
	decoded := decodeBody(fr)
	if strings.TrimSpace(string(decoded)) == "" {
		return nil, &Error{Code: CodeEmpty, Message: "nothing extractable on the page"}
	}
	ex := &extraction{meta: pageInfo{}, links: []Link{}}
	switch mediaType {
	case "text/markdown", "text/x-markdown":
		ex.preamble, ex.sections = splitSections(string(decoded))
		ex.outline = sectionModel(ex.sections)
	default:
		// The body rides the cap cascade as the headingless preamble, as
		// written but for its terminating newlines: joinParts adds the one
		// newline every content payload carries, so no line changes.
		ex.preamble = strings.TrimRight(string(decoded), "\n")
		// No heading can exist in a non-markdown body, so the outline is
		// the always-present empty list rather than the nil slice that
		// would marshal as null (DESIGN §7 document model).
		ex.outline = []Section{}
	}
	return ex, nil
}

// sectionModel builds the outline entries for the split chunks: ids unique
// within the run, the heading level and plain-text title, and the chunk's
// char count.
func sectionModel(raw []mdSection) []Section {
	sections := make([]Section, len(raw))
	ids := newIDSink()
	for i, s := range raw {
		sections[i] = Section{
			ID:    ids.id(s.title),
			Level: s.level,
			Title: s.title,
			Chars: runeCount(s.chunk),
		}
	}
	return sections
}

// document is the payload shell every view fills in: the metadata, the
// populated outline and the two always-present, empty-by-default lists.
func (ex *extraction) document(rawURL string, fr *FetchResult) *Document {
	return &Document{
		URL:         rawURL,
		FinalURL:    fr.FinalURL,
		Title:       ex.meta.title,
		Published:   ex.meta.published,
		Modified:    ex.meta.modified,
		Lang:        ex.meta.lang,
		ContentType: fr.ContentType,
		Extraction:  "http",
		Outline:     ex.outline,
		Sections:    []Section{},
		Links:       []Link{},
	}
}

// articleLinks collects the links inside the extracted article node in
// document order. That node is the main-content region readability
// extracted: nav and footer around the article never arrive (the frozen
// linksNavPage case), and markup within it is content by definition -
// readability removes footer and aside from the article but not nav, so an
// in-article <nav> keeps its anchors on purpose.
func articleLinks(node *html.Node, base *url.URL) []Link {
	links := []Link{}
	if node == nil {
		return links
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			if l, ok := articleLink(n, base); ok {
				links = append(links, l)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(node)
	return links
}

// articleLink turns one anchor into a link, keeping it only when it has
// text and is http(s). Fragment-only detection sees the raw href:
// readability leaves "#…" unresolved, so a post-resolution scheme check
// would keep it. Resolution against the stripped base leaves an href
// readability already made absolute unchanged. An href url.Parse refuses is
// classified before the verbatim rule and emitted as written, with no
// resolution, only when it is an http(s) target or a clean relative one: a
// malformed-but-http target is data, not a drop (DECISIONS 2026-11-25,
// DESIGN §7 links bullet). url.Parse refuses an href for more than a
// malformed escape: control bytes, invalid hosts and bad fragment escapes
// all fail it.
func articleLink(n *html.Node, base *url.URL) (Link, bool) {
	raw := strings.TrimSpace(attr(n, "href"))
	if raw == "" || strings.HasPrefix(raw, "#") {
		return Link{}, false
	}
	text := collapseSpace(textContent(n))
	if text == "" {
		return Link{}, false
	}
	ref, err := url.Parse(raw)
	if err != nil {
		// The skip list still applies to an unparseable href, judged on
		// the effective scheme: tab/LF/CR are stripped first because a
		// consumer's URL parser does the same, so java\tscript: is a
		// live javascript: target and not data.
		if !keepVerbatimHref(raw) {
			return Link{}, false
		}
		return Link{Text: text, URL: raw}, true
	}
	abs := base.ResolveReference(ref)
	if !httpScheme(abs.Scheme) {
		return Link{}, false
	}
	return Link{Text: text, URL: abs.String()}, true
}

// httpScheme reports whether s is the http or https scheme, case-folded.
func httpScheme(s string) bool {
	return strings.EqualFold(s, "http") || strings.EqualFold(s, "https")
}

// keepVerbatimHref reports whether an href url.Parse refused is emitted as
// written. The scheme is read from the href with ASCII tab/LF/CR stripped,
// the WHATWG normalization a consumer's URL parser applies, and a non-empty
// scheme alone decides: http or https (case-folded) is kept, every other
// scheme is not, whatever the rest of the href carries. An href with no
// clean scheme behind it - a relative reference, or one with a control byte
// before the scheme terminator - falls to the scan of the raw href: an ASCII
// control byte other than tab/LF/CR is a smuggle or corruption marker and
// means no emission, so only a clean relative href is kept as data. The
// strip is for classification only, never from the emitted text, and an
// http(s) href is kept as written whatever follows its scheme terminator
// (DECISIONS 2026-11-25).
func keepVerbatimHref(raw string) bool {
	if s := rawScheme(stripURLSpace(raw)); s != "" {
		return httpScheme(s)
	}
	return !hasOtherControlByte(raw)
}

// stripURLSpace removes the ASCII tab, LF and CR a consumer's URL parser
// strips inside a URL.
func stripURLSpace(raw string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\t', '\n', '\r':
			return -1
		}
		return r
	}, raw)
}

// hasOtherControlByte reports whether raw carries an ASCII control byte
// other than the tab/LF/CR stripURLSpace removes: a smuggle or corruption
// marker, never clean data.
func hasOtherControlByte(raw string) bool {
	for i := 0; i < len(raw); i++ {
		switch c := raw[i]; {
		case c == '\t', c == '\n', c == '\r':
		case c < 0x20, c == 0x7f:
			return true
		}
	}
	return false
}

// rawScheme returns the scheme prefix of an href (already stripped of
// tab/LF/CR) url.Parse refused, or "" when it carries none (a relative
// reference). It follows the scheme grammar url.Parse itself accepts, so
// the skip list keeps its meaning for the hrefs that do not parse.
func rawScheme(raw string) string {
	for i := 0; i < len(raw); i++ {
		switch c := raw[i]; {
		case c == ':':
			return raw[:i]
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9', c == '+', c == '-', c == '.':
			if i == 0 {
				return ""
			}
		default:
			return ""
		}
	}
	return ""
}

// collapseSpace folds every whitespace run to a single space and trims.
func collapseSpace(s string) string { return strings.Join(strings.Fields(s), " ") }

// baseURL parses raw and strips any userinfo, so credentials in a named
// URL cannot reach the links readability resolves against the base. A
// URL that does not parse yields an empty base.
func baseURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil || u == nil {
		return &url.URL{}
	}
	u.User = nil
	return u
}

// extractionFailure classifies a page whose extraction itself failed: a
// page carrying a script src is needs_js, anything else is empty.
func extractionFailure(meta pageInfo, message string) *Error {
	if meta.hasScriptSrc {
		return &Error{Code: CodeNeedsJS, Message: "the page has almost no text; its content is built by scripts"}
	}
	return &Error{Code: CodeEmpty, Message: message}
}

// decodeBody turns the fetched body into UTF-8, honouring the response
// Content-Type and the document's meta charset. A body that cannot be
// decoded is used as fetched rather than failing the fetch.
func decodeBody(fr *FetchResult) []byte {
	reader, err := charset.NewReader(bytes.NewReader(fr.Body), fr.ContentType)
	if err != nil {
		return fr.Body
	}
	decoded, err := io.ReadAll(reader)
	if err != nil {
		return fr.Body
	}
	return decoded
}

// guardStartTags is the hostile-page pre-scan: count start tags with the
// tokenizer and refuse a page with more than maxStartTags of them.
func guardStartTags(body []byte) error {
	tokenizer := html.NewTokenizer(bytes.NewReader(body))
	count := 0
	for {
		tt := tokenizer.Next()
		if tt == html.ErrorToken {
			return nil
		}
		if tt == html.StartTagToken || tt == html.SelfClosingTagToken {
			count++
			if count > maxStartTags {
				return &Error{Code: CodeTooLarge, Message: fmt.Sprintf("the page carries more than %d start tags", maxStartTags)}
			}
		}
	}
}

// markdownConverter is the one converter every extraction shares: base,
// CommonMark and the table plugin at minimal padding, so a <table> renders
// as a GFM table - a delimiter row, then one row per line with its cells
// separated - instead of the stock render's single collapsed line. The
// plugin set is the stock one plus the table plugin, so non-table output
// stays byte-identical.
var markdownConverter = converter.NewConverter(converter.WithPlugins(
	base.NewBasePlugin(),
	commonmark.NewCommonmarkPlugin(),
	table.NewTablePlugin(table.WithCellPaddingBehavior(table.CellPaddingBehaviorMinimal)),
))

// articleMarkdown converts the extracted article subtree to markdown.
func articleMarkdown(article readability.Article) (string, error) {
	if article.Node == nil {
		return "", nil
	}
	b, err := markdownConverter.ConvertNode(article.Node)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)) + "\n", nil
}

// plainBody measures the extracted prose: heading marks, link targets
// and other markdown syntax are dropped and blank lines collapsed, so a
// link-heavy page with little text is not mistaken for a long body.
func plainBody(markdown string) int {
	var b strings.Builder
	for _, line := range strings.Split(markdown, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			continue
		}
		// Heading marks carry a level, not text.
		line = strings.TrimSpace(strings.TrimLeft(line, "#"))
		line = stripLinkTargets(line)
		// Remaining markdown syntax carries no text either.
		line = strings.Map(func(r rune) rune {
			switch r {
			case '*', '_', '`', '~', '[', ']', '|', '>':
				return -1
			}
			return r
		}, line)
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(line)
	}
	return runeCount(b.String())
}

// stripLinkTargets drops the "(target)" part of an inline link or image,
// keeping only its text.
func stripLinkTargets(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == ']' && i+1 < len(s) && s[i+1] == '(' {
			if end := strings.IndexByte(s[i+2:], ')'); end >= 0 {
				i += 2 + end
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func runeCount(s string) int { return len([]rune(s)) }

// pageInfo is the front matter read from the original document.
type pageInfo struct {
	title        string
	published    any
	modified     any
	lang         string
	hasScriptSrc bool
}

// pageMeta walks the original document for the title, the article dates,
// the language and whether any script carries a src.
func readPageMeta(doc *html.Node) pageInfo {
	var m pageInfo
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "html":
				if m.lang == "" {
					m.lang = attr(n, "lang")
				}
			case "title":
				if m.title == "" {
					m.title = strings.TrimSpace(textContent(n))
				}
			case "meta":
				prop := strings.ToLower(strings.TrimSpace(attr(n, "property")))
				// An empty content value is absent, not an empty
				// string, and must not block a later tag.
				content := strings.TrimSpace(attr(n, "content"))
				switch prop {
				case "article:published_time":
					if m.published == nil && content != "" {
						m.published = content
					}
				case "article:modified_time":
					if m.modified == nil && content != "" {
						m.modified = content
					}
				}
			case "script":
				if strings.TrimSpace(attr(n, "src")) != "" {
					m.hasScriptSrc = true
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return m
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}

func textContent(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}
