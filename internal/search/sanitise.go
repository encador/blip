package search

import (
	"html"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	xhtml "golang.org/x/net/html"
)

// maxContentRunes caps a result's sanitised content (DESIGN §6). The cap
// counts runes: a 501-rune snippet is one rune too long, not two bytes.
const maxContentRunes = 500

var (
	// ansiRE matches ANSI escape sequences: CSI (ESC `[…m` and friends, or
	// its C1 form U+009B) and OSC (`\x1b]…\x07` / `\x1b]…\x1b\\`).
	// Whatever ESC remains after this is removed by the control-character
	// pass; a C1 CSI introducer is a control rune too, but its parameters
	// must be matched so the whole sequence goes at once. The final byte is
	// preferred when one arrives (Go's regexp is leftmost-first, so the first
	// alternative wins); when none does, the tail alternative takes the rest
	// of the text, so an unterminated sequence consumes to the end (terminal
	// semantics) rather than letting its parameters and trailing text leak
	// into the snippet.
	ansiRE = regexp.MustCompile(`\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|(?:\x1b\[|\x{009B})[0-?]*[ -/]*(?:[@-~]|[\s\S]*)`)
)

// stripTags removes markup with the HTML5 tokenizer (DESIGN §12) and keeps
// only text tokens: tags and comments go, and a bare `<` that does not start
// a tag stays visible text. Raw text is emitted, not Tokenizer.Text, so
// entities are decoded exactly once below rather than twice.
func stripTags(s string) string {
	var b strings.Builder
	z := xhtml.NewTokenizer(strings.NewReader(s))
	for {
		switch z.Next() {
		case xhtml.ErrorToken:
			return b.String()
		case xhtml.TextToken:
			b.Write(z.Raw())
		}
	}
}

// sanitiseText makes upstream text presentable: HTML tags stripped, HTML
// entities decoded, ANSI escape sequences and remaining control characters
// removed. Tags are stripped before entities are decoded so that an escaped
// tag (`&lt;b&gt;`) stays visible text instead of becoming markup.
func sanitiseText(s string) string {
	s = stripTags(s)
	s = html.UnescapeString(s)
	s = ansiRE.ReplaceAllString(s, "")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// usableResultURL reports whether an upstream result's url is one the
// envelope can carry: a parseable absolute http(s) URL with a non-empty
// host (DESIGN §6). The brave-shell class (`http:///go/v1/dest?x=1`),
// empty and relative urls, protocol-relative urls and other schemes all
// fail. A result that fails is dropped before limit slicing.
func usableResultURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Hostname() != ""
}

// sanitiseResult maps one upstream result onto the six envelope keys,
// sanitising title and content and applying the content cap. The cap counts
// runes of the sanitised text, not bytes of the raw field. The array
// position is the rank: there is no score key.
func sanitiseResult(r rawResult) Result {
	content := sanitiseText(r.Content)
	truncated := false
	if runes := []rune(content); len(runes) > maxContentRunes {
		content = string(runes[:maxContentRunes])
		truncated = true
	}

	engines := r.Engines
	if engines == nil {
		// The envelope's engines key is always a list, never null.
		engines = []string{}
	}

	return Result{
		Title:     sanitiseText(r.Title),
		URL:       r.URL,
		Content:   content,
		Truncated: truncated,
		Engines:   engines,
		Published: r.PublishedDate,
	}
}
