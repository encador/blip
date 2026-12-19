// The document model (DESIGN §7).
package read

// Section is one entry of the document model's ordered section list:
// a slug id stable within the run, the heading level, the heading
// title and the section's char count.
type Section struct {
	ID    string `json:"id"`
	Level int    `json:"level"`
	Title string `json:"title"`
	Chars int    `json:"chars"`
}

// Link is one main-content link, emitted only by the --links view; its
// array is [] when the page has no retained anchors.
type Link struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

// contentData is the optional embedded body payload: the default and
// --section views carry content, chars and full_chars, while the array-only
// views leave the pointer nil so every key is absent (even when zero).
type contentData struct {
	Content   string `json:"content"`
	Chars     int    `json:"chars"`
	FullChars int    `json:"full_chars"`
}

// setContent attaches the selected body payload to a body view. fullChars
// is the complete selected body's rune count before the cap, independent of
// the emitted content and its markers.
func (d *Document) setContent(content string, fullChars int) {
	d.contentData = &contentData{Content: content, Chars: runeCount(content), FullChars: fullChars}
}

// Document is the extracted payload for one URL (DESIGN §7): the common
// metadata plus only the selected view's data keys. NeedsJS is a fixed
// bool key on every URL object, false by default, and true on a
// below-threshold body whose page carries scripts: the agent's escalation
// hint, never a discard. An applicable array is non-nil so it emits []
// when empty; an unselected array is nil and omitted via omitzero. The
// CLI adds ProxyURL when the invocation selected an explicit proxy.
type Document struct {
	URL         string `json:"url"`
	FinalURL    string `json:"final_url"`
	Title       string `json:"title"`
	Published   any    `json:"published"`
	Modified    any    `json:"modified"`
	Lang        string `json:"lang"`
	ContentType string `json:"content_type"`
	Extraction  string `json:"extraction"`
	Truncated   bool   `json:"truncated"`
	NeedsJS     bool   `json:"needs_js"`
	*contentData
	Outline  []Section `json:"outline,omitzero"`
	Sections []Section `json:"sections,omitzero"`
	Links    []Link    `json:"links,omitzero"`
	ProxyURL string    `json:"proxy_url,omitempty"`
}

// Extraction failure codes (DESIGN §7 taxonomy).
const (
	CodeNeedsJS = "needs_js"
	CodeEmpty   = "empty"
	// CodeUnsupportedType is a media type read does not extract: led by
	// application/pdf and covering images, video and octet-stream, exit 5;
	// the message names the media type and never the body (DESIGN §7).
	CodeUnsupportedType = "unsupported_type"
)

// View failure codes (DESIGN §7 taxonomy, DECISIONS 2026-11-25).
const (
	CodeNoSection = "no_section"
)
