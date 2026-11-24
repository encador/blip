package egress

import (
	"context"
	"net/http"
)

// Rule is the host allowlist for one call: the instance's host for search;
// the hosts the caller named (plus in-domain redirect hops) for read.
type Rule struct{ Hosts []string }

// Allows reports whether host is inside the rule. Both sides are
// IDNA-normalised and compared case-insensitively; hosts arrive without
// ports.
//
// Stub: compile-time interface only; the task implementation replaces this.
func (r Rule) Allows(host string) bool {
	panic("egress: not implemented")
}

// New returns an http.Client whose dialer connects only to hosts the rule
// allows, and whose transport ignores the proxy environment.
//
// Stub: compile-time interface only; the task implementation replaces this.
func New(hosts ...string) *http.Client {
	panic("egress: not implemented")
}

// NewRequest builds a request that carries blip's User-Agent
// ("blip/<version>").
//
// Stub: compile-time interface only; the task implementation replaces this.
func NewRequest(ctx context.Context, method, rawURL string) (*http.Request, error) {
	panic("egress: not implemented")
}
