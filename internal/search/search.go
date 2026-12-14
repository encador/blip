// Package search makes one DuckDuckGo Lite request (DESIGN §6).
package search

import (
	"context"
	"errors"
	"io"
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
type Error struct {
	Kind   ErrorKind
	Status int
	Reason string
}

func (e *Error) Error() string { return string(e.Kind) }

// Result is one usable organic result, with title and snippet capped separately.
type Result struct {
	Title     string `json:"title"`
	URL       string `json:"url"`
	Snippet   string `json:"snippet"`
	Truncated bool   `json:"truncated"`
}

// Envelope contains the submitted query and the usable results in page order.
type Envelope struct {
	Query   string   `json:"query"`
	Results []Result `json:"results"`
}

func allowsLite(host, port string) bool {
	return host == liteHost && port == "443"
}

func newDirectTransport() *http.Transport {
	return egress.NewDirectTransport(dialTimeout, false, nil, allowsLite)
}

// Do searches the fixed Lite endpoint, directly or using a validated SOCKS5
// URL. A successful empty search has a non-nil, empty Results slice; all
// failures are *Error values.
func Do(ctx context.Context, query, endpoint string) (*Envelope, error) {
	if endpoint == "" {
		return do(ctx, query, newDirectTransport())
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return nil, &Error{Kind: KindUnreachable}
	}
	transport, err := egress.NewSOCKSConnTransport(dialTimeout, u.Host, allowsLite)
	if err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}
	return do(ctx, query, transport)
}

func do(ctx context.Context, query string, transport *http.Transport) (*Envelope, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	req, err := egress.NewBrowserRequest(ctx, liteEndpoint+"?"+url.Values{"q": {query}}.Encode())
	if err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}
	conn, err := openOrigin(req, transport)
	if err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}
	defer conn.Close()

	// A single connection exchange has neither Client.Do's redirect handling
	// nor Transport.RoundTrip's retry path (including HTTP/2 stream retries).
	resp, err := conn.RoundTrip(req)
	if err != nil {
		return nil, &Error{Kind: KindUnreachable}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return nil, &Error{Kind: KindUnexpectedRedirect, Status: resp.StatusCode}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &Error{Kind: KindHTTPError, Status: resp.StatusCode}
	}

	// The standard transport handles gzip; apply the cap to decoded bytes.
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
	if err != nil {
		if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, &Error{Kind: KindUnreachable}
		}
		return nil, &Error{Kind: KindInvalidResponse, Reason: "DuckDuckGo Lite response body could not be read"}
	}
	if len(body) > maxBodyBytes {
		return nil, &Error{Kind: KindTooLarge}
	}
	results, err := parseLite(body)
	if err != nil {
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
