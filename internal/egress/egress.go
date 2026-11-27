package egress

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/idna"

	"github.com/encador/blip/internal/build"
)

// Rule is the host allowlist for one call: the instance's host for search;
// the hosts the caller named (plus in-domain redirect hops) for read.
type Rule struct {
	Hosts []string
	// domains holds the derived registrable domains (eTLD+1) of the name
	// hosts a read call named. SiteRule is its only filler; an empty set
	// leaves Allows with its exact-host behaviour, so a Rule built from
	// Hosts alone (search) is unchanged.
	domains []string
}

// normaliseHost puts a host into its ASCII (punycode) form, lowercased, so
// that unicode and punycode spellings of the same name compare equal. The
// mapping is per label: a label IDNA cannot map (e.g. a name with an
// underscore) is lowercased on its own, so it does not keep the remaining
// labels from being mapped.
func normaliseHost(host string) string {
	host = strings.TrimSuffix(host, ".")
	labels := strings.Split(host, ".")
	for i, label := range labels {
		if ascii, err := idna.Lookup.ToASCII(label); err == nil {
			labels[i] = ascii
		} else {
			labels[i] = strings.ToLower(label)
		}
	}
	return strings.Join(labels, ".")
}

// Allows reports whether host is inside the rule. Both sides are
// IDNA-normalised and compared case-insensitively; hosts arrive without
// ports.
func (r Rule) Allows(host string) bool {
	want := normaliseHost(host)
	if want == "" {
		return false
	}
	for _, allowed := range r.Hosts {
		if normaliseHost(allowed) == want {
			return true
		}
	}
	// Derived registrable domains (SiteRule only): the domain itself and
	// every host below it. domains are stored normalised, and the suffix
	// comparison is label-aligned, so "badexample.org" stays outside
	// "example.org".
	for _, domain := range r.domains {
		if domain == "" {
			continue
		}
		if want == domain || strings.HasSuffix(want, "."+domain) {
			return true
		}
	}
	return false
}

// New returns an http.Client whose dialer connects only to hosts the rule
// allows, and whose transport ignores the proxy environment.
func New(hosts ...string) *http.Client {
	rule := Rule{Hosts: append([]string(nil), hosts...)}
	dialer := &net.Dialer{}
	transport := &http.Transport{
		// No proxy: HTTP(S)_PROXY must not divert or break a request.
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, fmt.Errorf("egress: bad dial address %q: %w", addr, err)
			}
			if !rule.Allows(host) {
				return nil, fmt.Errorf("egress: host %q is outside the rule", host)
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(host, port))
		},
	}
	return &http.Client{Transport: transport}
}

// NewWithTimeout is New with the connect timeout dial and the overall
// per-request timeout total (DESIGN §6: dial 1 s, whole call 30 s). The
// rule, the proxy refusal and the dialer check are the same as New's; New
// itself is unchanged.
func NewWithTimeout(dial, total time.Duration, hosts ...string) *http.Client {
	rule := Rule{Hosts: append([]string(nil), hosts...)}
	dialer := &net.Dialer{Timeout: dial}
	transport := &http.Transport{
		// No proxy: HTTP(S)_PROXY must not divert or break a request.
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, fmt.Errorf("egress: bad dial address %q: %w", addr, err)
			}
			if !rule.Allows(host) {
				return nil, fmt.Errorf("egress: host %q is outside the rule", host)
			}
			return dialer.DialContext(ctx, network, net.JoinHostPort(host, port))
		},
	}
	return &http.Client{Transport: transport, Timeout: total}
}

// NewRequest builds a request that carries blip's User-Agent
// ("blip/<version>"). It is the instance-facing builder: search, doctor
// and the instance readiness poll identify blip to blip's own destination
// (DESIGN §7, §11). Reads use NewBrowserRequest instead.
func NewRequest(ctx context.Context, method, rawURL string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "blip/"+build.Version)
	return req, nil
}

// browserHeaders is the DESIGN §7 pinned request shape reads carry on the
// wire: the Chrome UA and the accept/sec-fetch set, so a read is
// browser-shaped at the header layer (DECISIONS 2026-11-27).
// Accept-Encoding is deliberately absent: Go's transport advertises its own
// gzip, and blip advertises only what it decodes (DESIGN §11).
var browserHeaders = [][2]string{
	{"User-Agent", "Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36"},
	{"Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"},
	{"Accept-Language", "en-US,en;q=0.9"},
	{"Sec-Fetch-Dest", "document"},
	{"Sec-Fetch-Mode", "navigate"},
	{"Sec-Fetch-Site", "none"},
	{"Sec-Fetch-User", "?1"},
	{"Upgrade-Insecure-Requests", "1"},
}

// NewBrowserRequest builds the GET request a read issues: the pinned
// browser header set and no blip UA (DESIGN §7, §11). Referer is not part
// of the set — same-origin only is the fetch loop's decision, set per hop.
func NewBrowserRequest(ctx context.Context, rawURL string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	for _, kv := range browserHeaders {
		req.Header.Set(kv[0], kv[1])
	}
	return req, nil
}
