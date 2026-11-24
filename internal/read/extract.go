// Extraction: the document model and markdown body (DESIGN §7).
package read

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"strings"

	readability "codeberg.org/readeck/go-readability/v2"
	html2md "github.com/JohannesKaufmann/html-to-markdown/v2"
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
// page. maxChars of 0 means the default 20000; truncation is structural
// (whole sections dropped, marker appended, never a mid-sentence cut).
func Extract(rawURL string, fr *FetchResult, maxChars int) (*Document, error) {
	if maxChars == 0 {
		maxChars = defaultMaxChars
	}

	decoded := decodeBody(fr)

	// Hostile-page pre-scan: too many start tags is too_large before any
	// tree is built.
	if err := guardStartTags(decoded); err != nil {
		return nil, err
	}

	doc, err := html.Parse(bytes.NewReader(decoded))
	if err != nil {
		return nil, &Error{Code: CodeEmpty, Message: "extraction: the page could not be parsed"}
	}

	meta := readPageMeta(doc)

	pageURL, _ := url.Parse(rawURL)
	parser := readability.NewParser()
	article, err := parser.ParseDocument(doc, pageURL)
	if err != nil {
		return nil, &Error{Code: CodeEmpty, Message: "extraction: no main content could be extracted"}
	}

	markdown, err := articleMarkdown(article)
	if err != nil {
		return nil, &Error{Code: CodeEmpty, Message: "extraction: the main content could not be rendered"}
	}

	// Body thresholds: a body below the threshold is needs_js when the
	// page carries a script src, and empty when nothing extractable is
	// left.
	if plainBody(markdown) < bodyThreshold {
		if meta.hasScriptSrc {
			return nil, &Error{Code: CodeNeedsJS, Message: "the page has almost no text; its content is built by scripts"}
		}
		if strings.TrimSpace(markdown) == "" {
			return nil, &Error{Code: CodeEmpty, Message: "nothing extractable on the page"}
		}
	}

	preamble, raw := splitSections(markdown, headingTexts(article))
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

	content, truncated := assemble(preamble, raw, maxChars)

	return &Document{
		URL:         rawURL,
		FinalURL:    fr.FinalURL,
		Title:       meta.title,
		Published:   meta.published,
		Modified:    meta.modified,
		Lang:        meta.lang,
		ContentType: fr.ContentType,
		Extraction:  "http",
		Chars:       runeCount(content),
		Truncated:   truncated,
		Content:     content,
		Outline:     sections,
		Sections:    []Section{},
		Links:       []Link{},
	}, nil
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

// articleMarkdown converts the extracted article subtree to markdown.
func articleMarkdown(article readability.Article) (string, error) {
	if article.Node == nil {
		return "", nil
	}
	b, err := html2md.ConvertNode(article.Node)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)) + "\n", nil
}

// plainBody is the rune count of the markdown body with its heading marks
// and blank lines collapsed, the measure of "how much text" the body has.
func plainBody(markdown string) int {
	return runeCount(strings.TrimSpace(markdown))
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
				switch prop {
				case "article:published_time":
					if m.published == nil {
						m.published = attr(n, "content")
					}
				case "article:modified_time":
					if m.modified == nil {
						m.modified = attr(n, "content")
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

// headingTexts returns the extracted article's heading titles in document
// order, aligned with the markdown heading lines.
func headingTexts(article readability.Article) []string {
	if article.Node == nil {
		return nil
	}
	var titles []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6' {
			titles = append(titles, strings.Join(strings.Fields(textContent(n)), " "))
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(article.Node)
	return titles
}
