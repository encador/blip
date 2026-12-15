// Read's site rule and the shared guarded transports (DESIGN §7, §11).

package egress

import (
	"compress/gzip"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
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

// ErrTargetDNS marks a failure to resolve the request target locally: no
// name resolution produced a usable address. A local target resolution
// failure is route-independent — every proxy endpoint repeats it — so it
// is terminal for the invocation and never rotates a pool (DESIGN §§6/7).
var ErrTargetDNS = errors.New("egress: target name could not be resolved locally")

// ErrOutsideRule marks the destination allowlist's refusal: the host the
// transport was asked to dial is outside the call's rule. Another
// endpoint would repeat the same refusal, so it never rotates.
var ErrOutsideRule = errors.New("egress: host is outside the rule")

// ErrScopedTarget marks a target carrying an IPv6 zone: SOCKS5 cannot
// represent one, and stripping it would send a different destination. A
// property of the target, it never rotates.
var ErrScopedTarget = errors.New("egress: SOCKS5 cannot dial a scoped address")

// RotateFailure reports whether err is a transport failure a different
// SOCKS5 endpoint could realistically solve (DESIGN §§4/6/7): reaching the
// proxy — its address resolution or connection, SOCKS negotiation, an
// explicit CONNECT rejection — or moving bytes through it, including TLS
// verification failures, premature closes, resets and timeouts.
// Route-independent local refusals — the private-address guard, the
// destination rule, local target resolution, a scoped target — are
// terminal. The failure is classified where it happens, by the sentinels
// above; the final error kind or message text is never consulted. Callers
// check their own budget and cancellation before advancing.
func RotateFailure(err error) bool {
	if err == nil {
		return false
	}
	// Route-independent local refusals, marked where they are decided.
	if errors.Is(err, ErrPrivate) || errors.Is(err, ErrOutsideRule) ||
		errors.Is(err, ErrTargetDNS) || errors.Is(err, ErrScopedTarget) {
		return false
	}
	// Everything else the transport reports is external: the proxy's own
	// address resolution or connection, SOCKS negotiation and CONNECT
	// rejection, TLS verification and TLS I/O, premature closes, resets,
	// timeouts and framing — each measured to arrive as a plain wrapped
	// error, a *net.OpError, an EOF-shaped error or a
	// *tls.CertificateVerificationError. The caller checks its budget and
	// cancellation before advancing on this verdict.
	return true
}

// BodyInterrupted reports whether a response-body read error is an
// identified network interruption (DESIGN §§6/7): a connection closed,
// reset or timed out during transfer. It accepts only affirmative transport
// evidence — an incomplete framed body (io.ErrUnexpectedEOF) or a *net.Error.
// Decoding failures and unknown errors are terminal, never retried.
func BodyInterrupted(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr)
}

// bodyTracker records the first error returned by the framed HTTP body layer.
// Keeping the layer's own error separate from a decoder error lets callers
// attribute an interruption to the framed transfer before gzip instead of
// matching a merged error value either layer can produce.
type bodyTracker struct {
	r   io.Reader
	err error
}

func (b *bodyTracker) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	if err != nil && b.err == nil {
		b.err = err
	}
	return n, err
}

// ReadResponseBody reads at most limit+1 decoded bytes from resp.Body. When
// framedGzip is true the caller explicitly requested gzip, so the transport
// left any Content-Encoding: gzip stream in the framed HTTP body; this
// streams the body through compress/gzip and reports interrupted only for
// affirmative transport evidence recorded at the framed boundary before the
// decoder. Decoder failures and unknown errors are terminal. When framedGzip
// is false the transport's normal transparent gzip decoding and body
// classification helper applies.
func ReadResponseBody(resp *http.Response, limit int64, framedGzip bool) (body []byte, interrupted bool, err error) {
	if !framedGzip {
		body, err = io.ReadAll(io.LimitReader(resp.Body, limit+1))
		if err != nil {
			return nil, BodyInterrupted(err), err
		}
		return body, false, nil
	}
	framed := &bodyTracker{r: resp.Body}
	var reader io.Reader = framed
	if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		zr, zerr := gzip.NewReader(framed)
		if zerr != nil {
			if errors.Is(zerr, io.EOF) {
				return []byte{}, false, nil
			}
			return nil, BodyInterrupted(framed.err), zerr
		}
		defer zr.Close()
		reader = zr
	}
	body, err = io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, BodyInterrupted(framed.err), err
	}
	return body, false, nil
}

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

// NewDirectTransport applies the caller's authority rule and checks resolved
// addresses before connecting. Nil roots means the system TLS trust store.
// The caller's context sets any budget beyond the DNS/TCP connect timeout.
func NewDirectTransport(dial time.Duration, allowPrivate bool, roots *x509.CertPool, allows func(host, port string) bool) *http.Transport {
	dialer := &net.Dialer{Timeout: dial}
	if !allowPrivate {
		dialer.Control = guardPrivate
	}
	return newTransport(dialer, roots, allows)
}

// NewSOCKSTransport uses one explicit proxy address (host:port) and system
// TLS roots. Only destination addresses are subject to the IP guard.
func NewSOCKSTransport(dial time.Duration, allowPrivate bool, proxyAddr string, allows func(host, port string) bool) (http.RoundTripper, error) {
	transport, err := newSOCKSTransport(proxyAddr, socksTargetDialer{timeout: dial, allowPrivate: allowPrivate}, allows)
	if err != nil {
		return nil, err
	}
	return socksTransport{transport}, nil
}

// NewSOCKSConnTransport is for NewClientConn, which passes the caller's
// context directly to the dialer. It rejects private targets and makes only
// one SOCKS connection attempt, even when DNS returns multiple addresses.
func NewSOCKSConnTransport(dial time.Duration, proxyAddr string, allows func(host, port string) bool) (*http.Transport, error) {
	return newSOCKSTransport(proxyAddr, socksTargetDialer{timeout: dial, singleAttempt: true}, allows)
}

// NewSOCKSConnTransportForTarget is the NewClientConn transport for a call
// that applies its own private-address rule and iterates every resolved
// target address, matching read's ordinary SOCKS transport while keeping one
// SOCKS connection per attempt.
func NewSOCKSConnTransportForTarget(dial time.Duration, allowPrivate bool, proxyAddr string, allows func(host, port string) bool) (*http.Transport, error) {
	return newSOCKSTransport(proxyAddr, socksTargetDialer{timeout: dial, allowPrivate: allowPrivate}, allows)
}

func newSOCKSTransport(proxyAddr string, target socksTargetDialer, allows func(host, port string) bool) (*http.Transport, error) {
	dialer, err := proxy.SOCKS5("tcp", proxyAddr, nil, nil)
	if err != nil {
		return nil, errors.New("egress: cannot configure SOCKS5 dialer")
	}
	socks, ok := dialer.(proxy.ContextDialer)
	if !ok {
		return nil, errors.New("egress: SOCKS5 dialer does not support context")
	}
	target.proxy = socks
	return newTransport(target, nil, allows), nil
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
	proxy         proxy.ContextDialer
	timeout       time.Duration
	allowPrivate  bool
	singleAttempt bool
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
		return nil, fmt.Errorf("%w: %v", ErrTargetDNS, err)
	}
	if len(ips) == 0 {
		return nil, ErrTargetDNS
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
			failed = ErrScopedTarget
			continue
		}
		if err := budget.Err(); err != nil {
			return nil, err
		}
		conn, err := d.proxy.DialContext(budget, network, net.JoinHostPort(ip.String(), port))
		if err == nil || d.singleAttempt {
			return conn, err
		}
		failed = err
	}
	if failed != nil {
		return nil, failed
	}
	if refused {
		return nil, ErrPrivate
	}
	return nil, ErrTargetDNS
}

// newTransport shares the browser transport mechanics, not authority policy.
func newTransport(dialer proxy.ContextDialer, roots *x509.CertPool, allows func(host, port string) bool) *http.Transport {
	return &http.Transport{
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
			if !allows(host, port) {
				return nil, fmt.Errorf("egress: host %q is outside the rule: %w", host, ErrOutsideRule)
			}
			return dialer.DialContext(ctx, network, addr)
		},
		TLSClientConfig: &tls.Config{RootCAs: roots},
	}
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
