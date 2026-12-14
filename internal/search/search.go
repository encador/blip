// Package search makes one DuckDuckGo Lite request (DESIGN §6).
package search

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/encador/blip/internal/egress"
)

const (
	liteHost       = "lite.duckduckgo.com"
	liteAuthority  = liteHost + ":443"
	liteEndpoint   = "https://" + liteHost + "/lite/"
	dialTimeout    = time.Second
	requestTimeout = 30 * time.Second
	maxBodyBytes   = 8 << 20
)

// ErrorKind classifies a search failure for the CLI.
type ErrorKind string

const (
	KindUnexpectedRedirect ErrorKind = "unexpected_redirect"
	KindHTTPError          ErrorKind = "http_error"
	KindUnreachable        ErrorKind = "unreachable"
	KindTooLarge           ErrorKind = "too_large"
	KindInvalidResponse    ErrorKind = "invalid_response"
)

// Error carries only safe diagnostics, never upstream headers, body or query.
// rotate is set when the failure class qualifies for pool rotation; it is
// decided where the failure happens, never from the final kind alone.
type Error struct {
	Kind   ErrorKind
	Status int
	Reason string
	rotate bool
}

func (e *Error) Error() string { return string(e.Kind) }

// Result is one usable organic result, with title and snippet capped separately.
type Result struct {
	Title     string `json:"title"`
	URL       string `json:"url"`
	Snippet   string `json:"snippet"`
	Truncated bool   `json:"truncated"`
}

// Envelope contains the submitted query, the usable results in page order
// and the invocation's debug routing fields (DESIGN §6): ProxyURL names the
// endpoint whose attempt completed the response (empty when direct), and
// ProxyRotations always counts the pool advances during the request.
type Envelope struct {
	Query          string   `json:"query"`
	ProxyURL       string   `json:"proxy_url,omitempty"`
	ProxyRotations int      `json:"proxy_rotations"`
	Results        []Result `json:"results"`
}

func allowsLite(host, port string) bool {
	return host == liteHost && port == "443"
}

func newDirectTransport() *http.Transport {
	return egress.NewDirectTransport(dialTimeout, false, nil, allowsLite)
}

// Do searches the fixed Lite endpoint over the invocation's ordered route
// (DESIGN §§4/6): an empty route is direct, one entry is a single explicit
// proxy, and several are a pool's ordered selection. A successful empty
// search has a non-nil, empty Results slice; all failures are *Error values.
func Do(ctx context.Context, query string, route []string) (*Envelope, error) {
	attempts := make([]routeAttempt, 0, max(len(route), 1))
	if len(route) == 0 {
		attempts = append(attempts, routeAttempt{})
	}
	for _, endpoint := range route {
		attempts = append(attempts, routeAttempt{endpoint: endpoint})
	}
	return doRoute(ctx, query, attempts)
}

// routeAttempt is one route entry: the endpoint's spelling for reporting
// and the transport to attempt it on. A nil transport is built from the
// endpoint spelling; an empty spelling is the direct route.
type routeAttempt struct {
	endpoint  string
	transport *http.Transport
}

// doRoute runs the ordered attempts under one request budget. A failure
// rotates only when its class is exit-dependent, an alternate remains and
// the budget has not expired; the last attempt's classification is
// reported on exhaustion (DESIGN §6).
func doRoute(ctx context.Context, query string, attempts []routeAttempt) (*Envelope, error) {
	// One 30 s request budget covers every retry: an alternate inherits
	// only the time that remains, and each new connection keeps the 1 s
	// connect budget clipped to it (DESIGN §6).
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	rotations := 0
	var last *Error
	for i, attempt := range attempts {
		env, err := doAttempt(ctx, query, attempt, i+1 < len(attempts))
		if err == nil {
			env.ProxyURL = attempt.endpoint
			env.ProxyRotations = rotations
			return env, nil
		}
		var se *Error
		if !errors.As(err, &se) {
			se = &Error{Kind: KindUnreachable}
		}
		last = se
		// A qualifying failure advances only while an alternate remains and
		// the budget has not expired: cancellation or deadline expiry starts
		// no later attempt (DESIGN §6).
		if !se.rotate || i+1 == len(attempts) || ctx.Err() != nil {
			return nil, last
		}
		rotations++
	}
	return nil, last
}

// doAttempt builds the attempt's transport and runs one search against the
// fixed Lite endpoint.
func doAttempt(ctx context.Context, query string, attempt routeAttempt, hasAlternate bool) (*Envelope, error) {
	if attempt.transport != nil {
		return doRequest(ctx, query, attempt.transport, hasAlternate)
	}
	if attempt.endpoint == "" {
		return doRequest(ctx, query, newDirectTransport(), hasAlternate)
	}
	u, err := url.Parse(attempt.endpoint)
	if err != nil || u.Host == "" {
		return nil, &Error{Kind: KindUnreachable}
	}
	transport, err := egress.NewSOCKSConnTransport(dialTimeout, u.Host, allowsLite)
	if err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}
	return doRequest(ctx, query, transport, hasAlternate)
}

func do(ctx context.Context, query string, transport *http.Transport) (*Envelope, error) {
	return doRequest(ctx, query, transport, false)
}

func doRequest(ctx context.Context, query string, transport *http.Transport, hasAlternate bool) (*Envelope, error) {
	req, err := egress.NewBrowserRequest(ctx, liteEndpoint+"?"+url.Values{"q": {query}}.Encode())
	if err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}
	if hasAlternate {
		// Explicit gzip keeps the response framed for layer provenance:
		// the transport does not decode a body we may need to classify.
		req.Header.Set("Accept-Encoding", "gzip")
	}
	conn, err := openOrigin(req, transport)
	if err != nil {
		// openOrigin's own refusal is the fixed-origin authority check, a
		// local decision that never rotates; any other error is a
		// transport failure from NewClientConn — the dial, TLS handshake
		// and connection setup all happen there — classified by the
		// transport (DESIGN §§6/11).
		var refused *Error
		if errors.As(err, &refused) {
			return nil, refused
		}
		return nil, &Error{Kind: KindUnreachable, rotate: egress.RotateFailure(err)}
	}
	defer conn.Close()

	// A single connection exchange has neither Client.Do's redirect handling
	// nor Transport.RoundTrip's retry path (including HTTP/2 stream retries).
	resp, err := conn.RoundTrip(req)
	if err != nil {
		// The transport classifies: a local refusal never rotates, a
		// failure through the proxy does (DESIGN §6).
		return nil, &Error{Kind: KindUnreachable, rotate: egress.RotateFailure(err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return nil, &Error{Kind: KindUnexpectedRedirect, Status: resp.StatusCode, rotate: true}
	}
	if resp.StatusCode != http.StatusOK {
		// Every terminal status, 202 included, is exit-dependent.
		return nil, &Error{Kind: KindHTTPError, Status: resp.StatusCode, rotate: true}
	}

	// The transport handles gzip normally; with an alternate the framed body
	// is decoded here so only a framed-transfer interruption rotates. Apply
	// the cap to decoded bytes either way.
	body, interrupted, err := egress.ReadResponseBody(resp, int64(maxBodyBytes), hasAlternate)
	if err != nil {
		if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, &Error{Kind: KindUnreachable}
		}
		// An identified network interruption rotates; a decoding failure is
		// a property of the answer (DESIGN §6).
		return nil, &Error{Kind: KindInvalidResponse, Reason: "DuckDuckGo Lite response body could not be read", rotate: interrupted}
	}
	if len(body) > maxBodyBytes {
		return nil, &Error{Kind: KindTooLarge}
	}
	results, err := parseLite(body)
	if err != nil {
		// The whole parser class rotates as one kind: challenge form or
		// unrecognized markup alike (DESIGN §6, DECISIONS 2026-12-14).
		var se *Error
		if errors.As(err, &se) {
			se.rotate = true
			return nil, se
		}
		return nil, err
	}
	return &Envelope{Query: query, Results: results}, nil
}

func openOrigin(req *http.Request, transport *http.Transport) (*http.ClientConn, error) {
	u := req.URL
	if u.Scheme != "https" || (u.Host != liteHost && u.Host != liteAuthority) || u.User != nil {
		return nil, &Error{Kind: KindUnreachable}
	}
	return transport.NewClientConn(req.Context(), "https", liteAuthority)
}
