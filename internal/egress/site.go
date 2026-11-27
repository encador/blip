// Site rule and private-address guard for `read` (DESIGN §7, §11.3).

package egress

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"

	"golang.org/x/net/publicsuffix"
)

// ErrPrivate marks a dial refused by the private-address guard: the target
// resolved to an unspecified, loopback, private or link-local address and
// the call did not allow private targets.
var ErrPrivate = errors.New("egress: private address refused")

// SiteRule derives the read allowlist from the hosts the caller named
// (DESIGN §7/§11.3): an IP literal is allowed by exact host; a name-host
// allows every host within its registrable domain (eTLD+1,
// golang.org/x/net/publicsuffix); a host whose registrable domain cannot
// be derived (unknown suffix, single label) is allowed by exact host only.
func SiteRule(hosts ...string) Rule {
	rule := Rule{Hosts: make([]string, 0, len(hosts))}
	for _, host := range hosts {
		if net.ParseIP(host) != nil {
			rule.Hosts = append(rule.Hosts, host)
			continue
		}
		domain, ok := registrableDomain(host)
		if !ok {
			rule.Hosts = append(rule.Hosts, host)
			continue
		}
		rule.domains = append(rule.domains, domain)
	}
	return rule
}

// registrableDomain derives a name host's eTLD+1, reporting false when the
// host has no known registrable domain. The public suffix list's implicit
// "*" rule gives every multi-label name an eTLD+1 (it would derive
// "myhost.internal" from "myhost.internal"), which would widen a single
// named host into a whole unregistered suffix; only a suffix the list
// actually carries counts, so a name matched by the implicit rule alone
// falls back to exact-host. The implicit rule is visible as a non-ICANN
// public suffix that is the name's last label (a listed private-section
// suffix such as "github.io" spans more than one label).
func registrableDomain(host string) (string, bool) {
	norm := normaliseHost(host)
	domain, err := publicsuffix.EffectiveTLDPlusOne(norm)
	if err != nil {
		return "", false
	}
	if suffix, icann := publicsuffix.PublicSuffix(norm); !icann {
		if i := strings.LastIndexByte(norm, '.'); i < 0 || suffix == norm[i+1:] {
			return "", false
		}
	}
	return domain, true
}

// NewSiteWithTimeout is NewWithTimeout's shape with the read site rule and
// the private-address guard instead of the exact rule, except that it sets
// no client Timeout of its own (the client's Timeout stays 0): total is
// accepted only for the shared signature and is unused, because the
// whole-chain budget is the caller's context. The guard runs
// post-resolution (a hostname may resolve privately) on every dial;
// allowPrivate skips it.
func NewSiteWithTimeout(dial, total time.Duration, allowPrivate bool, hosts ...string) *http.Client {
	return newSiteClient(dial, total, nil, false, allowPrivate, hosts...)
}

// NewSiteWithTLSRoot is NewSiteWithTimeout with custom TLS roots
// (nil = system roots). Test seam so https behaviour can be pinned against
// self-signed httptest servers.
func NewSiteWithTLSRoot(dial, total time.Duration, rootCAs *x509.CertPool, allowPrivate bool, hosts ...string) *http.Client {
	return newSiteClient(dial, total, rootCAs, true, allowPrivate, hosts...)
}

// newSiteClient builds the read client: the site rule in the dialer, the
// private-address guard on every dial unless allowPrivate, the connect
// timeout dial. setRoots selects the TLS-root constructor's seam (nil
// rootCAs means system roots).
func newSiteClient(dial, total time.Duration, rootCAs *x509.CertPool, setRoots, allowPrivate bool, hosts ...string) *http.Client {
	// total is not the client's Timeout: the chain budget is the caller's
	// context, so the client carries none of its own.
	rule := SiteRule(hosts...)
	dialer := &net.Dialer{Timeout: dial}
	if !allowPrivate {
		dialer.Control = guardPrivate
	}
	transport := &http.Transport{
		// HTTP/2 is part of the measured browser shape (DESIGN §7):
		// a custom dialer otherwise leaves the transport on HTTP/1.1.
		ForceAttemptHTTP2: true,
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
	if setRoots {
		// RootCAs nil is the system pool, so the seam is always installed.
		transport.TLSClientConfig = &tls.Config{RootCAs: rootCAs}
	}
	return &http.Client{Transport: transport}
}

// guardPrivate is the net.Dialer.Control hook: it sees the address after
// DNS resolution, so a hostname that resolves to a private address is
// refused as well as an IP literal. It runs before the connect, so a
// refused target is never dialled.
func guardPrivate(network, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("egress: bad dial address %q: %w", address, err)
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("egress: cannot parse resolved address %q: %w", address, err)
	}
	if isPrivateIP(ip.Unmap()) {
		return fmt.Errorf("egress: %s refused by the private-address guard: %w", ip, ErrPrivate)
	}
	return nil
}

// isPrivateIP reports whether ip is a target the guard refuses:
// unspecified (0.0.0.0, :: — on Linux a dial there reaches the local host),
// loopback, RFC 1918 or IPv6 ULA (IsPrivate), and link-local unicast or
// multicast.
func isPrivateIP(ip netip.Addr) bool {
	return ip.IsUnspecified() || ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
}
