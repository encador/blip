// The read views (DESIGN §7): the default view is the body cascade with
// content, chars and full_chars; --outline, --section and --links each
// carry only their selected data under one per-URL rune budget.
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
	ViewLinks
)

// View is one read invocation's view selection (DESIGN §7): the kind and
// the repeatable --section values in argument order.
type View struct {
	Kind     ViewKind
	Sections []string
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
	}
	return nil, &Error{Code: "not_implemented", Message: "read view is not implemented"}
}

// The shared output budget's marker nouns (DESIGN §7): section metadata
// entries and the body's omitted items report apart.
const (
	outlineEntries = "outline entries"
	sectionEntries = "section entries"
)

// budget is one view's shared output budget: the cap bounds the whole
// returned payload. The section view draws its selected-section metadata
// entries first, then the body cascade takes the remainder. Each allocation
// records its own omission marker; no marker is ever charged against the
// cap. Array-only views ignore the budget's marker list.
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
// body's first, and are never charged against the cap. A payload the
// cascade left empty leaves the markers as the whole content.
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

// defaultPayload is the default view's payload: the full cap goes to the
// body's content cascade, while an exact decoded passthrough body that fits
// is emitted byte for byte; full_chars always counts the complete selected
// body before the cap.
func defaultPayload(ex *extraction, rawURL string, fr *FetchResult, maxChars int) *Document {
	var content string
	var truncated bool
	var fullChars int
	if ex.passthrough != "" {
		fullChars = runeCount(ex.passthrough)
		if fullChars <= maxChars {
			content = ex.passthrough
		} else {
			preview, cut, _ := assemble(ex.preamble, ex.sections, maxChars)
			content = preview
			truncated = cut || content != ex.passthrough
		}
	} else {
		content, truncated, fullChars = assemble(ex.preamble, ex.sections, maxChars)
	}

	doc := ex.document(rawURL, fr)
	doc.setContent(content, fullChars)
	doc.Truncated = truncated
	return doc
}

// outlinePayload is the --outline view: the whole-entry prefix under the
// full cap by entry weights, no marker prose, and outline as the only
// data key.
func outlinePayload(ex *extraction, rawURL string, fr *FetchResult, maxChars int) *Document {
	b := newBudget(maxChars)
	kept := b.drawEntries(outlineEntries, ex.outline)

	doc := ex.document(rawURL, fr)
	doc.Outline = make([]Section, kept)
	copy(doc.Outline, ex.outline[:kept])
	doc.Truncated = b.truncated
	return doc
}

// linksPayload is the --links view: the full cap goes to the longest
// document-order prefix of whole entries weighted by text plus URL runes.
// An entry is never clipped and a non-fitting entry stops the prefix with
// no skip-ahead; the array is [] when none fits or the page has no links,
// and truncated is the sole omission signal.
func linksPayload(ex *extraction, rawURL string, fr *FetchResult, maxChars int) *Document {
	links := make([]Link, 0, len(ex.links))
	used := 0
	for _, l := range ex.links {
		w := runeCount(l.Text) + runeCount(l.URL)
		if used+w > maxChars {
			break
		}
		used += w
		links = append(links, l)
	}

	doc := ex.document(rawURL, fr)
	doc.Links = links
	doc.Truncated = len(links) < len(ex.links)
	return doc
}

// sectionPayload is the --section view: every argument matched against
// the outline (id first, then the first exact title), all-or-nothing,
// and the matched sections in document order with their markdown chunks
// joined in the same order. Only the matched entries' sections metadata
// draw first; the remainder bounds the joined content (M3's assemble rule,
// so the joins are charged too) and drops whole matched sections from the
// end. A single matched section alone over the remainder is cut within it
// by the cascade, never emitted uncut. Metadata is emitted paired with the
// retained chunks, including an internally cut first chunk; body omission
// markers precede metadata omission markers.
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
	var chosen []int
	var candidates []Section
	for i, ok := range matched {
		if !ok {
			continue
		}
		chosen = append(chosen, i)
		candidates = append(candidates, ex.outline[i])
	}
	// The complete matched body, deduplicated in document order with no
	// preamble or unselected sections, is measured before either metadata or
	// content allocation; the join rules and terminator are the cascade's.
	parts := make([]string, len(chosen))
	for i, idx := range chosen {
		parts[i] = ex.sections[idx].chunk
	}
	fullChars := joinedTotal("", parts)

	// The full candidate list is fitted before the main field: the entries
	// of the matched sections draw from the cap, whole trailing entries
	// dropping and being counted apart from the chunks the cascade then
	// drops.
	chosen = chosen[:b.drawEntries(sectionEntries, candidates)]
	parts = parts[:len(chosen)]
	r := capCascade("", parts, b.remaining, true)

	doc := ex.document(rawURL, fr)
	sections := make([]Section, len(r.parts))
	for i := range r.parts {
		sections[i] = ex.outline[chosen[i]]
	}
	doc.Sections = sections
	doc.setContent(b.compose(r.content("sections")), fullChars)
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

// maxEchoRunes bounds every error message's echo of caller input
// (DESIGN §6).
const maxEchoRunes = 200

// truncateEcho cuts an error echo at maxEchoRunes and reports whether it cut.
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
