package egress_test

import (
	"compress/flate"
	"compress/gzip"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/encador/blip/internal/egress"
)

type recorder struct {
	hits int64
}

func (rec *recorder) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	atomic.AddInt64(&rec.hits, 1)
	w.WriteHeader(http.StatusOK)
}

func siteClient(dial time.Duration, allowPrivate bool, hosts ...string) *http.Client {
	rule := egress.SiteRule(hosts...)
	return &http.Client{Transport: egress.NewDirectTransport(dial, allowPrivate, nil, func(host, _ string) bool {
		return rule.Allows(host)
	})}
}

func TestInRuleHostSucceeds(t *testing.T) {
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := siteClient(time.Second, true, u.Hostname())
	req, err := egress.NewBrowserRequest(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("in-rule request failed: %v", err)
	}
	resp.Body.Close()
	if atomic.LoadInt64(&rec.hits) != 1 {
		t.Fatalf("server saw %d requests, want 1", rec.hits)
	}
}

func TestOutOfRuleHostRejectedBeforeConnect(t *testing.T) {
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	client := siteClient(time.Second, true, "allowed.example")
	req, err := egress.NewBrowserRequest(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Do(req); err == nil {
		t.Fatal("out-of-rule request must fail")
	}
	if atomic.LoadInt64(&rec.hits) != 0 {
		t.Fatalf("server was contacted despite the rule: %d hits", rec.hits)
	}
}

func TestRuleMatchesIDNAForms(t *testing.T) {
	unicodeRule := egress.Rule{Hosts: []string{"bücher.example"}}
	if !unicodeRule.Allows("xn--bcher-kva.example") {
		t.Fatal("unicode rule must match the punycode form of its host")
	}
	punycodeRule := egress.Rule{Hosts: []string{"xn--bcher-kva.example"}}
	if !punycodeRule.Allows("bücher.example") {
		t.Fatal("punycode rule must match the unicode form of its host")
	}
	if !unicodeRule.Allows("BÜCHER.EXAMPLE") {
		t.Fatal("matching must be case-insensitive")
	}
	if unicodeRule.Allows("other.example") {
		t.Fatal("rule must not match an unrelated host")
	}
}

func TestRuleCaseInsensitive(t *testing.T) {
	rule := egress.Rule{Hosts: []string{"EXAMPLE.com"}}
	if !rule.Allows("example.COM") {
		t.Fatal("ASCII hosts must match case-insensitively")
	}
}

func TestProxyEnvironmentIgnored(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")

	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := siteClient(time.Second, true, u.Hostname())
	req, err := egress.NewBrowserRequest(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("a bogus proxy env var must not divert or break a request: %v", err)
	}
	resp.Body.Close()
}

// Cases pinned by review 0011 for the task 3 diff.

func TestRedirectHopOutsideRuleRefused(t *testing.T) {
	in := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://out-of-rule.invalid/hop", http.StatusFound)
	}))
	defer in.Close()

	req, err := egress.NewBrowserRequest(context.Background(), in.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := siteClient(time.Second, true, "127.0.0.1")
	_, doErr := client.Do(req)
	if doErr == nil {
		t.Fatal("a redirect hop outside the rule must fail")
	}
	if !strings.Contains(doErr.Error(), "outside the rule") {
		t.Fatalf("hop must be refused by the rule dialer, got: %v", doErr)
	}
}

func TestTrailingDotMatches(t *testing.T) {
	rule := egress.Rule{Hosts: []string{"example.com"}}
	if !rule.Allows("example.com.") {
		t.Fatal("a trailing dot must not defeat the rule")
	}
}

func TestEmptyRuleRefusesEverything(t *testing.T) {
	if (egress.Rule{}).Allows("") {
		t.Fatal("an empty rule must not allow the empty host")
	}
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()
	req, err := egress.NewBrowserRequest(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := siteClient(time.Second, true) // no hosts: nothing may be dialled
	if _, doErr := client.Do(req); doErr == nil {
		t.Fatal("a client with an empty rule must refuse every request")
	}
	if atomic.LoadInt64(&rec.hits) != 0 {
		t.Fatalf("server was contacted despite the empty rule: %d hits", rec.hits)
	}
}

func TestIPv6LiteralExactMatch(t *testing.T) {
	if !((egress.Rule{Hosts: []string{"::1"}}).Allows("::1")) {
		t.Fatal("an IPv6 literal must match itself")
	}
	if (egress.Rule{Hosts: []string{"127.0.0.1"}}).Allows("::1") {
		t.Fatal("an IPv6 literal must not match a different address")
	}
}

func TestMixedIDNAEquivalence(t *testing.T) {
	// One IDNA-invalid label (underscore) must not break the
	// unicode<->punycode equivalence of the remaining labels.
	rule := egress.Rule{Hosts: []string{"a_b.bücher.example"}}
	if !rule.Allows("a_b.xn--bcher-kva.example") {
		t.Fatal("a_b.bücher.example must match its punycode form")
	}
}

// Cases pinned by review 0013 for the per-label IDNA fix.

func TestMixedIDNAReverseDirection(t *testing.T) {
	rule := egress.Rule{Hosts: []string{"a_b.xn--bcher-kva.example"}}
	if !rule.Allows("A_B.BÜCHER.EXAMPLE") {
		t.Fatal("punycode rule must match the uppercase unicode form")
	}
}

func TestTrailingDotWithInvalidLabel(t *testing.T) {
	rule := egress.Rule{Hosts: []string{"a_b.example"}}
	if !rule.Allows("A_B.example.") {
		t.Fatal("trailing dot must be stripped before the label split")
	}
}

func TestFallbackDoesNotMapFullwidthForms(t *testing.T) {
	// An IDNA-invalid label is compared as written (lowercased), not
	// IDNA-mapped: fullwidth characters do not become their ASCII forms.
	rule := egress.Rule{Hosts: []string{"b_x.example"}}
	if rule.Allows("Ｂ_x.example") {
		t.Fatal("the fallback must not IDNA-map a rejected label")
	}
}

func TestFallbackLowercasesUnicode(t *testing.T) {
	rule := egress.Rule{Hosts: []string{"bü_x.example"}}
	if !rule.Allows("Bü_x.example") {
		t.Fatal("the fallback must lowercase non-ASCII labels")
	}
}

// Cases frozen by job 0038 task 1 (site rule + private guard, DESIGN
// §7/§11.3).

func TestSiteRuleDomainMatch(t *testing.T) {
	rule := egress.SiteRule("www.example.org")
	for _, host := range []string{"example.org", "deep.example.org", "WWW.EXAMPLE.ORG"} {
		if !rule.Allows(host) {
			t.Fatalf("SiteRule(www.example.org) must allow %q", host)
		}
	}
	for _, host := range []string{"example.com", "badexample.org", "notexample.org", "example.org.evil.net"} {
		if rule.Allows(host) {
			t.Fatalf("SiteRule(www.example.org) must refuse %q", host)
		}
	}
}

func TestSiteRuleIPLiteralExact(t *testing.T) {
	rule := egress.SiteRule("192.0.2.10")
	if !rule.Allows("192.0.2.10") {
		t.Fatal("an IP-literal named host must allow exactly itself")
	}
	if rule.Allows("192.0.2.11") {
		t.Fatal("an IP-literal named host must not allow any other address")
	}
}

func TestSiteRuleUnknownSuffixFallsBackToExact(t *testing.T) {
	rule := egress.SiteRule("myhost.internal")
	if !rule.Allows("myhost.internal") {
		t.Fatal("a host without a derivable registrable domain must be allowed exactly")
	}
	if rule.Allows("sub.myhost.internal") || rule.Allows("myhost.internal.example.org") {
		t.Fatal("the fallback must be exact-host only, never a suffix match")
	}
}

func TestSiteClientRefusesLoopbackWithoutAllow(t *testing.T) {
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := siteClient(time.Second, false, u.Hostname())
	req, err := egress.NewBrowserRequest(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, doErr := client.Do(req)
	if doErr == nil {
		t.Fatal("a loopback target must be refused without allowPrivate")
	}
	if !errors.Is(doErr, egress.ErrPrivate) {
		t.Fatalf("the refusal must wrap egress.ErrPrivate, got: %v", doErr)
	}
	if atomic.LoadInt64(&rec.hits) != 0 {
		t.Fatal("the guard must refuse before the connection is made")
	}
}

func TestSiteClientRefusesPrivateByNamePostResolution(t *testing.T) {
	// "localhost" is not an IP literal: only a guard that runs after DNS
	// resolution can refuse this dial.
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := siteClient(time.Second, false, "localhost")
	req, err := egress.NewBrowserRequest(context.Background(), "http://localhost:"+u.Port()+"/")
	if err != nil {
		t.Fatal(err)
	}
	_, doErr := client.Do(req)
	if doErr == nil {
		t.Fatal("a name resolving to loopback must be refused without allowPrivate")
	}
	if !errors.Is(doErr, egress.ErrPrivate) {
		t.Fatalf("the refusal must wrap egress.ErrPrivate, got: %v", doErr)
	}
	if atomic.LoadInt64(&rec.hits) != 0 {
		t.Fatal("the guard must refuse after resolution but before the connect")
	}
}

func TestSiteClientAllowsPrivateWhenAllowed(t *testing.T) {
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := siteClient(time.Second, true, "localhost")
	req, err := egress.NewBrowserRequest(context.Background(), "http://localhost:"+u.Port()+"/")
	if err != nil {
		t.Fatal(err)
	}
	resp, doErr := client.Do(req)
	if doErr != nil {
		t.Fatalf("allowPrivate must permit the loopback dial: %v", doErr)
	}
	resp.Body.Close()
	if atomic.LoadInt64(&rec.hits) != 1 {
		t.Fatalf("server saw %d requests, want 1", rec.hits)
	}
}

// Cases pinned by review 0041 (task 1 triage).

func TestSiteClientRefusesUnspecifiedWithoutAllow(t *testing.T) {
	// On Linux a dial to 0.0.0.0 connects to the local host: an
	// unspecified target must be refused like any other private one.
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := siteClient(time.Second, false, "0.0.0.0")
	req, err := egress.NewBrowserRequest(context.Background(), "http://0.0.0.0:"+u.Port()+"/")
	if err != nil {
		t.Fatal(err)
	}
	_, doErr := client.Do(req)
	if doErr == nil {
		t.Fatal("an unspecified target must be refused without allowPrivate")
	}
	if !errors.Is(doErr, egress.ErrPrivate) {
		t.Fatalf("the refusal must wrap egress.ErrPrivate, got: %v", doErr)
	}
	if atomic.LoadInt64(&rec.hits) != 0 {
		t.Fatal("the guard must refuse before the connection is made")
	}
}

func TestSiteClientRefusesUnspecifiedIPv6(t *testing.T) {
	// :: is the IPv6 unspecified address: the same guard rule.
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := siteClient(time.Second, false, "::")
	req, err := egress.NewBrowserRequest(context.Background(), "http://[::]:"+u.Port()+"/")
	if err != nil {
		t.Fatal(err)
	}
	_, doErr := client.Do(req)
	if doErr == nil {
		t.Fatal("an unspecified IPv6 target must be refused without allowPrivate")
	}
	if !errors.Is(doErr, egress.ErrPrivate) {
		t.Fatalf("the refusal must wrap egress.ErrPrivate, got: %v", doErr)
	}
	if atomic.LoadInt64(&rec.hits) != 0 {
		t.Fatal("the guard must refuse before the connection is made")
	}
}

// Cases frozen by job 0256 (architect 0221 task 5): the refused set is
// exact, IPv4-mapped addresses are unmapped first, and allowPrivate
// permits exactly the pinned set.

func TestSiteClientRefusesPinnedNonPublicSet(t *testing.T) {
	// The new rows are red today: the guard knows only loopback, RFC1918
	// and link-local, so these literals reach the dial. The three
	// regression rows are green today (the unmapped/private rule already
	// covers them).
	for _, host := range []string{
		"100.64.0.1",
		"100.100.100.200",
		"198.18.0.1",
		"192.0.0.1",
		"240.0.0.1",
		"255.255.255.255",
		"224.0.1.1",
		"239.1.2.3",
		"127.0.0.1",
		"10.0.0.1",
		"192.168.1.1",
	} {
		t.Run(host, func(t *testing.T) {
			client := siteClient(250*time.Millisecond, false, host)
			req, err := egress.NewBrowserRequest(context.Background(), "http://"+host+"/")
			if err != nil {
				t.Fatal(err)
			}
			_, doErr := client.Do(req)
			if doErr == nil {
				t.Fatalf("%s must be refused without allowPrivate", host)
			}
			if !errors.Is(doErr, egress.ErrPrivate) {
				t.Fatalf("the refusal of %s must wrap egress.ErrPrivate, got: %v", host, doErr)
			}
		})
	}
}

func TestSiteClientRefusesPinnedSetEdges(t *testing.T) {
	// The masks are exact: the boundary addresses inside each pinned
	// block are refused, so a widened or narrowed mask shows up here.
	// Green today: the set is in place.
	for _, host := range []string{
		"100.64.0.1",      // inside CGNAT 100.64.0.0/10, near its low end
		"100.127.255.255", // the CGNAT block's high end, still inside
		"198.18.0.1",      // inside benchmarking 198.18.0.0/15, near its low end
		"198.19.255.255",  // the benchmarking block's high end, still inside
		"240.0.0.1",       // inside reserved 240.0.0.0/4
		"255.255.255.255", // broadcast, inside 240/4
	} {
		t.Run(host, func(t *testing.T) {
			client := siteClient(250*time.Millisecond, false, host)
			req, err := egress.NewBrowserRequest(context.Background(), "http://"+host+"/")
			if err != nil {
				t.Fatal(err)
			}
			_, doErr := client.Do(req)
			if doErr == nil {
				t.Fatalf("%s must be refused without allowPrivate", host)
			}
			if !errors.Is(doErr, egress.ErrPrivate) {
				t.Fatalf("the refusal of %s must wrap egress.ErrPrivate, got: %v", host, doErr)
			}
		})
	}
}

func TestSiteClientRefusesIPv4MappedLoopback(t *testing.T) {
	// The IPv4-mapped form must be unmapped before the check: this is a
	// green-today guard pin.
	client := siteClient(time.Second, false, "::ffff:127.0.0.1")
	req, err := egress.NewBrowserRequest(context.Background(), "http://[::ffff:127.0.0.1]/")
	if err != nil {
		t.Fatal(err)
	}
	_, doErr := client.Do(req)
	if doErr == nil {
		t.Fatal("an IPv4-mapped loopback target must be refused without allowPrivate")
	}
	if !errors.Is(doErr, egress.ErrPrivate) {
		t.Fatalf("the refusal must wrap egress.ErrPrivate, got: %v", doErr)
	}
}

func TestSiteClientRefusesIPv4MappedCGNAT(t *testing.T) {
	// The mapped form of a CGNAT address must be unmapped to the IPv4
	// address and then refused by the same block rule. Green-today guard
	// on unmap-then-CGNAT composition; the plain form is pinned above.
	const host = "::ffff:100.100.100.200"
	client := siteClient(time.Second, false, host)
	req, err := egress.NewBrowserRequest(context.Background(), "http://["+host+"]/")
	if err != nil {
		t.Fatal(err)
	}
	_, doErr := client.Do(req)
	if doErr == nil {
		t.Fatal("an IPv4-mapped CGNAT target must be refused without allowPrivate")
	}
	if !errors.Is(doErr, egress.ErrPrivate) {
		t.Fatalf("the refusal must wrap egress.ErrPrivate, got: %v", doErr)
	}
}

func TestSiteClientDoesNotRefuseGlobalUnicast(t *testing.T) {
	// The set is exact, not wider: a global-unicast address outside the
	// pinned blocks is attempted, so a short context ends in a transport
	// failure rather than a private-address refusal. Green-today guard.
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()
	client := siteClient(200*time.Millisecond, false, "192.0.2.1")
	req, err := egress.NewBrowserRequest(ctx, "http://192.0.2.1/")
	if err != nil {
		t.Fatal(err)
	}
	_, doErr := client.Do(req)
	if doErr == nil {
		t.Fatal("a TEST-NET-1 target must be attempted, not refused as private")
	}
	if errors.Is(doErr, egress.ErrPrivate) {
		t.Fatalf("a global-unicast address outside the pinned blocks must not be refused by the guard: %v", doErr)
	}
}

func TestSiteClientDoesNotRefusePinnedSetOutsideEdges(t *testing.T) {
	// The masks must not widen: the first address outside CGNAT and the
	// first address outside benchmarking are attempted, so a short
	// context ends in a transport failure rather than a refusal.
	// Green-today guards against over-refusal.
	for _, host := range []string{
		"100.128.0.1", // first address outside CGNAT 100.64.0.0/10
		"198.20.0.1",  // first address outside benchmarking 198.18.0.0/15
	} {
		t.Run(host, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
			defer cancel()
			client := siteClient(200*time.Millisecond, false, host)
			req, err := egress.NewBrowserRequest(ctx, "http://"+host+"/")
			if err != nil {
				t.Fatal(err)
			}
			_, doErr := client.Do(req)
			if doErr == nil {
				t.Fatalf("%s must be attempted, not refused as private", host)
			}
			if errors.Is(doErr, egress.ErrPrivate) {
				t.Fatalf("%s lies outside the pinned blocks and must not be refused by the guard: %v", host, doErr)
			}
		})
	}
}

func TestSiteClientAllowPrivatePermitsPinnedSet(t *testing.T) {
	// Both sides of the same CGNAT literal: without allowPrivate it is a
	// guard refusal (red today), with allowPrivate the dial is attempted
	// and the error is a transport failure, never ErrPrivate.
	const host = "100.64.0.1"
	raw := "http://" + host + "/"

	t.Run("without-allow", func(t *testing.T) {
		client := siteClient(250*time.Millisecond, false, host)
		req, err := egress.NewBrowserRequest(context.Background(), raw)
		if err != nil {
			t.Fatal(err)
		}
		_, doErr := client.Do(req)
		if doErr == nil {
			t.Fatalf("%s must be refused without allowPrivate", host)
		}
		if !errors.Is(doErr, egress.ErrPrivate) {
			t.Fatalf("the refusal of %s must wrap egress.ErrPrivate, got: %v", host, doErr)
		}
	})

	t.Run("with-allow", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
		defer cancel()
		client := siteClient(200*time.Millisecond, true, host)
		req, err := egress.NewBrowserRequest(ctx, raw)
		if err != nil {
			t.Fatal(err)
		}
		_, doErr := client.Do(req)
		if doErr == nil {
			t.Fatalf("allowPrivate must attempt the %s dial, not refuse it", host)
		}
		if errors.Is(doErr, egress.ErrPrivate) {
			t.Fatalf("allowPrivate must permit exactly the pinned set, not wrap egress.ErrPrivate: %v", doErr)
		}
	})
}

// socksRejectListener is a SOCKS5 server that accepts the method
// negotiation and answers every CONNECT with a general failure, the shape
// an explicit SOCKS CONNECT rejection takes on the wire.
func socksRejectListener(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				conn.SetDeadline(time.Now().Add(5 * time.Second))
				var hello [3]byte
				if _, err := io.ReadFull(conn, hello[:]); err != nil || hello != [3]byte{5, 1, 0} {
					return
				}
				if _, err := conn.Write([]byte{5, 0}); err != nil {
					return
				}
				var head [4]byte
				if _, err := io.ReadFull(conn, head[:]); err != nil || head[1] != 1 {
					return
				}
				var rest [2]byte
				switch head[3] {
				case 1:
					rest = [2]byte{net.IPv4len, 0}
				case 4:
					rest = [2]byte{net.IPv6len, 0}
				default:
					return
				}
				raw := make([]byte, int(rest[0])+2)
				if _, err := io.ReadFull(conn, raw); err != nil {
					return
				}
				conn.Write([]byte{5, 1, 0, 1, 0, 0, 0, 0, 0, 0})
			}(conn)
		}
	}()
	return ln
}

// proxiedClient builds a SOCKS client over proxyAddr, allowing every host;
// allow controls the private-address guard on the target.
func proxiedClient(allow bool, proxyAddr string) *http.Client {
	transport, err := egress.NewSOCKSTransport(time.Second, allow, proxyAddr, func(string, string) bool { return true })
	if err != nil {
		panic(err)
	}
	return &http.Client{Transport: transport}
}

// A qualifying transport failure rotates a pool: reaching the proxy or
// moving bytes through it. Measured through the real SOCKS dialer, not by
// matching error text (DESIGN §§4/6/7).
func TestRotateFailureQualifiesExternalShapes(t *testing.T) {
	t.Run("explicit SOCKS CONNECT rejection", func(t *testing.T) {
		ln := socksRejectListener(t)
		client := proxiedClient(true, ln.Addr().String())
		req, err := http.NewRequest(http.MethodGet, "http://192.0.2.1:80/x", nil)
		if err != nil {
			t.Fatal(err)
		}
		_, doErr := client.Do(req)
		if doErr == nil {
			t.Fatal("rejected CONNECT succeeded")
		}
		if !egress.RotateFailure(doErr) {
			t.Fatalf("CONNECT rejection must qualify for rotation: %v", doErr)
		}
	})

	t.Run("proxy connection refused", func(t *testing.T) {
		ln, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		addr := ln.Addr().String()
		ln.Close()
		client := proxiedClient(true, addr)
		req, _ := http.NewRequest(http.MethodGet, "http://192.0.2.1:80/x", nil)
		_, doErr := client.Do(req)
		if doErr == nil {
			t.Fatal("dial to a closed proxy port succeeded")
		}
		if !egress.RotateFailure(doErr) {
			t.Fatalf("proxy connection failure must qualify for rotation: %v", doErr)
		}
	})

	t.Run("premature close before headers", func(t *testing.T) {
		ln, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { ln.Close() })
		go func() {
			for {
				conn, err := ln.Accept()
				if err != nil {
					return
				}
				conn.Close()
			}
		}()
		client := proxiedClient(true, ln.Addr().String())
		req, _ := http.NewRequest(http.MethodGet, "http://192.0.2.1:80/x", nil)
		_, doErr := client.Do(req)
		if doErr == nil {
			t.Fatal("closed connection succeeded")
		}
		if !egress.RotateFailure(doErr) {
			t.Fatalf("a premature close must qualify for rotation: %v", doErr)
		}
	})

	t.Run("TLS verification failure", func(t *testing.T) {
		var verifyErr *tls.CertificateVerificationError
		wrapped := fmt.Errorf("Get %q: %w", "https://example.test/x", &tls.CertificateVerificationError{Err: errors.New("x509: certificate is valid for wrong.name, not example.test")})
		if !errors.As(wrapped, &verifyErr) {
			t.Fatalf("fixture does not carry a certificate verification error")
		}
		if !egress.RotateFailure(wrapped) {
			t.Fatal("a TLS verification failure must qualify for rotation")
		}
	})
}

// Route-independent local refusals never rotate: another endpoint would
// repeat the same refusal and only disclose the refused destination
// further (DESIGN §§6/7/11).
func TestRotateFailureRefusesLocalRefusals(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"private-address guard", fmt.Errorf("egress: %s refused by the private-address guard: %w", "127.0.0.1", egress.ErrPrivate)},
		{"local target resolution", fmt.Errorf("egress: %w: no such host", egress.ErrTargetDNS)},
		{"destination rule", fmt.Errorf("egress: host %q is outside the rule: %w", "bad.example", egress.ErrOutsideRule)},
		{"scoped target", fmt.Errorf("egress: %w: %s", egress.ErrScopedTarget, "fe80::1%eth0")},
		{"nil", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if egress.RotateFailure(tc.err) {
				t.Fatalf("%v must be terminal, not rotate", tc.err)
			}
		})
	}

	// The guard refuses the target before the proxy is ever dialled.
	t.Run("target resolution failure through the real dialer", func(t *testing.T) {
		client := proxiedClient(true, "127.0.0.1:1")
		req, _ := http.NewRequest(http.MethodGet, "http://this-host-does-not-exist.invalid:80/x", nil)
		_, doErr := client.Do(req)
		if doErr == nil {
			t.Fatal("unresolvable target succeeded")
		}
		if egress.RotateFailure(doErr) {
			t.Fatalf("a local target resolution failure must be terminal: %v", doErr)
		}
	})

	t.Run("private target through the real dialer", func(t *testing.T) {
		client := proxiedClient(false, "127.0.0.1:1")
		req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.2:80/x", nil)
		_, doErr := client.Do(req)
		if doErr == nil {
			t.Fatal("private target succeeded")
		}
		if !errors.Is(doErr, egress.ErrPrivate) || egress.RotateFailure(doErr) {
			t.Fatalf("the private-address guard must stay terminal: %v", doErr)
		}
	})
}

// The body-failure split (DESIGN §§6/7): an identified network
// interruption rotates, a decoding error does not. The shapes are
// measured, not guessed: a fixed-length body cut short and a gzip stream
// cut mid-transfer both surface as io.ErrUnexpectedEOF, while malformed
// compression surfaces as gzip.ErrHeader or flate.CorruptInputError.
func TestBodyInterruptedClassification(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"incomplete body of known length", io.ErrUnexpectedEOF, true},
		{"network operation error", &net.OpError{Op: "read", Net: "tcp", Err: os.ErrDeadlineExceeded}, true},
		{"reset during transfer", &net.OpError{Op: "read", Net: "tcp", Err: errors.New("connection reset by peer")}, true},
		{"malformed gzip header", gzip.ErrHeader, false},
		{"corrupt deflate data", flate.CorruptInputError(64), false},
		{"gzip checksum mismatch", gzip.ErrChecksum, false},
		{"nil", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := egress.BodyInterrupted(tc.err); got != tc.want {
				t.Fatalf("BodyInterrupted(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}

	t.Run("truncated body through the real transport", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "1000")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("cut short"))
			hj, ok := w.(http.Hijacker)
			if !ok {
				t.Error("server cannot hijack")
				return
			}
			conn, buf, _ := hj.Hijack()
			_ = buf
			conn.Close()
		}))
		defer srv.Close()
		client := &http.Client{}
		defer client.CloseIdleConnections()
		resp, err := client.Get(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		_, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr == nil {
			t.Fatal("truncated body read without error")
		}
		if !egress.BodyInterrupted(readErr) {
			t.Fatalf("a cut body must be an identified interruption: %v", readErr)
		}
	})
}
