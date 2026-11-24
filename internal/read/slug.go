// Section slugs and the markdown splitting the document model is built
// from.
package read

import (
	"fmt"
	"strings"
	"unicode"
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
// letters, not separators.
func slugify(title string) string {
	var b strings.Builder
	dash := false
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

// plainHeadingText reduces inline markdown to the text it renders as:
// backslash escapes are resolved, a link or image label replaces its
// destination, and code-span backticks and emphasis markers carry no
// text. The heading's title and slug are built from this text, never
// from the markdown source.
func plainHeadingText(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		switch c := s[i]; {
		case c == '\\' && i+1 < len(s) && strings.IndexByte(escapableASCII, s[i+1]) >= 0:
			b.WriteByte(s[i+1])
			i += 2
		case c == '`':
			if j := strings.IndexByte(s[i+1:], '`'); j >= 0 {
				b.WriteString(s[i+1 : i+1+j])
				i += j + 2
			} else {
				i++
			}
		case c == '!' && i+1 < len(s) && s[i+1] == '[':
			if label, next, ok := linkLabel(s, i+1); ok {
				b.WriteString(label)
				i = next
			} else {
				b.WriteByte(c)
				i++
			}
		case c == '[':
			if label, next, ok := linkLabel(s, i); ok {
				b.WriteString(label)
				i = next
			} else {
				b.WriteByte(c)
				i++
			}
		case c == '*' || c == '_' || c == '~':
			i++
		default:
			b.WriteByte(c)
			i++
		}
	}
	return strings.TrimSpace(b.String())
}

// linkLabel parses an inline link starting at the '[' at s[start] and
// returns the plain text of its label and the index just past the
// destination. ok is false when s[start:] is not an inline link.
func linkLabel(s string, start int) (string, int, bool) {
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth > 0 {
				continue
			}
			if i+1 >= len(s) || s[i+1] != '(' {
				return "", 0, false
			}
			closing := strings.IndexByte(s[i+2:], ')')
			if closing < 0 {
				return "", 0, false
			}
			return plainHeadingText(s[start+1 : i]), i + 2 + closing + 1, true
		}
	}
	return "", 0, false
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
