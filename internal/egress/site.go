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

	"golang.org/x/net/proxy"
	"golang.org/x/net/publicsuffix"
)

// ErrPrivate marks a dial refused by the private-address guard: the target
// resolved to a non-public address in the pinned refused set (DESIGN §11.3)
// and the call did not allow private targets.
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
func NewSiteWithTimeout(dial, _ time.Duration, allowPrivate bool, hosts ...string) *http.Client {
	return &http.Client{Transport: newSiteTransport(siteDialer(dial, allowPrivate), nil, false, hosts...)}
}

// NewSiteWithTLSRoot is NewSiteWithTimeout with custom TLS roots
// (nil = system roots). Test seam so https behaviour can be pinned against
// self-signed httptest servers.
func NewSiteWithTLSRoot(dial, _ time.Duration, rootCAs *x509.CertPool, allowPrivate bool, hosts ...string) *http.Client {
	return &http.Client{Transport: newSiteTransport(siteDialer(dial, allowPrivate), rootCAs, true, hosts...)}
}

func siteDialer(dial time.Duration, allowPrivate bool) *net.Dialer {
	dialer := &net.Dialer{Timeout: dial}
	if !allowPrivate {
		dialer.Control = guardPrivate
	}
	return dialer
}

// NewSiteWithSOCKS5 uses one explicit proxy address (host:port) and system
// TLS roots. Only destination addresses are subject to the site's IP guard.
func NewSiteWithSOCKS5(dial time.Duration, allowPrivate bool, proxyAddr string, hosts ...string) (*http.Client, error) {
	dialer, err := proxy.SOCKS5("tcp", proxyAddr, nil, nil)
	if err != nil {
		return nil, errors.New("egress: cannot configure SOCKS5 dialer")
	}
	socks, ok := dialer.(proxy.ContextDialer)
	if !ok {
		return nil, errors.New("egress: SOCKS5 dialer does not support context")
	}
	transport := newSiteTransport(socksTargetDialer{socks, dial, allowPrivate}, nil, false, hosts...)
	return &http.Client{Transport: socksTransport{transport}}, nil
}

// net/http detaches its dial context from the request so a dial may be
// reused after cancellation. Explicit SOCKS work must not outlive the chain
// that authorised it; preserve that original context as a value on this path.
type socksRequestContextKey struct{}

type socksTransport struct{ *http.Transport }

func (t socksTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := context.WithValue(req.Context(), socksRequestContextKey{}, req.Context())
	return t.Transport.RoundTrip(req.WithContext(ctx))
}

type socksTargetDialer struct {
	proxy        proxy.ContextDialer
	timeout      time.Duration
	allowPrivate bool
}

func (d socksTargetDialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	requestCtx, ok := ctx.Value(socksRequestContextKey{}).(context.Context)
	if !ok {
		requestCtx = ctx
	}
	budget, cancel := context.WithTimeout(requestCtx, d.timeout)
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()

	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(budget, "ip", host)
	if err != nil {
		return nil, err
	}
	var refused bool
	var failed error
	for _, ip := range ips {
		ip = ip.Unmap()
		if !d.allowPrivate && isPrivateIP(ip) {
			refused = true
			continue
		}
		// SOCKS5 cannot represent IPv6 zones. Passing one as a domain or
		// removing it would send a different destination to the proxy.
		if ip.Zone() != "" {
			failed = errors.New("egress: SOCKS5 cannot dial a scoped address")
			continue
		}
		if err := budget.Err(); err != nil {
			return nil, err
		}
		conn, err := d.proxy.DialContext(budget, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		failed = err
	}
	if failed != nil {
		return nil, failed
	}
	if refused {
		return nil, ErrPrivate
	}
	return nil, errors.New("egress: no destination addresses")
}

// newSiteTransport installs the same site check and transport in both modes.
// The caller's context owns the chain timeout, not the client.
func newSiteTransport(dialer proxy.ContextDialer, rootCAs *x509.CertPool, setRoots bool, hosts ...string) *http.Transport {
	rule := SiteRule(hosts...)
	transport := &http.Transport{
		// HTTP/2 is part of the measured browser shape (DESIGN §7):
		// a custom dialer otherwise leaves the transport on HTTP/1.1.
		ForceAttemptHTTP2: true,
		// Routing is entirely in the dialer; never consult HTTP(S)_PROXY.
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
	return transport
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

// isPrivateIP reports whether ip is a target the guard refuses (DESIGN
// §11.3). The pinned set is exact, not wider: everything that is not global
// unicast, plus the IANA special-purpose blocks an IPv4 dial can reach.
//
// Not global unicast covers unspecified (0.0.0.0, :: — on Linux a dial there
// reaches the local host), loopback, all multicast (link-local multicast
// included), and link-local unicast. The special-purpose blocks are:
//
//   - RFC 1918 private space and IPv6 ULA (IsPrivate)
//   - CGNAT 100.64.0.0/10 (cloud metadata endpoints such as 100.100.100.200
//     live inside it)
//   - benchmarking 198.18.0.0/15
//   - IETF protocol assignments 192.0.0.0/24
//   - deprecated 6to4 relay anycast 192.88.99.0/24
//   - reserved 240.0.0.0/4, the broadcast address 255.255.255.255 included
//
// IPv4-mapped addresses are unmapped first, so the check holds for a direct
// call as well as guardPrivate's. A global-unicast address outside those
// blocks — TEST-NET's 192.0.2.1, for example — is not refused and is dialled.
func isPrivateIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return true
	}
	if !ip.Is4() {
		return false
	}
	b := ip.As4()
	switch {
	case b[0] == 100 && b[1]&0xc0 == 64: // 100.64.0.0/10, CGNAT
		return true
	case b[0] == 198 && b[1]&0xfe == 18: // 198.18.0.0/15, benchmarking
		return true
	case b[0] == 192 && b[1] == 0 && b[2] == 0: // 192.0.0.0/24
		return true
	case b[0] == 192 && b[1] == 88 && b[2] == 99: // 192.88.99.0/24
		return true
	case b[0] >= 240: // 240.0.0.0/4, broadcast included
		return true
	}
	return false
}
