// Package search is the SearXNG client: one GET /search per call, param
// mapping, response verification and sanitising (DESIGN §6). It builds its
// own egress client from the base URL's host, never follows redirects, and
// never dials outside the instance's host.
package search

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/encador/blip/internal/egress"
)

// errBadScheme and errNoHost reject a base URL the client cannot search.
var (
	errBadScheme = errors.New("search: base URL scheme must be http or https")
	errNoHost    = errors.New("search: base URL has no host")
)

// dialTimeout and requestTimeout are the client's own bounds (DESIGN §6):
// one second to connect, thirty seconds for the whole call.
const (
	dialTimeout    = 1 * time.Second
	requestTimeout = 30 * time.Second
)

// defaultLimit is the result count when Params.Limit is 0.
const defaultLimit = 10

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

// Result is one sanitised search result: exactly the six keys of the blip
// envelope (DESIGN §6). Published is the upstream "publishedDate" passed
// through as found (string or number), or null when absent. There is no
// score key: the array position is the rank, and upstream's score is a
// 1/n positional artefact, not a confidence. A result whose url is not a
// usable http(s) URL is dropped before limit slicing (see usableResultURL).
type Result struct {
	Title     string   `json:"title"`
	URL       string   `json:"url"`
	Content   string   `json:"content"`
	Truncated bool     `json:"truncated"`
	Engines   []string `json:"engines"`
	Published any      `json:"published"`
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

// rawEnvelope is the subset of the upstream format=json response the
// client reads; every other key is dropped by not being decoded. The
// results key is not part of the struct: encoding/json would match it
// case-insensitively, and usability requires the upstream spelling (see
// resultsValue), so it is probed on the raw object instead.
type rawEnvelope struct {
	Query               string     `json:"query"`
	UnresponsiveEngines [][]string `json:"unresponsive_engines"`
}

// rawResult is one upstream result. SearXNG returns many UI-only keys;
// only these survive into Result. `score` is among the dropped keys: not
// decoding it is what keeps it out of the envelope.
type rawResult struct {
	Title         string   `json:"title"`
	URL           string   `json:"url"`
	Content       string   `json:"content"`
	Engines       []string `json:"engines"`
	PublishedDate any      `json:"publishedDate"`
}

// Do performs one search against the SearXNG instance at base and returns
// the sanitised envelope. All failures are *Error values.
func Do(ctx context.Context, base string, p Params) (*Envelope, error) {
	endpoint, host, err := searchURL(base, p)
	if err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}

	req, err := egress.NewRequest(ctx, http.MethodGet, endpoint)
	if err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}

	client := egress.NewWithTimeout(dialTimeout, requestTimeout, host)
	// A 3xx is an external bang reported to the caller, never a fetch:
	// the Location host is outside the egress rule and must not be dialled.
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	resp, err := client.Do(req)
	if err != nil {
		// Dial/connect failure, egress refusal, or the context deadline.
		return nil, &Error{Kind: KindUnreachable}
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode >= 300 && resp.StatusCode < 400:
		return nil, &Error{Kind: KindExternalBang, Target: resp.Header.Get("Location"), Status: resp.StatusCode}
	case resp.StatusCode == http.StatusForbidden:
		return nil, &Error{Kind: KindFormatRefused}
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return nil, &Error{Kind: KindHTTPError, Status: resp.StatusCode}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}

	// A 2xx that is not a usable format=json response means the instance did
	// not answer a search. Decoding as JSON is not enough: a search response
	// carries the upstream results key (spelled exactly as the instance
	// writes it), and a null value for it is an instance anomaly, not an
	// empty search.
	resultsRaw, ok := resultsValue(body)
	if !ok {
		return nil, &Error{Kind: KindUnreachable}
	}

	var raw rawEnvelope
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}
	var results []rawResult
	if err := json.Unmarshal(resultsRaw, &results); err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}

	env := &Envelope{
		Schema:              1,
		Query:               raw.Query,
		Results:             make([]Result, 0, len(results)),
		UnresponsiveEngines: raw.UnresponsiveEngines,
		UnknownBangs:        unknownBangs(raw.Query),
	}
	if env.UnresponsiveEngines == nil {
		// The CLI emits the envelope verbatim: an empty list, never null.
		env.UnresponsiveEngines = [][]string{}
	}

	limit := p.Limit
	if limit == 0 {
		limit = defaultLimit
	}
	if limit < 0 {
		limit = 0
	}

	// The drop happens before limit slicing, so a dropped result never
	// consumes one of the limit's slots. Results is built as a non-nil
	// empty slice above, so dropping every result leaves `results: []`.
	for _, r := range results {
		if !usableResultURL(r.URL) {
			continue
		}
		env.Results = append(env.Results, sanitiseResult(r))
	}
	if len(env.Results) > limit {
		env.Results = env.Results[:limit]
	}

	return env, nil
}

// resultsValue returns the raw value of the upstream `results` key. The key
// must be present under its literal lowercase spelling, because
// encoding/json matches struct fields case-insensitively and would otherwise
// accept `{"Results":[]}` as an empty search. A wrongly shaped value is
// rejected by the caller's unmarshal.
func resultsValue(body []byte) (json.RawMessage, bool) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, false
	}
	raw, ok := fields["results"]
	if !ok || !usableResults(raw) {
		return nil, false
	}
	return raw, true
}

// usableResults reports whether the upstream results value can hold a
// result list: the key must be present (not a nil RawMessage) and must not
// be JSON null, which unmarshals cleanly but carries no list. A wrongly
// shaped value is rejected by the caller's unmarshal.
func usableResults(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

// searchURL builds the endpoint for one call: <base>/search with the query
// percent-encoded and the optional time_range, and returns the instance
// host the egress rule is built from.
func searchURL(base string, p Params) (endpoint, host string, err error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", "", errBadScheme
	}
	if u.Hostname() == "" {
		return "", "", errNoHost
	}

	u.Path = strings.TrimSuffix(u.Path, "/") + "/search"
	values := url.Values{}
	values.Set("q", p.Query)
	values.Set("format", "json")
	if p.TimeRange != "" {
		values.Set("time_range", p.TimeRange)
	}
	u.RawQuery = values.Encode()
	u.Fragment = ""

	return u.String(), u.Hostname(), nil
}
