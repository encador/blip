// Package read is blip's one-shot page fetch and extraction (DESIGN §7).
//
// This file is the fetch engine: one GET per URL, manual redirects under
// the hop policy, the private-address guard and the 5 MiB body cap.
package read

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/idna"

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
// Content-Type and the body (bounded by the 5 MiB cap). ProxyURL and
// Rotations are the entry's debug routing (DESIGN §7): the endpoint
// selected when the fetch ended and the pool advances during it. On a
// fetch error the returned result carries only those two fields.
type FetchResult struct {
	FinalURL    string
	Status      int
	ContentType string
	Body        []byte
	ProxyURL    string
	Rotations   int
}

// Fetcher applies one call's hop policy: the private-address guard, the
// redirect refusals and the body cap. It is built once per `read`
// invocation and carries that invocation's ordered route: the current
// endpoint serves every hop until a qualifying failure advances the pool
// (DESIGN §7).
type Fetcher struct {
	client         *http.Client
	transports     []http.RoundTripper
	connTransports []*http.Transport
	endpoints      []string
	idx            int
}

// NewFetcher builds the fetcher for one direct call. namedURLs are every
// URL the caller named in that call; a malformed named URL (not a parseable
// http(s) URL with a non-empty host) is an error, not a skip.
func NewFetcher(allowPrivate bool, namedURLs ...string) (*Fetcher, error) {
	return newFetcher(nil, allowPrivate, nil, namedURLs)
}

// NewFetcherWithProxy builds the fetcher for one call using the ordered
// route of validated SOCKS5 endpoint URLs: one entry is a single explicit
// proxy, several are a pool's ordered selection, and an empty route is
// direct. Both SOCKS5 schemes resolve targets locally.
func NewFetcherWithProxy(allowPrivate bool, route []string, namedURLs ...string) (*Fetcher, error) {
	return newFetcher(nil, allowPrivate, route, namedURLs)
}

// NewFetcherWithTLSRoot is NewFetcher with custom TLS roots (nil = system).
// Test seam for self-signed httptest servers.
func NewFetcherWithTLSRoot(rootCAs *x509.CertPool, allowPrivate bool, namedURLs ...string) (*Fetcher, error) {
	return newFetcher(rootCAs, allowPrivate, nil, namedURLs)
}

// newFetcher validates the named URLs and builds the ordered route every
// fetch of the call shares. Read imposes no host allowlist: its authority
// callback permits every destination and the address guard and hop policy
// decide what may be reached.
func newFetcher(rootCAs *x509.CertPool, allowPrivate bool, route []string, namedURLs []string) (*Fetcher, error) {
	for i, raw := range namedURLs {
		if _, err := parseHTTPURL(raw); err != nil {
			// The raw input may carry credentials, so the error names
			// the argument by position and the reason, nothing more.
			return nil, fmt.Errorf("read: named URL %d is not a usable http(s) URL", i+1)
		}
	}

	allows := func(string, string) bool { return true }
	transports := make([]http.RoundTripper, 0, max(len(route), 1))
	connTransports := make([]*http.Transport, 0, max(len(route), 1))
	endpoints := make([]string, 0, max(len(route), 1))
	if len(route) == 0 {
		transports = append(transports, egress.NewDirectTransport(dialTimeout, allowPrivate, rootCAs, allows))
		connTransports = append(connTransports, nil)
		endpoints = append(endpoints, "")
	} else {
		for _, endpoint := range route {
			u, err := url.Parse(endpoint)
			if err != nil || u.Host == "" {
				return nil, errors.New("read: invalid SOCKS5 endpoint")
			}
			transport, terr := egress.NewSOCKSTransport(dialTimeout, allowPrivate, u.Host, allows)
			if terr != nil {
				return nil, terr
			}
			var connTransport *http.Transport
			if len(route) > 1 {
				connTransport, terr = egress.NewSOCKSConnTransportForTarget(dialTimeout, allowPrivate, u.Host, allows)
				if terr != nil {
					return nil, terr
				}
			}
			transports = append(transports, transport)
			connTransports = append(connTransports, connTransport)
			endpoints = append(endpoints, endpoint)
		}
	}
	client := &http.Client{
		Transport: transports[0],
		// Fetch follows redirects manually under the per-hop policy.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &Fetcher{client: client, transports: transports, connTransports: connTransports, endpoints: endpoints}, nil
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

// Fetch fetches one URL, following at most five redirect hops across
// any http(s) origin; hops must be http(s), never downgrade https→http,
// and are refused before a request when malformed or over the limit.
// Referer is sent on same-origin hops only, the private-address guard
// applies on every dial and the body is capped at 5 MiB. The returned
// result carries the entry's route metadata; on error only ProxyURL and
// Rotations are meaningful.
func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (*FetchResult, error) {
	u, err := parseHTTPURL(rawURL)
	if err != nil {
		// The input cannot be rendered safely, so no URL text is echoed.
		return f.routeMeta(0), &Error{Code: CodeUnreachable, Message: "unusable URL: it is not an http(s) URL with a host"}
	}

	// One budget for the whole chain: the redirect hops are one fetch.
	ctx, cancel := context.WithTimeout(ctx, chainTimeout)
	defer cancel()

	// rotations counts this entry's pool advances; the selected endpoint
	// persists into later URLs, which inherit the remaining alternates
	// (DESIGN §7).
	rotations := 0
	hops := 0
	referer := ""
	for {
		req, err := egress.NewBrowserRequest(ctx, u.String())
		if err != nil {
			return f.routeMeta(rotations), &Error{Code: CodeUnreachable, Message: fmt.Sprintf("fetching %s: the request could not be built", targetName(u))}
		}
		if referer != "" {
			req.Header.Set("Referer", referer)
		}
		hasAlternate := f.canAdvance()
		if hasAlternate {
			// Explicit gzip keeps the response framed so an interruption
			// can be attributed to the framed body before decoding.
			req.Header.Set("Accept-Encoding", "gzip")
		}

		resp, err := f.doHop(req, hasAlternate)
		if err != nil {
			// A malformed Location header line surfaces as a transport
			// error before any response exists, so classify it here.
			if isBadLocationError(err) {
				return f.routeMeta(rotations), badLocationRefusal(u)
			}
			if errors.Is(err, egress.ErrPrivate) {
				return f.routeMeta(rotations), &Error{Code: CodeBlockedTarget, Message: fmt.Sprintf("target %s is a private address", targetName(u))}
			}
			// A transport failure a different endpoint could realistically
			// solve advances the pool and retries only this hop; local
			// refusals and an expired budget stay terminal (DESIGN §7).
			if f.canAdvance() && ctx.Err() == nil && egress.RotateFailure(err) {
				rotations += f.advance()
				continue
			}
			return f.routeMeta(rotations), &Error{Code: CodeUnreachable, Message: fmt.Sprintf("fetching %s: the request failed", targetName(u))}
		}

		location := resp.Header.Get("Location")
		if isRedirect(resp.StatusCode) && location != "" {
			// Resolve against a copy without userinfo so a relative reference
			// cannot inherit the previous hop's credentials; an explicit
			// Location userinfo stays on the target for that hop only.
			base := *u
			base.User = nil
			next, perr := base.Parse(location)
			resp.Body.Close()
			if perr != nil || next.Hostname() == "" {
				return f.routeMeta(rotations), badLocationRefusal(u)
			}
			hops++
			if hops > maxHops {
				return f.routeMeta(rotations), &Error{Code: CodeRedirectBlocked, Target: targetName(next), Message: fmt.Sprintf("refused hop %d to %s: at most %d redirects are followed", hops, targetName(next), maxHops)}
			}
			if reason := f.refuseHop(u, next); reason != "" {
				return f.routeMeta(rotations), &Error{Code: CodeRedirectBlocked, Target: targetName(next), Message: reason}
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
			// A terminal HTTP answer is exit-dependent: the failed hop is
			// retried through the next distinct endpoint while one remains
			// and time is left; the last attempt's status is reported on
			// exhaustion (DESIGN §7).
			if f.canAdvance() && ctx.Err() == nil {
				rotations += f.advance()
				continue
			}
			return f.routeMeta(rotations), &Error{Code: CodeHTTPError, Status: resp.StatusCode, Message: fmt.Sprintf("%s: status %d", targetName(u), resp.StatusCode)}
		}
		body, interrupted, err := egress.ReadResponseBody(resp, int64(bodyCap), hasAlternate)
		resp.Body.Close()
		if err != nil {
			// Only an identified network interruption advances: a decoding
			// failure is a property of the answer (DESIGN §7).
			if f.canAdvance() && ctx.Err() == nil && interrupted {
				rotations += f.advance()
				continue
			}
			return f.routeMeta(rotations), &Error{Code: CodeUnreachable, Message: fmt.Sprintf("reading %s: the response body could not be read", targetName(u))}
		}
		if len(body) > bodyCap {
			return f.routeMeta(rotations), &Error{Code: CodeTooLarge, Message: fmt.Sprintf("%s: body exceeds %d bytes", targetName(u), bodyCap)}
		}
		return &FetchResult{
			FinalURL:    finalURLName(u),
			Status:      resp.StatusCode,
			ContentType: resp.Header.Get("Content-Type"),
			Body:        body,
			ProxyURL:    f.endpoints[f.idx],
			Rotations:   rotations,
		}, nil
	}
}

// doHop runs one request on the current endpoint. With an alternate
// remaining it uses a single-exchange ClientConn (HTTP/1.1 and HTTP/2) so no
// same-route replay can hide a failed exchange from the rotation loop; the
// dedicated connection closes when the response body closes or before a
// response is produced. Without an alternate the normal http.Client.Do path
// is preserved.
func (f *Fetcher) doHop(req *http.Request, hasAlternate bool) (*http.Response, error) {
	if !hasAlternate || f.connTransports[f.idx] == nil {
		return f.client.Do(req)
	}
	u := req.URL
	if u.User != nil && req.Header.Get("Authorization") == "" {
		password, _ := u.User.Password()
		req.SetBasicAuth(u.User.Username(), password)
	}
	conn, err := f.connTransports[f.idx].NewClientConn(req.Context(), u.Scheme, net.JoinHostPort(dialHost(u), effectivePort(u)))
	if err != nil {
		return nil, err
	}
	resp, err := conn.RoundTrip(req)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if resp.Body == nil {
		conn.Close()
		return resp, nil
	}
	resp.Body = &connBody{ReadCloser: resp.Body, conn: conn}
	return resp, nil
}

// connBody closes its dedicated ClientConn when the response body is closed.
type connBody struct {
	io.ReadCloser
	conn *http.ClientConn
}

func (b *connBody) Close() error {
	err := b.ReadCloser.Close()
	if cerr := b.conn.Close(); err == nil {
		err = cerr
	}
	return err
}

// routeMeta is the result that accompanies a fetch failure: only the
// entry's route metadata is set, naming the endpoint selected when the
// fetch ended and the pool advances during it (DESIGN §7).
func (f *Fetcher) routeMeta(rotations int) *FetchResult {
	return &FetchResult{ProxyURL: f.endpoints[f.idx], Rotations: rotations}
}

// canAdvance reports whether an untried distinct endpoint remains in the
// invocation's route. Direct and single-proxy routes never advance.
func (f *Fetcher) canAdvance() bool {
	return f.idx+1 < len(f.transports)
}

// advance selects the next distinct endpoint for every later hop and URL
// of the invocation and reports one pool advance.
func (f *Fetcher) advance() int {
	f.idx++
	f.client.Transport = f.transports[f.idx]
	return 1
}

// refuseHop applies the redirect policy to one hop before it is requested:
// http(s) only and no https→http downgrade. It returns "" when the hop may
// be followed.
func (f *Fetcher) refuseHop(cur, next *url.URL) string {
	if next.Scheme != "http" && next.Scheme != "https" {
		return fmt.Sprintf("redirect to non-http(s) target %s", targetName(next))
	}
	if cur.Scheme == "https" && next.Scheme == "http" {
		return fmt.Sprintf("refusing https→http downgrade to %s", targetName(next))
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
	if err == nil {
		return false
	}
	var uerr *url.Error
	if errors.As(err, &uerr) {
		if uerr.Err == nil {
			return false
		}
		err = uerr.Err
	}
	msg := err.Error()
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

// dialHost returns the host name net/http uses for the canonical dial
// address: an ASCII host is preserved as written, while a non-ASCII host is
// mapped to its IDNA A-label, falling back to the original on conversion
// error (net/http's canonicalAddr/idnaASCIIFromURL). The request URL itself
// keeps its original spelling.
func dialHost(u *url.URL) string {
	host := u.Hostname()
	if isASCII(host) {
		return host
	}
	if ascii, err := idna.Lookup.ToASCII(host); err == nil {
		return ascii
	}
	return host
}

// isASCII reports whether s contains only ASCII bytes.
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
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
