package search

import (
	"html"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	xhtml "golang.org/x/net/html"
)

// maxTextRunes caps a result's sanitised title and content, and an oversized
// published string (DESIGN §6). The cap counts runes: a 501-rune snippet is
// one rune too long, not two bytes.
const (
	maxTextRunes = 500
	maxURLRunes  = 4096
)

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
// envelope can carry: at most 4096 runes and a parseable absolute http(s)
// URL with a non-empty host (DESIGN §6). The brave-shell class
// (`http:///go/v1/dest?x=1`), empty and relative urls, protocol-relative
// urls and other schemes all fail. A result that fails is dropped before
// limit slicing.
func usableResultURL(raw string) bool {
	if utf8.RuneCountInString(raw) > maxURLRunes {
		return false
	}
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
// sanitising title and content and applying the shared cap to each. The cap
// counts runes of the sanitised text, not bytes of the raw field, and the
// truncated flag is true when either field fired. The array position is the
// rank: there is no score key.
func sanitiseResult(r rawResult) Result {
	content, contentCut := capRunes(sanitiseText(r.Content), maxTextRunes)
	title, titleCut := capRunes(sanitiseText(r.Title), maxTextRunes)

	engines := r.Engines
	if engines == nil {
		// The envelope's engines key is always a list, never null.
		engines = []string{}
	}

	return Result{
		Title:     title,
		URL:       r.URL,
		Content:   content,
		Truncated: contentCut || titleCut,
		Engines:   engines,
		Published: sanitisePublished(r.PublishedDate),
	}
}

// capRunes cuts s to max runes, reporting whether it cut. The []rune copy is
// made only when the field is actually over the cap.
func capRunes(s string, max int) (string, bool) {
	if utf8.RuneCountInString(s) <= max {
		return s, false
	}
	return string([]rune(s)[:max]), true
}

// sanitisePublished passes only JSON scalars through: null, bools and
// numbers survive, a string is null once it exceeds the text cap, and
// arrays, objects and any other value become null.
func sanitisePublished(v any) any {
	switch p := v.(type) {
	case nil, bool, float64, int, int64:
		return p
	case string:
		if utf8.RuneCountInString(p) > maxTextRunes {
			return nil
		}
		return p
	default:
		return nil
	}
}
