// The read views (DESIGN §7, job 0063 task 1): the default view is
// Extract unchanged, the outline and links views are below, and the
// section/for views stay stubbed for task 2.
package read

import "fmt"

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
	}
	// --section and --for belong to task 2: their stub answer is unchanged.
	return nil, &Error{Code: "not_implemented", Message: "read views are not implemented"}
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
// order, the outline populated, content empty unless the cap dropped
// some. The cap bounds the cumulative text+url chars per entry.
func linksPayload(ex *extraction, rawURL string, fr *FetchResult, maxChars int) *Document {
	weights := make([]int, len(ex.links))
	for i, l := range ex.links {
		weights[i] = runeCount(l.Text) + runeCount(l.URL)
	}
	kept, dropped, truncated := capItems(weights, maxChars)

	doc := ex.document(rawURL, fr)
	doc.Links = ex.links[:kept]
	if dropped > 0 {
		doc.Content = truncationMarker("links", len(ex.links)-kept, dropped)
	}
	doc.Chars = runeCount(doc.Content)
	doc.Truncated = truncated
	return doc
}

// capItems is the cap composition every view shares: as many leading
// items as fit by their weights, the whole trailing rest dropped and
// counted. When not even the first item fits it is kept whole and the
// rest dropped; the marker is never charged against the cap.
func capItems(weights []int, maxChars int) (kept, droppedChars int, truncated bool) {
	total := 0
	for _, w := range weights {
		total += w
	}
	if total <= maxChars {
		return len(weights), 0, false
	}

	used := 0
	for kept < len(weights) && used+weights[kept] <= maxChars {
		used += weights[kept]
		kept++
	}
	if kept == 0 && len(weights) > 0 {
		// Not even the first item fits: keep it whole rather than cut it.
		kept = 1
	}
	if kept >= len(weights) {
		// Nothing was droppable, so no marker.
		return kept, 0, true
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
	return joinParts("", nil, fmt.Sprintf("… %d %s omitted (%d chars)", dropped, noun, chars))
}
