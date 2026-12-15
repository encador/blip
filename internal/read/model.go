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

// Link is one main-content link. The links list is populated by the M4
// --links view; the key is always emitted, empty by default.
type Link struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

// Document is the extracted payload for one URL (DESIGN §7): metadata,
// the markdown body and the outline of the document model. Sections and
// Links are always emitted and empty by default; M4's view flags
// populate them. NeedsJS is a fixed bool key on every URL object, false
// by default, and true on a below-threshold body whose page carries
// scripts: the agent's escalation hint, never a discard. The CLI adds
// ProxyURL when the invocation selected an explicit proxy.
type Document struct {
	URL         string    `json:"url"`
	FinalURL    string    `json:"final_url"`
	Title       string    `json:"title"`
	Published   any       `json:"published"`
	Modified    any       `json:"modified"`
	Lang        string    `json:"lang"`
	ContentType string    `json:"content_type"`
	Extraction  string    `json:"extraction"`
	Chars       int       `json:"chars"`
	Truncated   bool      `json:"truncated"`
	NeedsJS     bool      `json:"needs_js"`
	Content     string    `json:"content"`
	Outline     []Section `json:"outline"`
	Sections    []Section `json:"sections"`
	Links       []Link    `json:"links"`
	ProxyURL    string    `json:"proxy_url,omitempty"`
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
	CodeNoMatch   = "no_match"
)
