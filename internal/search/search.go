// Package search is the SearXNG client: one GET /search per call, param
// mapping, response verification and sanitising (DESIGN §6). It builds its
// own egress client from the base URL's host, never follows redirects, and
// never dials outside the instance's host.
//
// This file is the compile stub for the task 1 test freeze: the types and
// signatures the frozen tests need, with no behaviour.
package search

import "context"

// ErrorKind classifies a failed search; the CLI maps it to an exit code
// and a JSON error code.
type ErrorKind string

// The search failure kinds.
const (
	// KindExternalBang: the instance answered a 3xx whose Location points
	// at a third-party engine (a `!!` bang). Target carries the Location.
	KindExternalBang ErrorKind = "external_bang"
	// KindUnreachable: the instance could not be reached, timed out, or
	// answered something that is not a usable format=json response.
	KindUnreachable ErrorKind = "unreachable"
	// KindHTTPError: any non-2xx status other than 3xx and 403. Status
	// carries the code.
	KindHTTPError ErrorKind = "http_error"
	// KindFormatRefused: 403 from an html-only instance (format=json not
	// enabled in its settings).
	KindFormatRefused ErrorKind = "format_refused"
)

// Error is a typed search failure. Target is set for KindExternalBang, and
// Status for KindHTTPError.
type Error struct {
	Kind   ErrorKind
	Target string
	Status int
}

// Error implements error.
func (e *Error) Error() string { return string(e.Kind) }

// Params is one search call. Query is the already-joined (or stdin) text,
// forwarded verbatim modulo percent-encoding. TimeRange is "" or one of
// day|week|month|year; the param is sent only when set. Limit of 0 means
// the default 10; values < 0 are the caller's validation error, not the
// client's.
type Params struct {
	Query     string
	TimeRange string
	Limit     int
}

// Result is one sanitised search result: exactly the seven keys of the
// blip envelope (DESIGN §6). Published is the upstream "publishedDate"
// passed through as found (string or number), or null when absent.
type Result struct {
	Title     string   `json:"title"`
	URL       string   `json:"url"`
	Content   string   `json:"content"`
	Truncated bool     `json:"truncated"`
	Engines   []string `json:"engines"`
	Published any      `json:"published"`
	Score     float64  `json:"score"`
}

// Envelope is the blip search output. Query is the query as echoed by the
// instance, bangs consumed. UnresponsiveEngines is the instance's own
// field, passed through unmodified. UnknownBangs are the `!`/`:`-prefixed
// tokens still present in the echoed query, in order, deduplicated.
type Envelope struct {
	Schema              int        `json:"schema"`
	Query               string     `json:"query"`
	Results             []Result   `json:"results"`
	UnresponsiveEngines [][]string `json:"unresponsive_engines"`
	UnknownBangs        []string   `json:"unknown_bangs"`
}

// Do performs one search against the SearXNG instance at base and returns
// the sanitised envelope. All failures are *Error values.
func Do(ctx context.Context, base string, p Params) (*Envelope, error) {
	return nil, nil
}
