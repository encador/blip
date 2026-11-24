// Extraction: the document model and markdown body (DESIGN §7). Task 2
// of the M3 architect job 0038; this file is the compile-time stub for
// the frozen tests, replaced wholesale by the task's writer.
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
// populate them.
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
	Content     string    `json:"content"`
	Outline     []Section `json:"outline"`
	Sections    []Section `json:"sections"`
	Links       []Link    `json:"links"`
}

// Extraction failure codes (DESIGN §7 taxonomy).
const (
	CodeNeedsJS = "needs_js"
	CodeEmpty   = "empty"
)

// Extract builds the document model and markdown body from one fetched
// page. maxChars of 0 means the default 20000; truncation is structural
// (whole sections dropped, marker appended, never a mid-sentence cut).
func Extract(rawURL string, fr *FetchResult, maxChars int) (*Document, error) {
	// stub (job 0050)
	return nil, &Error{Code: "not_implemented", Message: "extraction is job 0050"}
}
