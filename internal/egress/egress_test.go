package egress_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/encador/blip/internal/build"
	"github.com/encador/blip/internal/egress"
)

// recorder counts requests and captures the last User-Agent and header
// set.
type recorder struct {
	hits    int64
	ua      atomic.Value
	headers atomic.Value
}

func (rec *recorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	atomic.AddInt64(&rec.hits, 1)
	rec.ua.Store(r.UserAgent())
	rec.headers.Store(r.Header.Clone())
	w.WriteHeader(http.StatusOK)
}

func TestInRuleHostSucceeds(t *testing.T) {
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := egress.New(u.Hostname())
	req, err := egress.NewRequest(context.Background(), "GET", srv.URL)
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

	client := egress.New("allowed.example")
	req, err := egress.NewRequest(context.Background(), "GET", srv.URL)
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
	client := egress.New(u.Hostname())
	req, err := egress.NewRequest(context.Background(), "GET", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("a bogus proxy env var must not divert or break a request: %v", err)
	}
	resp.Body.Close()
}

func TestUserAgentIsBlipVersion(t *testing.T) {
	// NewRequest is the instance-facing builder: search, doctor and the
	// instance readiness poll all call it, so it carries blip's own UA
	// and no accept headers (DESIGN §7). Read requests are built for the
	// browser-shaping contract and their header set is pinned on the wire
	// in internal/read.
	rec := &recorder{}
	srv := httptest.NewServer(rec)
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := egress.New(u.Hostname())
	req, err := egress.NewRequest(context.Background(), "GET", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got, _ := rec.ua.Load().(string); got != "blip/"+build.Version {
		t.Fatalf("User-Agent %q, want %q", got, "blip/"+build.Version)
	}
	// Nothing else blip-shaped: an instance-facing request must not
	// arrive browser-shaped.
	h, _ := rec.headers.Load().(http.Header)
	for _, name := range []string{
		"Accept",
		"Accept-Language",
		"Sec-Fetch-Dest",
		"Sec-Fetch-Mode",
		"Sec-Fetch-Site",
		"Sec-Fetch-User",
		"Upgrade-Insecure-Requests",
	} {
		if got := h.Get(name); got != "" {
			t.Fatalf("an instance-facing request must not carry %s, got %q", name, got)
		}
	}
}

// Cases pinned by review 0011 for the task 3 diff.

func TestRedirectHopOutsideRuleRefused(t *testing.T) {
	in := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://out-of-rule.invalid/hop", http.StatusFound)
	}))
	defer in.Close()

	req, err := egress.NewRequest(context.Background(), "GET", in.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := egress.New("127.0.0.1")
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
	req, err := egress.NewRequest(context.Background(), "GET", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := egress.New() // no hosts: nothing may be dialled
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
	client := egress.NewSiteWithTimeout(time.Second, 5*time.Second, false, u.Hostname())
	req, err := egress.NewRequest(context.Background(), "GET", srv.URL)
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
	client := egress.NewSiteWithTimeout(time.Second, 5*time.Second, false, "localhost")
	req, err := egress.NewRequest(context.Background(), "GET", "http://localhost:"+u.Port()+"/")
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
	client := egress.NewSiteWithTimeout(time.Second, 5*time.Second, true, "localhost")
	req, err := egress.NewRequest(context.Background(), "GET", "http://localhost:"+u.Port()+"/")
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
	client := egress.NewSiteWithTimeout(time.Second, 5*time.Second, false, "0.0.0.0")
	req, err := egress.NewRequest(context.Background(), "GET", "http://0.0.0.0:"+u.Port()+"/")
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
	client := egress.NewSiteWithTimeout(time.Second, 5*time.Second, false, "::")
	req, err := egress.NewRequest(context.Background(), "GET", "http://[::]:"+u.Port()+"/")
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
			client := egress.NewSiteWithTimeout(250*time.Millisecond, 5*time.Second, false, host)
			req, err := egress.NewRequest(context.Background(), "GET", "http://"+host+"/")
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
			client := egress.NewSiteWithTimeout(250*time.Millisecond, 5*time.Second, false, host)
			req, err := egress.NewRequest(context.Background(), "GET", "http://"+host+"/")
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
	client := egress.NewSiteWithTimeout(time.Second, 5*time.Second, false, "::ffff:127.0.0.1")
	req, err := egress.NewRequest(context.Background(), "GET", "http://[::ffff:127.0.0.1]/")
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
	client := egress.NewSiteWithTimeout(time.Second, 5*time.Second, false, host)
	req, err := egress.NewRequest(context.Background(), "GET", "http://["+host+"]/")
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
	client := egress.NewSiteWithTimeout(200*time.Millisecond, 5*time.Second, false, "192.0.2.1")
	req, err := egress.NewRequest(ctx, "GET", "http://192.0.2.1/")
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
			client := egress.NewSiteWithTimeout(200*time.Millisecond, 5*time.Second, false, host)
			req, err := egress.NewRequest(ctx, "GET", "http://"+host+"/")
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
		client := egress.NewSiteWithTimeout(250*time.Millisecond, 5*time.Second, false, host)
		req, err := egress.NewRequest(context.Background(), "GET", raw)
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
		client := egress.NewSiteWithTimeout(200*time.Millisecond, 5*time.Second, true, host)
		req, err := egress.NewRequest(ctx, "GET", raw)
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
