// Site rule and private-address guard for `read` (DESIGN §7, §11.3).
//
// This file is the compile-time stub for the frozen tests of job 0039
// (task 1 of the M3 architect job); the task's writer replaces its
// contents wholesale.

package egress

import (
	"context"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"time"
)

// ErrPrivate marks a dial refused by the private-address guard: the target
// resolved to a loopback, private or link-local address and the call did
// not allow private targets.
var ErrPrivate = errors.New("egress: private address refused")

// SiteRule derives the read allowlist from the hosts the caller named
// (DESIGN §7/§11.3): an IP literal is allowed by exact host; a name-host
// allows every host within its registrable domain (eTLD+1,
// golang.org/x/net/publicsuffix); a host whose registrable domain cannot
// be derived (unknown suffix, single label) is allowed by exact host only.
func SiteRule(hosts ...string) Rule {
	// stub (job 0039): the derived rule allows nothing yet, so every
	// allow-assertion in the frozen tests fails until the real derivation
	// lands.
	return Rule{}
}

// NewSiteWithTimeout is NewWithTimeout's shape with the read site rule and
// the private-address guard instead of the exact rule. The guard runs
// post-resolution (a hostname may resolve privately) on every dial.
// allowPrivate skips the guard.
func NewSiteWithTimeout(dial, total time.Duration, allowPrivate bool, hosts ...string) *http.Client {
	return stubSiteClient()
}

// NewSiteWithTLSRoot is NewSiteWithTimeout with custom TLS roots
// (nil = system roots). Test seam so https behaviour can be pinned against
// self-signed httptest servers.
func NewSiteWithTLSRoot(dial, total time.Duration, rootCAs *x509.CertPool, allowPrivate bool, hosts ...string) *http.Client {
	return stubSiteClient()
}

// stubSiteClient dials nothing: every request fails.
func stubSiteClient() *http.Client {
	tr := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return nil, errors.New("egress: site client not implemented (job 0039)")
		},
	}
	return &http.Client{Transport: tr}
}
