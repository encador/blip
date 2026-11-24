package search

import (
	"html"
	"regexp"
	"strings"
	"unicode"
)

// maxContentRunes caps a result's sanitised content (DESIGN §6). The cap
// counts runes: a 501-rune snippet is one rune too long, not two bytes.
const maxContentRunes = 500

var (
	// tagRE matches HTML comments and tags. It requires a tag name after
	// `<` or `</`, so a bare `<` in a snippet is not treated as markup.
	tagRE = regexp.MustCompile(`(?s)<!--.*?-->|</?[a-zA-Z][^>]*>`)

	// ansiRE matches ANSI escape sequences: CSI (`\x1b[…m` and friends)
	// and OSC (`\x1b]…\x07` / `\x1b]…\x1b\\`). Whatever ESC remains after
	// this is removed by the control-character pass.
	ansiRE = regexp.MustCompile(`\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b\[[0-?]*[ -/]*[@-~]`)
)

// sanitiseText makes upstream text presentable: HTML tags stripped, HTML
// entities decoded, ANSI escape sequences and remaining control characters
// removed. Tags are stripped before entities are decoded so that an escaped
// tag (`&lt;b&gt;`) stays visible text instead of becoming markup.
func sanitiseText(s string) string {
	s = tagRE.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = ansiRE.ReplaceAllString(s, "")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// sanitiseResult maps one upstream result onto the seven envelope keys,
// sanitising title and content and applying the content cap. The cap counts
// runes of the sanitised text, not bytes of the raw field.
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
		Score:     r.Score,
	}
}
