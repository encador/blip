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
