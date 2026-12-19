package egress_test

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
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

// authorityClient builds a client whose guarded transport uses the
// explicit predicate allows(host, port); no site rule is involved.
func authorityClient(dial time.Duration, allowPrivate bool, allows func(host, port string) bool) *http.Client {
	return &http.Client{Transport: egress.NewDirectTransport(dial, allowPrivate, nil, allows)}
}

// siteClient is the host-list shorthand for the private-guard tests: it
// implements an explicit authority predicate matching the listed hosts.
func siteClient(dial time.Duration, allowPrivate bool, hosts ...string) *http.Client {
	return authorityClient(dial, allowPrivate, func(host, _ string) bool {
		for _, allowed := range hosts {
			if host == allowed {
				return true
			}
		}
		return false
	})
}

func TestInRuleHostSucceeds(t *testing.T) {
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := authorityClient(time.Second, true, func(host, port string) bool {
		return host == u.Hostname() && port == u.Port()
	})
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

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	var gotHost, gotPort string
	client := authorityClient(time.Second, true, func(host, port string) bool {
		gotHost, gotPort = host, port
		return host == "allowed.example"
	})
	req, err := egress.NewBrowserRequest(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, doErr := client.Do(req)
	if doErr == nil {
		t.Fatal("out-of-rule request must fail")
	}
	if !errors.Is(doErr, egress.ErrOutsideRule) {
		t.Fatalf("the refusal must wrap egress.ErrOutsideRule, got: %v", doErr)
	}
	if gotHost != u.Hostname() || gotPort != u.Port() {
		t.Fatalf("authority predicate saw %q:%q, want %q:%q", gotHost, gotPort, u.Hostname(), u.Port())
	}
	var urlErr *url.Error
	if !errors.As(doErr, &urlErr) {
		t.Fatalf("the refusal must wrap a *url.Error around the policy reason, got: %T %v", doErr, doErr)
	}
	if !strings.Contains(urlErr.Err.Error(), u.Hostname()) {
		t.Fatalf("the policy reason must name the refused host %q, got: %v", u.Hostname(), urlErr.Err)
	}
	if atomic.LoadInt64(&rec.hits) != 0 {
		t.Fatalf("server was contacted despite the rule: %d hits", rec.hits)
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
	client := authorityClient(time.Second, true, func(host, port string) bool {
		return host == u.Hostname() && port == u.Port()
	})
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

// Cases pinned by review 0011 for the task 3 diff, retained as the
// guarded transport boundary with an explicit authority predicate.

func TestRedirectHopOutsideRuleRefused(t *testing.T) {
	refused := &recorder{}
	out := httptest.NewServer(refused)
	defer out.Close()

	in := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, out.URL+"/hop", http.StatusFound)
	}))
	defer in.Close()

	u, err := url.Parse(in.URL)
	if err != nil {
		t.Fatal(err)
	}
	outURL, err := url.Parse(out.URL)
	if err != nil {
		t.Fatal(err)
	}
	if u.Hostname() != outURL.Hostname() || u.Port() == outURL.Port() {
		t.Fatalf("fixture servers %q and %q must share a host and use distinct ports", in.URL, out.URL)
	}
	req, err := egress.NewBrowserRequest(context.Background(), in.URL)
	if err != nil {
		t.Fatal(err)
	}
	// The predicate accepts the first server by port and refuses the second
	// on the same loopback host with a different port.
	client := authorityClient(time.Second, true, func(host, port string) bool {
		return host == u.Hostname() && port == u.Port()
	})
	_, doErr := client.Do(req)
	if doErr == nil {
		t.Fatal("a redirect hop outside the authority predicate must fail")
	}
	if !errors.Is(doErr, egress.ErrOutsideRule) {
		t.Fatalf("hop must be refused with egress.ErrOutsideRule, got: %v", doErr)
	}
	var urlErr *url.Error
	if !errors.As(doErr, &urlErr) {
		t.Fatalf("the refusal must wrap a *url.Error around the policy reason, got: %T %v", doErr, doErr)
	}
	if !errors.Is(urlErr.Err, egress.ErrOutsideRule) {
		t.Fatalf("the inner policy reason must wrap egress.ErrOutsideRule, got: %v", urlErr.Err)
	}
	if !strings.Contains(urlErr.Err.Error(), outURL.Hostname()) {
		t.Fatalf("the policy reason must name the refused host %q, got: %v", outURL.Hostname(), urlErr.Err)
	}
	if atomic.LoadInt64(&refused.hits) != 0 {
		t.Fatalf("the refused redirect target was contacted: %d hits", refused.hits)
	}
}

func TestAuthorityPredicateMatchesHostAndPort(t *testing.T) {
	allowed := &recorder{}
	srvAllowed := httptest.NewServer(allowed)
	defer srvAllowed.Close()
	rejected := &recorder{}
	srvRejected := httptest.NewServer(rejected)
	defer srvRejected.Close()

	uAllowed, err := url.Parse(srvAllowed.URL)
	if err != nil {
		t.Fatal(err)
	}
	uRejected, err := url.Parse(srvRejected.URL)
	if err != nil {
		t.Fatal(err)
	}
	var gotHost, gotPort string
	client := authorityClient(time.Second, true, func(host, port string) bool {
		gotHost, gotPort = host, port
		return host == uAllowed.Hostname() && port == uAllowed.Port()
	})

	req, err := egress.NewBrowserRequest(context.Background(), srvAllowed.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("the explicitly allowed host:port failed: %v", err)
	}
	resp.Body.Close()
	if gotHost != uAllowed.Hostname() || gotPort != uAllowed.Port() {
		t.Fatalf("allowed predicate saw %q:%q, want %q:%q", gotHost, gotPort, uAllowed.Hostname(), uAllowed.Port())
	}
	if atomic.LoadInt64(&allowed.hits) != 1 {
		t.Fatalf("allowed server saw %d requests, want 1", allowed.hits)
	}

	gotHost, gotPort = "", ""
	req, err = egress.NewBrowserRequest(context.Background(), srvRejected.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Do(req)
	if err == nil {
		t.Fatal("the same host on a different port must be refused")
	}
	if !errors.Is(err, egress.ErrOutsideRule) {
		t.Fatalf("the port mismatch must wrap egress.ErrOutsideRule, got: %v", err)
	}
	if gotHost != uRejected.Hostname() || gotPort != uRejected.Port() {
		t.Fatalf("rejected predicate saw %q:%q, want %q:%q", gotHost, gotPort, uRejected.Hostname(), uRejected.Port())
	}
	if atomic.LoadInt64(&rejected.hits) != 0 {
		t.Fatalf("rejected server saw %d requests, want 0", rejected.hits)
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
