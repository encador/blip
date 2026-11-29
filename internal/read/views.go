// The read views (DESIGN §7, job 0063): the default view is Extract
// unchanged; --outline and --links are the task 1 views, --section and
// --for (chunked and ranked in rank.go) are task 2. Every view draws its
// payload from one shared output budget, allocated navigation-first
// (DESIGN §7, 2026-11-28): the outline, then the view's sections metadata,
// then the main field from the remainder.
package read

import (
	"fmt"
	"strconv"
	"strings"
)

// ViewKind selects one of the read views onto the document model.
type ViewKind int

const (
	ViewDefault ViewKind = iota
	ViewOutline
	ViewSection
	ViewFor
	ViewLinks
)

// View is one read invocation's view selection (DESIGN §7): the kind,
// the repeatable --section values in argument order, and the --for
// query.
type View struct {
	Kind     ViewKind
	Sections []string
	ForQuery string
}

// ExtractView is Extract with a view selection. The default view is
// byte-identical to Extract (pinned). The failure taxonomy is part of
// building the extraction artifact, so a needs_js or empty page fails
// before any view shapes the payload.
func ExtractView(rawURL string, fr *FetchResult, v View, maxChars int) (*Document, error) {
	if maxChars == 0 {
		maxChars = defaultMaxChars
	}
	if v.Kind == ViewDefault {
		return Extract(rawURL, fr, maxChars)
	}
	switch v.Kind {
	case ViewOutline:
		ex, err := buildExtraction(fr)
		if err != nil {
			return nil, err
		}
		return outlinePayload(ex, rawURL, fr, maxChars), nil
	case ViewLinks:
		ex, err := buildExtraction(fr)
		if err != nil {
			return nil, err
		}
		return linksPayload(ex, rawURL, fr, maxChars), nil
	case ViewSection:
		ex, err := buildExtraction(fr)
		if err != nil {
			return nil, err
		}
		return sectionPayload(ex, v.Sections, rawURL, fr, maxChars)
	case ViewFor:
		ex, err := buildExtraction(fr)
		if err != nil {
			return nil, err
		}
		return forPayload(ex, rawURL, fr, v.ForQuery, maxChars)
	}
	return nil, &Error{Code: "not_implemented", Message: "read view is not implemented"}
}

// The shared output budget's marker nouns (DESIGN §7, 2026-11-28): every
// field reports its own omissions, the outline's entries and the view's
// sections metadata entries apart from the main field's items.
const (
	outlineEntries = "outline entries"
	sectionEntries = "section entries"
)

// budget is one view's shared output budget: the cap bounds the whole
// returned payload, allocated navigation-first. The outline draws first,
// then the view's sections metadata entries, then the main field from the
// remainder. Each allocation records its own omission marker, in that
// order; no marker is ever charged against the cap.
type budget struct {
	remaining int
	markers   []string
	truncated bool
}

func newBudget(maxChars int) *budget { return &budget{remaining: maxChars} }

// drawEntries fits a list of model entries by entry weight - whole
// trailing entries drop, their weight summed into the field's marker - and
// charges the kept entries against the budget. It returns the number kept;
// the caller keeps the same prefix of its own entry list.
func (b *budget) drawEntries(noun string, entries []Section) int {
	if len(entries) == 0 {
		return 0
	}
	weights := make([]int, len(entries))
	for i, s := range entries {
		weights[i] = entryWeight(s)
	}
	kept, droppedChars, truncated := capItems(weights, b.remaining)
	for _, w := range weights[:kept] {
		b.remaining -= w
	}
	if truncated {
		b.truncated = true
		b.markers = append(b.markers, omissionMarker(noun, len(entries)-kept, droppedChars))
	}
	return kept
}

// compose joins the main field's payload with the field markers the budget
// recorded: the markers follow the payload each on its own line, the
// outline's first, and are never charged against the cap. A payload the
// cascade left empty leaves the markers as the whole content, the outline
// view's shape.
func (b *budget) compose(payload string) string {
	if len(b.markers) == 0 {
		return payload
	}
	return joinParts("", []string{strings.TrimRight(payload, "\n"), strings.Join(b.markers, "\n")}, "")
}

// entryWeight is the contract's entry weight: an outline or sections
// metadata entry weighs its own serialized runes - its id, its title, and
// the decimal digits of its level and chars - never the body it points at.
func entryWeight(s Section) int {
	return runeCount(s.ID) + runeCount(s.Title) + len(strconv.Itoa(s.Level)) + len(strconv.Itoa(s.Chars))
}

// defaultPayload is the default view's payload: the outline draws first,
// then the body's content cascade takes the remainder.
func defaultPayload(ex *extraction, rawURL string, fr *FetchResult, maxChars int) *Document {
	b := newBudget(maxChars)
	keptOutline := b.drawEntries(outlineEntries, ex.outline)
	content, truncated := assemble(ex.preamble, ex.sections, b.remaining)

	doc := ex.document(rawURL, fr)
	doc.Outline = ex.outline[:keptOutline]
	doc.Content = b.compose(content)
	doc.Chars = runeCount(doc.Content)
	doc.Truncated = truncated || b.truncated
	return doc
}

// outlinePayload is the --outline view: the outline entries unchanged,
// content empty unless the cap dropped some, sections and links empty. The
// view's payload is the outline alone, so it draws the whole cap.
func outlinePayload(ex *extraction, rawURL string, fr *FetchResult, maxChars int) *Document {
	b := newBudget(maxChars)
	kept := b.drawEntries(outlineEntries, ex.outline)

	doc := ex.document(rawURL, fr)
	doc.Outline = ex.outline[:kept]
	doc.Content = b.compose("")
	doc.Chars = runeCount(doc.Content)
	doc.Truncated = b.truncated
	return doc
}

// linksPayload is the --links view: the outline draws first, then the
// main-content links in document order from the remainder, content empty
// unless the remainder cut some. The remainder bounds the cumulative
// text+url chars per entry: whole trailing links drop, and a single link
// alone over the remainder is cut within it - the cut lands on the text
// first, the URL intact whenever it fits, and a URL alone over the
// remainder is rune-cut with the text emptied - so no entry is ever
// emitted over the remainder. A non-positive remainder draws nothing: every
// link drops whole and the marker counts them all.
func linksPayload(ex *extraction, rawURL string, fr *FetchResult, maxChars int) *Document {
	b := newBudget(maxChars)
	keptOutline := b.drawEntries(outlineEntries, ex.outline)
	maxChars = b.remaining

	weights := make([]int, len(ex.links))
	for i, l := range ex.links {
		weights[i] = runeCount(l.Text) + runeCount(l.URL)
	}
	links := make([]Link, 0, len(ex.links))
	used := 0
	for _, w := range weights {
		if used+w > maxChars {
			break
		}
		used += w
		links = append(links, ex.links[len(links)])
	}

	var payload string
	var markers []string
	if len(links) < len(ex.links) {
		droppedChars := 0
		for _, w := range weights[len(links):] {
			droppedChars += w
		}
		switch {
		case maxChars <= 0:
			// A non-positive remainder produces nothing: a cut within zero
			// chars would emit a phantom empty text+url entry, so every link
			// drops whole and the marker counts them all.
			markers = append(markers, omissionMarker("links", len(ex.links), droppedChars))
		case len(links) > 0:
			markers = append(markers, omissionMarker("links", len(ex.links)-len(links), droppedChars))
		default:
			// Not even the first link fits: cut it within, the text first,
			// within what the outline left of the cap.
			cutText, cutURL, cut := cutLink(ex.links[0], maxChars)
			links = append(links, Link{Text: cutText, URL: cutURL})
			droppedChars -= weights[0]
			if len(ex.links) > 1 {
				markers = append(markers, omissionMarker("links", len(ex.links)-1, droppedChars))
			}
			if cut > 0 {
				markers = append(markers, fmt.Sprintf("… %d chars omitted", cut))
			}
		}
	}

	if len(markers) > 0 {
		payload = joinParts("", []string{strings.Join(markers, "\n")}, "")
	}

	doc := ex.document(rawURL, fr)
	doc.Outline = ex.outline[:keptOutline]
	doc.Links = links
	doc.Content = b.compose(payload)
	doc.Chars = runeCount(doc.Content)
	doc.Truncated = payload != "" || b.truncated
	return doc
}

// cutLink cuts one link alone over the cap: the cut lands on the text
// first, the URL intact whenever it fits, and a URL alone over the cap is
// rune-cut with the text emptied. It returns the kept text and URL and the
// chars cut from the entry.
func cutLink(l Link, maxChars int) (text, url string, cutChars int) {
	urlRunes := []rune(l.URL)
	textRunes := []rune(l.Text)
	if len(urlRunes) <= maxChars {
		room := maxChars - len(urlRunes)
		if room >= len(textRunes) {
			return l.Text, l.URL, 0
		}
		return string(textRunes[:room]), l.URL, len(textRunes) - room
	}
	return "", string(urlRunes[:maxChars]), len(textRunes) + len(urlRunes) - maxChars
}

// sectionPayload is the --section view: every argument matched against
// the outline (id first, then the first exact title), all-or-nothing,
// and the matched sections in document order with their markdown chunks
// joined in the same order. The outline and the matched entries' sections
// metadata draw first; the remainder bounds the joined content (M3's
// assemble rule, so the joins are charged too) and drops whole matched
// sections from the end; a single matched section alone over the remainder
// is cut within it by the cascade, never emitted uncut.
func sectionPayload(ex *extraction, args []string, rawURL string, fr *FetchResult, maxChars int) (*Document, error) {
	matched := make([]bool, len(ex.sections))
	var missing []string
	for _, arg := range args {
		i := matchSection(ex, arg)
		if i < 0 {
			missing = append(missing, arg)
			continue
		}
		matched[i] = true
	}
	if len(missing) > 0 {
		quoted := make([]string, len(missing))
		truncated := false
		for i, m := range missing {
			echo, cut := truncateEcho(m)
			quoted[i] = fmt.Sprintf("%q", echo)
			truncated = truncated || cut
		}
		message := "no section named " + strings.Join(quoted, ", ")
		if truncated {
			message += fmt.Sprintf(" (value truncated at %d runes)", maxEchoRunes)
		}
		return nil, &Error{Code: CodeNoSection, Message: message}
	}

	b := newBudget(maxChars)
	keptOutline := b.drawEntries(outlineEntries, ex.outline)

	var chosen []int
	var candidates []Section
	for i, ok := range matched {
		if !ok {
			continue
		}
		chosen = append(chosen, i)
		candidates = append(candidates, ex.outline[i])
	}
	// The full candidate list is fitted before the main field: the entries
	// of the matched sections draw from the remainder, whole trailing
	// entries dropping and being counted apart from the chunks the cascade
	// then drops.
	chosen = chosen[:b.drawEntries(sectionEntries, candidates)]

	parts := make([]string, len(chosen))
	for i, idx := range chosen {
		parts[i] = ex.sections[idx].chunk
	}
	r := capCascade("", parts, b.remaining, true)

	doc := ex.document(rawURL, fr)
	doc.Outline = ex.outline[:keptOutline]
	sections := make([]Section, len(r.parts))
	for i := range r.parts {
		sections[i] = ex.outline[chosen[i]]
	}
	doc.Sections = sections
	doc.Content = b.compose(r.content("sections"))
	doc.Chars = runeCount(doc.Content)
	doc.Truncated = r.truncated() || b.truncated
	return doc, nil
}

// matchSection finds the section one --section value addresses: an exact
// id match wins outright, otherwise the first section in document order
// whose plain-text title matches exactly. It returns -1 when nothing
// matches.
func matchSection(ex *extraction, arg string) int {
	for i, s := range ex.outline {
		if s.ID == arg {
			return i
		}
	}
	for i, s := range ex.outline {
		if s.Title == arg {
			return i
		}
	}
	return -1
}

// forPayload is the --for view: BM25-ranked passages (positive only, up
// to three), each reported under its parent section entry, the passages
// joined in rank order with their heading lines. All scores zero is
// no_match, never a document-order fallback. The outline and the passages'
// parent entries draw first; the remainder bounds the joined passage
// content (M3's assemble rule) and drops whole passages from the rank tail;
// a single passage alone over the remainder is cut within it by the
// cascade.
func forPayload(ex *extraction, rawURL string, fr *FetchResult, query string, maxChars int) (*Document, error) {
	ranked := rankPassages(passageChunks(ex), query)
	if len(ranked) == 0 {
		echo, truncated := truncateEcho(query)
		message := fmt.Sprintf("no passage matched %q", echo)
		if truncated {
			message += fmt.Sprintf(" (query truncated at %d runes)", maxEchoRunes)
		}
		return nil, &Error{Code: CodeNoMatch, Message: message}
	}

	b := newBudget(maxChars)
	keptOutline := b.drawEntries(outlineEntries, ex.outline)

	// The passages' parent entries are the view's sections metadata: they
	// weigh their own serialized runes with the passage's own length for
	// chars, and the full candidate list is fitted before the passages take
	// the remainder.
	candidates := make([]Section, len(ranked))
	for i, p := range ranked {
		candidates[i] = p.parent
		candidates[i].Chars = runeCount(p.text)
	}
	ranked = ranked[:b.drawEntries(sectionEntries, candidates)]

	parts := make([]string, len(ranked))
	for i, p := range ranked {
		parts[i] = p.text
	}
	// The first item is the one the cascade cuts within, so its nature - a
	// section passage carries its heading line, a headless preamble passage
	// does not - decides whether a "# " first line is privileged.
	firstHeaded := len(ranked) > 0 && ranked[0].headed
	r := capCascade("", parts, b.remaining, firstHeaded)

	doc := ex.document(rawURL, fr)
	doc.Outline = ex.outline[:keptOutline]
	sections := make([]Section, len(r.parts))
	for i := range r.parts {
		sections[i] = ranked[i].parent
		sections[i].Chars = runeCount(r.parts[i])
	}
	doc.Sections = sections
	doc.Content = b.compose(r.content("passages"))
	doc.Chars = runeCount(doc.Content)
	doc.Truncated = r.truncated() || b.truncated
	return doc, nil
}

// maxEchoRunes bounds every error message's echo of caller input
// (DESIGN §6).
const maxEchoRunes = 200

// truncateEcho cuts a query echo at maxEchoRunes and reports whether it cut.
func truncateEcho(s string) (string, bool) {
	runes := []rune(s)
	if len(runes) <= maxEchoRunes {
		return s, false
	}
	return string(runes[:maxEchoRunes]), true
}

// capItems fits whole items by their weights: the trailing rest drops and
// is counted. Entries are never cut, so the cap only selects them - an
// item that alone exceeds the cap drops like any other. The marker is
// never charged against the cap.
func capItems(weights []int, maxChars int) (kept, droppedChars int, truncated bool) {
	used := 0
	for kept < len(weights) && used+weights[kept] <= maxChars {
		used += weights[kept]
		kept++
	}
	if kept == len(weights) {
		// The whole list fits: nothing was dropped, so no marker.
		return kept, 0, false
	}
	for _, w := range weights[kept:] {
		droppedChars += w
	}
	return kept, droppedChars, true
}

// omissionMarker is the marker text alone, without the trailing newline
// joinParts adds: a content payload joins it as its last part.
func omissionMarker(noun string, dropped, chars int) string {
	return fmt.Sprintf("… %d %s omitted (%d chars)", dropped, noun, chars)
}
