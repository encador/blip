// The read views (DESIGN §7, job 0063): the default view is Extract
// unchanged; --outline and --links are the task 1 views, --section and
// --for (chunked and ranked in rank.go) are task 2.
package read

import (
	"fmt"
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

// outlinePayload is the --outline view: the outline entries unchanged,
// content empty unless the cap dropped some, sections and links empty.
// The cap bounds the cumulative chars of the outline entries.
func outlinePayload(ex *extraction, rawURL string, fr *FetchResult, maxChars int) *Document {
	weights := make([]int, len(ex.outline))
	for i, s := range ex.outline {
		weights[i] = s.Chars
	}
	kept, dropped, truncated := capItems(weights, maxChars)

	doc := ex.document(rawURL, fr)
	doc.Outline = ex.outline[:kept]
	if dropped > 0 {
		doc.Content = truncationMarker("sections", len(ex.outline)-kept, dropped)
	}
	doc.Chars = runeCount(doc.Content)
	doc.Truncated = truncated
	return doc
}

// linksPayload is the --links view: the main-content links in document
// order, the outline populated, content empty unless the cap cut some. The
// cap bounds the cumulative text+url chars per entry: whole trailing links
// drop, and a single link alone over the cap is cut within it - the cut
// lands on the text first, the URL intact whenever it fits, and a URL
// alone over the cap is rune-cut with the text emptied - so no entry is
// ever emitted over the cap.
func linksPayload(ex *extraction, rawURL string, fr *FetchResult, maxChars int) *Document {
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

	var markers []string
	var cutChars, droppedChars int
	if len(links) < len(ex.links) {
		for _, w := range weights[len(links):] {
			droppedChars += w
		}
		if len(links) > 0 {
			markers = append(markers, omissionMarker("links", len(ex.links)-len(links), droppedChars))
		} else {
			// Not even the first link fits: cut it within, the text first.
			cutText, cutURL, cut := cutLink(ex.links[0], maxChars)
			links = append(links, Link{Text: cutText, URL: cutURL})
			droppedChars -= weights[0]
			cutChars = cut
			if len(ex.links) > 1 {
				markers = append(markers, omissionMarker("links", len(ex.links)-1, droppedChars))
			}
			if cutChars > 0 {
				markers = append(markers, fmt.Sprintf("… %d chars omitted", cutChars))
			}
		}
	}

	doc := ex.document(rawURL, fr)
	doc.Links = links
	if len(markers) > 0 {
		doc.Content = joinParts("", []string{strings.Join(markers, "\n")}, "")
	}
	doc.Chars = runeCount(doc.Content)
	doc.Truncated = doc.Content != ""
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
// joined in the same order. The cap bounds the joined content (M3's
// assemble rule, so the joins are charged too) and drops whole matched
// sections from the end; a single matched section alone over the cap is
// cut within it by the cascade, never emitted uncut.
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
		for i, m := range missing {
			quoted[i] = fmt.Sprintf("%q", m)
		}
		return nil, &Error{Code: CodeNoSection, Message: "no section named " + strings.Join(quoted, ", ")}
	}

	var chosen []int
	var parts []string
	for i, ok := range matched {
		if !ok {
			continue
		}
		chosen = append(chosen, i)
		parts = append(parts, ex.sections[i].chunk)
	}
	r := capCascade("", parts, maxChars, true)

	doc := ex.document(rawURL, fr)
	sections := make([]Section, len(r.parts))
	for i := range r.parts {
		sections[i] = ex.outline[chosen[i]]
	}
	doc.Sections = sections
	doc.Content = r.content("sections")
	doc.Chars = runeCount(doc.Content)
	doc.Truncated = r.truncated()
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
// no_match, never a document-order fallback. The cap bounds the joined
// passage content (M3's assemble rule) and drops whole passages from the
// rank tail; a single passage alone over the cap is cut within it by the
// cascade.
func forPayload(ex *extraction, rawURL string, fr *FetchResult, query string, maxChars int) (*Document, error) {
	ranked := rankPassages(passageChunks(ex), query)
	if len(ranked) == 0 {
		return nil, &Error{Code: CodeNoMatch, Message: fmt.Sprintf("no passage matched %q", query)}
	}

	parts := make([]string, len(ranked))
	for i, p := range ranked {
		parts[i] = p.text
	}
	// The first item is the one the cascade cuts within, so its nature - a
	// section passage carries its heading line, a headless preamble passage
	// does not - decides whether a "# " first line is privileged.
	r := capCascade("", parts, maxChars, ranked[0].headed)

	doc := ex.document(rawURL, fr)
	sections := make([]Section, len(r.parts))
	for i := range r.parts {
		sections[i] = ranked[i].parent
		sections[i].Chars = runeCount(r.parts[i])
	}
	doc.Sections = sections
	doc.Content = r.content("passages")
	doc.Chars = runeCount(doc.Content)
	doc.Truncated = r.truncated()
	return doc, nil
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

// truncationMarker is the M3 structural marker for a list view: dropped
// whole items counted and their chars summed, ending in the newline the
// body always carries.
func truncationMarker(noun string, dropped, chars int) string {
	return joinParts("", nil, omissionMarker(noun, dropped, chars))
}

// omissionMarker is the marker text alone, without the trailing newline
// joinParts adds: a content payload joins it as its last part.
func omissionMarker(noun string, dropped, chars int) string {
	return fmt.Sprintf("… %d %s omitted (%d chars)", dropped, noun, chars)
}
