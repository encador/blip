package egress

import (
	"context"
	"net/http"
	"strings"

	"golang.org/x/net/idna"
)

// Rule is read's host allowlist: exact hosts and the registrable domains
// derived by SiteRule from the caller's named URLs.
type Rule struct {
	Hosts   []string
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

// browserHeaders is the shared Chrome navigation profile (DESIGN §11).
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

// NewBrowserRequest builds a GET with the pinned navigation headers.
// Referer is not part of the set; read alone adds it on same-origin hops.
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
