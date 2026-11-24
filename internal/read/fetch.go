// Package read is blip's one-shot page fetch and extraction (DESIGN §7).
//
// This file is the compile-time stub for the frozen tests of job 0039
// (task 1: fetch, redirect policy, egress extension); the task's writer
// replaces its contents wholesale. Extraction (task 2) and the CLI
// (task 3) are later jobs.
package read

import (
	"context"
	"crypto/x509"
)

// Failure codes, the read slice of DESIGN §7's taxonomy (paywall is
// reserved — never emitted; needs_js and empty arrive with extraction).
const (
	CodeRedirectBlocked = "redirect_blocked"
	CodeBlockedTarget   = "blocked_target"
	CodeTooLarge        = "too_large"
	CodeHTTPError       = "http_error"
	CodeUnreachable     = "unreachable"
)

// Error is one fetch failure. Code is the taxonomy code; Target names the
// refused redirect target for CodeRedirectBlocked; Status carries the final
// HTTP status for CodeHTTPError.
type Error struct {
	Code    string
	Target  string
	Status  int
	Message string
}

// Error implements error.
func (e *Error) Error() string { return e.Code + ": " + e.Message }

// FetchResult is one successful fetch: the URL after following
// policy-allowed redirect hops, the final status, the response
// Content-Type and the body (bounded by the 5 MiB cap).
type FetchResult struct {
	FinalURL    string
	Status      int
	ContentType string
	Body        []byte
}

// Fetcher applies one call's egress rule: the sites of every URL the
// caller named, plus redirect hops within those sites. It is built once
// per `read` invocation.
type Fetcher struct{}

// NewFetcher builds the fetcher for one call. namedURLs are every URL the
// caller named in that call; a malformed named URL (not a parseable
// http(s) URL with a non-empty host) is an error, not a skip.
func NewFetcher(allowPrivate bool, namedURLs ...string) (*Fetcher, error) {
	// stub (job 0039)
	return &Fetcher{}, nil
}

// NewFetcherWithTLSRoot is NewFetcher with custom TLS roots (nil = system).
// Test seam for self-signed httptest servers.
func NewFetcherWithTLSRoot(rootCAs *x509.CertPool, allowPrivate bool, namedURLs ...string) (*Fetcher, error) {
	// stub (job 0039)
	return &Fetcher{}, nil
}

// Fetch fetches one URL, following at most five redirect hops, each hop
// within the named sites (exact IP literal or eTLD+1), http→https only,
// Referer on same-origin hops only, the private-address guard on every
// dial, the 5 MiB body cap.
func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (*FetchResult, error) {
	// stub (job 0039)
	return nil, &Error{Code: "not_implemented", Message: "read fetch is job 0039"}
}
