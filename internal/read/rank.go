// Passage chunking and BM25 ranking for the --for view (DESIGN §7,
// job 0063 task 2): the preamble is one heading-less chunk, a section
// splits at paragraph boundaries and packs greedily under the passage
// cap, and the chunks are ranked positive-only with rune-count lengths.
package read

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

const (
	// passageRunes bounds one --for passage: heading line plus packed
	// paragraphs. A single paragraph over it is one whole passage.
	passageRunes = 900
	// passageLimit is the --for top-N: up to three ranked passages.
	passageLimit = 3

	// BM25 constants (DESIGN §7 view-payload block).
	bm25K1 = 1.2
	bm25B  = 0.75
)

// passage is one rankable --for chunk: its text (the heading line
// included when it has a parent) and the parent outline entry the
// payload reports. headed says the text starts with a section's heading
// line: a section passage carries it, a preamble passage is headless, so
// its first line is data even when it opens with "# ". Chunks are built
// in document order, which is the tie-break the rank keeps.
type passage struct {
	text   string
	parent Section
	headed bool
}

// passageChunks splits the extraction artifact into rankable passages in
// document order: the preamble first as heading-less chunks packed at its
// paragraph boundaries, then each section's chunk split at paragraph
// boundaries after its heading line.
func passageChunks(ex *extraction) []passage {
	var out []passage
	if strings.TrimSpace(ex.preamble) != "" {
		for _, text := range packParagraphs("", ex.preamble) {
			out = append(out, passage{text: text})
		}
	}
	for i, s := range ex.sections {
		for _, text := range sectionPassages(s.chunk) {
			out = append(out, passage{text: text, parent: ex.outline[i], headed: true})
		}
	}
	return out
}

// sectionPassages splits one section chunk into passages: the heading
// line is carried by every passage it starts, and paragraphs are packed
// greedily while the heading plus the packed paragraphs stays within
// passageRunes. A single paragraph over the cap is one whole passage,
// never split; the first paragraph always joins the heading line. A
// chunk with no body at all - a heading-only section - is one passage
// carrying its heading line, so a query naming it still finds it.
func sectionPassages(chunk string) []string {
	heading, body := firstLine(chunk)
	return packParagraphs(heading, body)
}

// packParagraphs packs paragraphs at blank lines greedily under
// passageRunes, each passage starting with heading (empty for a
// heading-less preamble). The first paragraph always joins the heading
// line even when that alone exceeds the cap; a single paragraph over the
// cap is one whole passage. Fences and table rows are atomic:
// splitParagraphs never cuts one, so an oversize fenced block stays whole
// here too and a table's rows pack greedily as paragraphs, a row never cut
// mid-line. With no paragraphs at all, a heading alone is still a passage.
func packParagraphs(heading, body string) []string {
	start := func(p string) string {
		if heading == "" {
			return p
		}
		return heading + "\n\n" + p
	}

	var out []string
	cur := ""
	first := true
	for _, p := range splitParagraphs(body) {
		switch {
		case first:
			// The first paragraph always joins the heading line, even
			// when that alone exceeds the cap.
			first = false
			cur = start(p)
		case runeCount(cur+"\n\n"+p) <= passageRunes:
			cur += "\n\n" + p
		default:
			out = append(out, cur)
			cur = start(p)
		}
	}
	if first {
		// No paragraphs: a heading-only block is its own passage.
		if heading != "" {
			out = append(out, heading)
		}
		return out
	}
	return append(out, cur)
}

// firstLine splits s at its first newline, trimming the heading line and
// leaving the body as written: a body line's trailing CRs and indent are
// classification data (a would-be closer with two CRs, a delimiter's valid
// indent), never edge whitespace for this split.
func firstLine(s string) (string, string) {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i]), s[i+1:]
	}
	return strings.TrimSpace(s), ""
}

// splitParagraphs splits markdown body text into the units --for packs,
// returning the blocks in order. A blank line (whitespace-only line run)
// ends a block. Two shapes are atomic:
//
//   - A fenced code block is one unit: fences are tracked by extract.go's
//     shared raw-line fenceOpen/fenceClose, so an opener needs at most
//     three leading ASCII spaces, a run of three or more backticks or
//     tildes, and no backtick after a backtick run; only a line with the
//     same indentation rule, the same character at least as long, and
//     nothing but spaces or tabs after it closes it. A four-backtick block
//     is atomic like a three-backtick one, its inner ``` line and blank
//     lines are content, and an unclosed fence runs to the end of input.
//   - A table row line - one whose first non-space character is a pipe -
//     is one unit of its own: it ends the running paragraph and is emitted
//     trimmed, so consecutive rows become consecutive units that
//     packParagraphs then packs greedily. A row line is never cut, because
//     a unit is never cut, and it never opens or closes a fence (that test
//     comes first, so a row inside a fence stays content).
//
// A fence-shaped marker line fenceOpen refused marks its block raw, so a
// retained four-space marker line keeps its literal indentation and rankingText
// cannot read it as a fence; a block that retained a raw line keeps every line
// as stored after its leading edge through blockText, so a valid delimiter
// indent and a would-be closer's trailing CRs survive. That leading edge is
// trimmed unless the first content line is itself delimiter-shaped, so ordinary
// prose ahead of a marker is trimmed as before and a leading inline span keeps
// its indent.
func splitParagraphs(body string) []string {
	var out []string
	var cur []string
	var fenceMark byte
	fenceRun := 0
	raw := false
	flush := func() {
		if len(cur) == 0 {
			return
		}
		if text := blockText(cur, raw); text != "" {
			out = append(out, text)
		}
		cur = cur[:0]
		raw = false
	}
	for _, line := range strings.Split(body, "\n") {
		if fenceRun > 0 {
			cur = append(cur, line)
			if fenceClose(line, fenceMark, fenceRun) {
				fenceRun = 0
			}
			continue
		}
		if mark, run, ok := fenceOpen(line); ok {
			fenceMark, fenceRun, raw = mark, run, true
			cur = append(cur, line)
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "|") {
			flush()
			out = append(out, trimmed)
			continue
		}
		if trimmed == "" {
			flush()
			continue
		}
		if _, _, ok := fenceOpen(trimmed); ok {
			// Trimming this line would hand consumers a fence the raw line
			// never opened: keep the block raw so its literal indentation
			// survives and the one classifier still reads the same answer.
			raw = true
		}
		cur = append(cur, line)
	}
	flush()
	return out
}

// rankPassages scores every passage with BM25 over its rune-count length
// and returns the positive-scoring ones by score descending, ties by
// document order, at most passageLimit. A passage carrying no query term
// scores zero and is never a filler result.
func rankPassages(ps []passage, query string) []passage {
	if len(ps) == 0 {
		return nil
	}
	qterms := queryTerms(query)
	if len(qterms) == 0 {
		return nil
	}

	docs := make([]map[string]int, len(ps))
	lens := make([]int, len(ps))
	total := 0
	df := make(map[string]int, len(qterms))
	for i, p := range ps {
		docs[i] = map[string]int{}
		// Ranking text is the passage's plain prose: a link label and
		// ordinary text score, its destination never (M3's
		// stripLinkTargets precedent), and a fenced code block is
		// content left untouched. The emitted passage content stays
		// markdown. The BM25 length term measures that same plain text,
		// so a long URL cannot move a passage's score.
		plain := rankingText(p.text)
		for _, t := range tokenize(plain) {
			docs[i][t]++
		}
		lens[i] = runeCount(plain)
		total += lens[i]
		for _, t := range qterms {
			if docs[i][t] > 0 {
				df[t]++
			}
		}
	}
	avgdl := float64(total) / float64(len(ps))
	n := len(ps)

	type scored struct {
		passage passage
		score   float64
	}
	hits := make([]scored, 0, len(ps))
	for i, p := range ps {
		score := 0.0
		for _, t := range qterms {
			tf := docs[i][t]
			if tf == 0 {
				continue
			}
			idf := math.Log(1 + (float64(n)-float64(df[t])+0.5)/(float64(df[t])+0.5))
			denom := float64(tf) + bm25K1*(1-bm25B+bm25B*float64(lens[i])/avgdl)
			score += idf * (float64(tf) * (bm25K1 + 1)) / denom
		}
		if score > 0 {
			hits = append(hits, scored{passage: p, score: score})
		}
	}

	// ps arrives in document order, so a stable sort keeps ties there.
	sort.SliceStable(hits, func(a, b int) bool { return hits[a].score > hits[b].score })
	out := make([]passage, 0, min(len(hits), passageLimit))
	for _, h := range hits {
		if len(out) == passageLimit {
			break
		}
		out = append(out, h.passage)
	}
	return out
}

// rankingText returns the text a passage is ranked on: its plain prose.
// Link and image labels and ordinary text stay, link and image
// destinations are dropped; code keeps every line as written, because its
// text is content and call syntax like dispatch(handler)(request) is not a
// link target. That holds for a fenced block and for an inline code span
// alike: a span is a run of N backticks closed by the next run of N
// (slug.go's inlinePieces scanner), its body scoring verbatim with
// nothing stripped. Fences use extract.go's shared raw-line fenceOpen and
// fenceClose, so an indented marker line outside a fence is prose and its
// destination is dropped like any other, and a four-backtick block's inner
// ``` line stays inert.
func rankingText(s string) string {
	lines := strings.Split(s, "\n")
	var fenceMark byte
	fenceRun := 0
	for i, line := range lines {
		if fenceRun > 0 {
			if fenceClose(line, fenceMark, fenceRun) {
				fenceRun = 0
			}
			continue
		}
		if mark, run, ok := fenceOpen(line); ok {
			fenceMark, fenceRun = mark, run
			continue
		}
		lines[i] = stripDestinations(line)
	}
	return strings.Join(lines, "\n")
}

// stripDestinations drops the "(destination)" run of an inline link or
// image, keeping the label text. The destination is parsed with balanced
// parentheses and backslash escapes (slug.go's linkLabel grammar), so
// Foo_(bar) is dropped whole; the first-')' rule would leak its tail into
// the tokens. Unbalanced parens are not a destination and stay as text.
// An inline code span is code, not a link: its body is copied verbatim and
// nothing inside it is stripped, so handlers[i](request) in backticks
// keeps its tokens. A backslash escape is consumed with its character
// (slug.go's escapable), so an escaped backtick is literal text and can
// neither open nor close a span. A backtick run that never pairs is
// literal text.
func stripDestinations(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '\\' && i+1 < len(s) && escapable(s[i+1]) {
			b.WriteString(s[i : i+2])
			i += 2
			continue
		}
		if s[i] == '`' {
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			if end := codeSpanEnd(s, i+n, n); end >= 0 {
				b.WriteString(s[i : end+n])
				i = end + n
				continue
			}
			b.WriteString(s[i : i+n])
			i += n
			continue
		}
		if s[i] == ']' && i+1 < len(s) && s[i+1] == '(' {
			if end := destinationEnd(s, i+2); end >= 0 {
				i = end + 1
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// codeSpanEnd returns the index where the run of n backticks closing a
// code span opened at start begins, or -1 when no run of exactly n
// follows (slug.go's inlinePieces: a longer run is inner text, not a
// close). A backslash escape is consumed with its character, so an
// escaped backtick never closes a span.
func codeSpanEnd(s string, start, n int) int {
	for i := start; i < len(s); {
		if s[i] == '\\' && i+1 < len(s) && escapable(s[i+1]) {
			i += 2
			continue
		}
		if s[i] != '`' {
			i++
			continue
		}
		m := 1
		for i+m < len(s) && s[i+m] == '`' {
			m++
		}
		if m == n {
			return i
		}
		i += m
	}
	return -1
}

// destinationEnd returns the index of the ')' closing a link destination
// that starts at start, or -1 when the parens never balance.
func destinationEnd(s string, start int) int {
	depth := 1
	for i := start; i < len(s); i++ {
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
				return i
			}
		}
	}
	return -1
}

// queryTerms returns the distinct query terms in first-appearance order.
func queryTerms(query string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tokenize(query) {
		if seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

// tokenize splits text into lowercase terms: runs of letters, digits and
// marks. Everything else is a separator.
func tokenize(s string) []string {
	var out []string
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		if b.Len() > 0 {
			out = append(out, b.String())
			b.Reset()
		}
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}
