// Section slugs and the markdown splitting the document model is built
// from.
package read

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// mdSection is one heading-started chunk of the article's markdown.
type mdSection struct {
	level int
	title string
	chunk string
}

// newIDSink returns a slug de-duplicator: ids are unique within the run.
// The first occurrence of a slug keeps it; a later one that collides with
// an id already assigned takes the smallest unused numeric suffix
// (service, service-2, service-3).
func newIDSink() *idSink {
	return &idSink{used: map[string]bool{}}
}

type idSink struct {
	used map[string]bool
}

func (s *idSink) id(title string) string {
	base := slugify(title)
	if base == "" {
		base = "section"
	}
	id := base
	for n := 2; s.used[id]; n++ {
		id = fmt.Sprintf("%s-%d", base, n)
	}
	s.used[id] = true
	return id
}

// slugify lowercases a heading and folds every run of non-alphanumerics
// into a single dash, trimming dashes at both ends. Letters, digits and
// combining marks are the stdlib's: CJK, Arabic and Hebrew letters,
// non-ASCII digits and the marks that belong to their base letters are
// letters, not separators. A slug with no letter or digit - a heading of
// only marks, say - folds to empty, so the id sink's fallback fires.
func slugify(title string) string {
	var b strings.Builder
	dash := false
	word := false
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) {
			dash = true
			continue
		}
		if dash && b.Len() > 0 {
			b.WriteByte('-')
		}
		dash = false
		b.WriteRune(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			word = true
		}
	}
	if !word {
		return ""
	}
	return b.String()
}

// splitSections splits the article markdown at heading lines (outside
// fenced code), returning the preamble before the first heading and one
// chunk per heading. A section's title is its own markdown heading line,
// so the outline can never drift from the body it describes.
func splitSections(markdown string) (string, []mdSection) {
	type heading struct {
		start int
		level int
		title string
	}
	var heads []heading
	inFence := false
	for i := 0; i < len(markdown); {
		end := strings.IndexByte(markdown[i:], '\n')
		lineEnd := len(markdown)
		if end >= 0 {
			lineEnd = i + end
		}
		line := markdown[i:lineEnd]
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
		} else if !inFence {
			if level, title, ok := atxHeading(trimmed); ok {
				heads = append(heads, heading{start: i, level: level, title: title})
			}
		}
		if lineEnd == len(markdown) {
			break
		}
		i = lineEnd + 1
	}

	if len(heads) == 0 {
		return strings.TrimSpace(markdown), nil
	}

	preamble := strings.TrimSpace(markdown[:heads[0].start])
	sections := make([]mdSection, len(heads))
	for i := range heads {
		end := len(markdown)
		if i+1 < len(heads) {
			end = heads[i+1].start
		}
		sections[i] = mdSection{
			level: heads[i].level,
			title: heads[i].title,
			chunk: strings.TrimSpace(markdown[heads[i].start:end]),
		}
	}
	return preamble, sections
}

// atxHeading reports whether line is an ATX heading and returns its level
// and plain text. A closing sequence of #s is stripped only when it is
// preceded by a space or tab (CommonMark), so "## C#" keeps its hash. The
// text is the heading's plain text: inline markup is reduced to what it
// renders as, so a title is never the markdown source and its slug is
// never the link target.
func atxHeading(line string) (int, string, bool) {
	level := 0
	for level < len(line) && line[level] == '#' {
		level++
	}
	if level == 0 || level > 6 {
		return 0, "", false
	}
	if level < len(line) && line[level] != ' ' && line[level] != '\t' {
		return 0, "", false
	}
	text := strings.TrimRight(line[level:], " \t")
	if strings.HasSuffix(text, "#") {
		i := len(text)
		for i > 0 && text[i-1] == '#' {
			i--
		}
		switch {
		case i == 0:
			// The text is only hashes, preceded by the opening
			// sequence's space: an empty heading.
			text = ""
		case text[i-1] == ' ' || text[i-1] == '\t':
			text = strings.TrimRight(text[:i], " \t")
		}
	}
	return level, plainHeadingText(text), true
}

const escapableASCII = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"

func escapable(b byte) bool {
	return b < utf8.RuneSelf && strings.IndexByte(escapableASCII, b) >= 0
}

// inlinePiece is one piece of a heading's inline source: either literal
// text or a run of emphasis delimiters awaiting a balanced partner.
type inlinePiece struct {
	text     string
	delim    byte
	count    int
	canOpen  bool
	canClose bool
	paired   bool
}

// plainHeadingText reduces inline markdown to the text it renders as:
// backslash escapes are resolved, a link, image or autolink is replaced
// by its text, code-span backticks carry no text, and an emphasis run is
// dropped only when it has a balanced partner. An unmatched delimiter
// and a delimiter inside a word are literal text. The heading's title
// and slug are built from this text, never from the markdown source.
func plainHeadingText(s string) string {
	s = unescapeBackticks(s)
	pieces := inlinePieces(s)
	resolveEmphasis(pieces)
	var b strings.Builder
	for _, p := range pieces {
		if p.delim == 0 {
			b.WriteString(p.text)
			continue
		}
		if !p.paired {
			b.WriteString(strings.Repeat(string(p.delim), p.count))
		}
	}
	return strings.TrimSpace(b.String())
}

// unescapeBackticks drops the escape html2md puts before every literal
// backtick. Code-span delimiters are recognised on the unescaped run, so
// a doubled delimiter keeps its inner backtick; a backtick that never
// pairs is put back literally by the code-span branch.
func unescapeBackticks(s string) string {
	if !strings.Contains(s, "\\`") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && s[i+1] == '`' {
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// inlinePieces splits heading source into literal text and emphasis runs,
// resolving escapes, code spans, links, images and autolinks as it goes.
func inlinePieces(s string) []inlinePiece {
	var pieces []inlinePiece
	var lit strings.Builder
	flush := func() {
		if lit.Len() == 0 {
			return
		}
		pieces = append(pieces, inlinePiece{text: lit.String()})
		lit.Reset()
	}
	for i := 0; i < len(s); {
		switch c := s[i]; {
		case c == '\\' && i+1 < len(s) && escapable(s[i+1]):
			lit.WriteByte(s[i+1])
			i += 2
		case c == '`':
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			closeStart := -1
			for j := i + n; j < len(s); {
				if s[j] != '`' {
					j++
					continue
				}
				m := 1
				for j+m < len(s) && s[j+m] == '`' {
					m++
				}
				if m == n {
					closeStart = j
					break
				}
				j += m
			}
			if closeStart < 0 {
				lit.WriteString(s[i : i+n])
				i += n
				continue
			}
			lit.WriteString(s[i+n : closeStart])
			i = closeStart + n
		case c == '!' && i+1 < len(s) && s[i+1] == '[':
			if label, next, ok := linkLabel(s, i+1); ok {
				lit.WriteString(label)
				i = next
			} else {
				lit.WriteByte(c)
				i++
			}
		case c == '[':
			if label, next, ok := linkLabel(s, i); ok {
				lit.WriteString(label)
				i = next
			} else {
				lit.WriteByte(c)
				i++
			}
		case c == '<':
			if text, next, ok := autolink(s, i); ok {
				lit.WriteString(text)
				i = next
			} else {
				lit.WriteByte(c)
				i++
			}
		case c == '*' || c == '_' || c == '~':
			n := 1
			for i+n < len(s) && s[i+n] == c {
				n++
			}
			prev, hasPrev := runeBefore(s, i)
			next, hasNext := runeAt(s, i+n)
			if hasPrev && hasNext && isWordRune(prev) && isWordRune(next) {
				// A delimiter inside a word is literal text.
				lit.WriteString(s[i : i+n])
				i += n
				continue
			}
			flush()
			pieces = append(pieces, inlinePiece{
				delim:    c,
				count:    n,
				canOpen:  hasNext && !unicode.IsSpace(next),
				canClose: hasPrev && !unicode.IsSpace(prev),
			})
			i += n
		default:
			lit.WriteByte(c)
			i++
		}
	}
	flush()
	return pieces
}

// resolveEmphasis drops delimiter runs only in balanced pairs of the same
// character; an unmatched run stays literal text.
func resolveEmphasis(pieces []inlinePiece) {
	var stack []int
	for i := range pieces {
		p := &pieces[i]
		if p.delim == 0 {
			continue
		}
		if p.canClose && len(stack) > 0 && pieces[stack[len(stack)-1]].delim == p.delim {
			open := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			pieces[open].paired = true
			p.paired = true
			continue
		}
		if p.canOpen {
			stack = append(stack, i)
		}
	}
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func runeBefore(s string, i int) (rune, bool) {
	if i <= 0 {
		return 0, false
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return r, true
}

func runeAt(s string, i int) (rune, bool) {
	if i >= len(s) {
		return 0, false
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	return r, true
}

// linkLabel parses an inline link starting at the '[' at s[start] and
// returns the plain text of its label and the index just past the
// destination. An escaped bracket does not close the label, and balanced
// inner parens (or an escaped ')') stay inside the destination. ok is
// false when s[start:] is not an inline link.
func linkLabel(s string, start int) (string, int, bool) {
	depth := 0
	labelEnd := -1
	for i := start; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && escapable(s[i+1]) {
			i++
			continue
		}
		switch s[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				labelEnd = i
			}
		}
		if labelEnd >= 0 {
			break
		}
	}
	if labelEnd < 0 || labelEnd+1 >= len(s) || s[labelEnd+1] != '(' {
		return "", 0, false
	}
	depth = 1
	end := -1
	for i := labelEnd + 2; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && escapable(s[i+1]) {
			i++
			continue
		}
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				end = i
			}
		}
		if end >= 0 {
			break
		}
	}
	if end < 0 {
		return "", 0, false
	}
	return plainHeadingText(s[start+1 : labelEnd]), end + 1, true
}

// autolink reduces an autolink starting at s[start] ('<') to its URL
// text. Whitespace or another '<' inside the brackets means it is not an
// autolink, and neither does text that is not a URI or email.
func autolink(s string, start int) (string, int, bool) {
	for i := start + 1; i < len(s); i++ {
		switch s[i] {
		case '<', ' ', '\t', '\n', '\r':
			return "", 0, false
		case '>':
			inner := s[start+1 : i]
			if !looksLikeAutolink(inner) {
				return "", 0, false
			}
			return inner, i + 1, true
		}
	}
	return "", 0, false
}

func looksLikeAutolink(s string) bool {
	for i, r := range s {
		switch {
		case r == ':':
			return i > 0
		case r == '@':
			return i > 0 && i < len(s)-1
		case !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '+' && r != '.' && r != '-':
			return false
		}
	}
	return false
}

// assemble renders the final content under the char cap: sections are
// dropped whole from the end until the kept content fits, and when
// sections were dropped the truncation marker is appended. The marker
// never cuts a section, and a first section that alone exceeds the cap is
// kept whole with the dropped rest counted behind it.
func assemble(preamble string, sections []mdSection, maxChars int) (string, bool) {
	full := joinParts(preamble, chunks(sections), "")
	if runeCount(full) <= maxChars {
		return full, false
	}
	if len(sections) == 0 {
		// A headingless body has no structural boundary to cut at: it
		// is returned whole, unmarked and not reported as truncated.
		return full, false
	}

	kept := 0
	for kept < len(sections) {
		candidate := joinParts(preamble, chunks(sections[:kept+1]), "")
		if runeCount(candidate) > maxChars {
			break
		}
		kept++
	}
	if kept == 0 {
		// Preamble plus the first section exceed the cap: keep that
		// section whole rather than cut it.
		kept = 1
	}
	if kept >= len(sections) {
		// Nothing was dropped, so no marker.
		return joinParts(preamble, chunks(sections[:kept]), ""), true
	}

	dropped := sections[kept:]
	marker := fmt.Sprintf("… %d sections omitted (%d chars)", len(dropped), sectionChars(dropped))
	return joinParts(preamble, chunks(sections[:kept]), marker), true
}

func chunks(sections []mdSection) []string {
	out := make([]string, len(sections))
	for i, s := range sections {
		out[i] = s.chunk
	}
	return out
}

func sectionChars(sections []mdSection) int {
	n := 0
	for _, s := range sections {
		n += runeCount(s.chunk)
	}
	return n
}

func joinParts(preamble string, parts []string, marker string) string {
	var b strings.Builder
	add := func(s string) {
		if strings.TrimSpace(s) == "" {
			return
		}
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(s)
	}
	add(preamble)
	for _, p := range parts {
		add(p)
	}
	add(marker)
	if b.Len() == 0 {
		return ""
	}
	return b.String() + "\n"
}
