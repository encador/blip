// Package read is blip's one-shot page fetch and extraction (DESIGN §7).
//
// This file is the fetch engine: one GET per URL, manual redirects under
// the call's site rule, the private-address guard and the 5 MiB body cap.
package read

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/encador/blip/internal/egress"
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

// Timeouts and bounds (DESIGN §7; the chain budget is this task's
// decision): five seconds to connect, thirty seconds for the whole
// redirect chain of one URL, a 5 MiB body, at most five redirect hops.
const (
	dialTimeout  = 5 * time.Second
	chainTimeout = 30 * time.Second
	bodyCap      = 5 << 20
	maxHops      = 5
)

// Error is one fetch failure. Code is the taxonomy code; Target names the
// refused redirect target for CodeRedirectBlocked in rendered form (no
// userinfo, no fragment), or is empty when the target cannot be rendered;
// Status carries the final HTTP status for CodeHTTPError.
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
type Fetcher struct {
	rule   egress.Rule
	client *http.Client
}

// NewFetcher builds the fetcher for one call. namedURLs are every URL the
// caller named in that call; a malformed named URL (not a parseable
// http(s) URL with a non-empty host) is an error, not a skip.
func NewFetcher(allowPrivate bool, namedURLs ...string) (*Fetcher, error) {
	return newFetcher(nil, false, allowPrivate, "", namedURLs)
}

// NewFetcherWithProxy builds the fetcher for one call using a single
// validated SOCKS5 endpoint URL, or direct if endpoint is empty. Both SOCKS5
// schemes resolve targets locally.
func NewFetcherWithProxy(allowPrivate bool, endpoint string, namedURLs ...string) (*Fetcher, error) {
	if endpoint == "" {
		return NewFetcher(allowPrivate, namedURLs...)
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return nil, errors.New("read: invalid SOCKS5 endpoint")
	}
	return newFetcher(nil, false, allowPrivate, u.Host, namedURLs)
}

// NewFetcherWithTLSRoot is NewFetcher with custom TLS roots (nil = system).
// Test seam for self-signed httptest servers.
func NewFetcherWithTLSRoot(rootCAs *x509.CertPool, allowPrivate bool, namedURLs ...string) (*Fetcher, error) {
	return newFetcher(rootCAs, true, allowPrivate, "", namedURLs)
}

// newFetcher parses the named URLs, derives the call's site rule from their
// hosts and builds the one client every fetch of the call shares.
func newFetcher(rootCAs *x509.CertPool, useTLSRoot, allowPrivate bool, proxyAddr string, namedURLs []string) (*Fetcher, error) {
	hosts := make([]string, 0, len(namedURLs))
	for i, raw := range namedURLs {
		u, err := parseHTTPURL(raw)
		if err != nil {
			// The raw input may carry credentials, so the error names
			// the argument by position and the reason, nothing more.
			return nil, fmt.Errorf("read: named URL %d is not a usable http(s) URL", i+1)
		}
		hosts = append(hosts, u.Hostname())
	}

	var client *http.Client
	switch {
	case proxyAddr != "":
		var err error
		client, err = egress.NewSiteWithSOCKS5(dialTimeout, allowPrivate, proxyAddr, hosts...)
		if err != nil {
			return nil, err
		}
	case useTLSRoot:
		client = egress.NewSiteWithTLSRoot(dialTimeout, chainTimeout, rootCAs, allowPrivate, hosts...)
	default:
		client = egress.NewSiteWithTimeout(dialTimeout, chainTimeout, allowPrivate, hosts...)
	}
	// Redirects are followed by Fetch under the per-hop policy, never by
	// the client (the search client's precedent).
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	return &Fetcher{rule: egress.SiteRule(hosts...), client: client}, nil
}

// parseHTTPURL accepts only a parseable http(s) URL with a host.
func parseHTTPURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("scheme %q is not http or https", u.Scheme)
	}
	if u.Hostname() == "" {
		return nil, errors.New("no host")
	}
	return u, nil
}

// Fetch fetches one URL, following at most five redirect hops, each hop
// within the named sites (exact IP literal or eTLD+1), http→https only,
// Referer on same-origin hops only, the private-address guard on every
// dial, the 5 MiB body cap.
func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (*FetchResult, error) {
	u, err := parseHTTPURL(rawURL)
	if err != nil {
		// The input cannot be rendered safely, so no URL text is echoed.
		return nil, &Error{Code: CodeUnreachable, Message: "unusable URL: it is not an http(s) URL with a host"}
	}

	// One budget for the whole chain: the redirect hops are one fetch.
	ctx, cancel := context.WithTimeout(ctx, chainTimeout)
	defer cancel()

	hops := 0
	referer := ""
	for {
		req, err := egress.NewBrowserRequest(ctx, u.String())
		if err != nil {
			return nil, &Error{Code: CodeUnreachable, Message: fmt.Sprintf("fetching %s: the request could not be built", targetName(u))}
		}
		if referer != "" {
			req.Header.Set("Referer", referer)
		}

		resp, err := f.client.Do(req)
		if err != nil {
			// The client parses Location before consulting CheckRedirect,
			// so a malformed one surfaces here instead of below.
			if isBadLocationError(err) {
				return nil, badLocationRefusal(u)
			}
			if errors.Is(err, egress.ErrPrivate) {
				return nil, &Error{Code: CodeBlockedTarget, Message: fmt.Sprintf("target %s is a private address", targetName(u))}
			}
			return nil, &Error{Code: CodeUnreachable, Message: fmt.Sprintf("fetching %s: the request failed", targetName(u))}
		}

		location := resp.Header.Get("Location")
		if isRedirect(resp.StatusCode) && location != "" {
			next, perr := u.Parse(location)
			resp.Body.Close()
			if perr != nil || next.Hostname() == "" {
				return nil, badLocationRefusal(u)
			}
			hops++
			if hops > maxHops {
				return nil, &Error{Code: CodeRedirectBlocked, Target: targetName(next), Message: fmt.Sprintf("refused hop %d to %s: at most %d redirects are followed", hops, targetName(next), maxHops)}
			}
			if reason := f.refuseHop(u, next); reason != "" {
				return nil, &Error{Code: CodeRedirectBlocked, Target: targetName(next), Message: reason}
			}
			referer = ""
			if sameOrigin(u, next) {
				referer = strippedURLName(u)
			}
			u = next
			continue
		}

		// The final status decides before the body is read: a non-2xx
		// answer is http_error whatever its body size, so the body is
		// never buffered and the cap never applies to it.
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			resp.Body.Close()
			return nil, &Error{Code: CodeHTTPError, Status: resp.StatusCode, Message: fmt.Sprintf("%s: status %d", targetName(u), resp.StatusCode)}
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, bodyCap+1))
		resp.Body.Close()
		if err != nil {
			return nil, &Error{Code: CodeUnreachable, Message: fmt.Sprintf("reading %s: the response body could not be read", targetName(u))}
		}
		if len(body) > bodyCap {
			return nil, &Error{Code: CodeTooLarge, Message: fmt.Sprintf("%s: body exceeds %d bytes", targetName(u), bodyCap)}
		}
		return &FetchResult{
			FinalURL:    finalURLName(u),
			Status:      resp.StatusCode,
			ContentType: resp.Header.Get("Content-Type"),
			Body:        body,
		}, nil
	}
}

// refuseHop applies the redirect policy to one hop before it is requested:
// http(s) only, no https→http downgrade, and the target host inside the
// call's site rule. It returns "" when the hop may be followed.
func (f *Fetcher) refuseHop(cur, next *url.URL) string {
	if next.Scheme != "http" && next.Scheme != "https" {
		return fmt.Sprintf("redirect to non-http(s) target %s", targetName(next))
	}
	if cur.Scheme == "https" && next.Scheme == "http" {
		return fmt.Sprintf("refusing https→http downgrade to %s", targetName(next))
	}
	if !f.rule.Allows(next.Hostname()) {
		return fmt.Sprintf("hop to %s is outside the named sites", targetName(next))
	}
	return ""
}

// targetName renders a URL for an error as scheme://host[:port]/path[?query],
// with no userinfo and no fragment. url.Redacted keeps the username, which can
// itself be a bearer token, so the userinfo is dropped entirely rather than
// masked. The query stays so a refused hop can still be fetched explicitly; a
// fragment is never transmitted, so it is dropped. A path-less URL renders the
// canonical trailing-slash form; a URL with no host renders nothing (the raw
// input may carry credentials, so it is never a fallback).
func targetName(u *url.URL) string {
	if u.Hostname() == "" {
		return ""
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	name := u.Scheme + "://" + u.Host + path
	if u.RawQuery != "" {
		name += "?" + u.RawQuery
	}
	return name
}

// finalURLName renders the URL after the chain for FetchResult.FinalURL:
// the URL with its userinfo stripped and everything else intact — path,
// query and fragment. A fragment is informational and never transmitted,
// but final_url reports the URL as it was named. The same-origin Referer
// uses the same credential-free rendering.
func finalURLName(u *url.URL) string {
	return strippedURLName(u)
}

// strippedURLName renders u with its userinfo removed and everything else
// intact: the one credential-free rendering shared by final_url and the
// same-origin Referer, so a bearer token in userinfo never reaches either.
func strippedURLName(u *url.URL) string {
	c := *u
	c.User = nil
	return c.String()
}

// StripUserinfo returns raw with its userinfo removed, the payload's
// credential-free url (DESIGN §7). The userinfo is cut out of the raw text
// rather than re-rendered through url.String(), which would re-escape a path
// the caller spelled differently: the named URL is echoed as named, with
// exactly the user:pw@ part removed and every other byte intact. A URL that
// carries no userinfo is returned verbatim. Input that does not parse is
// returned unchanged; the CLI layer has already refused an unusable URL, so
// there is nothing safe to render.
func StripUserinfo(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if u.User == nil {
		return raw
	}

	// The raw authority runs from after "://" to the first '/', '?' or '#';
	// the userinfo inside it ends at the last '@' (a literal '@' in the
	// userinfo must be escaped, so the last one is the delimiter). Without
	// "://" there is no authority to cut, so the input is left as parsed.
	schemeEnd := strings.Index(raw, "://")
	if schemeEnd < 0 {
		return raw
	}
	authStart := schemeEnd + len("://")
	authEnd := len(raw)
	if i := strings.IndexAny(raw[authStart:], "/?#"); i >= 0 {
		authEnd = authStart + i
	}
	authority := raw[authStart:authEnd]
	at := strings.LastIndex(authority, "@")
	if at < 0 {
		return raw
	}
	return raw[:authStart] + authority[at+1:] + raw[authEnd:]
}

// badLocationRefusal is the one refusal for a Location that does not parse or
// names no host: redirect_blocked, no target (the raw header may carry
// credentials) and a message that names only the referring URL.
func badLocationRefusal(cur *url.URL) *Error {
	return &Error{
		Code:    CodeRedirectBlocked,
		Message: fmt.Sprintf("refusing redirect from %s: the redirect target is not usable", targetName(cur)),
	}
}

// isBadLocationError reports whether err is net/http's refusal of a redirect
// whose Location header does not parse or cannot be put on the wire. The
// client parses Location before it consults CheckRedirect, so the response
// never reaches Fetch; the error is the only signal, and its text (which
// carries the raw header) is matched, never surfaced.
//
// Two shapes are the same refusal: blip's own parse failure ("failed to parse
// Location header …", the tab case) and the transport's rejection of the
// header line before parsing ("malformed MIME header line: …", the DEL/NUL
// case, wrapped in a broken-connection error). The MIME error quotes the raw
// line, and net/textproto canonicalizes a valid header name in place but
// leaves a noCanon one (a space before the colon) as written, so the name is
// compared up to its colon, case-insensitively and with noCanon's spaces
// tolerated. Only a malformed *Location* line is this refusal: a malformed
// other header breaks the response before any redirect exists to refuse, so
// it stays the transport failure.
func isBadLocationError(err error) bool {
	var uerr *url.Error
	if !errors.As(err, &uerr) || uerr.Err == nil {
		return false
	}
	msg := uerr.Err.Error()
	return strings.HasPrefix(msg, "failed to parse Location header ") || isMalformedLocationLine(msg)
}

// mimeErrorPrefix introduces net/textproto's malformed-header error, whose
// quoted line follows it.
const mimeErrorPrefix = `malformed MIME header line: "`

// isMalformedLocationLine reports whether msg carries a malformed MIME header
// line whose header name is Location, whatever its case and whatever trailing
// bytes the name carries. The line is %q-quoted through to the end of the
// message, so unquoting restores the raw line: a real tab, DEL or NUL in the
// name comes back as that byte rather than as its escape shape. Cutting the
// raw line at its first colon and trimming the trailing spaces and control
// bytes leaves the name as written before the noCanon space or the byte that
// made the line malformed.
func isMalformedLocationLine(msg string) bool {
	i := strings.Index(msg, mimeErrorPrefix)
	if i < 0 {
		return false
	}
	// The prefix ends with the opening quote; Unquote needs both quotes.
	line, err := strconv.Unquote(msg[i+len(mimeErrorPrefix)-1:])
	if err != nil {
		return false
	}
	name, _, ok := strings.Cut(line, ":")
	if !ok {
		return false
	}
	name = strings.TrimRightFunc(name, func(r rune) bool {
		return r == ' ' || unicode.IsControl(r)
	})
	return strings.EqualFold(name, "location")
}

// isRedirect reports whether status is a redirect Fetch follows.
func isRedirect(status int) bool {
	switch status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	}
	return false
}

// sameOrigin reports whether a and b share scheme, host and port (default
// ports included), the condition for sending a Referer on a hop.
func sameOrigin(a, b *url.URL) bool {
	return a.Scheme == b.Scheme &&
		strings.EqualFold(a.Hostname(), b.Hostname()) &&
		effectivePort(a) == effectivePort(b)
}

// effectivePort returns the URL's explicit port or its scheme default.
func effectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}
