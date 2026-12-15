package egress

import (
	"context"
	"net/http"
)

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
