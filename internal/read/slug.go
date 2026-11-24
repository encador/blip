// Section slugs and the markdown splitting the document model is built
// from.
package read

import (
	"fmt"
	"strings"
)

// mdSection is one heading-started chunk of the article's markdown.
type mdSection struct {
	level int
	title string
	chunk string
}

// newIDSink returns a slug de-duplicator: the first occurrence of a slug
// keeps it and later ones get a numeric suffix (service, service-2).
func newIDSink() *idSink {
	return &idSink{used: map[string]int{}}
}

type idSink struct {
	used map[string]int
}

func (s *idSink) id(title string) string {
	base := slugify(title)
	if base == "" {
		base = "section"
	}
	s.used[base]++
	if n := s.used[base]; n > 1 {
		return fmt.Sprintf("%s-%d", base, n)
	}
	return base
}

// slugify lowercases a heading and folds every run of non-alphanumerics
// into a single dash, trimming dashes at both ends.
func slugify(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		case r > 127 && (isLetter(r) || isDigit(r)):
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		default:
			dash = true
		}
	}
	return b.String()
}

func isLetter(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || (r > 127 && strings.ToLower(string(r)) != strings.ToUpper(string(r)))
}
func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// splitSections splits the article markdown at heading lines (outside
// fenced code), returning the preamble before the first heading and one
// chunk per heading. htmlTitles, when it aligns with the markdown heading
// count, supplies the heading text as extracted from the DOM.
func splitSections(markdown string, htmlTitles []string) (string, []mdSection) {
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

	if len(htmlTitles) == len(heads) {
		for i := range heads {
			if htmlTitles[i] != "" {
				heads[i].title = htmlTitles[i]
			}
		}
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
// and text.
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
	text := strings.TrimSpace(line[level:])
	text = strings.TrimSpace(strings.TrimRight(text, "#"))
	return level, text, true
}

// assemble renders the final content under the char cap: sections are
// dropped whole from the end until the kept content fits, and when
// sections were dropped the truncation marker is appended. The marker
// (and the first-section-exceeds rule) never cut a section.
func assemble(preamble string, sections []mdSection, maxChars int) (string, bool) {
	full := joinParts(preamble, chunks(sections), "")
	if runeCount(full) <= maxChars {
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
	switch {
	case kept == 0 && len(sections) > 0:
		// The first section alone exceeds the cap: keep it whole and
		// add no marker.
		return joinParts(preamble, chunks(sections[:1]), ""), true
	case kept == len(sections):
		// Nothing droppable (only the preamble is oversize).
		return full, true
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
