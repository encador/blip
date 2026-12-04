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
	return &idSink{used: map[string]bool{}, next: map[string]int{}}
}

type idSink struct {
	used map[string]bool
	// next is the per-base smallest suffix not yet known to be used: the
	// first occurrence of a base keeps the bare slug, and every later one
	// resumes here, so assignment never rescans the whole id space.
	next map[string]int
}

// id returns the title's unique id. The first occurrence of a base keeps
// the bare slug; a later one takes base-n with n the smallest unused
// suffix, the counter resuming at that base's last answer and advancing
// past an id another base's suffixed form already claimed (a-2 can be
// taken by a heading of its own before a's own repeat). The result is
// identical to a rescan from 2 on every collision, in document order, at
// linear total cost.
func (s *idSink) id(title string) string {
	base := slugify(title)
	if base == "" {
		base = "section"
	}
	id := base
	if s.used[id] {
		n := s.next[base]
		if n < 2 {
			n = 2
		}
		for s.used[fmt.Sprintf("%s-%d", base, n)] {
			n++
		}
		id = fmt.Sprintf("%s-%d", base, n)
		s.next[base] = n + 1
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
//
// Fence tracking has CommonMark's shape, local to the splitter: rank.go
// and the cap cascade carry their own classifiers over trimmed lines and
// keep them. A fence opens only on a raw line with at most three leading
// spaces and no leading tab, then a run of three or more backticks or
// tildes whose remainder - the info string - carries no backtick: that is
// rank.go's fenceStart rule, and it is what keeps a line-start ```code```
// span a code span instead of a fence. It closes only on a raw line with
// at most three leading spaces, the same character repeated at least as
// long as the opening run, and nothing but spaces or tabs after it
// (extract.go's fenceClose shape). While a fence is open no line is a
// heading, however much it looks like one.
func splitSections(markdown string) (string, []mdSection) {
	type heading struct {
		start int
		level int
		title string
	}
	var heads []heading
	var fenceMark byte
	fenceRun := 0
	for i := 0; i < len(markdown); {
		end := strings.IndexByte(markdown[i:], '\n')
		lineEnd := len(markdown)
		if end >= 0 {
			lineEnd = i + end
		}
		line := markdown[i:lineEnd]
		switch {
		case fenceRun > 0:
			if splitFenceEnds(line, fenceMark, fenceRun) {
				fenceRun = 0
			}
		default:
			if mark, run, ok := splitFenceStart(line); ok {
				fenceMark, fenceRun = mark, run
			} else if headingCandidate(line) {
				if level, title, ok := atxHeading(strings.TrimSpace(line)); ok {
					heads = append(heads, heading{start: i, level: level, title: title})
				}
			}
		}
		if lineEnd == len(markdown) {
			break
		}
		i = lineEnd + 1
	}

	if len(heads) == 0 {
		return trimBlankLines(markdown), nil
	}

	preamble := trimBlankLines(markdown[:heads[0].start])
	sections := make([]mdSection, len(heads))
	for i := range heads {
		end := len(markdown)
		if i+1 < len(heads) {
			end = heads[i+1].start
		}
		sections[i] = mdSection{
			level: heads[i].level,
			title: heads[i].title,
			chunk: trimBlankLines(markdown[heads[i].start:end]),
		}
	}
	return preamble, sections
}

// headingCandidate reports whether a raw line may be a heading line: at
// most three leading spaces, and no tab at the indent position. CommonMark
// counts a tab as four columns, so a tab-indented line is indented code.
// A deeper line is code and never a section, and the heading text itself is
// atxHeading's business, unchanged.
func headingCandidate(line string) bool {
	indent := 0
	for indent < len(line) && line[indent] == ' ' {
		indent++
	}
	if indent > 3 {
		return false
	}
	return indent == len(line) || line[indent] != '\t'
}

// splitFenceStart returns a raw line's opening fence: its character and run
// length. The line carries at most three leading spaces (a leading tab
// disqualifies - four columns), then a run of three or more backticks or
// tildes, then an info string free of backticks. The backtick test is
// rank.go's fenceStart precedent and CommonMark's own rule, and it is why
// a line-start ```code``` span, a fence-like run closed on the same line,
// is never a fence.
func splitFenceStart(line string) (mark byte, run int, ok bool) {
	indent := 0
	for indent < len(line) && line[indent] == ' ' {
		indent++
	}
	if indent > 3 {
		return 0, 0, false
	}
	rest := line[indent:]
	for _, m := range []byte{'`', '~'} {
		n := 0
		for n < len(rest) && rest[n] == m {
			n++
		}
		if n >= 3 && !strings.ContainsRune(rest[n:], '`') {
			return m, n, true
		}
	}
	return 0, 0, false
}

// splitFenceEnds reports whether a raw line closes the fence opened by mark
// repeated run times: at most three leading spaces (a leading tab
// disqualifies), the same character at least as long as the opening run,
// and only spaces or tabs after it. A shorter run is content inside the
// block, and trailing text keeps the fence open. A trailing CR counts as
// whitespace, not content: a CRLF body reaches the splitter with its \r
// intact (decodePassthrough keeps it; the HTML path renders LF), so the
// closer's CR is the line-ending convention and must not hold the block
// open past the headings that follow it.
func splitFenceEnds(line string, mark byte, run int) bool {
	indent := 0
	for indent < len(line) && line[indent] == ' ' {
		indent++
	}
	if indent > 3 {
		return false
	}
	rest := line[indent:]
	n := 0
	for n < len(rest) && rest[n] == mark {
		n++
	}
	return n >= run && strings.Trim(rest[n:], " \t\r") == ""
}

// trimBlankLines drops leading and trailing whitespace-only lines from one
// span, keeping every content line verbatim: a code line's indentation is
// never stripped, and a preamble's first-line indent survives. A span of
// whitespace-only lines alone trims to the empty string.
func trimBlankLines(span string) string {
	if strings.TrimSpace(span) == "" {
		return ""
	}
	for {
		i := strings.IndexByte(span, '\n')
		if i < 0 || strings.TrimSpace(span[:i]) != "" {
			break
		}
		span = span[i+1:]
	}
	for {
		i := strings.LastIndexByte(span, '\n')
		if i < 0 || strings.TrimSpace(span[i+1:]) != "" {
			break
		}
		span = span[:i]
	}
	return span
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

// assemble renders the final content under the char cap by the absolute
// cap cascade: whole sections drop from the tail first, and when not even
// the first section fits it is cut within at its internal boundaries -
// trailing paragraphs whole, then lines, then runes. A section is never
// reduced below its heading line, and a headingless body is preamble-only
// and rides the same cascade. The truncation flag is the cascade's own
// outcome, never merely the fact that the cascade ran: a body that lands
// exactly at the cap by the fit measure (its terminator's newline is the
// accepted overshoot) drops and cuts nothing, so it is not truncated.
func assemble(preamble string, sections []mdSection, maxChars int) (string, bool) {
	parts := chunks(sections)
	if joinedTotal(preamble, parts) <= maxChars {
		// The whole body fits the cap: nothing was dropped or cut.
		return joinParts(preamble, parts, ""), false
	}
	r := capCascade(preamble, parts, maxChars, true)
	return r.content("sections"), r.truncated()
}

func chunks(sections []mdSection) []string {
	out := make([]string, len(sections))
	for i, s := range sections {
		out[i] = s.chunk
	}
	return out
}

// capResult is one payload's cascade outcome: the prefix as emitted (cut
// when it was the oversize item), the whole items kept ahead of the
// truncation point - the first one cut within when it was the oversize
// item - and the counts the marker lines report.
type capResult struct {
	prefix       string
	parts        []string
	droppedItems int
	droppedChars int
	paras        int
	paraChars    int
	tailChars    int
}

// truncated reports whether the cap dropped or cut anything.
func (r capResult) truncated() bool {
	return r.droppedItems > 0 || r.paras > 0 || r.tailChars > 0
}

// content joins the cascade's payload: the emitted prefix, the kept item
// texts, then the marker lines - the whole-item form first (the mixed
// sections-and-paragraphs form when both were dropped), the within-item
// tail-cut form last. The marker lines are one part, line-separated, so
// they read as a single trailing block.
func (r capResult) content(noun string) string {
	parts := make([]string, 0, len(r.parts)+1)
	parts = append(parts, r.parts...)
	var markers []string
	switch {
	case r.droppedItems > 0 && r.paras > 0:
		markers = append(markers, fmt.Sprintf("… %d %s, %d paragraphs omitted (%d chars)",
			r.droppedItems, noun, r.paras, r.droppedChars+r.paraChars))
	case r.droppedItems > 0:
		markers = append(markers, omissionMarker(noun, r.droppedItems, r.droppedChars))
	case r.paras > 0:
		markers = append(markers, omissionMarker("paragraphs", r.paras, r.paraChars))
	}
	if r.tailChars > 0 {
		markers = append(markers, fmt.Sprintf("… %d chars omitted", r.tailChars))
	}
	if len(markers) > 0 {
		parts = append(parts, strings.Join(markers, "\n"))
	}
	return joinParts(r.prefix, parts, "")
}

// capCascade applies the absolute cap to one payload (DESIGN §7): whole
// items drop from the tail first, and when not even the first item fits it
// is cut within at its internal boundaries. A prefix - the default view's
// preamble, free text ahead of every item - is never cut while an item can
// still sit after it; when every item drops and the prefix alone exceeds
// the cap, the prefix is the remaining oversize item and rides the same
// cascade. Items are the parts the view joins blank-line separated.
// firstHeaded says the first item is a section chunk or passage, known to
// start with a heading line: only such an item's heading line is
// privileged, so a headless passage's "# " first line is data and is cut
// like any other line. Callers whose items are section chunks pass true;
// --for passes the top-ranked passage's own nature.
func capCascade(prefix string, items []string, maxChars int, firstHeaded bool) capResult {
	r := capResult{prefix: prefix}
	prefixWidth := partWidth(prefix)
	prefixWhole := 0
	if prefixWidth > 0 {
		prefixWhole = prefixWidth + 1
	}

	// Scan the items once, carrying the running joinParts width. The fit
	// test is monotone, so the first candidate over the cap ends the scan.
	width := prefixWidth
	kept := 0
	for kept < len(items) {
		candidate := addJoinWidth(width, partWidth(items[kept]))
		total := candidate
		if total > 0 {
			total++
		}
		if total > maxChars {
			break
		}
		width = candidate
		kept++
	}
	switch {
	case kept == len(items) && len(items) > 0:
		// Everything fits: nothing was dropped or cut.
		r.parts = items
	case kept > 0:
		// The kept prefix fits; the tail drops whole.
		r.parts = items[:kept]
	case len(items) > 0 && prefixWhole <= maxChars:
		// The prefix fits but not even the first item does: cut that item
		// within. When its heading line alone exceeds the cap it drops
		// whole, its whole chunk counted. A candidate is measured as the
		// prefix plus its own width, never rebuilt to be counted.
		fit := func(w int) bool {
			return addJoinWidth(prefixWidth, w) <= maxChars
		}
		cut, paras, paraChars, tailChars, ok := capCutOne(items[0], firstHeaded, fit)
		if ok {
			r.parts = []string{cut}
			r.paras, r.paraChars, r.tailChars = paras, paraChars, tailChars
		}
	default:
		// Every item drops whole; the prefix is the remaining oversize
		// item - a headingless body, or the preamble left alone - and is
		// cut within. The preamble privileges no line, so its cut cannot
		// fail: the rune level always fits, and ok is discarded as true.
		fit := func(w int) bool {
			return w <= maxChars
		}
		cut, paras, paraChars, tailChars, _ := capCutOne(prefix, false, fit)
		r.prefix = cut
		r.paras, r.paraChars, r.tailChars = paras, paraChars, tailChars
	}
	r.droppedItems = len(items) - len(r.parts)
	for _, item := range items[len(r.parts):] {
		r.droppedChars += runeCount(item)
	}
	return r
}

// capCutOne cuts one oversize item at its internal boundaries, coarse to
// fine: whole trailing paragraphs drop first (blank-line separated, a
// fenced code block atomic - capBlocks' rule), then the remaining first
// paragraph at its last line boundary that fits, then at runes. A fenced
// code block is atomic at every level: it is never cut inside, so a fence
// that does not fit drops whole and is counted as a dropped paragraph,
// leaving the heading line (or only the marker for a headingless body).
// headed says the item is a section chunk or passage, known to start with
// a heading line: only then is that line privileged and never cut, so an
// item whose heading line alone exceeds the cap is dropped whole, ok
// false. A headingless item - the default view's preamble or a --for
// preamble passage - privileges no line: a first line that looks like a
// heading is data, cut like any other line, so nothing can vanish. Every
// item rides the one cascade: paragraphs, then whole lines, then runes,
// the rune level only when not even one whole line fits. fits reports
// whether a candidate text of the given rune width fits the cap; a zero
// width means no emitted text. Paragraph candidates are measured from a
// running width, while the line and rune fallbacks keep their original
// string-shaped checks over that fit.
func capCutOne(text string, headed bool, fits func(width int) bool) (kept string, paras, paraChars, tailChars int, ok bool) {
	heading, body := "", text
	if headed {
		if line, rest, isHeading := splitHeadingLine(text); isHeading {
			heading, body = line, rest
		}
	}
	join := func(blocks []string) string {
		parts := make([]string, 0, len(blocks)+1)
		if heading != "" {
			parts = append(parts, heading)
		}
		parts = append(parts, blocks...)
		return strings.Join(parts, "\n\n")
	}
	fitsText := func(text string) bool { return fits(partWidth(text)) }

	blocks := capBlocks(body)
	if len(blocks) == 0 {
		// A heading-only item has no block to cut: it is either its
		// heading line alone or it drops whole.
		if !fitsText(join(nil)) {
			return "", 0, 0, 0, false
		}
		return join(nil), 0, 0, 0, true
	}

	// Whole trailing paragraphs drop first, the first paragraph always
	// remaining as the block to cut inside. Measure the full join once,
	// then carry its width down as trailing blocks drop, so no candidate
	// prefix is rebuilt.
	n := len(blocks)
	width := joinedWidth(heading, blocks)
	for n > 1 && !fits(width) {
		n--
		w := runeCount(blocks[n])
		paraChars += w
		width -= w + 2
	}
	if fits(width) {
		return join(blocks[:n]), len(blocks) - n, paraChars, 0, true
	}
	if !fitsText(join(nil)) {
		// The heading line alone exceeds the cap: the item drops whole.
		return "", 0, 0, 0, false
	}
	if hasFence(blocks[0]) {
		// The first block is a fenced code block and does not fit even
		// without its tail: a fence is atomic, so it drops whole and is
		// counted as a dropped paragraph. The kept remainder is the
		// heading line, or nothing for a headingless body - the marker
		// alone then stands for the block.
		return join(nil), len(blocks), runeChars(blocks), 0, true
	}

	// The heading line fits alone: cut inside the first paragraph at its
	// last line boundary that fits, then at runes. The line count is a
	// monotone fit search, so binary-search it; each string candidate is
	// measured through fitsText, and only the chosen prefix is joined.
	first := blocks[0]
	dropped := len(blocks) - 1
	paraChars = runeChars(blocks[1:])
	lines := strings.Split(first, "\n")
	lo, hi := 0, len(lines)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if fitsText(join([]string{strings.Join(lines[:mid], "\n")})) {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	m := lo
	var keptPara string
	if m > 0 {
		keptPara = strings.Join(lines[:m], "\n")
	} else {
		// One line over the cap: rune-cut it exactly at the cap.
		runes := []rune(lines[0])
		lo, hi := 0, len(runes)
		for lo < hi {
			mid := (lo + hi + 1) / 2
			if fitsText(join([]string{string(runes[:mid])})) {
				lo = mid
			} else {
				hi = mid - 1
			}
		}
		keptPara = string(runes[:lo])
	}
	keptPara = strings.TrimRight(keptPara, " \t")
	return join([]string{keptPara}), dropped, paraChars, runeCount(first) - runeCount(keptPara), true
}

// capBlocks splits markdown body text at blank lines (whitespace-only line
// runs), returning the trimmed blocks in order. It tracks fences the
// CommonMark way, so a fenced code block is one atomic block and a blank
// line inside it is content, never a paragraph boundary: a fence opens with
// a run of three or more backticks or tildes, and only a line of the same
// character with a run at least as long, alone on its line, closes it.
// That is stricter than splitParagraphs' toggle, which a four-backtick
// fence (html2md's answer to an embedded triple-backtick fence) would
// close at an inner ``` line and then split at the following blank line.
// splitParagraphs keeps its own use for --for packing; the cap cascade
// uses this splitter only.
func capBlocks(body string) []string {
	var out []string
	var cur []string
	fence := "" // the opening run while inside a fence
	flush := func() {
		if len(cur) == 0 {
			return
		}
		if text := strings.TrimSpace(strings.Join(cur, "\n")); text != "" {
			out = append(out, text)
		}
		cur = cur[:0]
	}
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if fence != "" {
			cur = append(cur, line)
			if capFenceEnd(trimmed, fence) {
				fence = ""
			}
			continue
		}
		if run, ok := capFenceStart(trimmed); ok {
			fence = run
			cur = append(cur, line)
			continue
		}
		if trimmed == "" {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	return out
}

// hasFence reports whether block carries a fence opening line: a block that
// contains a fenced code block is atomic, never cut inside at a line or
// rune boundary.
func hasFence(block string) bool {
	for _, line := range strings.Split(block, "\n") {
		if _, ok := capFenceStart(strings.TrimSpace(line)); ok {
			return true
		}
	}
	return false
}

// capFenceStart returns the opening run of a fence line: a run of three or
// more backticks or tildes at the line's start (leading whitespace aside).
// No backtick may follow the run: a line-start code span (a ``` span behind
// a longer delimiter run closed on the same line) is not a fence. CommonMark
// forbids a backtick in a backtick fence's info string; rank.go's fenceStart
// applies the same test to both marks, so the cascade agrees with it.
func capFenceStart(trimmed string) (string, bool) {
	for _, mark := range []byte{'`', '~'} {
		n := 0
		for n < len(trimmed) && trimmed[n] == mark {
			n++
		}
		if n >= 3 && !strings.ContainsRune(trimmed[n:], '`') {
			return trimmed[:n], true
		}
	}
	return "", false
}

// capFenceEnd reports whether line closes the fence opened by run: the line
// is the same character repeated at least as many times, alone on its line.
// A shorter run is an inner line of the block, and trailing text keeps the
// fence open.
func capFenceEnd(trimmed, run string) bool {
	n := 0
	for n < len(trimmed) && trimmed[n] == run[0] {
		n++
	}
	return n >= len(run) && n == len(trimmed)
}

// splitHeadingLine splits an item into its heading line and body when it
// starts with an ATX heading: a section chunk and a section passage both
// carry their heading line first, and that line is never cut.
func splitHeadingLine(text string) (heading, body string, ok bool) {
	line, rest := firstLine(text)
	if _, _, isHeading := atxHeading(line); !isHeading {
		return "", "", false
	}
	return line, rest, true
}

// partWidth is one part's rune width as joinParts measures it: a
// whitespace-only part contributes nothing, so a zero width means no
// emitted text.
func partWidth(part string) int {
	if strings.TrimSpace(part) == "" {
		return 0
	}
	return runeCount(part)
}

// addJoinWidth appends one part of width w to a joinParts payload whose
// current width is width (zero when empty). A zero-width part is ignored
// and takes no separator.
func addJoinWidth(width, w int) int {
	if w == 0 {
		return width
	}
	if width > 0 {
		width += 2
	}
	return width + w
}

// joinedWidth is the rune width of joinParts without the newline it ends
// the content with: the cap measures the content itself, and that last
// newline is the body's own terminator.
func joinedWidth(prefix string, parts []string) int {
	width := addJoinWidth(0, partWidth(prefix))
	for _, p := range parts {
		width = addJoinWidth(width, partWidth(p))
	}
	return width
}

// joinedTotal is runeCount(joinParts(preamble, parts, "")): the joined
// width plus the terminating newline a nonempty payload carries.
func joinedTotal(preamble string, parts []string) int {
	if width := joinedWidth(preamble, parts); width > 0 {
		return width + 1
	}
	return 0
}

// runeChars sums the rune counts of parts.
func runeChars(parts []string) int {
	n := 0
	for _, p := range parts {
		n += runeCount(p)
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
