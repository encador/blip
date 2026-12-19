package read_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"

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

// wantFailureMessage asserts message names rendered (the redacted target)
// and carries one of the class markers beyond that target, so words in the
// fixture path cannot satisfy it. forbidden lists raw detail that must not
// leak.
func wantFailureMessage(t *testing.T, label, message, rendered string, forbidden []string, markers ...string) {
	t.Helper()
	if !strings.Contains(message, rendered) {
		t.Fatalf("%s: message %q lacks redacted target %q", label, message, rendered)
	}
	for _, raw := range forbidden {
		if raw != "" && strings.Contains(message, raw) {
			t.Fatalf("%s: message %q leaks raw detail %q", label, message, raw)
		}
	}
	rest := strings.ToLower(strings.Replace(message, rendered, "", 1))
	for _, marker := range markers {
		if strings.Contains(rest, strings.ToLower(marker)) {
			return
		}
	}
	t.Fatalf("%s: diagnostic %q beyond target names none of %q", label, rest, markers)
}

func mustFetcher(t *testing.T, namedURL string) *read.Fetcher {
	t.Helper()
	f, err := read.NewFetcher(true, namedURL)
	if err != nil {
		t.Fatalf("NewFetcher: %v", err)
	}
	return f
}

func basicAuthValue(user, pass string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
}

// newLoopback2Server serves handler on 127.0.0.2, a different host from
// the ordinary 127.0.0.1 httptest server, for cross-host redirect fixtures.
func newLoopback2Server(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	srv := httptest.NewUnstartedServer(handler)
	ln, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Fatalf("binding 127.0.0.2: %v", err)
	}
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

// downgradeFetcher builds a TLS fetcher whose first response redirects to
// location; the https→http downgrade keeps the hop a genuine refusal for
// redaction assertions without relying on a retired site allowlist.
func downgradeFetcher(t *testing.T, location string) (*read.Fetcher, string) {
	t.Helper()
	srv := httptest.NewTLSServer(&probe{next: location})
	t.Cleanup(srv.Close)
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	start := srv.URL + "/start"
	f, err := read.NewFetcherWithTLSRoot(pool, true, start)
	if err != nil {
		t.Fatalf("NewFetcherWithTLSRoot: %v", err)
	}
	return f, start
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

func TestFetchFollowsCrossSiteHop(t *testing.T) {
	target := &probe{body: []byte("ok")}
	srv2 := newLoopback2Server(t, target)

	first := &probe{next: srv2.URL + "/target"}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()

	f := mustFetcher(t, srv1.URL+"/start")
	res, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	if ferr != nil {
		t.Fatalf("a cross-site redirect must be followed: %v", ferr)
	}
	if res.FinalURL != srv2.URL+"/target" {
		t.Fatalf("final_url %q, want %q", res.FinalURL, srv2.URL+"/target")
	}
	if res.Status != http.StatusOK || string(res.Body) != "ok" {
		t.Fatalf("result status %d body %q, want 200 and %q", res.Status, res.Body, "ok")
	}
	assertReadHeaders(t, "first hop", headersOf(t, first, 0), "")
	assertReadHeaders(t, "cross-site hop", headersOf(t, target, 0), "")
	if atomic.LoadInt64(&first.hits) != 1 || atomic.LoadInt64(&target.hits) != 1 {
		t.Fatalf("hits %d/%d, want 1/1", first.hits, target.hits)
	}
}

func TestFetchNamedCredentialsOwnHopAndRelativeNoInherit(t *testing.T) {
	type seen struct{ path, auth, referer string }
	var mu sync.Mutex
	var reqs []seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reqs = append(reqs, seen{r.URL.Path, r.Header.Get("Authorization"), r.Referer()})
		mu.Unlock()
		switch r.URL.Path {
		case "/start":
			http.Redirect(w, r, "/next", http.StatusFound)
		case "/next":
			_, _ = w.Write([]byte("ok"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	raw := strings.Replace(srv.URL, "http://", "http://user:sekret@", 1) + "/start"
	f := mustFetcher(t, raw)
	res, ferr := f.Fetch(context.Background(), raw)
	if ferr != nil {
		t.Fatalf("a credentialed named URL with a relative redirect must succeed: %v", ferr)
	}
	if res.FinalURL != srv.URL+"/next" {
		t.Fatalf("final_url %q, want the stripped redirect target %q", res.FinalURL, srv.URL+"/next")
	}
	mu.Lock()
	got := append([]seen(nil), reqs...)
	mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("origin requests %v, want /start then /next", got)
	}
	if got[0].path != "/start" || got[0].auth != basicAuthValue("user", "sekret") || got[0].referer != "" {
		t.Fatalf("named hop = %+v, want Basic auth on /start with no Referer", got[0])
	}
	if got[1].path != "/next" || got[1].auth != "" || got[1].referer != srv.URL+"/start" {
		t.Fatalf("relative hop = %+v, want no Authorization and stripped same-origin Referer %q", got[1], srv.URL+"/start")
	}
}

func TestFetchLocationCredentialsOwnHopAndRelativeNoInherit(t *testing.T) {
	type seen struct{ path, auth, referer string }
	var mu sync.Mutex
	var reqs []seen
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reqs = append(reqs, seen{r.URL.Path, r.Header.Get("Authorization"), r.Referer()})
		mu.Unlock()
		switch r.URL.Path {
		case "/start":
			http.Redirect(w, r, strings.Replace(srv.URL, "http://", "http://user:pw@", 1)+"/cred", http.StatusFound)
		case "/cred":
			http.Redirect(w, r, "/after", http.StatusFound)
		case "/after":
			_, _ = w.Write([]byte("ok"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	f := mustFetcher(t, srv.URL+"/start")
	res, ferr := f.Fetch(context.Background(), srv.URL+"/start")
	if ferr != nil {
		t.Fatalf("explicit Location credentials with a relative redirect must succeed: %v", ferr)
	}
	if res.FinalURL != srv.URL+"/after" {
		t.Fatalf("final_url %q, want the stripped redirect target %q", res.FinalURL, srv.URL+"/after")
	}
	mu.Lock()
	got := append([]seen(nil), reqs...)
	mu.Unlock()
	if len(got) != 3 {
		t.Fatalf("origin requests %v, want /start, /cred, /after", got)
	}
	if got[0].path != "/start" || got[0].auth != "" || got[0].referer != "" {
		t.Fatalf("initial hop = %+v, want no Authorization or Referer", got[0])
	}
	if got[1].path != "/cred" || got[1].auth != basicAuthValue("user", "pw") || got[1].referer != srv.URL+"/start" {
		t.Fatalf("Location hop = %+v, want explicit Basic auth and stripped Referer %q", got[1], srv.URL+"/start")
	}
	if got[2].path != "/after" || got[2].auth != "" || got[2].referer != srv.URL+"/cred" {
		t.Fatalf("relative hop = %+v, want no inherited Authorization and stripped same-origin Referer %q", got[2], srv.URL+"/cred")
	}
}

func TestFetchRefusesHTTPSDowngrade(t *testing.T) {
	plain := &probe{}
	srvPlain := newLoopback2Server(t, plain)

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

	// The upgrade also crosses hosts: the named server is 127.0.0.2 and
	// the TLS target is 127.0.0.1.
	plain := &probe{next: tlsSrv.URL + "/to"}
	srv := newLoopback2Server(t, plain)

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

func TestFetchFollowsAtMostFiveHopsAcrossHosts(t *testing.T) {
	for _, tc := range []struct {
		name       string
		hops       int
		wantRefuse bool
	}{
		{name: "five hops across different hosts", hops: 5},
		{name: "sixth hop across different hosts refused", hops: 6, wantRefuse: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var srvA, srvB *httptest.Server
			var mu sync.Mutex
			var paths []string
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var idx int
				if _, err := fmt.Sscanf(r.URL.Path, "/h%d", &idx); err != nil {
					http.NotFound(w, r)
					return
				}
				mu.Lock()
				paths = append(paths, r.URL.Path)
				mu.Unlock()
				if idx == tc.hops {
					_, _ = w.Write([]byte("ok"))
					return
				}
				target := srvB.URL
				if idx%2 == 1 {
					target = srvA.URL
				}
				http.Redirect(w, r, fmt.Sprintf("%s/h%d", target, idx+1), http.StatusFound)
			})
			srvA = httptest.NewServer(handler)
			defer srvA.Close()
			srvB = newLoopback2Server(t, handler)

			f := mustFetcher(t, srvA.URL+"/h0")
			res, ferr := f.Fetch(context.Background(), srvA.URL+"/h0")
			if tc.wantRefuse {
				rerr := fetchErr(t, ferr)
				if rerr.Code != read.CodeRedirectBlocked {
					t.Fatalf("code %q, want redirect_blocked", rerr.Code)
				}
				if !strings.Contains(rerr.Message, "6") {
					t.Fatalf("the refusal must name the hop count: %q", rerr.Message)
				}
				wantTarget := srvA.URL + "/h6"
				if rerr.Target != wantTarget {
					t.Fatalf("refused Target %q, want the sixth hop %q", rerr.Target, wantTarget)
				}
			} else {
				if ferr != nil {
					t.Fatalf("five hops across different hosts must be followed: %v", ferr)
				}
				if res.FinalURL != srvB.URL+"/h5" {
					t.Fatalf("final_url %q, want %q", res.FinalURL, srvB.URL+"/h5")
				}
				// A second URL on the same fetcher gets its own five hops.
				if _, err := f.Fetch(context.Background(), srvA.URL+"/h0"); err != nil {
					t.Fatalf("the five-hop budget must be per URL, not per invocation: %v", err)
				}
			}
			mu.Lock()
			got := append([]string(nil), paths...)
			mu.Unlock()
			wantPaths := make([]string, 0, 7)
			if tc.wantRefuse {
				for i := 0; i <= 5; i++ {
					wantPaths = append(wantPaths, fmt.Sprintf("/h%d", i))
				}
			} else {
				for i := 0; i <= 5; i++ {
					wantPaths = append(wantPaths, fmt.Sprintf("/h%d", i))
				}
				for i := 0; i <= 5; i++ {
					wantPaths = append(wantPaths, fmt.Sprintf("/h%d", i))
				}
			}
			if !slices.Equal(got, wantPaths) {
				t.Fatalf("origin paths %v, want %v", got, wantPaths)
			}
		})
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

func TestFetchFollowsProtocolRelativeCrossSiteHop(t *testing.T) {
	// "//host:port/x" inherits the current scheme and here crosses to a
	// different host, which the retired site allowlist must not block.
	target := &probe{body: []byte("ok")}
	srv2 := newLoopback2Server(t, target)

	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "//127.0.0.2:" + portOf(t, srv2.URL) + "/target"

	f := mustFetcher(t, srv1.URL+"/start")
	res, ferr := f.Fetch(context.Background(), srv1.URL+"/start")
	if ferr != nil {
		t.Fatalf("a protocol-relative cross-site hop must be followed: %v", ferr)
	}
	want := "http://127.0.0.2:" + portOf(t, srv2.URL) + "/target"
	if res.FinalURL != want {
		t.Fatalf("final_url %q, want %q", res.FinalURL, want)
	}
	if string(res.Body) != "ok" {
		t.Fatalf("body %q, want %q", res.Body, "ok")
	}
	assertReadHeaders(t, "protocol-relative cross-site hop", headersOf(t, target, 0), "")
	if atomic.LoadInt64(&first.hits) != 1 || atomic.LoadInt64(&target.hits) != 1 {
		t.Fatalf("hits %d/%d, want 1/1", first.hits, target.hits)
	}
}

func TestFetchCrossSiteRedirectDropsNamedCredentials(t *testing.T) {
	type seen struct{ path, auth, referer string }
	var mu sync.Mutex
	var reqs []seen
	target := newLoopback2Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reqs = append(reqs, seen{r.URL.Path, r.Header.Get("Authorization"), r.Referer()})
		mu.Unlock()
		_, _ = w.Write([]byte("ok"))
	}))

	first := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reqs = append(reqs, seen{r.URL.Path, r.Header.Get("Authorization"), r.Referer()})
		mu.Unlock()
		http.Redirect(w, r, target.URL+"/target", http.StatusFound)
	})
	srv := httptest.NewServer(first)
	defer srv.Close()

	raw := strings.Replace(srv.URL, "http://", "http://user:secret@", 1) + "/start"
	f := mustFetcher(t, raw)
	res, ferr := f.Fetch(context.Background(), raw)
	if ferr != nil {
		t.Fatalf("a credentialed cross-site redirect must be followed: %v", ferr)
	}
	if res.FinalURL != target.URL+"/target" {
		t.Fatalf("final_url %q, want %q", res.FinalURL, target.URL+"/target")
	}
	mu.Lock()
	got := append([]seen(nil), reqs...)
	mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("origin requests %v, want /start then /target", got)
	}
	if got[0].path != "/start" || got[0].auth != basicAuthValue("user", "secret") || got[0].referer != "" {
		t.Fatalf("named hop = %+v, want Basic auth and no Referer", got[0])
	}
	if got[1].path != "/target" || got[1].auth != "" || got[1].referer != "" {
		t.Fatalf("cross-site hop = %+v, want no Authorization and no Referer", got[1])
	}
}

func TestFetchSOCKSFollowsCrossSiteRedirect(t *testing.T) {
	const namedPort = "48243"
	var mu sync.Mutex
	var hosts []string
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hosts = append(hosts, r.Host)
		mu.Unlock()
		switch r.URL.Path {
		case "/start":
			http.Redirect(w, r, "http://127.0.0.2:"+namedPort+"/target", http.StatusFound)
		case "/target":
			_, _ = w.Write([]byte("ok"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer origin.Close()
	_, originPort, err := net.SplitHostPort(origin.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	proxy := newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
	target := "http://127.0.0.1:" + namedPort + "/start"
	f, err := read.NewFetcherWithProxy(true, []string{proxy.endpoint}, target)
	if err != nil {
		t.Fatal(err)
	}
	res, ferr := f.Fetch(context.Background(), target)
	if ferr != nil {
		t.Fatalf("a cross-site redirect through SOCKS must be followed: %v", ferr)
	}
	want := "http://127.0.0.2:" + namedPort + "/target"
	if res.FinalURL != want || string(res.Body) != "ok" {
		t.Fatalf("result final_url %q body %q, want %q and ok", res.FinalURL, res.Body, want)
	}
	if res.ProxyURL != proxy.endpoint || res.Rotations != 0 {
		t.Fatalf("route %q with %d rotations, want %q and 0", res.ProxyURL, res.Rotations, proxy.endpoint)
	}
	mu.Lock()
	gotHosts := append([]string(nil), hosts...)
	mu.Unlock()
	wantHosts := []string{"127.0.0.1:" + namedPort, "127.0.0.2:" + namedPort}
	if !slices.Equal(gotHosts, wantHosts) {
		t.Fatalf("origin Hosts %v, want %v", gotHosts, wantHosts)
	}
	if !slices.Contains(proxy.connects(), "127.0.0.1:"+namedPort) || !slices.Contains(proxy.connects(), "127.0.0.2:"+namedPort) {
		t.Fatalf("SOCKS CONNECT targets %v, want both cross-site destinations", proxy.connects())
	}
}

func TestFetchSOCKSFollowsCrossSiteHTTPSRedirect(t *testing.T) {
	const namedPort = "48245"
	cert, rootPEM := testReadTLSFixtureCertFor(t, "localhost", "127.0.0.1")
	rootFile := filepath.Join(t.TempDir(), "root.pem")
	if err := os.WriteFile(rootFile, rootPEM, 0600); err != nil {
		t.Fatal(err)
	}
	emptyRootsDir := t.TempDir()

	type seen struct{ path, host, sni string }
	var mu sync.Mutex
	var reqs []seen
	origin := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sni := ""
		if r.TLS != nil {
			sni = r.TLS.ServerName
		}
		mu.Lock()
		reqs = append(reqs, seen{r.URL.Path, r.Host, sni})
		mu.Unlock()
		switch r.URL.Path {
		case "/start":
			http.Redirect(w, r, "https://localhost:"+namedPort+"/target", http.StatusFound)
		case "/target":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, "ok")
		default:
			http.NotFound(w, r)
		}
	}))
	origin.EnableHTTP2 = true
	origin.TLS = &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{"h2", "http/1.1"},
	}
	origin.StartTLS()
	defer origin.Close()
	_, originPort, err := net.SplitHostPort(origin.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	first := newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
	second := newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
	target := "https://127.0.0.1:" + namedPort + "/start"

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFetchProxyHTTP2Child$")
	cmd.Env = append(os.Environ(),
		"BLIP_TEST_READ_H2_CHILD=1",
		"BLIP_TEST_READ_H2_TARGET="+target,
		"BLIP_TEST_READ_H2_FIRST="+first.endpoint,
		"BLIP_TEST_READ_H2_SECOND="+second.endpoint,
		"SSL_CERT_FILE="+rootFile,
		"SSL_CERT_DIR="+emptyRootsDir,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("HTTPS SOCKS child failed: %v; stderr %q; stdout %q", err, stderr.String(), string(out))
	}
	if stderr.Len() != 0 {
		t.Fatalf("HTTPS SOCKS child stderr %q, want empty", stderr.String())
	}
	var got fetchHTTP2ChildOutcome
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("decode child output %q: %v", string(out), err)
	}
	wantFinal := "https://localhost:" + namedPort + "/target"
	if got.ErrorCode != "" || got.ErrorMessage != "" {
		t.Fatalf("cross-site HTTPS SOCKS fetch failed: code %q message %q", got.ErrorCode, got.ErrorMessage)
	}
	if got.FinalURL != wantFinal || got.Status != http.StatusOK || got.Body != "ok" {
		t.Fatalf("child result final_url %q status %d body %q, want %q, 200, ok", got.FinalURL, got.Status, got.Body, wantFinal)
	}
	if got.ProxyURL != first.endpoint || got.Rotations != 0 {
		t.Fatalf("route %q with %d rotations, want %q and 0", got.ProxyURL, got.Rotations, first.endpoint)
	}
	if second.accepts.Load() != 0 {
		t.Fatalf("alternate proxy accepted %d connections, want 0", second.accepts.Load())
	}
	mu.Lock()
	gotReqs := append([]seen(nil), reqs...)
	mu.Unlock()
	if len(gotReqs) != 2 {
		t.Fatalf("origin requests %+v, want /start then /target", gotReqs)
	}
	if gotReqs[0].path != "/start" || gotReqs[0].host != "127.0.0.1:"+namedPort {
		t.Fatalf("initial request %+v, want /start on 127.0.0.1:%s", gotReqs[0], namedPort)
	}
	if gotReqs[1].path != "/target" || gotReqs[1].host != "localhost:"+namedPort || gotReqs[1].sni != "localhost" {
		t.Fatalf("cross-site TLS request %+v, want /target on localhost:%s with SNI localhost", gotReqs[1], namedPort)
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
	// A non-http(s) Location is still refused after the site allowlist is
	// retired, so it carries the credential-redaction assertion.
	first := &probe{}
	srv1 := httptest.NewServer(first)
	defer srv1.Close()
	first.next = "ftp://user:pw@127.0.0.9/x"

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
	wantFailureMessage(t, "refused redirect target", rerr.Message, "http://127.0.0.1:1/x", []string{"token@"}, "refused")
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
	// A Location with no path still names a canonical target; the
	// https→http downgrade keeps it a genuine refusal.
	f, start := downgradeFetcher(t, "http://user:pw@127.0.0.9")
	_, ferr := f.Fetch(context.Background(), start)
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
	// The https→http downgrade keeps the refused target an HTTP URL.
	f, start := downgradeFetcher(t, "http://user:pw@127.0.0.9/x?token=abc#frag")
	_, ferr := f.Fetch(context.Background(), start)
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
	wantFailureMessage(t, "refused named URL", rerr.Message, "http://127.0.0.1:1/x", nil, "refused")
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
	wantFailureMessage(t, "refused with query", rerr.Message, "http://127.0.0.1:1/x?token=abc", []string{"#frag"}, "refused")
}

// Cases pinned by review 0049 (0048 triage): pins of already-decided
// behaviour the reviews questioned.

func TestFetchFailureMessageClasses(t *testing.T) {
	credTarget := func(base string) (raw, rendered string) {
		rendered = base + "/x?token=abc"
		raw = strings.Replace(base, "://", "://user:secret@", 1) + "/x?token=abc#frag%20secret"
		return raw, rendered
	}
	for _, tc := range []struct {
		name    string
		kind    string
		markers []string
		forbid  []string
	}{
		{name: "untrusted TLS certificate", kind: "tls", markers: []string{"tls"}, forbid: []string{"x509:"}},
		{name: "plaintext HTTP answer to TLS ClientHello", kind: "scheme", markers: []string{"tls"}, forbid: []string{"server gave HTTP response", "HTTPS client"}},
		{name: "plain short content-length", kind: "short", markers: []string{"interrupt", "incomplete", "transfer"}, forbid: []string{"EOF"}},
		{name: "cancellation after request start", kind: "cancel", markers: []string{"cancel"}, forbid: []string{"context canceled"}},
		{name: "deadline after request start", kind: "deadline", markers: []string{"timeout", "timed out", "deadline"}, forbid: []string{"context deadline exceeded"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw, rendered string
			var ferr error
			switch tc.kind {
			case "tls":
				origin := httptest.NewTLSServer(&probe{body: []byte("ok")})
				defer origin.Close()
				raw, rendered = credTarget(origin.URL)
				_, ferr = mustFetcher(t, raw).Fetch(context.Background(), raw)
			case "scheme":
				raw, rendered = credTarget(schemeMismatchServer(t))
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_, ferr = mustFetcher(t, raw).Fetch(ctx, raw)
			case "short":
				origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					w.Header().Set("Content-Length", "100")
					_, _ = io.WriteString(w, "short")
				}))
				defer origin.Close()
				raw, rendered = credTarget(origin.URL)
				_, ferr = mustFetcher(t, raw).Fetch(context.Background(), raw)
			default:
				started := make(chan struct{}, 1)
				origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					select {
					case started <- struct{}{}:
					default:
					}
					<-r.Context().Done()
				}))
				defer origin.Close()
				raw, rendered = credTarget(origin.URL)
				f := mustFetcher(t, raw)
				var ctx context.Context
				var cancel context.CancelFunc
				if tc.kind == "deadline" {
					ctx, cancel = context.WithTimeout(context.Background(), 500*time.Millisecond)
				} else {
					ctx, cancel = context.WithCancel(context.Background())
				}
				defer cancel()
				done := make(chan error, 1)
				go func() { _, err := f.Fetch(ctx, raw); done <- err }()
				select {
				case <-started:
				case <-time.After(5 * time.Second):
					t.Fatal("handler did not start")
				}
				if tc.kind == "cancel" {
					cancel()
				}
				select {
				case ferr = <-done:
				case <-time.After(5 * time.Second):
					t.Fatal("fetch did not return")
				}
			}
			rerr := fetchErr(t, ferr)
			if rerr.Code != read.CodeUnreachable {
				t.Fatalf("code %q, want unreachable", rerr.Code)
			}
			forbidden := append([]string{"secret", "#frag", "frag%20"}, tc.forbid...)
			wantFailureMessage(t, tc.name, rerr.Message, rendered, forbidden, tc.markers...)
		})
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
	// credential and must not survive either; the https→http downgrade
	// keeps the hop a genuine refusal.
	f, start := downgradeFetcher(t, "http://token@127.0.0.9/x")
	_, ferr := f.Fetch(context.Background(), start)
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
	// The initial public-class URL reaches the local origin through the
	// SOCKS fixture; its redirect to 0.0.0.0 must be refused by the
	// address guard before any second destination is dialled.
	const namedPort = "48240"
	var targetHits atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			http.Redirect(w, r, "http://0.0.0.0:"+namedPort+"/x", http.StatusFound)
			return
		}
		targetHits.Add(1)
		_, _ = w.Write([]byte("bad"))
	}))
	defer origin.Close()
	_, originPort, err := net.SplitHostPort(origin.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	proxy := newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
	target := "http://192.0.2.1:" + namedPort + "/start"
	f, err := read.NewFetcherWithProxy(false, []string{proxy.endpoint}, target)
	if err != nil {
		t.Fatal(err)
	}
	_, ferr := f.Fetch(context.Background(), target)
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeBlockedTarget {
		t.Fatalf("code %q, want blocked_target for the redirected unspecified destination", rerr.Code)
	}
	if !strings.Contains(rerr.Message, "0.0.0.0") {
		t.Fatalf("the refusal must name the unspecified target, got %q", rerr.Message)
	}
	if targetHits.Load() != 0 {
		t.Fatal("the refused hop must not be dialled")
	}
	if got := proxy.connects(); len(got) != 1 || got[0] != "192.0.2.1:"+namedPort {
		t.Fatalf("SOCKS CONNECT targets %v, want only the initial 192.0.2.1:%s", got, namedPort)
	}
}

func TestFetchRedirectHopAppliesAddressGuard(t *testing.T) {
	const namedPort = "48241"
	const redirectTarget = "http://127.0.0.1:" + namedPort + "/target"
	for _, tc := range []struct {
		name         string
		allowPrivate bool
		wantCode     string
	}{
		{name: "without allowPrivate", allowPrivate: false, wantCode: read.CodeBlockedTarget},
		{name: "with allowPrivate", allowPrivate: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var targetHits atomic.Int32
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/start":
					http.Redirect(w, r, redirectTarget, http.StatusFound)
				case "/target":
					targetHits.Add(1)
					_, _ = w.Write([]byte("ok"))
				default:
					http.NotFound(w, r)
				}
			}))
			defer origin.Close()
			_, originPort, err := net.SplitHostPort(origin.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			proxy := newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
			target := "http://192.0.2.1:" + namedPort + "/start"
			f, err := read.NewFetcherWithProxy(tc.allowPrivate, []string{proxy.endpoint}, target)
			if err != nil {
				t.Fatal(err)
			}
			fr, ferr := f.Fetch(context.Background(), target)
			if tc.wantCode != "" {
				rerr := fetchErr(t, ferr)
				if rerr.Code != tc.wantCode {
					t.Fatalf("code %q, want %q", rerr.Code, tc.wantCode)
				}
				if !strings.Contains(rerr.Message, "127.0.0.1:"+namedPort) {
					t.Fatalf("the refusal must name the redirected target, got %q", rerr.Message)
				}
				if targetHits.Load() != 0 {
					t.Fatal("the private redirect hop was dialled without allowPrivate")
				}
				if got := proxy.connects(); len(got) != 1 || got[0] != "192.0.2.1:"+namedPort {
					t.Fatalf("SOCKS CONNECT targets %v, want only the initial destination", got)
				}
				return
			}
			if ferr != nil {
				t.Fatalf("allowPrivate must permit the redirect hop: %v", ferr)
			}
			if fr.FinalURL != redirectTarget || string(fr.Body) != "ok" || targetHits.Load() != 1 {
				t.Fatalf("opted-in result final_url %q body %q hits %d, want %q, ok, 1", fr.FinalURL, fr.Body, targetHits.Load(), redirectTarget)
			}
			if !slices.Contains(proxy.connects(), "127.0.0.1:"+namedPort) {
				t.Fatalf("SOCKS CONNECT targets %v, want the opted-in redirect destination 127.0.0.1:%s", proxy.connects(), namedPort)
			}
		})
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

// schemeMismatchServer is a disposable raw loopback listener that receives
// the TLS ClientHello record and answers with an ordinary HTTP response, so
// net/http's client maps the TLS record header to its scheme-mismatch
// sentinel. Accept and connection deadlines bound the fixture, and the
// listener closes at test cleanup.
func schemeMismatchServer(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	if tcpLn, ok := ln.(*net.TCPListener); ok {
		_ = tcpLn.SetDeadline(time.Now().Add(5 * time.Second))
	}
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		var record [5]byte
		if _, err := io.ReadFull(conn, record[:]); err != nil {
			return
		}
		size := int(binary.BigEndian.Uint16(record[3:5]))
		if record[0] != 22 || size == 0 || size > 16384 {
			return
		}
		if _, err := io.CopyN(io.Discard, conn, int64(size)); err != nil {
			return
		}
		_, _ = io.WriteString(conn, "HTTP/1.0 400 Bad Request\r\nContent-Length: 0\r\n\r\n")
	}()
	return "https://" + ln.Addr().String()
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

// testSOCKS is a minimal SOCKS5 endpoint for route fixtures. mode
// "tunnel" relays numeric CONNECTs to the allowed ports; "reject" refuses
// the method negotiation; "connectrefuse" answers every CONNECT with a
// general failure — the explicit SOCKS CONNECT rejection; "close" closes
// the connection right after accepting it, a network failure after proxy
// TCP success.
type testSOCKS struct {
	endpoint string
	accepts  atomic.Int32
	mu       sync.Mutex
	targets  []string
}

func newTestSOCKS(t *testing.T, mode string, ports ...string) *testSOCKS {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &testSOCKS{endpoint: "socks5://" + ln.Addr().String()}
	ctx, cancel := context.WithCancel(context.Background())
	var handlers sync.WaitGroup
	handlers.Add(1)
	go func() {
		defer handlers.Done()
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			p.accepts.Add(1)
			handlers.Go(func() {
				defer conn.Close()
				stop := context.AfterFunc(ctx, func() { conn.Close() })
				defer stop()
				conn.SetDeadline(time.Now().Add(15 * time.Second))
				p.serve(conn, mode, ports)
			})
		}
	}()
	t.Cleanup(func() { cancel(); ln.Close(); handlers.Wait() })
	return p
}

func (p *testSOCKS) serve(conn net.Conn, mode string, ports []string) {
	if mode == "close" {
		return
	}
	var hello [3]byte
	if _, err := io.ReadFull(conn, hello[:]); err != nil || hello != [3]byte{5, 1, 0} {
		return
	}
	if mode == "reject" {
		conn.Write([]byte{5, 255})
		return
	}
	if _, err := conn.Write([]byte{5, 0}); err != nil {
		return
	}
	var header [4]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil || header[0] != 5 || header[1] != 1 {
		return
	}
	var size int
	switch header[3] {
	case 1:
		size = net.IPv4len
	case 4:
		size = net.IPv6len
	default:
		return
	}
	raw := make([]byte, size+2)
	if _, err := io.ReadFull(conn, raw); err != nil {
		return
	}
	port := strconv.Itoa(int(binary.BigEndian.Uint16(raw[size:])))
	p.record(net.JoinHostPort(net.IP(raw[:size]).String(), port))
	if mode == "connectrefuse" {
		conn.Write([]byte{5, 1, 0, 1, 0, 0, 0, 0, 0, 0})
		return
	}
	for _, allowed := range ports {
		// An entry "from=to" answers a CONNECT to "from" by dialing "to",
		// so two endpoints can tunnel the same named port to different
		// origins; a bare entry tunnels the port to itself.
		dialPort := allowed
		if from, to, ok := strings.Cut(allowed, "="); ok && port == from {
			dialPort = to
		} else if port != allowed {
			continue
		}
		origin, err := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", dialPort), time.Second)
		if err != nil {
			return
		}
		defer origin.Close()
		if _, err := conn.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0}); err != nil {
			return
		}
		done := make(chan struct{})
		go func() { io.Copy(origin, conn); origin.Close(); close(done) }()
		io.Copy(conn, origin)
		conn.Close()
		<-done
		return
	}
	conn.Write([]byte{5, 2, 0, 1, 0, 0, 0, 0, 0, 0})
}

func (p *testSOCKS) record(target string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.targets = append(p.targets, target)
}

func (p *testSOCKS) connects() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.targets...)
}

// onceThenHandler serves status then 200 with the good body from the
// second call on: a qualifying failure the first endpoint answers and the
// alternate survives.
func onceThenHandler(status int, on string) (http.HandlerFunc, *atomic.Int32) {
	var calls atomic.Int32
	return func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, on)
	}, &calls
}

// A qualifying failure retries only the failed hop through the alternate
// (DESIGN §7): reaching the proxy or moving the request through it, and a
// terminal HTTP error status.
func TestFetchRouteAdvances(t *testing.T) {
	good := `<!doctype html><html><head><title>Good</title></head><body><p>Served whole.</p></body></html>`

	t.Run("explicit SOCKS CONNECT rejection", func(t *testing.T) {
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, good)
		}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		rejecting := newTestSOCKS(t, "connectrefuse")
		tunnel := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(true, []string{rejecting.endpoint, tunnel.endpoint}, origin.URL)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), origin.URL)
		if ferr != nil {
			t.Fatalf("rotation did not recover: %v", ferr)
		}
		if fr.ProxyURL != tunnel.endpoint || fr.Rotations != 1 {
			t.Fatalf("route metadata %q with %d rotations, want the tunnel and 1", fr.ProxyURL, fr.Rotations)
		}
		if rejecting.accepts.Load() != 1 || len(tunnel.connects()) != 1 {
			t.Fatalf("attempts %d and %v, want one rejection then one tunnel", rejecting.accepts.Load(), tunnel.connects())
		}
	})

	t.Run("proxy dies after TCP success", func(t *testing.T) {
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, good)
		}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		dying := newTestSOCKS(t, "close")
		tunnel := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(true, []string{dying.endpoint, tunnel.endpoint}, origin.URL)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), origin.URL)
		if ferr != nil {
			t.Fatalf("rotation did not recover: %v", ferr)
		}
		if fr.ProxyURL != tunnel.endpoint || fr.Rotations != 1 || dying.accepts.Load() != 1 || len(tunnel.connects()) != 1 {
			t.Fatalf("unexpected recovery: %q, %d rotations, %d accepts, %v", fr.ProxyURL, fr.Rotations, dying.accepts.Load(), tunnel.connects())
		}
	})

	t.Run("terminal HTTP error status", func(t *testing.T) {
		handler, calls := onceThenHandler(http.StatusServiceUnavailable, good)
		origin := httptest.NewServer(handler)
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		first := newTestSOCKS(t, "tunnel", port)
		second := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, origin.URL)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), origin.URL)
		if ferr != nil {
			t.Fatalf("rotation did not recover from the 503: %v", ferr)
		}
		if fr.ProxyURL != second.endpoint || fr.Rotations != 1 {
			t.Fatalf("route metadata %q with %d rotations, want the second tunnel and 1", fr.ProxyURL, fr.Rotations)
		}
		if calls.Load() != 2 || len(first.connects()) != 1 || len(second.connects()) != 1 {
			t.Fatalf("origin calls %d, tunnels %v and %v; want one failed GET and one retry", calls.Load(), first.connects(), second.connects())
		}
	})

	t.Run("interrupted otherwise-successful body", func(t *testing.T) {
		var calls atomic.Int32
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) == 1 {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Content-Length", "4096")
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, good)
				if hj, ok := w.(http.Hijacker); ok {
					conn, buf, _ := hj.Hijack()
					_ = buf
					conn.Close()
				}
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, good)
		}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		first := newTestSOCKS(t, "tunnel", port)
		second := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, origin.URL)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), origin.URL)
		if ferr != nil {
			t.Fatalf("rotation did not recover from the cut body: %v", ferr)
		}
		if fr.ProxyURL != second.endpoint || fr.Rotations != 1 {
			t.Fatalf("route metadata %q with %d rotations, want the second tunnel and 1", fr.ProxyURL, fr.Rotations)
		}
		if calls.Load() != 2 || !strings.Contains(string(fr.Body), "Served whole.") {
			t.Fatalf("incomplete content emitted or no fresh response: %d calls, body %q", calls.Load(), fr.Body)
		}
	})
}

// Route-independent local refusals and properties of the answer never
// rotate (DESIGN §7): another endpoint repeats them.
func TestFetchRouteTerminalRefusals(t *testing.T) {
	t.Run("private target", func(t *testing.T) {
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		first := newTestSOCKS(t, "tunnel", port)
		second := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(false, []string{first.endpoint, second.endpoint}, "http://127.0.0.9:"+port)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), "http://127.0.0.9:"+port)
		var rerr *read.Error
		if !errors.As(ferr, &rerr) || rerr.Code != read.CodeBlockedTarget {
			t.Fatalf("want blocked_target, got %v", ferr)
		}
		if first.accepts.Load() != 0 || second.accepts.Load() != 0 {
			t.Fatal("a refused private target reached SOCKS")
		}
		if fr == nil || fr.ProxyURL != first.endpoint || fr.Rotations != 0 {
			t.Fatalf("failure metadata %#v, want the first endpoint and 0 rotations", fr)
		}
	})

	t.Run("refused redirect", func(t *testing.T) {
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "ftp://192.0.2.9/elsewhere", http.StatusFound)
		}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		first := newTestSOCKS(t, "tunnel", port)
		second := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, origin.URL)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), origin.URL)
		var rerr *read.Error
		if !errors.As(ferr, &rerr) || rerr.Code != read.CodeRedirectBlocked {
			t.Fatalf("want redirect_blocked, got %v", ferr)
		}
		total := first.accepts.Load() + second.accepts.Load()
		if total != 1 {
			t.Fatalf("a refused redirect made %d proxy contacts, want exactly one", total)
		}
		if fr == nil || fr.Rotations != 0 {
			t.Fatalf("failure metadata %#v, want 0 rotations", fr)
		}
	})

	for _, tc := range []struct {
		name   string
		pooled bool
	}{
		{name: "direct"},
		{name: "pooled terminal", pooled: true},
	} {
		t.Run("local target resolution failure/"+tc.name, func(t *testing.T) {
			dnsAddr := newTestDNSServer(t, map[string]net.IP{})
			const (
				raw      = "http://user:secret@missing-0520.invalid:8080/x?token=abc#frag%20secret"
				rendered = "http://missing-0520.invalid:8080/x?token=abc"
			)
			var first, second *testSOCKS
			firstEndpoint, secondEndpoint := "", ""
			if tc.pooled {
				first = newTestSOCKS(t, "tunnel")
				second = newTestSOCKS(t, "tunnel")
				firstEndpoint, secondEndpoint = first.endpoint, second.endpoint
			}
			got := runReadIDNChild(t, raw, dnsAddr, firstEndpoint, secondEndpoint)
			if got.ErrorCode != read.CodeUnreachable {
				t.Fatalf("code %q, want unreachable (message %q)", got.ErrorCode, got.ErrorMessage)
			}
			wantFailureMessage(t, "local target resolution failure", got.ErrorMessage, rendered, []string{"secret", "#frag", "no such host"}, "dns", "resolve")
			if got.Rotations != 0 || got.ProxyURL != firstEndpoint {
				t.Fatalf("failure route %q with %d rotations, want %q with 0", got.ProxyURL, got.Rotations, firstEndpoint)
			}
			if tc.pooled && (first.accepts.Load() != 0 || second.accepts.Load() != 0) {
				t.Fatalf("a locally unresolvable target reached SOCKS: accepts %d/%d", first.accepts.Load(), second.accepts.Load())
			}
		})
	}

	t.Run("single proxy hostname resolution failure", func(t *testing.T) {
		dnsAddr := newTestDNSServer(t, map[string]net.IP{})
		const (
			proxy  = "socks5://missing-proxy.invalid:1080"
			target = "http://127.0.0.1:54321/probe"
		)
		got := runReadIDNChild(t, target, dnsAddr, proxy, "")
		if got.ErrorCode != read.CodeUnreachable {
			t.Fatalf("code %q, want unreachable (message %q)", got.ErrorCode, got.ErrorMessage)
		}
		if got.ProxyURL != proxy || got.Rotations != 0 {
			t.Fatalf("failure route %q with %d rotations, want the single proxy %q with 0", got.ProxyURL, got.Rotations, proxy)
		}
		wantFailureMessage(t, "proxy hostname resolution failure", got.ErrorMessage, target, []string{"no such host", "missing-proxy.invalid"}, "dns", "resolv", "lookup")
		if strings.Contains(strings.ToLower(got.ErrorMessage), "target dns") {
			t.Fatalf("the DNS failure is the proxy hostname, not the numeric target: %q", got.ErrorMessage)
		}
	})

	t.Run("oversized body", func(t *testing.T) {
		var calls atomic.Int32
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			w.Header().Set("Content-Length", strconv.Itoa(readBodyCap+1))
			w.WriteHeader(http.StatusOK)
			_, _ = io.CopyN(w, zeroReader{}, readBodyCap+1)
		}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		first := newTestSOCKS(t, "tunnel", port)
		second := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, origin.URL)
		if err != nil {
			t.Fatal(err)
		}
		_, ferr := f.Fetch(context.Background(), origin.URL)
		var rerr *read.Error
		if !errors.As(ferr, &rerr) || rerr.Code != read.CodeTooLarge {
			t.Fatalf("want too_large, got %v", ferr)
		}
		if calls.Load() != 1 || second.accepts.Load() != 0 {
			t.Fatalf("an oversized body rotated: %d origin calls, %d second accepts", calls.Load(), second.accepts.Load())
		}
	})
}

// readBodyCap mirrors the package's 5 MiB body cap for the oversized
// fixture.
const readBodyCap = 5 << 20

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// A retry repeats only the failed hop of the current URL: completed
// redirects are not replayed, the hop count and Referer rule are
// unchanged (DESIGN §7).
func TestFetchRouteRetryOnlyFailedHop(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	var refers []string
	handler, _ := onceThenHandler(http.StatusServiceUnavailable, "")
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		refers = append(refers, r.Header.Get("Referer"))
		mu.Unlock()
		switch r.URL.Path {
		case "/start":
			http.Redirect(w, r, "/final", http.StatusFound)
		case "/final":
			handler(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	defer origin.Close()
	_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
	first := newTestSOCKS(t, "tunnel", port)
	second := newTestSOCKS(t, "tunnel", port)
	f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, origin.URL+"/start")
	if err != nil {
		t.Fatal(err)
	}
	fr, ferr := f.Fetch(context.Background(), origin.URL+"/start")
	if ferr != nil {
		t.Fatalf("rotation did not recover the failed hop: %v", ferr)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"/start", "/final", "/final"}
	if !slices.Equal(paths, want) {
		t.Fatalf("origin paths %v, want the redirect once and only the failed hop retried", paths)
	}
	wantRefer := origin.URL + "/start"
	for _, refer := range refers[1:] {
		if refer != wantRefer {
			t.Fatalf("retried hop Referer %q, want the same-origin %q", refer, wantRefer)
		}
	}
	if fr.ProxyURL != second.endpoint || fr.Rotations != 1 {
		t.Fatalf("route metadata %q with %d rotations, want the second tunnel and 1", fr.ProxyURL, fr.Rotations)
	}
	if fr.FinalURL != origin.URL+"/final" {
		t.Fatalf("final URL %q, want the redirect target", fr.FinalURL)
	}
}

func TestFetchCredentialsOnPooledRetry(t *testing.T) {
	const namedPort = "48242"
	type seen struct{ path, auth, referer string }
	setup := func(t *testing.T, namedURL string, handler http.Handler) (*read.Fetcher, *testSOCKS) {
		t.Helper()
		origin := httptest.NewServer(handler)
		t.Cleanup(origin.Close)
		_, originPort, err := net.SplitHostPort(origin.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		first := newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
		second := newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, namedURL)
		if err != nil {
			t.Fatal(err)
		}
		return f, second
	}
	wantPaths := func(t *testing.T, reqs []seen, want []string) {
		t.Helper()
		if len(reqs) != len(want) {
			t.Fatalf("origin requests %+v, want paths %v", reqs, want)
		}
		for i := range want {
			if reqs[i].path != want[i] {
				t.Fatalf("request %d path %q, want %q (requests %+v)", i, reqs[i].path, want[i], reqs)
			}
		}
	}

	t.Run("named credentials retry same hop", func(t *testing.T) {
		var mu sync.Mutex
		var reqs []seen
		var calls atomic.Int32
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			reqs = append(reqs, seen{r.URL.Path, r.Header.Get("Authorization"), r.Referer()})
			mu.Unlock()
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_, _ = w.Write([]byte("ok"))
		})
		namedURL := "http://user:secret@127.0.0.1:" + namedPort + "/start"
		f, second := setup(t, namedURL, handler)
		res, ferr := f.Fetch(context.Background(), namedURL)
		wantFinal := "http://127.0.0.1:" + namedPort + "/start"
		if ferr != nil {
			t.Fatalf("the named credentialed hop did not recover: %v", ferr)
		}
		if res.FinalURL != wantFinal || string(res.Body) != "ok" {
			t.Fatalf("result final_url %q body %q, want %q and ok", res.FinalURL, res.Body, wantFinal)
		}
		if res.ProxyURL != second.endpoint || res.Rotations != 1 {
			t.Fatalf("route %q with %d rotations, want %q and 1", res.ProxyURL, res.Rotations, second.endpoint)
		}
		mu.Lock()
		got := append([]seen(nil), reqs...)
		mu.Unlock()
		wantPaths(t, got, []string{"/start", "/start"})
		for i, req := range got {
			if req.auth != basicAuthValue("user", "secret") || req.referer != "" {
				t.Fatalf("attempt %d = %+v, want the named Basic auth and no Referer on both attempts", i, req)
			}
		}
	})

	t.Run("explicit Location credentials retry same hop", func(t *testing.T) {
		var mu sync.Mutex
		var reqs []seen
		var hopCalls atomic.Int32
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			reqs = append(reqs, seen{r.URL.Path, r.Header.Get("Authorization"), r.Referer()})
			mu.Unlock()
			switch r.URL.Path {
			case "/start":
				http.Redirect(w, r, "http://user:pw@127.0.0.1:"+namedPort+"/hop", http.StatusFound)
			case "/hop":
				if hopCalls.Add(1) == 1 {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				_, _ = w.Write([]byte("ok"))
			default:
				http.NotFound(w, r)
			}
		})
		namedURL := "http://127.0.0.1:" + namedPort + "/start"
		f, second := setup(t, namedURL, handler)
		res, ferr := f.Fetch(context.Background(), namedURL)
		wantFinal := "http://127.0.0.1:" + namedPort + "/hop"
		if ferr != nil {
			t.Fatalf("the explicit Location credentialed hop did not recover: %v", ferr)
		}
		if res.FinalURL != wantFinal || string(res.Body) != "ok" {
			t.Fatalf("result final_url %q body %q, want %q and ok", res.FinalURL, res.Body, wantFinal)
		}
		if res.ProxyURL != second.endpoint || res.Rotations != 1 {
			t.Fatalf("route %q with %d rotations, want %q and 1", res.ProxyURL, res.Rotations, second.endpoint)
		}
		mu.Lock()
		got := append([]seen(nil), reqs...)
		mu.Unlock()
		wantPaths(t, got, []string{"/start", "/hop", "/hop"})
		if got[0].auth != "" || got[0].referer != "" {
			t.Fatalf("initial hop = %+v, want no Authorization or Referer", got[0])
		}
		for i := 1; i < len(got); i++ {
			if got[i].auth != basicAuthValue("user", "pw") || got[i].referer != namedURL {
				t.Fatalf("redirected attempt %d = %+v, want the Location Basic auth and same-origin Referer %q", i, got[i], namedURL)
			}
		}
	})

	t.Run("relative location does not inherit named credentials on retry", func(t *testing.T) {
		var mu sync.Mutex
		var reqs []seen
		var hopCalls atomic.Int32
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			reqs = append(reqs, seen{r.URL.Path, r.Header.Get("Authorization"), r.Referer()})
			mu.Unlock()
			switch r.URL.Path {
			case "/start":
				http.Redirect(w, r, "/hop", http.StatusFound)
			case "/hop":
				if hopCalls.Add(1) == 1 {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				_, _ = w.Write([]byte("ok"))
			default:
				http.NotFound(w, r)
			}
		})
		namedURL := "http://user:secret@127.0.0.1:" + namedPort + "/start"
		f, second := setup(t, namedURL, handler)
		res, ferr := f.Fetch(context.Background(), namedURL)
		wantFinal := "http://127.0.0.1:" + namedPort + "/hop"
		if ferr != nil {
			t.Fatalf("the relative redirect with retry did not recover: %v", ferr)
		}
		if res.FinalURL != wantFinal || string(res.Body) != "ok" {
			t.Fatalf("result final_url %q body %q, want %q and ok", res.FinalURL, res.Body, wantFinal)
		}
		if res.ProxyURL != second.endpoint || res.Rotations != 1 {
			t.Fatalf("route %q with %d rotations, want %q and 1", res.ProxyURL, res.Rotations, second.endpoint)
		}
		mu.Lock()
		got := append([]seen(nil), reqs...)
		mu.Unlock()
		wantPaths(t, got, []string{"/start", "/hop", "/hop"})
		wantReferer := "http://127.0.0.1:" + namedPort + "/start"
		if got[0].auth != basicAuthValue("user", "secret") || got[0].referer != "" {
			t.Fatalf("named hop = %+v, want the named Basic auth and no Referer", got[0])
		}
		for i := 1; i < len(got); i++ {
			if got[i].auth != "" || got[i].referer != wantReferer {
				t.Fatalf("relative attempt %d = %+v, want no inherited Authorization and stripped Referer %q", i, got[i], wantReferer)
			}
		}
	})
}

func TestFetchIntermediateRetryKeepsFlatHopCount(t *testing.T) {
	const namedPort = "48244"
	for _, tc := range []struct {
		name       string
		hops       int
		wantRefuse bool
	}{
		{name: "five hops with intermediate retry", hops: 5},
		{name: "sixth hop refused after intermediate retry", hops: 6, wantRefuse: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			paths := map[string]int{}
			var seenPaths, seenHosts []string
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var idx int
				if _, err := fmt.Sscanf(r.URL.Path, "/r%d", &idx); err != nil {
					http.NotFound(w, r)
					return
				}
				mu.Lock()
				paths[r.URL.Path]++
				count := paths[r.URL.Path]
				seenPaths = append(seenPaths, r.URL.Path)
				seenHosts = append(seenHosts, r.Host)
				mu.Unlock()
				if idx == 2 && count == 1 {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				if idx == tc.hops {
					_, _ = w.Write([]byte("ok"))
					return
				}
				host := "127.0.0.1"
				if idx%2 == 0 {
					host = "127.0.0.2"
				}
				http.Redirect(w, r, fmt.Sprintf("http://%s:%s/r%d", host, namedPort, idx+1), http.StatusFound)
			})
			origin := httptest.NewServer(handler)
			defer origin.Close()
			_, originPort, err := net.SplitHostPort(origin.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			first := newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
			second := newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
			target := "http://127.0.0.1:" + namedPort + "/r0"
			f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, target)
			if err != nil {
				t.Fatal(err)
			}
			res, ferr := f.Fetch(context.Background(), target)
			if tc.wantRefuse {
				if ferr == nil {
					t.Fatalf("the sixth hop was followed and succeeded; want redirect_blocked naming hop 6 (final_url %q)", res.FinalURL)
				}
				rerr := fetchErr(t, ferr)
				if rerr.Code != read.CodeRedirectBlocked {
					t.Fatalf("code %q, want redirect_blocked", rerr.Code)
				}
				if !strings.Contains(rerr.Message, "6") {
					t.Fatalf("the refusal must name the flat sixth hop: %q", rerr.Message)
				}
				wantTarget := "http://127.0.0.1:" + namedPort + "/r6"
				if rerr.Target != wantTarget {
					t.Fatalf("refused Target %q, want %q", rerr.Target, wantTarget)
				}
				if res == nil || res.ProxyURL != second.endpoint || res.Rotations != 1 {
					t.Fatalf("failure route %#v, want %q with 1 rotation", res, second.endpoint)
				}
			} else {
				if ferr != nil {
					t.Fatalf("the intermediate retry must not reset the five-hop budget: %v", ferr)
				}
				wantFinal := "http://127.0.0.2:" + namedPort + "/r5"
				if res.FinalURL != wantFinal || string(res.Body) != "ok" {
					t.Fatalf("result final_url %q body %q, want %q and ok", res.FinalURL, res.Body, wantFinal)
				}
				if res.ProxyURL != second.endpoint || res.Rotations != 1 {
					t.Fatalf("route %q with %d rotations, want %q and 1", res.ProxyURL, res.Rotations, second.endpoint)
				}
			}
			mu.Lock()
			gotPaths := append([]string(nil), seenPaths...)
			gotHosts := append([]string(nil), seenHosts...)
			mu.Unlock()
			wantPaths := []string{"/r0", "/r1", "/r2", "/r2", "/r3", "/r4", "/r5"}
			wantHosts := []string{
				"127.0.0.1:" + namedPort,
				"127.0.0.2:" + namedPort,
				"127.0.0.1:" + namedPort,
				"127.0.0.1:" + namedPort,
				"127.0.0.2:" + namedPort,
				"127.0.0.1:" + namedPort,
				"127.0.0.2:" + namedPort,
			}
			if !slices.Equal(gotPaths, wantPaths) {
				t.Fatalf("origin paths %v, want %v (no completed hop replayed, failed hop retried once)", gotPaths, wantPaths)
			}
			if !slices.Equal(gotHosts, wantHosts) {
				t.Fatalf("origin Hosts %v, want %v", gotHosts, wantHosts)
			}
		})
	}
}

// An exhausted rotation reports the last attempt's classification, and
// later URLs share the remaining budget: once spent they run on the last
// selected endpoint with no further switching (DESIGN §7).
func TestFetchRouteExhaustionAndSharedBudget(t *testing.T) {
	t.Run("exhaustion reports the last attempt", func(t *testing.T) {
		unlucky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer unlucky.Close()
		worse := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer worse.Close()
		_, unluckyPort, _ := net.SplitHostPort(unlucky.Listener.Addr().String())
		_, worsePort, _ := net.SplitHostPort(worse.Listener.Addr().String())
		// Both endpoints answer a CONNECT to the same named port, but each
		// tunnels it to its own origin, so the last attempt answers 404.
		named := "41234"
		first := newTestSOCKS(t, "tunnel", named+"="+unluckyPort)
		second := newTestSOCKS(t, "tunnel", named+"="+worsePort)
		target := "http://127.0.0.1:" + named + "/x"
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, target)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), target)
		var rerr *read.Error
		if !errors.As(ferr, &rerr) || rerr.Code != read.CodeHTTPError || rerr.Status != http.StatusNotFound {
			t.Fatalf("want the last attempt's 404, got %v", ferr)
		}
		if fr == nil || fr.ProxyURL != second.endpoint || fr.Rotations != 1 {
			t.Fatalf("failure metadata %#v, want the second endpoint and 1 rotation", fr)
		}
		if len(first.connects()) != 1 || len(second.connects()) != 1 {
			t.Fatalf("tunnels %v and %v, want one attempt each", first.connects(), second.connects())
		}
	})

	t.Run("later URLs share the remaining budget", func(t *testing.T) {
		good := `<!doctype html><html><body><p>Good.</p></body></html>`
		var calls503 atomic.Int32
		var callsAlways atomic.Int32
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/once":
				if calls503.Add(1) == 1 {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
			case "/always":
				callsAlways.Add(1)
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, good)
		}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		first := newTestSOCKS(t, "tunnel", port)
		second := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, origin.URL+"/once", origin.URL+"/always", origin.URL+"/later")
		if err != nil {
			t.Fatal(err)
		}

		fr, ferr := f.Fetch(context.Background(), origin.URL+"/once")
		if ferr != nil || fr.ProxyURL != second.endpoint || fr.Rotations != 1 {
			t.Fatalf("first URL: %v, %q, %d rotations; want recovery via the second", ferr, fr.ProxyURL, fr.Rotations)
		}
		fr, ferr = f.Fetch(context.Background(), origin.URL+"/always")
		var rerr *read.Error
		if !errors.As(ferr, &rerr) || rerr.Code != read.CodeHTTPError {
			t.Fatalf("second URL: want http_error, got %v", ferr)
		}
		if fr.ProxyURL != second.endpoint || fr.Rotations != 0 || callsAlways.Load() != 1 {
			t.Fatalf("second URL ran with %d rotations on %q, %d calls; want the spent budget on the last endpoint", fr.Rotations, fr.ProxyURL, callsAlways.Load())
		}
		fr, ferr = f.Fetch(context.Background(), origin.URL+"/later")
		if ferr != nil || fr.ProxyURL != second.endpoint || fr.Rotations != 0 {
			t.Fatalf("third URL: %v, %q, %d rotations; want the last endpoint with no switching", ferr, fr.ProxyURL, fr.Rotations)
		}
		if first.accepts.Load() != 1 || second.accepts.Load() < 1 || calls503.Load() != 2 || callsAlways.Load() != 1 {
			t.Fatalf("endpoint use %d and %d, origin calls %d/%d; want one first-endpoint contact and every later URL on the last", first.accepts.Load(), second.accepts.Load(), calls503.Load(), callsAlways.Load())
		}
	})
}

// Cancellation and an expired budget start no later retry, preserving the
// one chain budget across attempts (DESIGN §7).
func TestFetchRouteCancellationAndBudget(t *testing.T) {
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer origin.Close()
	_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
	first := newTestSOCKS(t, "tunnel", port)
	second := newTestSOCKS(t, "tunnel", port)
	f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, origin.URL)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("expired budget starts no later attempt", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		_, ferr := f.Fetch(ctx, origin.URL)
		var rerr *read.Error
		if !errors.As(ferr, &rerr) || rerr.Code != read.CodeUnreachable {
			t.Fatalf("want unreachable, got %v", ferr)
		}
		if second.accepts.Load() != 0 {
			t.Fatal("an expired budget started another attempt")
		}
	})

	t.Run("cancellation starts no later attempt", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			for first.accepts.Load() == 0 {
				time.Sleep(5 * time.Millisecond)
			}
			cancel()
		}()
		_, ferr := f.Fetch(ctx, origin.URL)
		var rerr *read.Error
		if !errors.As(ferr, &rerr) || rerr.Code != read.CodeUnreachable {
			t.Fatalf("want unreachable, got %v", ferr)
		}
		if second.accepts.Load() != 0 {
			t.Fatal("cancellation started another attempt")
		}
	})
}

// Route metadata on every outcome (DESIGN §7): the endpoint selected when
// the fetch ended, and the advances during it.
func TestFetchRouteMetadata(t *testing.T) {
	good := `<!doctype html><html><body><p>Good.</p></body></html>`

	t.Run("direct fetch omits the endpoint", func(t *testing.T) {
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, good)
		}))
		defer origin.Close()
		f, err := read.NewFetcher(true, origin.URL)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), origin.URL)
		if ferr != nil {
			t.Fatal(ferr)
		}
		if fr.ProxyURL != "" || fr.Rotations != 0 {
			t.Fatalf("direct metadata %q and %d, want empty and 0", fr.ProxyURL, fr.Rotations)
		}
	})

	t.Run("single endpoint and failures carry metadata", func(t *testing.T) {
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		only := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(true, []string{only.endpoint}, origin.URL)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), origin.URL)
		var rerr *read.Error
		if !errors.As(ferr, &rerr) || rerr.Code != read.CodeHTTPError {
			t.Fatalf("want http_error, got %v", ferr)
		}
		if fr == nil || fr.ProxyURL != only.endpoint || fr.Rotations != 0 {
			t.Fatalf("failure metadata %#v, want the single endpoint and 0 rotations", fr)
		}
	})
}

// Compositions the rotation introduces inside one fetch: an advance
// followed by a later local refusal stays terminal on the advanced
// endpoint, and cancellation after a rotation has started ends the
// sequence without a third attempt (DESIGN §7).
func TestFetchRouteAdvanceCompositions(t *testing.T) {
	good := `<!doctype html><html><body><p>Good.</p></body></html>`

	t.Run("advance then terminal redirect refusal", func(t *testing.T) {
		var contacts [3]int32
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&contacts[0], 1)
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer origin.Close()
		refusing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&contacts[1], 1)
			http.Redirect(w, r, "ftp://192.0.2.9/elsewhere", http.StatusFound)
		}))
		defer refusing.Close()
		third := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&contacts[2], 1)
			fmt.Fprint(w, good)
		}))
		defer third.Close()
		_, port1, _ := net.SplitHostPort(origin.Listener.Addr().String())
		_, port2, _ := net.SplitHostPort(refusing.Listener.Addr().String())
		_, port3, _ := net.SplitHostPort(third.Listener.Addr().String())
		first := newTestSOCKS(t, "tunnel", port1)
		// The retried hop reaches the same named port through the second
		// endpoint, remapped there to the refusing origin.
		second := newTestSOCKS(t, "tunnel", port1+"="+port2)
		unused := newTestSOCKS(t, "tunnel", port3)
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint, unused.endpoint}, origin.URL)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), origin.URL)
		var rerr *read.Error
		if !errors.As(ferr, &rerr) || rerr.Code != read.CodeRedirectBlocked {
			t.Fatalf("want redirect_blocked after the advance, got %v", ferr)
		}
		if fr == nil || fr.ProxyURL != second.endpoint || fr.Rotations != 1 {
			t.Fatalf("failure metadata %#v, want the second endpoint and 1 rotation", fr)
		}
		if atomic.LoadInt32(&contacts[2]) != 0 || unused.accepts.Load() != 0 {
			t.Fatal("a local refusal after an advance reached a third endpoint")
		}
	})

	t.Run("cancellation after a rotation started", func(t *testing.T) {
		hangSeen := make(chan struct{}, 8)
		var calls atomic.Int32
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// The first attempt answers 503 so the pool advances; the
			// retried hop then stalls at the origin until cancellation.
			if calls.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			hangSeen <- struct{}{}
			<-r.Context().Done()
		}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		first := newTestSOCKS(t, "tunnel", port)
		second := newTestSOCKS(t, "tunnel", port)
		third := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint, third.endpoint}, origin.URL+"/start")
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			<-hangSeen
			cancel()
		}()
		fr, ferr := f.Fetch(ctx, origin.URL+"/start")
		var rerr *read.Error
		if !errors.As(ferr, &rerr) || rerr.Code != read.CodeUnreachable {
			t.Fatalf("want unreachable, got %v", ferr)
		}
		if fr == nil || fr.Rotations != 1 || fr.ProxyURL != second.endpoint {
			t.Fatalf("failure metadata %#v, want one completed advance to the second endpoint", fr)
		}
		if third.accepts.Load() != 0 {
			t.Fatal("cancellation started a third attempt")
		}
		if first.accepts.Load() != 1 || second.accepts.Load() != 1 {
			t.Fatalf("attempts %d and %d, want exactly one each", first.accepts.Load(), second.accepts.Load())
		}
	})
}

func testReadGzipBytes(t *testing.T, payload string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := io.WriteString(zw, payload); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// readGzipResponse writes the exact gzip bytes with the declared framed
// length; when declared exceeds the bytes, it closes the connection during
// transfer.
func readGzipResponse(w http.ResponseWriter, body []byte, declared int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Encoding", "gzip")
	w.Header().Set("Content-Length", strconv.Itoa(declared))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
	if declared > len(body) {
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		if hj, ok := w.(http.Hijacker); ok {
			conn, buf, err := hj.Hijack()
			if err == nil {
				_ = buf
				_ = conn.Close()
			}
		}
	}
}

func TestFetchGzipBodyOutcomes(t *testing.T) {
	validPayload := `<!doctype html><html><body><p>Valid gzip payload.</p></body></html>`
	alternatePayload := `<!doctype html><html><body><p>Alternate gzip payload.</p></body></html>`
	valid := testReadGzipBytes(t, validPayload)
	alternate := testReadGzipBytes(t, alternatePayload)
	truncated := append([]byte(nil), valid[:len(valid)-4]...)
	corrupt := append([]byte(nil), valid...)
	corrupt[len(corrupt)-8] ^= 0xff
	malformed := []byte("this is a fully delivered malformed gzip header long enough for gzip.ErrHeader")
	type reply struct {
		body     []byte
		declared int
	}
	type gcase struct {
		name     string
		replies  []reply
		wantBody string
		wantCode string
		poolOnly bool
	}
	cases := []gcase{
		{name: "valid control", replies: []reply{{valid, len(valid)}}, wantBody: validPayload},
		{name: "malformed gzip header", replies: []reply{{malformed, len(malformed)}}, wantCode: "invalid_response"},
		{name: "corrupted gzip checksum", replies: []reply{{corrupt, len(corrupt)}}, wantCode: "invalid_response"},
		{name: "complete gzip missing trailer", replies: []reply{{truncated, len(truncated)}, {alternate, len(alternate)}}},
		{name: "gzip four-byte wire shortfall", replies: []reply{{truncated, len(truncated) + 4}, {alternate, len(alternate)}}, wantBody: alternatePayload, poolOnly: true},
	}
	routes := []struct {
		name    string
		proxies int
	}{
		{name: "direct"},
		{name: "single SOCKS", proxies: 1},
		{name: "two-entry SOCKS", proxies: 2},
	}
	for _, route := range routes {
		for _, tc := range cases {
			if tc.poolOnly && route.proxies != 2 {
				continue
			}
			t.Run(route.name+"/"+tc.name, func(t *testing.T) {
				var mu sync.Mutex
				calls := 0
				acceptEnc := make([]string, 0, 2)
				origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					mu.Lock()
					n := calls
					calls++
					acceptEnc = append(acceptEnc, r.Header.Get("Accept-Encoding"))
					mu.Unlock()
					reply := tc.replies[len(tc.replies)-1]
					if n < len(tc.replies) {
						reply = tc.replies[n]
					}
					readGzipResponse(w, reply.body, reply.declared)
				}))
				defer origin.Close()
				_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
				target := origin.URL + "/x"
				var first, second *testSOCKS
				var proxied []string
				if route.proxies > 0 {
					first = newTestSOCKS(t, "tunnel", port)
					proxied = append(proxied, first.endpoint)
				}
				if route.proxies > 1 {
					second = newTestSOCKS(t, "tunnel", port)
					proxied = append(proxied, second.endpoint)
				}
				endpoints := []string{""}
				var f *read.Fetcher
				var err error
				if len(proxied) == 0 {
					f, err = read.NewFetcher(true, target)
				} else {
					endpoints = proxied
					f, err = read.NewFetcherWithProxy(true, proxied, target)
				}
				if err != nil {
					t.Fatal(err)
				}
				fr, ferr := f.Fetch(context.Background(), target)
				mu.Lock()
				gotCalls := calls
				gotAcceptEnc := append([]string(nil), acceptEnc...)
				mu.Unlock()
				wantProxy, wantRotations, wantCalls, wantSecond := 0, 0, 1, 0
				wantFirst := 0
				if route.proxies > 0 {
					wantFirst = 1
				}
				wantCode := tc.wantCode
				if tc.wantBody != "" {
					wantCode = ""
				}
				if tc.name == "complete gzip missing trailer" {
					wantCode = read.CodeUnreachable
					if route.proxies == 2 {
						wantCode = "invalid_response"
					}
				}
				if tc.name == "gzip four-byte wire shortfall" {
					wantProxy, wantRotations, wantCalls, wantSecond = 1, 1, 2, 1
				}
				if wantCode == "" {
					if ferr != nil || fr == nil || string(fr.Body) != tc.wantBody {
						t.Fatalf("result %#v with error %v, want body %q", fr, ferr, tc.wantBody)
					}
				} else {
					if ferr == nil {
						t.Fatalf("expected %s, got success body %q via %q", wantCode, fr.Body, fr.ProxyURL)
					}
					rerr := fetchErr(t, ferr)
					if rerr.Code != wantCode {
						t.Fatalf("code %q, want %q (message %q)", rerr.Code, wantCode, rerr.Message)
					}
					if tc.name == "complete gzip missing trailer" && route.proxies != 2 {
						want := "reading " + target + ": the response body could not be read"
						if rerr.Message != want {
							t.Fatalf("transparent missing trailer message %q, want exact generic %q", rerr.Message, want)
						}
					} else {
						wantFailureMessage(t, tc.name, rerr.Message, target, []string{"EOF"}, "gzip", "decod", "malform", "corrupt", "invalid")
					}
				}
				if fr == nil || fr.ProxyURL != endpoints[wantProxy] || fr.Rotations != wantRotations {
					t.Fatalf("route metadata %#v, want %q with %d rotations", fr, endpoints[wantProxy], wantRotations)
				}
				if gotCalls != wantCalls {
					t.Fatalf("origin calls %d, want %d", gotCalls, wantCalls)
				}
				firstConnects, secondConnects := 0, 0
				if first != nil {
					firstConnects = len(first.connects())
				}
				if second != nil {
					secondConnects = len(second.connects())
				}
				if firstConnects != wantFirst || secondConnects != wantSecond {
					t.Fatalf("endpoint connections %d/%d, want %d/%d", firstConnects, secondConnects, wantFirst, wantSecond)
				}
				if route.proxies == 2 && wantCode == "invalid_response" && second.accepts.Load() != 0 {
					t.Fatalf("confirmed corruption contacted alternate %d times", second.accepts.Load())
				}
				for _, got := range gotAcceptEnc {
					if got != "gzip" {
						t.Fatalf("Accept-Encoding %q, want Go's gzip", got)
					}
				}
			})
		}
	}
}

func TestFetchCompressedTooLarge(t *testing.T) {
	var calls atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		zw := gzip.NewWriter(w)
		_, _ = io.CopyN(zw, zeroReader{}, readBodyCap+1)
		_ = zw.Close()
	}))
	defer origin.Close()
	_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
	first := newTestSOCKS(t, "tunnel", port)
	second := newTestSOCKS(t, "tunnel", port)
	f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, origin.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, ferr := f.Fetch(context.Background(), origin.URL)
	rerr := fetchErr(t, ferr)
	if rerr.Code != read.CodeTooLarge {
		t.Fatalf("want too_large, got %v", ferr)
	}
	if calls.Load() != 1 || second.accepts.Load() != 0 {
		t.Fatalf("a compressed oversized body rotated: %d origin calls, %d second accepts", calls.Load(), second.accepts.Load())
	}
	if got := len(first.connects()); got != 1 {
		t.Fatalf("first endpoint connections %d, want 1", got)
	}
}

func TestFetchTerminalStatusPrecedesFailingBody(t *testing.T) {
	good := `<!doctype html><html><body><p>Status alternate payload.</p></body></html>`

	t.Run("success through alternate", func(t *testing.T) {
		var mu sync.Mutex
		calls := 0
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			mu.Lock()
			n := calls
			calls++
			mu.Unlock()
			if n == 0 {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Content-Encoding", "gzip")
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = io.WriteString(w, "this is not gzip data")
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, good)
		}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		first := newTestSOCKS(t, "tunnel", port)
		second := newTestSOCKS(t, "tunnel", port)
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, origin.URL)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), origin.URL)
		if ferr != nil {
			t.Fatalf("status rotation did not recover: %v", ferr)
		}
		if string(fr.Body) != good || fr.ProxyURL != second.endpoint || fr.Rotations != 1 {
			t.Fatalf("got body %q via %q with %d rotations, want the alternate payload via the second endpoint with 1", fr.Body, fr.ProxyURL, fr.Rotations)
		}
		if calls != 2 || len(first.connects()) != 1 || len(second.connects()) != 1 {
			t.Fatalf("origin calls %d, tunnels %v and %v; want one failed GET and one retry", calls, first.connects(), second.connects())
		}
	})

	t.Run("exhaustion reports last status not body", func(t *testing.T) {
		var mu sync.Mutex
		calls := 0
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			mu.Lock()
			n := calls
			calls++
			mu.Unlock()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Content-Encoding", "gzip")
			if n == 0 {
				w.WriteHeader(http.StatusServiceUnavailable)
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
			_, _ = io.WriteString(w, "this is not gzip data")
		}))
		defer origin.Close()
		_, port, _ := net.SplitHostPort(origin.Listener.Addr().String())
		first := newTestSOCKS(t, "tunnel", port)
		second := newTestSOCKS(t, "tunnel", port)
		target := origin.URL + "/status"
		f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, target)
		if err != nil {
			t.Fatal(err)
		}
		fr, ferr := f.Fetch(context.Background(), target)
		rerr := fetchErr(t, ferr)
		if rerr.Code != read.CodeHTTPError || rerr.Status != http.StatusNotFound {
			t.Fatalf("want the last attempt's http_error 404, got %v", ferr)
		}
		if rerr.Message != target+": status 404" {
			t.Fatalf("message %q, want the last status %q", rerr.Message, target+": status 404")
		}
		if fr == nil || fr.ProxyURL != second.endpoint || fr.Rotations != 1 {
			t.Fatalf("failure metadata %#v, want the second endpoint with 1 rotation", fr)
		}
		mu.Lock()
		gotCalls := calls
		mu.Unlock()
		if gotCalls != 2 || len(first.connects()) != 1 || len(second.connects()) != 1 {
			t.Fatalf("origin calls %d, tunnels %v and %v; want one attempt each", gotCalls, first.connects(), second.connects())
		}
	})
}

// A failed /second hop on the first endpoint must rotate before any
// same-endpoint replay. The origin closes before headers on /second even
// when a candidate dials a fresh connection, and a second /second on that
// endpoint is trapped with a recognisable payload. Successful hops do not
// pin tunnel counts.
func TestFetchPoolDoesNotReplayFailedHop(t *testing.T) {
	const namedPort = "48231"
	const (
		firstPayload      = `<!doctype html><html><body><p>First payload.</p></body></html>`
		secondPayload     = `<!doctype html><html><body><p>Second payload from alternate.</p></body></html>`
		laterPayload      = `<!doctype html><html><body><p>Later payload from alternate.</p></body></html>`
		trappedPayload    = `<!doctype html><html><body><p>Trapped same-endpoint replay.</p></body></html>`
		firstLaterPayload = `<!doctype html><html><body><p>Later payload from first endpoint.</p></body></html>`
	)

	var firstMu sync.Mutex
	var firstPaths []string
	firstOrigin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		firstMu.Lock()
		firstPaths = append(firstPaths, r.URL.Path)
		n := 0
		for _, p := range firstPaths {
			if p == "/second" {
				n++
			}
		}
		firstMu.Unlock()
		switch r.URL.Path {
		case "/first":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, firstPayload)
		case "/second":
			if n == 1 {
				panic(http.ErrAbortHandler)
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, trappedPayload)
		case "/later":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, firstLaterPayload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer firstOrigin.Close()

	var secondMu sync.Mutex
	var secondPaths []string
	secondOrigin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secondMu.Lock()
		secondPaths = append(secondPaths, r.URL.Path)
		secondMu.Unlock()
		switch r.URL.Path {
		case "/second":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, secondPayload)
		case "/later":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, laterPayload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer secondOrigin.Close()

	_, firstPort, _ := net.SplitHostPort(firstOrigin.Listener.Addr().String())
	_, secondPort, _ := net.SplitHostPort(secondOrigin.Listener.Addr().String())
	first := newTestSOCKS(t, "tunnel", namedPort+"="+firstPort)
	second := newTestSOCKS(t, "tunnel", namedPort+"="+secondPort)
	base := "http://127.0.0.1:" + namedPort
	f, err := read.NewFetcherWithProxy(true, []string{first.endpoint, second.endpoint}, base+"/first", base+"/second", base+"/later")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	frFirst, errFirst := f.Fetch(ctx, base+"/first")
	frSecond, errSecond := f.Fetch(ctx, base+"/second")
	frLater, errLater := f.Fetch(ctx, base+"/later")

	firstMu.Lock()
	gotFirstPaths := append([]string(nil), firstPaths...)
	firstMu.Unlock()
	secondMu.Lock()
	gotSecondPaths := append([]string(nil), secondPaths...)
	secondMu.Unlock()

	if errFirst != nil || frFirst == nil || string(frFirst.Body) != firstPayload || frFirst.ProxyURL != first.endpoint || frFirst.Rotations != 0 {
		t.Fatalf("first URL: err %v, metadata %#v; want the first endpoint with 0 rotations (paths first=%v second=%v)", errFirst, frFirst, gotFirstPaths, gotSecondPaths)
	}
	if errSecond != nil || frSecond == nil {
		t.Fatalf("second URL did not recover through the alternate: %v (paths first=%v second=%v)", errSecond, gotFirstPaths, gotSecondPaths)
	}
	if string(frSecond.Body) != secondPayload || frSecond.ProxyURL != second.endpoint || frSecond.Rotations != 1 {
		t.Fatalf("second URL: got body %q via %q with %d rotations; want the alternate payload via the alternate spelling with 1 rotation (paths first=%v second=%v)", frSecond.Body, frSecond.ProxyURL, frSecond.Rotations, gotFirstPaths, gotSecondPaths)
	}
	if errLater != nil || frLater == nil || string(frLater.Body) != laterPayload || frLater.ProxyURL != second.endpoint || frLater.Rotations != 0 {
		t.Fatalf("later URL: err %v, metadata %#v; want the alternate endpoint with 0 rotations (paths first=%v second=%v)", errLater, frLater, gotFirstPaths, gotSecondPaths)
	}
	if !slices.Equal(gotFirstPaths, []string{"/first", "/second"}) {
		t.Fatalf("first endpoint paths %v, want [/first /second] exactly once each: a failed /second must not be replayed on the same endpoint (alternate paths %v)", gotFirstPaths, gotSecondPaths)
	}
	if !slices.Equal(gotSecondPaths, []string{"/second", "/later"}) {
		t.Fatalf("alternate endpoint paths %v, want [/second /later] (first paths %v)", gotSecondPaths, gotFirstPaths)
	}
}

func testReadTLSFixtureCertFor(t *testing.T, dnsNames ...string) (tls.Certificate, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	var ips []net.IP
	for _, name := range dnsNames {
		if ip := net.ParseIP(name); ip != nil {
			ips = append(ips, ip)
		} else {
			names = append(names, name)
		}
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		DNSNames:              names,
		IPAddresses:           ips,
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}
	root := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return cert, root
}

func testReadTLSFixtureCert(t *testing.T) (tls.Certificate, []byte) {
	t.Helper()
	return testReadTLSFixtureCertFor(t, "localhost")
}

type fetchHTTP2ChildOutcome struct {
	FinalURL     string `json:"final_url"`
	Status       int    `json:"status"`
	ContentType  string `json:"content_type"`
	Body         string `json:"body"`
	ProxyURL     string `json:"proxy_url"`
	Rotations    int    `json:"rotations"`
	ErrorCode    string `json:"error_code"`
	ErrorStatus  int    `json:"error_status"`
	ErrorMessage string `json:"error_message"`
}

func TestFetchProxyHTTP2Child(t *testing.T) {
	if os.Getenv("BLIP_TEST_READ_H2_CHILD") != "1" {
		return
	}
	target := os.Getenv("BLIP_TEST_READ_H2_TARGET")
	first := os.Getenv("BLIP_TEST_READ_H2_FIRST")
	second := os.Getenv("BLIP_TEST_READ_H2_SECOND")
	f, err := read.NewFetcherWithProxy(true, []string{first, second}, target)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fr, ferr := f.Fetch(context.Background(), target)
	out := fetchHTTP2ChildOutcome{}
	if fr != nil {
		out.FinalURL = fr.FinalURL
		out.Status = fr.Status
		out.ContentType = fr.ContentType
		out.Body = string(fr.Body)
		out.ProxyURL = fr.ProxyURL
		out.Rotations = fr.Rotations
	}
	if ferr != nil {
		var rerr *read.Error
		if errors.As(ferr, &rerr) {
			out.ErrorCode = rerr.Code
			out.ErrorStatus = rerr.Status
			out.ErrorMessage = rerr.Message
		} else {
			out.ErrorCode = "other"
			out.ErrorMessage = ferr.Error()
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(0)
}

const trappedHTTP2Replay = `<!doctype html><html><body><p>Trapped HTTP/2 same-route replay.</p></body></html>`

func TestFetchProxyHTTP2NoSameRouteReplay(t *testing.T) {
	cert, rootPEM := testReadTLSFixtureCert(t)
	rootFile := filepath.Join(t.TempDir(), "root.pem")
	if err := os.WriteFile(rootFile, rootPEM, 0600); err != nil {
		t.Fatal(err)
	}
	emptyRootsDir := t.TempDir()

	listener, err := tls.Listen("tcp4", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{http2.NextProtoTLS},
	})
	if err != nil {
		t.Fatal(err)
	}
	originCtx, stopOrigin := context.WithCancel(context.Background())
	var streams atomic.Int32
	var observedMu sync.Mutex
	var observedProtos []string
	var observedSNIs []string
	var connMu sync.Mutex
	conns := make(map[net.Conn]bool)
	var acceptWG, serveWG sync.WaitGroup
	acceptWG.Add(1)
	go func() {
		defer acceptWG.Done()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			connMu.Lock()
			conns[conn] = true
			connMu.Unlock()
			serveWG.Add(1)
			go func(conn net.Conn) {
				defer serveWG.Done()
				defer func() {
					conn.Close()
					connMu.Lock()
					delete(conns, conn)
					connMu.Unlock()
				}()
				stop := context.AfterFunc(originCtx, func() { conn.Close() })
				defer stop()
				_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
				preface := make([]byte, len(http2.ClientPreface))
				if _, err := io.ReadFull(conn, preface); err != nil || string(preface) != http2.ClientPreface {
					return
				}
				if tc, ok := conn.(*tls.Conn); ok {
					state := tc.ConnectionState()
					observedMu.Lock()
					observedProtos = append(observedProtos, state.NegotiatedProtocol)
					observedSNIs = append(observedSNIs, state.ServerName)
					observedMu.Unlock()
				}
				fr := http2.NewFramer(conn, conn)
				if fr.WriteSettings() != nil {
					return
				}
				for {
					frame, err := fr.ReadFrame()
					if err != nil {
						return
					}
					switch f := frame.(type) {
					case *http2.SettingsFrame:
						if !f.IsAck() && fr.WriteSettingsAck() != nil {
							return
						}
					case *http2.PingFrame:
						if !f.IsAck() && fr.WritePing(true, f.Data) != nil {
							return
						}
					case *http2.HeadersFrame:
						if streams.Add(1) == 1 {
							if fr.WriteRSTStream(f.StreamID, http2.ErrCodeRefusedStream) != nil {
								return
							}
							continue
						}
						// A same-route replay is trapped with a recognisable
						// successful response on this endpoint.
						var block bytes.Buffer
						enc := hpack.NewEncoder(&block)
						for _, field := range []hpack.HeaderField{
							{Name: ":status", Value: "200"},
							{Name: "content-type", Value: "text/html; charset=utf-8"},
							{Name: "content-length", Value: strconv.Itoa(len(trappedHTTP2Replay))},
						} {
							if err := enc.WriteField(field); err != nil {
								return
							}
						}
						if fr.WriteHeaders(http2.HeadersFrameParam{
							StreamID:      f.StreamID,
							BlockFragment: block.Bytes(),
							EndHeaders:    true,
							EndStream:     false,
						}) != nil {
							return
						}
						if fr.WriteData(f.StreamID, true, []byte(trappedHTTP2Replay)) != nil {
							return
						}
					}
				}
			}(conn)
		}
	}()
	t.Cleanup(func() {
		stopOrigin()
		listener.Close()
		acceptWG.Wait()
		connMu.Lock()
		for conn := range conns {
			conn.Close()
		}
		connMu.Unlock()
		serveWG.Wait()
	})
	_, firstPort, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	const healthyBody = `<!doctype html><html><body><p>Healthy HTTP/2 alternate.</p></body></html>`
	var altMu sync.Mutex
	var altPaths []string
	var altProto, altHost, altSNI string
	alternate := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		altMu.Lock()
		altPaths = append(altPaths, r.URL.Path)
		altProto = r.Proto
		altHost = r.Host
		if r.TLS != nil {
			altSNI = r.TLS.ServerName
		}
		altMu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, healthyBody)
	}))
	alternate.EnableHTTP2 = true
	alternate.TLS = &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{"h2", "http/1.1"},
	}
	alternate.StartTLS()
	defer alternate.Close()
	_, altPort, err := net.SplitHostPort(alternate.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	const namedPort = "48232"
	first := newTestSOCKS(t, "tunnel", namedPort+"="+firstPort)
	second := newTestSOCKS(t, "tunnel", namedPort+"="+altPort)
	target := "https://localhost:" + namedPort + "/x"

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFetchProxyHTTP2Child$")
	cmd.Env = append(os.Environ(),
		"BLIP_TEST_READ_H2_CHILD=1",
		"BLIP_TEST_READ_H2_TARGET="+target,
		"BLIP_TEST_READ_H2_FIRST="+first.endpoint,
		"BLIP_TEST_READ_H2_SECOND="+second.endpoint,
		"SSL_CERT_FILE="+rootFile,
		"SSL_CERT_DIR="+emptyRootsDir,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("HTTP/2 child failed: %v; stderr %q; stdout %q", err, stderr.String(), string(out))
	}
	if stderr.Len() != 0 {
		t.Fatalf("HTTP/2 child stderr %q, want empty", stderr.String())
	}
	var got fetchHTTP2ChildOutcome
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("decode child output %q: %v", string(out), err)
	}
	if got.ErrorCode != "" || got.ErrorMessage != "" {
		t.Fatalf("child fetch failed: code %q status %d message %q (first endpoint streams %d)", got.ErrorCode, got.ErrorStatus, got.ErrorMessage, streams.Load())
	}
	gotStreams := streams.Load()
	if got.Body == trappedHTTP2Replay {
		t.Fatalf("read replayed the refused stream on the first endpoint and accepted its trapped HTTP/2 response after %d first-endpoint streams: %#v", gotStreams, got)
	}
	if got.FinalURL != target || got.Status != http.StatusOK || got.Body != healthyBody {
		t.Fatalf("child result %#v after %d first-endpoint streams, want the healthy alternate payload over HTTP/2", got, gotStreams)
	}
	if got.ProxyURL != second.endpoint || got.Rotations != 1 {
		t.Fatalf("child route %q with %d rotations after %d first-endpoint streams, want the HTTP/2 alternate %q with 1", got.ProxyURL, got.Rotations, gotStreams, second.endpoint)
	}
	if gotStreams != 1 {
		t.Fatalf("first HTTP/2 endpoint saw %d request streams, want exactly 1: a before-header REFUSED_STREAM must rotate without replay on the same route", gotStreams)
	}
	observedMu.Lock()
	protos := append([]string(nil), observedProtos...)
	snis := append([]string(nil), observedSNIs...)
	observedMu.Unlock()
	if len(protos) == 0 {
		t.Fatal("first endpoint observed no TLS handshake")
	}
	for _, proto := range protos {
		if proto != http2.NextProtoTLS {
			t.Fatalf("first endpoint negotiated %q, want h2", proto)
		}
	}
	for _, sni := range snis {
		if sni != "localhost" {
			t.Fatalf("first endpoint SNI %q, want localhost", sni)
		}
	}
	altMu.Lock()
	gotAltPaths := append([]string(nil), altPaths...)
	gotAltProto, gotAltHost, gotAltSNI := altProto, altHost, altSNI
	altMu.Unlock()
	if !slices.Equal(gotAltPaths, []string{"/x"}) {
		t.Fatalf("alternate endpoint paths %v, want [/x]", gotAltPaths)
	}
	if gotAltProto != "HTTP/2.0" {
		t.Fatalf("alternate negotiated protocol %q, want HTTP/2.0", gotAltProto)
	}
	if gotAltHost != "localhost:"+namedPort {
		t.Fatalf("alternate Host %q, want localhost:%s", gotAltHost, namedPort)
	}
	if gotAltSNI != "localhost" {
		t.Fatalf("alternate TLS SNI %q, want localhost", gotAltSNI)
	}
}

func TestFetchIDNChild(t *testing.T) {
	if os.Getenv("BLIP_TEST_READ_IDN_CHILD") != "1" {
		return
	}
	target := os.Getenv("BLIP_TEST_READ_IDN_TARGET")
	first := os.Getenv("BLIP_TEST_READ_IDN_FIRST")
	second := os.Getenv("BLIP_TEST_READ_IDN_SECOND")
	route := make([]string, 0, 2)
	if first != "" {
		route = append(route, first)
	}
	if second != "" {
		route = append(route, second)
	}
	if dnsAddr := os.Getenv("BLIP_TEST_READ_IDN_DNS"); dnsAddr != "" {
		net.DefaultResolver = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "udp", dnsAddr)
			},
		}
	}
	var f *read.Fetcher
	var err error
	if len(route) == 0 {
		f, err = read.NewFetcher(true, target)
	} else {
		f, err = read.NewFetcherWithProxy(true, route, target)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fr, ferr := f.Fetch(context.Background(), target)
	out := fetchHTTP2ChildOutcome{}
	if fr != nil {
		out.FinalURL = fr.FinalURL
		out.Status = fr.Status
		out.ContentType = fr.ContentType
		out.Body = string(fr.Body)
		out.ProxyURL = fr.ProxyURL
		out.Rotations = fr.Rotations
	}
	if ferr != nil {
		var rerr *read.Error
		if errors.As(ferr, &rerr) {
			out.ErrorCode = rerr.Code
			out.ErrorStatus = rerr.Status
			out.ErrorMessage = rerr.Message
		} else {
			out.ErrorCode = "other"
			out.ErrorMessage = ferr.Error()
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(0)
}

func runReadIDNChild(t *testing.T, target, dnsAddr, first, second string, extraEnv ...string) fetchHTTP2ChildOutcome {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFetchIDNChild$")
	cmd.Env = append(os.Environ(),
		"BLIP_TEST_READ_IDN_CHILD=1",
		"BLIP_TEST_READ_IDN_TARGET="+target,
		"BLIP_TEST_READ_IDN_FIRST="+first,
		"BLIP_TEST_READ_IDN_SECOND="+second,
		"BLIP_TEST_READ_IDN_DNS="+dnsAddr,
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("read child failed: %v; stderr %q; stdout %q", err, stderr.String(), string(out))
	}
	if stderr.Len() != 0 {
		t.Fatalf("read child stderr %q, want empty", stderr.String())
	}
	var got fetchHTTP2ChildOutcome
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("decode child output %q: %v", string(out), err)
	}
	return got
}

// assertNumericLoopbackTarget pins one checked numeric SOCKS CONNECT target:
// the testSOCKS fixture only records numeric ATYP requests, and the address must
// be loopback localhost at the named target port.
func assertNumericLoopbackTarget(t *testing.T, where string, targets []string, wantPort string) {
	t.Helper()
	if len(targets) != 1 {
		t.Fatalf("%s: SOCKS CONNECT targets %v, want exactly one checked numeric target", where, targets)
	}
	host, port, err := net.SplitHostPort(targets[0])
	if err != nil {
		t.Fatalf("%s: SOCKS CONNECT target %q is not host:port: %v", where, targets[0], err)
	}
	ip := net.ParseIP(host)
	if ip == nil {
		t.Fatalf("%s: SOCKS CONNECT target %q is not numeric; the Unicode host must be normalized before the checked target", where, targets[0])
	}
	if !ip.IsLoopback() {
		t.Fatalf("%s: SOCKS CONNECT target %q is not loopback localhost", where, targets[0])
	}
	if port != wantPort {
		t.Fatalf("%s: SOCKS CONNECT target port %q, want %q", where, port, wantPort)
	}
}

// newTestDNSServer is the synthetic A-label-only resolver fixture: it
// answers A for the listed names with loopback and returns NXDOMAIN for
// everything else. The read child points net.DefaultResolver's dialer at
// this local UDP listener, so no platform resolver configuration or
// external DNS is used.
func newTestDNSServer(t *testing.T, hosts map[string]net.IP) string {
	t.Helper()
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	go func() {
		buf := make([]byte, 2048)
		for {
			n, addr, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			var query dnsmessage.Message
			if err := query.Unpack(buf[:n]); err != nil {
				continue
			}
			resp := dnsmessage.Message{
				Header: dnsmessage.Header{
					ID:                 query.Header.ID,
					Response:           true,
					Authoritative:      true,
					RecursionDesired:   query.Header.RecursionDesired,
					RecursionAvailable: true,
				},
				Questions: query.Questions,
			}
			known := true
			for _, q := range query.Questions {
				name := strings.TrimSuffix(strings.ToLower(q.Name.String()), ".")
				ip, ok := hosts[name]
				if !ok {
					known = false
					break
				}
				if q.Type != dnsmessage.TypeA {
					// Known A-label, no AAAA answer: leave NOERROR empty.
					continue
				}
				ip4 := ip.To4()
				if ip4 == nil {
					continue
				}
				var a [4]byte
				copy(a[:], ip4)
				resp.Answers = append(resp.Answers, dnsmessage.Resource{
					Header: dnsmessage.ResourceHeader{
						Name:  q.Name,
						Type:  dnsmessage.TypeA,
						Class: dnsmessage.ClassINET,
						TTL:   60,
					},
					Body: &dnsmessage.AResource{A: a},
				})
			}
			if !known {
				resp.Header.RCode = dnsmessage.RCodeNameError
			}
			out, err := resp.Pack()
			if err != nil {
				continue
			}
			_, _ = pc.WriteTo(out, addr)
		}
	}()
	return pc.LocalAddr().String()
}

// The pooled read path must preserve net/http's IDNA authority handling:
// a Unicode URL host succeeds on the single-proxy client path and must also
// succeed through a pool with an alternate. The synthetic resolver answers
// only the A-label, and the origin cert names only the A-label, so the request
// must arrive over verified TLS/HTTP/2 with ASCII Host and SNI, a numeric
// loopback CONNECT target, and no alternate contact or rotation.
func TestFetchPoolPreservesIDNAAuthority(t *testing.T) {
	const (
		namedPort  = "48233"
		targetPath = "/idna"
		aLabel     = "xn--caf-dma.example"
		expected   = `<!doctype html><html><body><p>IDNA local authority payload.</p></body></html>`
	)
	target := "https://café.example:" + namedPort + targetPath

	for _, tc := range []struct {
		name   string
		pooled bool
	}{
		{name: "single proxy control"},
		{name: "pool with alternate", pooled: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dnsAddr := newTestDNSServer(t, map[string]net.IP{aLabel: net.IPv4(127, 0, 0, 1)})
			cert, rootPEM := testReadTLSFixtureCertFor(t, aLabel)
			rootFile := filepath.Join(t.TempDir(), "root.pem")
			if err := os.WriteFile(rootFile, rootPEM, 0600); err != nil {
				t.Fatal(err)
			}
			emptyRootsDir := t.TempDir()

			type seenRequest struct {
				method, path, proto, host, sni string
				header                         http.Header
			}
			var mu sync.Mutex
			var seen []seenRequest
			origin := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				sni := ""
				if r.TLS != nil {
					sni = r.TLS.ServerName
				}
				mu.Lock()
				seen = append(seen, seenRequest{
					method: r.Method,
					path:   r.URL.Path,
					proto:  r.Proto,
					host:   r.Host,
					sni:    sni,
					header: r.Header.Clone(),
				})
				mu.Unlock()
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = io.WriteString(w, expected)
			}))
			origin.EnableHTTP2 = true
			origin.TLS = &tls.Config{
				Certificates: []tls.Certificate{cert},
				NextProtos:   []string{"h2", "http/1.1"},
			}
			origin.StartTLS()
			defer origin.Close()
			_, originPort, err := net.SplitHostPort(origin.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}

			first := newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
			route := []string{first.endpoint}
			var second *testSOCKS
			secondEndpoint := ""
			if tc.pooled {
				second = newTestSOCKS(t, "tunnel", namedPort+"="+originPort)
				route = append(route, second.endpoint)
				secondEndpoint = second.endpoint
			}

			got := runReadIDNChild(t, target, dnsAddr, first.endpoint, secondEndpoint,
				"SSL_CERT_FILE="+rootFile,
				"SSL_CERT_DIR="+emptyRootsDir,
			)

			mu.Lock()
			observed := append([]seenRequest(nil), seen...)
			mu.Unlock()
			firstAccepts := first.accepts.Load()
			firstTargets := first.connects()
			secondAccepts := int32(0)
			var secondTargets []string
			if second != nil {
				secondAccepts = second.accepts.Load()
				secondTargets = second.connects()
			}
			if got.ErrorCode != "" || got.ErrorMessage != "" {
				t.Fatalf("%s of Unicode host %q failed (%s: %s), origin requests %d, first proxy accepts %d targets %v, alternate accepts %d targets %v; want HTTP/2 success via the IDNA-normalized A-label authority %q with no alternate contact", tc.name, target, got.ErrorCode, got.ErrorMessage, len(observed), firstAccepts, firstTargets, secondAccepts, secondTargets, aLabel)
			}
			if got.Status != http.StatusOK || got.Body != expected {
				t.Fatalf("%s result status %d body %q, want 200 and %q", tc.name, got.Status, got.Body, expected)
			}
			if got.ProxyURL != first.endpoint || got.Rotations != 0 {
				t.Fatalf("%s route %q with %d rotations, want %q with 0", tc.name, got.ProxyURL, got.Rotations, first.endpoint)
			}

			if len(observed) != 1 {
				t.Fatalf("%s origin requests %d, want 1", tc.name, len(observed))
			}
			req := observed[0]
			if req.method != http.MethodGet || req.path != targetPath {
				t.Fatalf("%s request %s %s, want GET %s", tc.name, req.method, req.path, targetPath)
			}
			if req.proto != "HTTP/2.0" {
				t.Fatalf("%s negotiated protocol %q, want HTTP/2.0 over verified TLS", tc.name, req.proto)
			}
			if req.host != aLabel+":"+namedPort {
				t.Fatalf("%s Host %q, want %s:%s", tc.name, req.host, aLabel, namedPort)
			}
			if req.sni != aLabel {
				t.Fatalf("%s TLS SNI %q, want %s", tc.name, req.sni, aLabel)
			}
			assertReadHeaders(t, tc.name+" request", req.header, "")

			if firstAccepts != 1 {
				t.Fatalf("%s first proxy accepts %d, want 1", tc.name, firstAccepts)
			}
			assertNumericLoopbackTarget(t, tc.name, firstTargets, namedPort)
			if second != nil {
				if secondAccepts != 0 || len(secondTargets) != 0 {
					t.Fatalf("%s alternate proxy accepts %d targets %v, want no alternate contact", tc.name, secondAccepts, secondTargets)
				}
			}
		})
	}
}
