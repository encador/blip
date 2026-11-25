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
// payload reports. Chunks are built in document order, which is the
// tie-break the rank keeps.
type passage struct {
	text   string
	parent Section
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
			out = append(out, passage{text: text, parent: ex.outline[i]})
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
// cap is one whole passage. Fences are atomic: splitParagraphs never cuts
// one, so an oversize fenced block stays whole here too. With no
// paragraphs at all, a heading alone is still a passage.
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
// the body's surrounding whitespace.
func firstLine(s string) (string, string) {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i]), s[i+1:]
	}
	return s, ""
}

// splitParagraphs splits markdown body text at blank lines (whitespace-
// only line runs), returning the trimmed blocks in order. A fenced code
// block is one atomic unit: fences are tracked the way splitSections
// tracks them, so a blank line inside a fence is content, never a
// paragraph boundary.
func splitParagraphs(body string) []string {
	var out []string
	var cur []string
	inFence := false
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
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			cur = append(cur, line)
			continue
		}
		if trimmed == "" && !inFence {
			flush()
			continue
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
		// Ranking text is the passage's plain text: a link label scores,
		// its destination never (M3's stripLinkTargets precedent). The
		// emitted passage content stays markdown.
		for _, t := range tokenize(stripLinkTargets(p.text)) {
			docs[i][t]++
		}
		lens[i] = runeCount(p.text)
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
