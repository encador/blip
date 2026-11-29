package read_test

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/encador/blip/internal/read"
)

// probe records hits, the request header set of every hit and the last
// Referer. When next is non-empty it serves a 302 there instead of a body.
type probe struct {
	hits    int64
	mu      sync.Mutex
	headers []http.Header
	referer atomic.Value
	next    string
	status  int
	body    []byte
}

func (p *probe) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	atomic.AddInt64(&p.hits, 1)
	p.mu.Lock()
	p.headers = append(p.headers, r.Header.Clone())
	p.mu.Unlock()
	p.referer.Store(r.Referer())
	if p.next != "" {
		// Single-use: the hop target serves a body instead of
		// redirecting back to itself.
		next := p.next
		p.next = ""
		http.Redirect(w, r, next, http.StatusFound)
		return
	}
	if p.status != 0 {
		w.WriteHeader(p.status)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	w.Write(p.body)
}

// headersOf returns the header set the probe saw on hit i (0-based); a
// hit it never recorded fails the test rather than reading a stale one.
func headersOf(t *testing.T, p *probe, i int) http.Header {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	if i >= len(p.headers) {
		t.Fatalf("probe hit %d was not observed (%d hits)", i+1, len(p.headers))
	}
	return p.headers[i]
}

// pinnedReadHeaders is the browser header set every read request carries,
// first hop and redirect hop alike (DESIGN §7, DECISIONS 2026-11-27): the
// pinned Chrome UA and the accept/sec-fetch set. Measured through Fetch:
// on the wire Go adds its own Accept-Encoding (gzip) and puts Host in
// r.Host; nothing else appears.
var pinnedReadHeaders = [][2]string{
	{"User-Agent", "Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36"},
	{"Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"},
	{"Accept-Language", "en-US,en;q=0.9"},
	{"Sec-Fetch-Dest", "document"},
	{"Sec-Fetch-Mode", "navigate"},
	{"Sec-Fetch-Site", "none"},
	{"Sec-Fetch-User", "?1"},
	{"Upgrade-Insecure-Requests", "1"},
}

// assertReadHeaders pins the browser header set on one observed read
// request: every pinned header at its exact value, the Referer the hop
// rule calls for ("" when the hop must carry none), and no header beyond
// the set but Go's own Accept-Encoding and Host.
func assertReadHeaders(t *testing.T, where string, h http.Header, wantReferer string) {
	t.Helper()
	for _, kv := range pinnedReadHeaders {
		if got := h.Get(kv[0]); got != kv[1] {
			t.Fatalf("%s: %s = %q, want %q: a read request carries the pinned browser header set, not blip's UA", where, kv[0], got, kv[1])
		}
	}
	if got := h.Get("Referer"); got != wantReferer {
		t.Fatalf("%s: Referer = %q, want %q", where, got, wantReferer)
	}
	pinned := make(map[string]bool, len(pinnedReadHeaders))
	for _, kv := range pinnedReadHeaders {
		pinned[kv[0]] = true
	}
	for name := range h {
		// Accept-Encoding is Go's own gzip, never set by hand; Host is
		// r.Host, not a header; Referer is the hop rule's, checked above.
		if name == "Accept-Encoding" || name == "Referer" || pinned[name] {
			continue
		}
		t.Fatalf("%s: unexpected header %s = %q beyond the pinned browser set", where, name, h.Get(name))
	}
}

// fetchErr asserts err is a *read.Error and returns it.
func fetchErr(t *testing.T, err error) *read.Error {
	t.Helper()
	var rerr *read.Error
	if !errors.As(err, &rerr) {
		t.Fatalf("error is not *read.Error: %v", err)
	}
	return rerr
}

func mustFetcher(t *testing.T, namedURL string) *read.Fetcher {
	t.Helper()
	f, err := read.NewFetcher(true, namedURL)
	if err != nil {
		t.Fatalf("NewFetcher: %v", err)
	}
	return f
}

func TestFetchFollowsSameHostRedirect(t *testing.T) {
	second := &probe{body: []byte("ok")}
	srv2 := httptest.NewServer(second)
	defer srv2.Close()

	first := &probe{next: srv2.URL + "/hop"}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()

	f := mustFetcher(t, srv1.URL+"/start")
	res, err := f.Fetch(context.Background(), srv1.URL+"/start")
	if err != nil {
		t.Fatalf("a redirect within the named host must be followed: %v", err)
	}
	if res.FinalURL != srv2.URL+"/hop" {
		t.Fatalf("final_url %q, want %q", res.FinalURL, srv2.URL+"/hop")
	}
	if res.Status != http.StatusOK {
		t.Fatalf("status %d, want 200", res.Status)
	}
	if string(res.Body) != "ok" {
		t.Fatalf("body %q, want %q", res.Body, "ok")
	}
	// The full browser set on the first hop and on the redirect hop.
	assertReadHeaders(t, "first hop", headersOf(t, first, 0), "")
	assertReadHeaders(t, "redirect hop", headersOf(t, second, 0), "")
	// Different port: a different origin, so no Referer on the hop.
	if ref, _ := second.referer.Load().(string); ref != "" {
		t.Fatalf("a cross-origin hop must carry no Referer, got %q", ref)
	}
	if atomic.LoadInt64(&first.hits) != 1 || atomic.LoadInt64(&second.hits) != 1 {
		t.Fatalf("hits %d/%d, want 1/1", first.hits, second.hits)
	}
}

func TestFetchSendsRefererOnSameOriginHop(t *testing.T) {
	p := &probe{body: []byte("ok")}
	srv := httptest.NewServer(p)
	defer srv.Close()
	p.next = srv.URL + "/to"

	f := mustFetcher(t, srv.URL+"/from")
	res, err := f.Fetch(context.Background(), srv.URL+"/from")
	if err != nil {
		t.Fatalf("same-origin hop must be followed: %v", err)
	}
	if res.FinalURL != srv.URL+"/to" {
		t.Fatalf("final_url %q, want %q", res.FinalURL, srv.URL+"/to")
	}
	if atomic.LoadInt64(&p.hits) != 2 {
		t.Fatalf("hits %d, want 2", p.hits)
	}
	// The same full browser set on the first hop and the same-origin hop;
	// the hop alone carries the Referer.
	assertReadHeaders(t, "first hop", headersOf(t, p, 0), "")
	assertReadHeaders(t, "same-origin hop", headersOf(t, p, 1), srv.URL+"/from")
	if ref, _ := p.referer.Load().(string); ref != srv.URL+"/from" {
		t.Fatalf("same-origin hop must carry Referer %q, got %q", srv.URL+"/from", ref)
	}
}

func TestFetchRefusesCrossSiteHop(t *testing.T) {
	// A second loopback address plays the role of a different site: the
	// named host is 127.0.0.1, the hop target is 127.0.0.2 — IP literals
	// compare by exact host.
	victim := &probe{}
	srv2 := httptest.NewUnstartedServer(victim)
	ln, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Fatalf("binding 127.0.0.2: %v", err)
	}
	srv2.Listener = ln
	srv2.Start()
	defer srv2.Close()

	first := &probe{next: srv2.URL + "/target"}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if rerr.Target != srv2.URL+"/target" {
		t.Fatalf("the refusal must name the target, got %q", rerr.Target)
	}
	// The egress assertion: the refused hop is never dialled.
	if atomic.LoadInt64(&victim.hits) != 0 {
		t.Fatal("the refused hop must not be dialled")
	}
}

func TestFetchRefusesHTTPSDowngrade(t *testing.T) {
	plain := &probe{}
	srvPlain := httptest.NewServer(plain)
	defer srvPlain.Close()

	tlsP := &probe{next: srvPlain.URL + "/x"}
	tlsSrv := httptest.NewTLSServer(tlsP)
	defer tlsSrv.Close()

	pool := x509.NewCertPool()
	pool.AddCert(tlsSrv.Certificate())

	f, err := read.NewFetcherWithTLSRoot(pool, true, tlsSrv.URL+"/start")
	if err != nil {
		t.Fatalf("NewFetcherWithTLSRoot: %v", err)
	}
	_, ferr := f.Fetch(context.Background(), tlsSrv.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if rerr.Target != srvPlain.URL+"/x" {
		t.Fatalf("the refusal must name the http target, got %q", rerr.Target)
	}
	if atomic.LoadInt64(&plain.hits) != 0 {
		t.Fatal("the downgraded hop must not be dialled")
	}
}

func TestFetchAllowsHTTPSUpgrade(t *testing.T) {
	tlsP := &probe{body: []byte("ok")}
	tlsSrv := httptest.NewTLSServer(tlsP)
	defer tlsSrv.Close()

	plain := &probe{next: tlsSrv.URL + "/to"}
	srv := httptest.NewServer(plain)
	defer srv.Close()

	pool := x509.NewCertPool()
	pool.AddCert(tlsSrv.Certificate())

	f, err := read.NewFetcherWithTLSRoot(pool, true, srv.URL+"/from")
	if err != nil {
		t.Fatalf("NewFetcherWithTLSRoot: %v", err)
	}
	res, ferr := f.Fetch(context.Background(), srv.URL+"/from")
	if ferr != nil {
		t.Fatalf("an http→https hop must be followed: %v", ferr)
	}
	if res.FinalURL != tlsSrv.URL+"/to" {
		t.Fatalf("final_url %q, want %q", res.FinalURL, tlsSrv.URL+"/to")
	}
	if string(res.Body) != "ok" {
		t.Fatalf("body %q, want %q", res.Body, "ok")
	}
}

func TestFetchFollowsAtMostFiveHops(t *testing.T) {
	mux := http.NewServeMux()
	// Success chain: /g0 → /g1 → … → /g5 (five hops) serving a body.
	for i := 0; i < 5; i++ {
		i := i
		mux.HandleFunc(fmt.Sprintf("/g%d", i), func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, fmt.Sprintf("/g%d", i+1), http.StatusFound)
		})
	}
	final := &probe{body: []byte("ok")}
	mux.Handle("/g5", final)
	// Refusal chain: /h0 → … → /h5, and /h5's Location is the sixth hop.
	for i := 0; i <= 5; i++ {
		i := i
		mux.HandleFunc(fmt.Sprintf("/h%d", i), func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, fmt.Sprintf("/h%d", i+1), http.StatusFound)
		})
	}

	srv := httptest.NewServer(mux)
	defer srv.Close()

	f := mustFetcher(t, srv.URL+"/g0")
	res, err := f.Fetch(context.Background(), srv.URL+"/g0")
	if err != nil {
		t.Fatalf("five hops must be followed: %v", err)
	}
	if res.FinalURL != srv.URL+"/g5" {
		t.Fatalf("final_url %q, want %q", res.FinalURL, srv.URL+"/g5")
	}

	f2 := mustFetcher(t, srv.URL+"/h0")
	_, ferr := f2.Fetch(context.Background(), srv.URL+"/h0")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "6") {
		t.Fatalf("the refusal must name the hop count: %q", rerr.Message)
	}
}

func TestFetchTooLarge(t *testing.T) {
	p := &probe{body: make([]byte, 5<<20+1)}
	srv := httptest.NewServer(p)
	defer srv.Close()

	f := mustFetcher(t, srv.URL+"/big")
	_, ferr := f.Fetch(context.Background(), srv.URL+"/big")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeTooLarge {
		t.Fatalf("code %q, want too_large", rerr.Code)
	}
}

func TestFetchHTTPError(t *testing.T) {
	p := &probe{status: http.StatusNotFound}
	srv := httptest.NewServer(p)
	defer srv.Close()

	f := mustFetcher(t, srv.URL+"/missing")
	_, ferr := f.Fetch(context.Background(), srv.URL+"/missing")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeHTTPError {
		t.Fatalf("code %q, want http_error", rerr.Code)
	}
	if rerr.Status != http.StatusNotFound {
		t.Fatalf("status %d, want 404", rerr.Status)
	}
}

func TestFetchUnreachable(t *testing.T) {
	srv := httptest.NewServer(&probe{})
	dead := srv.URL
	srv.Close()

	f := mustFetcher(t, dead)
	_, ferr := f.Fetch(context.Background(), dead)
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeUnreachable {
		t.Fatalf("code %q, want unreachable", rerr.Code)
	}
}

func TestFetchPrivateGuard(t *testing.T) {
	p := &probe{body: []byte("ok")}
	srv := httptest.NewServer(p)
	defer srv.Close()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	byName := "http://localhost:" + u.Port() + "/x"

	// Without --allow-private the loopback target is refused.
	f, err := read.NewFetcher(false, srv.URL+"/x")
	if err != nil {
		t.Fatal(err)
	}
	_, ferr := f.Fetch(context.Background(), srv.URL+"/x")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeBlockedTarget {
		t.Fatalf("code %q, want blocked_target", rerr.Code)
	}
	if atomic.LoadInt64(&p.hits) != 0 {
		t.Fatal("the refused target must not be dialled")
	}

	// By name: the guard must fire after resolution.
	fName, err := read.NewFetcher(false, byName)
	if err != nil {
		t.Fatal(err)
	}
	_, ferr = fName.Fetch(context.Background(), byName)
	rerr = fetchErr(t, ferr)
	if rerr.Code != read.CodeBlockedTarget {
		t.Fatalf("code %q, want blocked_target (by name)", rerr.Code)
	}

	// With allowPrivate the same fetch succeeds.
	fOK, err := read.NewFetcher(true, byName)
	if err != nil {
		t.Fatal(err)
	}
	res, ferr := fOK.Fetch(context.Background(), byName)
	if ferr != nil {
		t.Fatalf("allowPrivate must permit the loopback dial: %v", ferr)
	}
	if string(res.Body) != "ok" {
		t.Fatalf("body %q, want %q", res.Body, "ok")
	}
}

func TestNewFetcherRejectsBadURL(t *testing.T) {
	if _, err := read.NewFetcher(true, "not a url"); err == nil {
		t.Fatal("a named URL that is not a parseable http(s) URL with a host must be an error")
	}
	if _, err := read.NewFetcher(true, "ftp://example.org/x"); err == nil {
		t.Fatal("a non-http(s) named URL must be an error")
	}
}

// Cases pinned by review 0041 (task 1 triage).

func TestFetchHTTPErrorWinsOverTooLarge(t *testing.T) {
	// A non-2xx answer with an oversized body: the status decides, and
	// the body is never buffered.
	p := &probe{status: http.StatusNotFound, body: make([]byte, 5<<20+1)}
	srv := httptest.NewServer(p)
	defer srv.Close()

	f := mustFetcher(t, srv.URL+"/missing")
	_, ferr := f.Fetch(context.Background(), srv.URL+"/missing")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeHTTPError {
		t.Fatalf("code %q, want http_error: the final status decides", rerr.Code)
	}
	if rerr.Status != http.StatusNotFound {
		t.Fatalf("status %d, want 404", rerr.Status)
	}
}

func TestFetchExactlyAtBodyCap(t *testing.T) {
	p := &probe{body: make([]byte, 5<<20)}
	srv := httptest.NewServer(p)
	defer srv.Close()

	f := mustFetcher(t, srv.URL+"/edge")
	res, ferr := f.Fetch(context.Background(), srv.URL+"/edge")
	if ferr != nil {
		t.Fatalf("a body of exactly 5 MiB must succeed: %v", ferr)
	}
	if len(res.Body) != 5<<20 {
		t.Fatalf("body length %d, want %d", len(res.Body), 5<<20)
	}
}

func TestFetchRefusesProtocolRelativeHop(t *testing.T) {
	// "//host:port/x" inherits the current scheme and here crosses the
	// site: same refusal as an absolute cross-site Location.
	victim := &probe{}
	srv2 := httptest.NewUnstartedServer(victim)
	ln, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Fatalf("binding 127.0.0.2: %v", err)
	}
	srv2.Listener = ln
	srv2.Start()
	defer srv2.Close()

	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "//127.0.0.2:" + portOf(t, srv2.URL) + "/target"

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if rerr.Target != "http://127.0.0.2:"+portOf(t, srv2.URL)+"/target" {
		t.Fatalf("the refusal must name the resolved target, got %q", rerr.Target)
	}
	if atomic.LoadInt64(&victim.hits) != 0 {
		t.Fatal("the refused hop must not be dialled")
	}
}

func TestFetchHTTPErrorOnLocationlessRedirect(t *testing.T) {
	// A 3xx with no Location cannot be followed: it is simply a non-2xx
	// final answer.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	f := mustFetcher(t, srv.URL+"/loop")
	_, ferr := f.Fetch(context.Background(), srv.URL+"/loop")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeHTTPError {
		t.Fatalf("code %q, want http_error", rerr.Code)
	}
	if rerr.Status != http.StatusFound {
		t.Fatalf("status %d, want 302", rerr.Status)
	}
}

func TestFetchRedactsTargetCredentials(t *testing.T) {
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "http://user:pw@127.0.0.9/x"

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if strings.Contains(rerr.Target, "user:pw") {
		t.Fatalf("Target must not carry credentials, got %q", rerr.Target)
	}
	if !strings.Contains(rerr.Target, "127.0.0.9") {
		t.Fatalf("Target must still name the refused host, got %q", rerr.Target)
	}
}

// portOf extracts a URL's port.
func portOf(t *testing.T, raw string) string {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u.Port()
}

// Cases pinned by review 0045 (task 1 re-split: uniform safe error
// rendering). One rule covers every error path: the target is named as
// scheme://host[:port]/path[?query] with no userinfo and no fragment;
// a hostless or malformed target is not named at all and the message
// names the referring URL; messages never embed raw transport errors or
// raw Location text.

func TestFetchUnreachableMessageHasNoUserInfo(t *testing.T) {
	// An in-site hop to a closed port, credentialed: the transport
	// failure names the target without echoing url.Error raw text.
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "http://token@127.0.0.1:1/x" // port 1: nothing listens

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeUnreachable {
		t.Fatalf("code %q, want unreachable", rerr.Code)
	}
	if strings.Contains(rerr.Message, "token@") {
		t.Fatalf("Message must not carry userinfo, got %q", rerr.Message)
	}
	if !strings.Contains(rerr.Message, "127.0.0.1") {
		t.Fatalf("Message must still name the target host, got %q", rerr.Message)
	}
}

func TestFetchMalformedLocationAfterHop(t *testing.T) {
	// The malformed Location arrives on a followed hop: the refusal
	// names the URL that carried it, never the raw header text.
	mux := http.NewServeMux()
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/b", http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	mux.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://[bad")
		w.WriteHeader(http.StatusFound)
	})

	f := mustFetcher(t, srv.URL+"/a")
	_, ferr := f.Fetch(context.Background(), srv.URL+"/a")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if rerr.Target != "" {
		t.Fatalf("a malformed target is not named, got Target %q", rerr.Target)
	}
	if !strings.Contains(rerr.Message, srv.URL+"/b") {
		t.Fatalf("the message must name the referring URL, got %q", rerr.Message)
	}
	if strings.Contains(rerr.Message, "bad") {
		t.Fatalf("the raw Location must not be echoed, got %q", rerr.Message)
	}
}

func TestFetchHostOnlyLocationCanonical(t *testing.T) {
	// A Location with no path still names a canonical target.
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "http://user:pw@127.0.0.9"

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if rerr.Target != "http://127.0.0.9/" {
		t.Fatalf("Target must be the canonical host-only form, got %q", rerr.Target)
	}
}

func TestFetchOpaqueLocationRefusedCleanly(t *testing.T) {
	// "http:user:pw@host/x" parses but carries no host: refused like a
	// malformed one, with no raw text in Target or Message.
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "http:user:pw@127.0.0.9/x"

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if strings.Contains(rerr.Target+" "+rerr.Message, "pw") {
		t.Fatalf("a hostless Location must not be echoed raw - Target %q Message %q", rerr.Target, rerr.Message)
	}
	if !strings.Contains(rerr.Message, srv1.URL+"/start") {
		t.Fatalf("the message must name the referring URL, got %q", rerr.Message)
	}
}

func TestFetchTargetKeepsQueryDropsFragment(t *testing.T) {
	// The agent must be able to fetch a refused target explicitly, so
	// the query stays; a fragment is never transmitted and is dropped.
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "http://user:pw@127.0.0.9/x?token=abc#frag"

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if rerr.Target != "http://127.0.0.9/x?token=abc" {
		t.Fatalf("Target must keep the query and drop userinfo and fragment, got %q", rerr.Target)
	}
}

// Cases pinned by review 0047 (safe-rendering triage).

func TestNewFetcherRejectsBadURLCleanly(t *testing.T) {
	// The constructor's error names which URL failed and why - never
	// the raw input, which may carry credentials.
	_, err := read.NewFetcher(true, "ftp://user:pw@example.org/x")
	if err == nil {
		t.Fatal("a non-http(s) named URL must be an error")
	}
	if strings.Contains(err.Error(), "user:pw") || strings.Contains(err.Error(), "ftp://") {
		t.Fatalf("the constructor's error must not echo the raw input, got %q", err)
	}
}

func TestFetchHopLimitNamesRenderedSixthHop(t *testing.T) {
	// The sixth hop's own Location is credentialed: the refusal names
	// the hop count and the rendered target, never the credentials.
	mux := http.NewServeMux()
	for i := 0; i < 5; i++ {
		i := i
		mux.HandleFunc(fmt.Sprintf("/d%d", i), func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, fmt.Sprintf("/d%d", i+1), http.StatusFound)
		})
	}
	srv := httptest.NewServer(mux)
	defer srv.Close()
	mux.HandleFunc("/d5", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://user:pw@127.0.0.1/x", http.StatusFound)
	})

	f := mustFetcher(t, srv.URL+"/d0")
	_, ferr := f.Fetch(context.Background(), srv.URL+"/d0")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "6") {
		t.Fatalf("the refusal must name the hop count: %q", rerr.Message)
	}
	if rerr.Target != "http://127.0.0.1/x" {
		t.Fatalf("Target must be the rendered sixth hop, got %q", rerr.Target)
	}
	if strings.Contains(rerr.Message, "pw") {
		t.Fatalf("Message must not carry credentials, got %q", rerr.Message)
	}
}

func TestFetchRefusesNonHTTPLocationCleanly(t *testing.T) {
	// A non-http(s) in-site Location with credentials: refused, target
	// rendered without the credentials.
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "ftp://user:pw@127.0.0.1/x"

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if rerr.Target != "ftp://127.0.0.1/x" {
		t.Fatalf("Target must be the rendered non-http target, got %q", rerr.Target)
	}
	if strings.Contains(rerr.Target+rerr.Message, "pw") {
		t.Fatalf("no credentials in error output - Target %q Message %q", rerr.Target, rerr.Message)
	}
}

func TestFetchUnreachableNamedURLRendered(t *testing.T) {
	// A credentialed named URL that cannot be reached: the message
	// names the rendered URL only.
	f := mustFetcher(t, "http://user:pw@127.0.0.1:1/x")
	_, ferr := f.Fetch(context.Background(), "http://user:pw@127.0.0.1:1/x")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeUnreachable {
		t.Fatalf("code %q, want unreachable", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "http://127.0.0.1:1/x") {
		t.Fatalf("Message must name the rendered URL, got %q", rerr.Message)
	}
	if strings.Contains(rerr.Message, "pw") {
		t.Fatalf("Message must not carry credentials, got %q", rerr.Message)
	}
}

func TestFetchFinalURLStripsUserinfo(t *testing.T) {
	// A credentialed but in-site hop is followed: final_url reports the
	// URL with userinfo stripped (the fragment is informational and
	// stays).
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	u, err := url.Parse(srv1.URL)
	if err != nil {
		t.Fatal(err)
	}
	first.next = fmt.Sprintf("http://user:pw@127.0.0.1:%s/b#sec", u.Port())

	f := mustFetcher(t, srv1.URL+"/a")
	res, ferr := f.Fetch(context.Background(), srv1.URL+"/a")
	if ferr != nil {
		t.Fatalf("an in-site credentialed hop must be followed: %v", ferr)
	}
	want := fmt.Sprintf("http://127.0.0.1:%s/b#sec", u.Port())
	if res.FinalURL != want {
		t.Fatalf("final_url %q, want %q", res.FinalURL, want)
	}
}

func TestFetchUnreachableKeepsQueryDropsFragment(t *testing.T) {
	f := mustFetcher(t, "http://127.0.0.1:1/x?token=abc#frag")
	_, ferr := f.Fetch(context.Background(), "http://127.0.0.1:1/x?token=abc#frag")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeUnreachable {
		t.Fatalf("code %q, want unreachable", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "?token=abc") {
		t.Fatalf("Message must keep the query, got %q", rerr.Message)
	}
	if strings.Contains(rerr.Message, "#frag") {
		t.Fatalf("Message must drop the fragment, got %q", rerr.Message)
	}
}

// Cases pinned by review 0049 (0048 triage): pins of already-decided
// behaviour the reviews questioned.

func TestNewFetcherUnparseableNamedURLCleanly(t *testing.T) {
	// The parse-failure branch of the constructor, credentialed: index
	// and reason, never parser text or the input.
	_, err := read.NewFetcher(true, "http://user:pw@127.0.0.1:notaport/x")
	if err == nil {
		t.Fatal("an unparseable named URL must be an error")
	}
	if strings.Contains(err.Error(), "pw") || strings.Contains(err.Error(), "notaport") {
		t.Fatalf("the error must not echo input or parser text, got %q", err)
	}
	if !strings.Contains(err.Error(), "named URL 1") {
		t.Fatalf("the error must name the failing URL's index, got %q", err)
	}
}

func TestNewFetcherNamesSecondURL(t *testing.T) {
	// The index is 1-based: a bad second URL names URL 2.
	srv := httptest.NewServer(&probe{})
	defer srv.Close()
	_, err := read.NewFetcher(true, srv.URL, "ftp://user:pw@example.org/x")
	if err == nil {
		t.Fatal("a bad second named URL must be an error")
	}
	if !strings.Contains(err.Error(), "named URL 2") {
		t.Fatalf("the error must name URL 2 (1-based), got %q", err)
	}
	if strings.Contains(err.Error(), "pw") {
		t.Fatalf("the error must not echo the input, got %q", err)
	}
}

func TestFetchFinalURLKeepsFragmentNoRedirect(t *testing.T) {
	// final_url renders through the same userinfo-stripping form even
	// when no redirect was followed.
	p := &probe{body: []byte("ok")}
	srv := httptest.NewServer(p)
	defer srv.Close()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	raw := fmt.Sprintf("http://user:pw@127.0.0.1:%s/x#f", u.Port())

	f := mustFetcher(t, raw)
	res, ferr := f.Fetch(context.Background(), raw)
	if ferr != nil {
		t.Fatalf("fetch must succeed: %v", ferr)
	}
	want := fmt.Sprintf("http://127.0.0.1:%s/x#f", u.Port())
	if res.FinalURL != want {
		t.Fatalf("final_url %q, want %q", res.FinalURL, want)
	}
}

func TestFetchFinalURLPathLessAsFetched(t *testing.T) {
	// A path-less URL renders as fetched, without a forced trailing
	// slash - error targets canonicalise to "/", final_url does not.
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	u, err := url.Parse(srv1.URL)
	if err != nil {
		t.Fatal(err)
	}
	first.next = fmt.Sprintf("http://user:pw@127.0.0.1:%s", u.Port())

	f := mustFetcher(t, srv1.URL+"/a")
	res, ferr := f.Fetch(context.Background(), srv1.URL+"/a")
	if ferr != nil {
		t.Fatalf("an in-site path-less hop must be followed: %v", ferr)
	}
	want := fmt.Sprintf("http://127.0.0.1:%s", u.Port())
	if res.FinalURL != want {
		t.Fatalf("final_url %q, want %q (as fetched, no forced slash)", res.FinalURL, want)
	}
}

func TestFetchFinalURLKeepsFragmentVerbatim(t *testing.T) {
	// The decided split: error targets drop fragments, final_url keeps
	// them (informational, never transmitted anywhere).
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	u, err := url.Parse(srv1.URL)
	if err != nil {
		t.Fatal(err)
	}
	first.next = fmt.Sprintf("http://user:pw@127.0.0.1:%s/b?q=1#access_token=s3cret", u.Port())

	f := mustFetcher(t, srv1.URL+"/a")
	res, ferr := f.Fetch(context.Background(), srv1.URL+"/a")
	if ferr != nil {
		t.Fatalf("an in-site credentialed hop must be followed: %v", ferr)
	}
	want := fmt.Sprintf("http://127.0.0.1:%s/b?q=1#access_token=s3cret", u.Port())
	if res.FinalURL != want {
		t.Fatalf("final_url %q, want %q", res.FinalURL, want)
	}
}

// Cases pinned by review 0043 (fix-forward triage).

func TestFetchRedactsUserInfoEntirely(t *testing.T) {
	// Redacted() keeps the username: a bearer token in userinfo is a
	// credential and must not survive either.
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "http://token@127.0.0.9/x"

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if strings.Contains(rerr.Target, "token@") {
		t.Fatalf("Target must not carry userinfo, got %q", rerr.Target)
	}
	if strings.Contains(rerr.Message, "token@") {
		t.Fatalf("Message must not carry userinfo, got %q", rerr.Message)
	}
	if !strings.Contains(rerr.Target, "127.0.0.9") {
		t.Fatalf("Target must still name the refused host, got %q", rerr.Target)
	}
}

func TestFetchUnparseableLocationHidesRawTarget(t *testing.T) {
	// A Location that cannot be parsed is refused without echoing the
	// raw string: it may carry credentials.
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "http://user:pw@127.0.0.9:notaport/x"

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if strings.Contains(rerr.Target, "pw") || strings.Contains(rerr.Message, "pw") {
		t.Fatalf("an unparseable Location must not be echoed raw - Target %q Message %q", rerr.Target, rerr.Message)
	}
}

func TestFetchHopLimitRedactsCredentialedTarget(t *testing.T) {
	mux := http.NewServeMux()
	for i := 0; i <= 5; i++ {
		i := i
		mux.HandleFunc(fmt.Sprintf("/c%d", i), func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, fmt.Sprintf("/c%d", i+1), http.StatusFound)
		})
	}
	srv := httptest.NewServer(mux)
	defer srv.Close()
	// The sixth hop is in-site but over the limit, and credentialed.
	mux.HandleFunc("/c6", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://user:pw@127.0.0.1/x", http.StatusFound)
	})

	f := mustFetcher(t, srv.URL+"/c0")
	_, ferr := f.Fetch(context.Background(), srv.URL+"/c0")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "6") {
		t.Fatalf("the refusal must name the hop count: %q", rerr.Message)
	}
	if strings.Contains(rerr.Target, "user:pw") {
		t.Fatalf("Target must not carry credentials, got %q", rerr.Target)
	}
}

func TestFetchRefusesUnspecifiedRedirectTarget(t *testing.T) {
	// A hop to 0.0.0.0 is outside the named site (127.0.0.1): the policy
	// refuses it, and a wrongly-followed dial would hit the loopback
	// server, so hits must stay zero.
	victim := &probe{}
	srv := httptest.NewServer(victim)
	defer srv.Close()

	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = strings.Replace(srv.URL, "127.0.0.1", "0.0.0.0", 1) + "/x"

	f := mustFetcher(t, srv1.URL+"/start")
	_, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeRedirectBlocked {
		t.Fatalf("code %q, want redirect_blocked", rerr.Code)
	}
	if !strings.Contains(rerr.Target, "0.0.0.0") {
		t.Fatalf("the refusal must name the unspecified target, got %q", rerr.Target)
	}
	if atomic.LoadInt64(&victim.hits) != 0 {
		t.Fatal("the refused hop must not be dialled")
	}
}

func TestFetchHTTPErrorWithTruncatedBody(t *testing.T) {
	// A 404 whose announced body never arrives: the status has already
	// decided, and no body is buffered, so the answer is http_error.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 4096)
				c.Read(buf)
				c.Write([]byte("HTTP/1.1 404 Not Found\r\nContent-Length: 100\r\n\r\n"))
			}(conn)
		}
	}()
	defer ln.Close()
	dead := fmt.Sprintf("http://127.0.0.1:%d/x", ln.Addr().(*net.TCPAddr).Port)

	f := mustFetcher(t, dead)
	_, ferr := f.Fetch(context.Background(), dead)
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeHTTPError {
		t.Fatalf("code %q, want http_error: the status decides before any body is read", rerr.Code)
	}
	if rerr.Status != http.StatusNotFound {
		t.Fatalf("status %d, want 404", rerr.Status)
	}
}

// Cases pinned by review 0209 (browser-shaped read requests, DESIGN §7).

func TestFetchNegotiatesHTTP2(t *testing.T) {
	// The pinned browser shape is HTTP/2 too (DESIGN §7): a custom dialer
	// otherwise leaves the transport on HTTP/1.1, so the read wire must
	// negotiate h2 over TLS and carry the pinned set there exactly as
	// over h1.
	type wire struct {
		proto      string
		protoMajor int
	}
	p := &probe{body: []byte("ok")}
	var seen atomic.Value
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen.Store(wire{proto: r.Proto, protoMajor: r.ProtoMajor})
		p.ServeHTTP(w, r)
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()

	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())

	f, err := read.NewFetcherWithTLSRoot(pool, true, srv.URL+"/x")
	if err != nil {
		t.Fatalf("NewFetcherWithTLSRoot: %v", err)
	}
	res, ferr := f.Fetch(context.Background(), srv.URL+"/x")
	if ferr != nil {
		t.Fatalf("a read over an h2 server must succeed: %v", ferr)
	}
	if res.Status != http.StatusOK {
		t.Fatalf("status %d, want 200", res.Status)
	}
	if string(res.Body) != "ok" {
		t.Fatalf("body %q, want %q", res.Body, "ok")
	}
	observed, _ := seen.Load().(wire)
	if observed.protoMajor != 2 {
		t.Fatalf("the server saw %q (ProtoMajor %d), want HTTP/2: the read transport must negotiate h2 over TLS", observed.proto, observed.protoMajor)
	}
	// The same pinned browser set over h2.
	assertReadHeaders(t, "h2 request", headersOf(t, p, 0), "")
}

// Cases frozen by job 0256 (architect 0221 task 5): the read-level twins
// of the guard, credentials stripped from Referer and payload, and
// control-byte Locations.

func TestFetchRefusesPinnedNonPublicSet(t *testing.T) {
	// Without allowPrivate the read-level code is blocked_target; with
	// it the dial is attempted and the code is the transport failure
	// unreachable, never blocked_target.
	for _, host := range []string{"100.64.0.1", "100.100.100.200"} {
		raw := "http://" + host + "/"

		t.Run(host+"/without-allow", func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
			defer cancel()
			f, err := read.NewFetcher(false, raw)
			if err != nil {
				t.Fatal(err)
			}
			_, ferr := f.Fetch(ctx, raw)
			rerr := fetchErr(t, ferr)
			if rerr.Code != read.CodeBlockedTarget {
				t.Fatalf("code %q, want blocked_target for %s without allowPrivate", rerr.Code, host)
			}
		})

		t.Run(host+"/with-allow", func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
			defer cancel()
			f, err := read.NewFetcher(true, raw)
			if err != nil {
				t.Fatal(err)
			}
			_, ferr := f.Fetch(ctx, raw)
			rerr := fetchErr(t, ferr)
			if rerr.Code == read.CodeBlockedTarget {
				t.Fatalf("allowPrivate must permit the %s dial, got blocked_target: %v", host, rerr)
			}
			if rerr.Code != read.CodeUnreachable {
				t.Fatalf("code %q, want unreachable (the dial was attempted)", rerr.Code)
			}
		})
	}
}

func TestFetchStripsUserinfoFromSameOriginReferer(t *testing.T) {
	// A credentialed named URL redirected same-origin: the hop's Referer
	// is the userinfo-stripped URL, and final_url is stripped as well.
	p := &probe{body: []byte("ok")}
	srv := httptest.NewServer(p)
	defer srv.Close()
	p.next = srv.URL + "/hop2"

	raw := strings.Replace(srv.URL, "http://", "http://user:sekret@", 1) + "/start"
	f := mustFetcher(t, srv.URL+"/start")
	res, ferr := f.Fetch(context.Background(), raw)
	if ferr != nil {
		t.Fatalf("a same-origin credentialed hop must be followed: %v", ferr)
	}
	if res.FinalURL != srv.URL+"/hop2" {
		t.Fatalf("final_url %q, want %q", res.FinalURL, srv.URL+"/hop2")
	}
	if atomic.LoadInt64(&p.hits) != 2 {
		t.Fatalf("hits %d, want 2", p.hits)
	}
	want := srv.URL + "/start"
	assertReadHeaders(t, "same-origin hop", headersOf(t, p, 1), want)
	if ref, _ := p.referer.Load().(string); ref != want {
		t.Fatalf("same-origin hop must carry Referer %q, got %q", want, ref)
	}
	if strings.Contains(headersOf(t, p, 1).Get("Referer"), "sekret") {
		t.Fatal("the hop's Referer must not carry the named URL's credentials")
	}
}

// controlByteLocationServer serves one raw redirect whose Location carries
// control bytes. net/http's own response writer refuses to put a control
// byte on the wire, so the fixture writes the response bytes itself.
func controlByteLocationServer(t *testing.T, location string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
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
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 4096)
				c.Read(buf)
				fmt.Fprintf(c, "HTTP/1.1 302 Found\r\nLocation: %s\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", location)
			}(conn)
		}
	}()
	return "http://" + ln.Addr().String() + "/a"
}

// lowercaseControlByteLocationServer is controlByteLocationServer with the
// header name written lowercase: a header name is case-insensitive, so the
// same refusal must follow whatever the case of the name on the wire.
func lowercaseControlByteLocationServer(t *testing.T, location string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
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
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 4096)
				c.Read(buf)
				fmt.Fprintf(c, "HTTP/1.1 302 Found\r\nlocation: %s\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", location)
			}(conn)
		}
	}()
	return "http://" + ln.Addr().String() + "/a"
}

// rawHeaderLineServer serves one raw redirect whose whole header line is
// written verbatim. net/textproto's noCanon path (a space before the colon,
// go.dev/issue/34540) keeps the header name as written on the wire, so the
// fixture must be able to name a header the response writer would refuse.
func rawHeaderLineServer(t *testing.T, line string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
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
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 4096)
				c.Read(buf)
				fmt.Fprintf(c, "HTTP/1.1 302 Found\r\n%s\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", line)
			}(conn)
		}
	}()
	return "http://" + ln.Addr().String() + "/a"
}

func TestFetchControlByteLocationRefused(t *testing.T) {
	// Every row must carry its own wantCode (redirect_blocked unless the
	// row says otherwise), name the referring URL, and echo neither the raw
	// control byte nor the header's host. The tab row is
	// the unchanged shape; DEL and NUL are green today on the capital
	// header name (the transport rejects the line and the classifier
	// matches that shape); the lowercase rows pin that the header name's
	// case is irrelevant to the refusal. The raw-line rows pin the
	// noCanon shape (a space before the colon), where the name reaches the
	// classifier as written: a malformed Location line is still the
	// refusal, a malformed non-Location line is not (there is no Location
	// to refuse, so the response is simply unreachable). The tab-name-del
	// row has a real tab in the name, which noCanon cannot keep on the
	// wire: textproto rejects the line and %q-quotes the tab as the two
	// characters `\t`, so the name the classifier sees is not the name on
	// the wire and the refusal must match it anyway. The round-4 rows take
	// one representative per remaining escape shape: del-name-del is a
	// lowercase name carrying a DEL (quoted `location\x7f`) and
	// space-tab-name-del is a space before a real tab (quoted
	// "Location \t", whose trailing space stays after the quoted tab is
	// cut). Both are unreachable today: the compared name is neither
	// "location" nor "Location ". The backslash-t-name-del row spells the
	// name's `\t` as the two characters backslash and t, not a real tab: the
	// unquoted name keeps the backslash, so it is not Location either and the
	// response stays unreachable, where an escape-matching classifier would
	// read the pair as a tab and refuse.
	cases := []struct {
		name      string
		location  string
		lowercase bool
		rowByte   string
		rawLine   string
		wantCode  string
	}{
		{"tab", "http://attacker.invalid\t/x", false, "", "", ""},
		{"del", "http://attacker.invalid\x7f/x", false, "", "", ""},
		{"nul", "http://attacker.invalid\x00/x", false, "", "", ""},
		{"ctrl-0x01", "http://attacker.invalid\x01/x", false, "\x01", "", ""},
		{"lowercase-del", "http://attacker.invalid\x7f/x", true, "", "", ""},
		{"lowercase-tab", "http://attacker.invalid\t/x", true, "", "", ""},
		{"space-name-del", "", false, "", "Location : http://attacker.invalid\x7f/x", ""},
		{"lower-space-nul", "", false, "", "location : http://attacker.invalid\x00/x", ""},
		{"tab-name-del", "", false, "", "Location\t: http://attacker.invalid\x7f/x", ""},
		{"del-name-del", "", false, "", "location\x7f: http://attacker.invalid\x7f/x", ""},
		{"space-tab-name-del", "", false, "", "Location \t: http://attacker.invalid\x7f/x", ""},
		{"other-header-del", "", false, "", "X-Where: http://attacker.invalid\x7f/x", read.CodeUnreachable},
		{"backslash-t-name-del", "", false, "", "Location\\t: http://attacker.invalid\x7f/x", read.CodeUnreachable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srvURL := controlByteLocationServer(t, tc.location)
			if tc.lowercase {
				srvURL = lowercaseControlByteLocationServer(t, tc.location)
			}
			if tc.rawLine != "" {
				srvURL = rawHeaderLineServer(t, tc.rawLine)
			}
			f := mustFetcher(t, srvURL)
			_, ferr := f.Fetch(context.Background(), srvURL)
			rerr := fetchErr(t, ferr)
			wantCode := tc.wantCode
			if wantCode == "" {
				wantCode = read.CodeRedirectBlocked
			}
			if rerr.Code != wantCode {
				t.Fatalf("code %q, want %q", rerr.Code, wantCode)
			}
			if !strings.Contains(rerr.Message, srvURL) {
				t.Fatalf("the message must name the referring URL %q, got %q", srvURL, rerr.Message)
			}
			if tc.wantCode == read.CodeUnreachable && !strings.Contains(rerr.Message, "the request failed") {
				t.Fatalf("a malformed non-Location header must surface as the transport failure, got %q", rerr.Message)
			}
			echoed := []string{"\t", "\x7f", "\x00", "attacker.invalid"}
			if tc.rowByte != "" {
				echoed = append(echoed, tc.rowByte)
			}
			for _, raw := range echoed {
				if strings.Contains(rerr.Target, raw) {
					t.Fatalf("Target must not echo the raw Location, got %q", rerr.Target)
				}
				if strings.Contains(rerr.Message, raw) {
					t.Fatalf("Message must not echo the raw Location, got %q", rerr.Message)
				}
			}
		})
	}
}
