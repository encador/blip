package search

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/http2"
)

// wantChallengeReason is the fixed diagnostic for a structural challenge in an
// HTTP 200 body (DESIGN §6).
const wantChallengeReason = "DuckDuckGo Lite returned a challenge page"

// wantChromeHeaders is the measured navigation profile search must send
// (DESIGN §11). It is duplicated here because the header set is the wire
// contract, not an implementation detail.
var wantChromeHeaders = map[string]string{
	"User-Agent":                "Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36",
	"Accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
	"Accept-Language":           "en-US,en;q=0.9",
	"Sec-Fetch-Dest":            "document",
	"Sec-Fetch-Mode":            "navigate",
	"Sec-Fetch-Site":            "none",
	"Sec-Fetch-User":            "?1",
	"Upgrade-Insecure-Requests": "1",
}

// testWireRequest is one request the local TLS server received.
type testWireRequest struct {
	Method     string
	Path       string
	RawQuery   string
	Host       string
	SNI        string
	ProtoMajor int
	Header     http.Header
}

type testWireRecorder struct {
	mu   sync.Mutex
	reqs []testWireRequest
}

func (r *testWireRecorder) wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		sni := ""
		if req.TLS != nil {
			sni = req.TLS.ServerName
		}
		r.mu.Lock()
		r.reqs = append(r.reqs, testWireRequest{
			Method:     req.Method,
			Path:       req.URL.Path,
			RawQuery:   req.URL.RawQuery,
			Host:       req.Host,
			SNI:        sni,
			ProtoMajor: req.ProtoMajor,
			Header:     req.Header.Clone(),
		})
		r.mu.Unlock()
		next(w, req)
	}
}

func (r *testWireRecorder) snapshot() []testWireRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]testWireRequest(nil), r.reqs...)
}

// testCert makes a self-signed server certificate and a root pool that
// trusts it. Names are the DNS names the certificate covers.
func testCert(t *testing.T, names ...string) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate test key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: names[0]},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              names,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create test certificate: %v", err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse test certificate: %v", err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, roots
}

// startTestServer starts a local TLS server with the fixed origin's certificate.
// h2 controls whether the server offers HTTP/2.
func startTestServer(t *testing.T, cert tls.Certificate, h http.HandlerFunc, h2 bool) *httptest.Server {
	t.Helper()
	srv := httptest.NewUnstartedServer(h)
	srv.EnableHTTP2 = h2
	protos := []string{"http/1.1"}
	if h2 {
		protos = []string{"h2", "http/1.1"}
	}
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}, NextProtos: protos}
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv
}

// testTransportFor builds the search transport and maps only the fixed dial
// authority to the local server. The TLS roots are the only other change:
// normal certificate and hostname verification stays on.
func testTransportFor(t *testing.T, srv *httptest.Server, roots *x509.CertPool) *http.Transport {
	t.Helper()
	transport := newDirectTransport()
	if transport == nil {
		t.Fatal("newDirectTransport returned nil")
	}
	if transport.DialTLSContext != nil || transport.DialTLS != nil {
		t.Fatal("test transport has a separate TLS dialer; refusing to risk an external dial")
	}
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != "lite.duckduckgo.com:443" {
			return nil, fmt.Errorf("test: refusing dial to %q", addr)
		}
		var dialer net.Dialer
		return dialer.DialContext(ctx, network, srv.Listener.Addr().String())
	}
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	} else {
		transport.TLSClientConfig = transport.TLSClientConfig.Clone()
	}
	transport.TLSClientConfig.RootCAs = roots
	t.Cleanup(transport.CloseIdleConnections)
	return transport
}

// runTestHandler runs one search against a local TLS server. h2 selects HTTP/2
// on the server; the request still names the fixed production authority.
func runTestHandler(t *testing.T, ctx context.Context, query string, h2 bool, h http.HandlerFunc) (*Envelope, error, []testWireRequest) {
	t.Helper()
	cert, roots := testCert(t, "lite.duckduckgo.com")
	rec := &testWireRecorder{}
	srv := startTestServer(t, cert, rec.wrap(h), h2)
	transport := testTransportFor(t, srv, roots)
	env, err := do(ctx, query, transport)
	return env, err, rec.snapshot()
}

// doTestReply serves one fixed status, header set and body over local HTTP/2.
func doTestReply(t *testing.T, query string, status int, headers map[string]string, body string) (*Envelope, error, []testWireRequest) {
	t.Helper()
	cert, roots := testCert(t, "lite.duckduckgo.com")
	rec := &testWireRecorder{}
	srv := startTestServer(t, cert, rec.wrap(func(w http.ResponseWriter, _ *http.Request) {
		if _, ok := headers["Content-Type"]; !ok {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}
		for name, value := range headers {
			w.Header().Set(name, value)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}), true)
	transport := testTransportFor(t, srv, roots)
	env, err := do(context.Background(), query, transport)
	return env, err, rec.snapshot()
}

func testFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("read testdata/%s: %v", name, err)
	}
	return string(b)
}

// liteRow is one organic Lite result in the observed shape: the
// result-link row, its following snippet row, a display-URL row and a
// separator row. An empty snippet omits the snippet row; unobserved
// display rows must not become results.
func testLiteRow(href, title, snippet string) string {
	row := `<tr><td></td><td><a class="result-link" href="` + html.EscapeString(href) + `">` + title + `</a></td></tr>`
	if snippet != "" {
		row += `<tr><td></td><td class="result-snippet">` + snippet + `</td></tr>`
	}
	row += `<tr><td></td><td><span class="link-text">display.example/path</span></td></tr>`
	row += `<tr><td colspan="2">&nbsp;</td></tr>`
	return row
}

func testLitePage(rows ...string) string {
	return `<!doctype html><html><body><table>` + strings.Join(rows, "") + `</table></body></html>`
}

func testOrganicRow(i int) string {
	return testLiteRow(
		fmt.Sprintf("https://example.com/organic/%02d", i),
		fmt.Sprintf("Organic %02d", i),
		fmt.Sprintf("Snippet %02d", i),
	)
}

func testOrganicResult(i int) Result {
	return Result{
		Title:   fmt.Sprintf("Organic %02d", i),
		URL:     fmt.Sprintf("https://example.com/organic/%02d", i),
		Snippet: fmt.Sprintf("Snippet %02d", i),
	}
}

func checkTestResults(t *testing.T, got, want []Result) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d results, want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Title != want[i].Title ||
			got[i].URL != want[i].URL ||
			got[i].Snippet != want[i].Snippet ||
			got[i].Truncated != want[i].Truncated {
			t.Fatalf("result %d = %#v, want %#v", i, got[i], want[i])
		}
	}
}

func requireTestKind(t *testing.T, err error, kind string) *Error {
	t.Helper()
	if err == nil {
		t.Fatalf("no error, want %q", kind)
	}
	var se *Error
	if !errors.As(err, &se) {
		t.Fatalf("error type %T, want *Error", err)
	}
	if string(se.Kind) != kind {
		t.Fatalf("kind %q, want %q (reason %q)", se.Kind, kind, se.Reason)
	}
	return se
}

func TestDirectWire(t *testing.T) {
	body := testFixture(t, "lite-organic.html")
	cases := []struct {
		name  string
		query string
	}{
		{"plain", "Go net/http package"},
		{"literal punctuation and unicode", `"quoted" café — 100% & more`},
		{"dash among words", "alpha - beta"},
		{"query characters stay literal", "a+b & c=d"},
		{"bang-like text stays literal", "!gh :fr nerdctl"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env, err, reqs := doTestReply(t, tc.query, http.StatusOK, nil, body)
			if err != nil {
				t.Fatalf("do: unexpected error: %v", err)
			}
			if env.Query != tc.query {
				t.Fatalf("query %q, want the submitted text %q", env.Query, tc.query)
			}
			if len(reqs) != 1 {
				t.Fatalf("received %d requests, want exactly 1", len(reqs))
			}
			req := reqs[0]
			if req.Method != http.MethodGet {
				t.Fatalf("method %q, want GET", req.Method)
			}
			if req.Path != "/lite/" {
				t.Fatalf("path %q, want /lite/", req.Path)
			}
			if req.ProtoMajor != 2 {
				t.Fatalf("HTTP/%d, want HTTP/2", req.ProtoMajor)
			}
			if req.Host != "lite.duckduckgo.com" {
				t.Fatalf("Host %q, want lite.duckduckgo.com", req.Host)
			}
			if req.SNI != "lite.duckduckgo.com" {
				t.Fatalf("TLS SNI %q, want lite.duckduckgo.com", req.SNI)
			}
			values, err := url.ParseQuery(req.RawQuery)
			if err != nil {
				t.Fatalf("parse query: %v", err)
			}
			if len(values) != 1 {
				t.Fatalf("query parameters %v, want only q", values)
			}
			if got := values["q"]; len(got) != 1 || got[0] != tc.query {
				t.Fatalf("q = %v, want exactly %q", got, tc.query)
			}
			for name, want := range wantChromeHeaders {
				if got := req.Header.Get(name); got != want {
					t.Fatalf("header %s = %q, want %q", name, got, want)
				}
			}
			if got := req.Header.Get("Accept-Encoding"); got != "gzip" {
				t.Fatalf("Accept-Encoding %q, want Go's gzip", got)
			}
			if got := req.Header.Get("Referer"); got != "" {
				t.Fatalf("Referer %q, want none", got)
			}
			if got := req.Header.Get("Cookie"); got != "" {
				t.Fatalf("Cookie %q, want none", got)
			}
		})
	}
}

func TestGzipResponseIsDecoded(t *testing.T) {
	body := testFixture(t, "lite-organic.html")
	cert, roots := testCert(t, "lite.duckduckgo.com")
	rec := &testWireRecorder{}
	srv := startTestServer(t, cert, rec.wrap(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		zw := gzip.NewWriter(w)
		_, _ = io.WriteString(zw, body)
		_ = zw.Close()
	}), true)
	transport := testTransportFor(t, srv, roots)

	env, err := do(context.Background(), "Go net/http package", transport)
	if err != nil {
		t.Fatalf("do: unexpected error: %v", err)
	}
	checkTestResults(t, env.Results, []Result{
		{Title: "Example HTTP package", URL: "https://docs.example/network/http?lang=en&view=short", Snippet: "Reference for the HTTP client and server."},
		{Title: "Example web guide", URL: "https://tutorial.example/web/guide", Snippet: "A second example covering web requests."},
	})
	reqs := rec.snapshot()
	if len(reqs) != 1 {
		t.Fatalf("received %d requests, want exactly 1", len(reqs))
	}
	if got := reqs[0].Header.Get("Accept-Encoding"); got != "gzip" {
		t.Fatalf("Accept-Encoding %q, want Go's gzip", got)
	}
}

func TestLiteResults(t *testing.T) {
	caps := func(n int) string { return strings.Repeat("é", n) }
	cases := []struct {
		name  string
		query string
		body  string
		want  []Result
	}{
		{
			name:  "measured organic shape",
			query: "Go net/http package",
			body:  testFixture(t, "lite-organic.html"),
			want: []Result{
				{Title: "Example HTTP package", URL: "https://docs.example/network/http?lang=en&view=short", Snippet: "Reference for the HTTP client and server."},
				{Title: "Example web guide", URL: "https://tutorial.example/web/guide", Snippet: "A second example covering web requests."},
			},
		},
		{
			name:  "fewer than ten is not padded",
			query: "three results",
			body:  testLitePage(testOrganicRow(1), testOrganicRow(2), testOrganicRow(3)),
			want:  []Result{testOrganicResult(1), testOrganicResult(2), testOrganicResult(3)},
		},
		{
			name:  "first ten usable in page order",
			query: "twelve results",
			body: testLitePage(
				`<tr><td><a href="https://nav.example/">navigation</a></td></tr>`,
				`<tr><td><a class="result-sponsored" href="https://ads.example/">sponsored</a></td></tr>`,
				testOrganicRow(1),
				testOrganicRow(2),
				`<tr><td><a href="https://nav.example/two">more navigation</a></td></tr>`,
				testOrganicRow(3),
				testLiteRow("http:///missing-host", "Bad hostless", "bad snippet"),
				testOrganicRow(4),
				testOrganicRow(5),
				testOrganicRow(6),
				testOrganicRow(7),
				testOrganicRow(8),
				testOrganicRow(9),
				testOrganicRow(10),
				testOrganicRow(11),
				testOrganicRow(12),
				`<tr><td><form method="post" action="/next"><button>Next page</button></form></td></tr>`,
			),
			want: []Result{
				testOrganicResult(1), testOrganicResult(2), testOrganicResult(3), testOrganicResult(4), testOrganicResult(5),
				testOrganicResult(6), testOrganicResult(7), testOrganicResult(8), testOrganicResult(9), testOrganicResult(10),
			},
		},
		{
			name:  "missing snippet stays empty before another result",
			query: "missing snippet",
			body: testLitePage(
				testLiteRow("https://example.com/without", "Without snippet", ""),
				testLiteRow("https://example.com/with", "With snippet", "Its own snippet"),
			),
			want: []Result{
				{Title: "Without snippet", URL: "https://example.com/without"},
				{Title: "With snippet", URL: "https://example.com/with", Snippet: "Its own snippet"},
			},
		},
		{
			name:  "unusable row snippet does not leak",
			query: "bad snippet",
			body: testLitePage(
				testLiteRow("javascript:alert(1)", "Unusable", "This snippet belongs to the dropped row"),
				testLiteRow("https://example.com/usable", "Usable", ""),
				testOrganicRow(1),
			),
			want: []Result{
				{Title: "Usable", URL: "https://example.com/usable"},
				testOrganicResult(1),
			},
		},
		{
			name:  "allowed wrappers decode locally",
			query: "wrappers",
			body: testLitePage(
				testLiteRow("/l/?uddg="+url.QueryEscape("https://relative.example/path?lang=en&view=short"), "Relative", "relative"),
				testLiteRow("//duckduckgo.com/l/?uddg="+url.QueryEscape("https://scheme.example/"), "Scheme relative", "scheme"),
				testLiteRow("https://duckduckgo.com/l/?uddg="+url.QueryEscape("https://apex.example/"), "Apex", "apex"),
				testLiteRow("https://www.duckduckgo.com/l/?uddg="+url.QueryEscape("https://www.example/"), "WWW", "www"),
				testLiteRow("https://lite.duckduckgo.com/l/?uddg="+url.QueryEscape("https://lite.example/"), "Lite", "lite"),
				testLiteRow("https://direct.example/page?x=1&y=2", "Direct", "direct"),
			),
			want: []Result{
				{Title: "Relative", URL: "https://relative.example/path?lang=en&view=short", Snippet: "relative"},
				{Title: "Scheme relative", URL: "https://scheme.example/", Snippet: "scheme"},
				{Title: "Apex", URL: "https://apex.example/", Snippet: "apex"},
				{Title: "WWW", URL: "https://www.example/", Snippet: "www"},
				{Title: "Lite", URL: "https://lite.example/", Snippet: "lite"},
				{Title: "Direct", URL: "https://direct.example/page?x=1&y=2", Snippet: "direct"},
			},
		},
		{
			name:  "foreign wrapper and lookalike host stay untouched",
			query: "foreign wrapper",
			body: testLitePage(
				testLiteRow("https://example.com/l/?uddg="+url.QueryEscape("https://secret.example/"), "Foreign", "foreign"),
				testLiteRow("https://lite.duckduckgo.com.evil.example/l/?uddg="+url.QueryEscape("https://secret2.example/"), "Lookalike", "lookalike"),
			),
			want: []Result{
				{Title: "Foreign", URL: "https://example.com/l/?uddg=" + url.QueryEscape("https://secret.example/"), Snippet: "foreign"},
				{Title: "Lookalike", URL: "https://lite.duckduckgo.com.evil.example/l/?uddg=" + url.QueryEscape("https://secret2.example/"), Snippet: "lookalike"},
			},
		},
		{
			name:  "nested wrapper is not unwrapped again",
			query: "nested wrapper",
			body:  testLitePage(testLiteRow("/l/?uddg="+url.QueryEscape("https://duckduckgo.com/l/?uddg=https%3A%2F%2Fdestination.example%2F"), "Nested", "")),
			want:  []Result{{Title: "Nested", URL: "https://duckduckgo.com/l/?uddg=https%3A%2F%2Fdestination.example%2F"}},
		},
		{
			name:  "hidden organic row does not produce a result",
			query: "visible row",
			body: testLitePage(
				`<tr hidden><td><a class="result-link" href="https://hidden.example/">Hidden</a></td></tr>`,
				testOrganicRow(1),
			),
			want: []Result{testOrganicResult(1)},
		},
		{
			name:  "invalid destinations are dropped",
			query: "invalid destinations",
			body: testLitePage(
				testLiteRow("http:///missing-host", "Hostless", "hostless"),
				testLiteRow("https://user:pass@example.com/private", "Userinfo", "userinfo"),
				testLiteRow("https://example.com/a b", "Whitespace", "whitespace"),
				testLiteRow("https://example.com/a\tb", "Control", "control"),
				testLiteRow("https://example.com/"+strings.Repeat("a", 4100), "Overlong", "overlong"),
				testLiteRow("ftp://files.example/x", "FTP", "ftp"),
				testLiteRow("//example.com/scheme-relative", "Scheme relative non-wrapper", "scheme"),
				testLiteRow("https://good.example/", "Good", "good"),
			),
			want: []Result{
				{Title: "Good", URL: "https://good.example/", Snippet: "good"},
			},
		},
		{
			name:  "nested text entities unicode and controls",
			query: "sanitising",
			body: testLitePage(
				testLiteRow(
					"https://example.com/text",
					`café — 日本語 <b>A</b>`+"\x1b[31mB\x1b[0m\x07C",
					`5 &lt; 6 &amp;&amp; &amp;lt;literal&amp;gt; <i>tail</i>`,
				),
			),
			want: []Result{{
				Title:   "café — 日本語 ABC",
				URL:     "https://example.com/text",
				Snippet: "5 < 6 && &lt;literal&gt; tail",
			}},
		},
	}

	// The caps cases are generated: a 500-rune title and snippet are kept,
	// while either field at 501 runes sets truncated and is cut. Counting
	// runes, not bytes, is checked by the multi-byte é.
	for _, tc := range []struct {
		name    string
		title   string
		snippet string
		want    Result
	}{
		{
			name:    "500 title and snippet",
			title:   caps(500),
			snippet: caps(500),
			want:    Result{Title: caps(500), Snippet: caps(500), URL: "https://example.com/caps"},
		},
		{
			name:    "501 title",
			title:   caps(501),
			snippet: "short",
			want:    Result{Title: caps(500), Snippet: "short", URL: "https://example.com/caps", Truncated: true},
		},
		{
			name:    "501 snippet",
			title:   "short",
			snippet: caps(501),
			want:    Result{Title: "short", Snippet: caps(500), URL: "https://example.com/caps", Truncated: true},
		},
		{
			name:    "501 title and snippet",
			title:   caps(501),
			snippet: caps(501),
			want:    Result{Title: caps(500), Snippet: caps(500), URL: "https://example.com/caps", Truncated: true},
		},
	} {
		cases = append(cases, struct {
			name  string
			query string
			body  string
			want  []Result
		}{
			name:  tc.name,
			query: "caps",
			body:  testLitePage(testLiteRow("https://example.com/caps", tc.title, tc.snippet)),
			want:  []Result{tc.want},
		})
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env, err, reqs := doTestReply(t, tc.query, http.StatusOK, nil, tc.body)
			if err != nil {
				t.Fatalf("do: unexpected error: %v", err)
			}
			if env.Query != tc.query {
				t.Fatalf("query %q, want %q", env.Query, tc.query)
			}
			checkTestResults(t, env.Results, tc.want)
			if len(reqs) != 1 {
				t.Fatalf("received %d requests, want exactly 1", len(reqs))
			}
		})
	}
}

func TestLiteEmptiness(t *testing.T) {
	emptyFixture := testFixture(t, "lite-empty.html")
	emptyMessage := `<div class="no-results__message"><h1>No results found for <strong>placeholder query</strong></h1></div>`
	cases := []struct {
		name      string
		body      string
		wantEmpty bool
	}{
		{"saved empty shape", emptyFixture, true},
		{"irregular whitespace", "<div class=\"no-results__message\"><h1>No   results\nfound for <strong>placeholder</strong></h1></div>", true},
		{"phrase only with no following text", `<div class="no-results__message"><h1>No results found for</h1></div>`, false},
		{"case sensitive phrase", `<div class="no-results__message"><h1>no results found for <strong>x</strong></h1></div>`, false},
		{"phrase outside the message", `<p>No results found for <strong>x</strong></p>`, false},
		{"nonbreaking space is not an HTML class separator", `<div class="other&nbsp;no-results__message">No results found for x</div>`, false},
		{"phrase in script", `<div class="no-results__message"><script>var x = "No results found for x";</script></div>`, false},
		{"phrase in style", `<div class="no-results__message"><style>.x{content:"No results found for x"}</style></div>`, false},
		{"phrase in comment", `<div class="no-results__message"><!-- No results found for x --></div>`, false},
		{"phrase in hidden element", `<div class="no-results__message"><span hidden>No results found for x</span></div>`, false},
		{"phrase in form value", `<div class="no-results__message"><form><input type="hidden" value="No results found for x"><textarea>No results found for x</textarea></form></div>`, false},
		{"phrase under a hidden ancestor", `<div hidden><div class="no-results__message">No results found for x</div></div>`, false},
		{"phrase hidden by inline style", `<div class="no-results__message" style="color: red; DISPLAY : none !important">No results found for x</div>`, false},
		{"phrase in result row", testLitePage(testLiteRow("https:///no-host", `<span class="no-results__message">No results found for x</span>`, "")), false},
		{"empty message container", `<div class="no-results__message"></div>`, false},
		{"unrecognized layout", `<html><body><p>Nothing here yet.</p></body></html>`, false},
		{"unusable result candidates with empty message", testLitePage(testLiteRow("http:///missing-host", "Bad", "bad")) + emptyMessage, false},
		{"hidden organic candidate still prevents empty success", testLitePage(`<tr hidden><td><a class="result-link" href="https://hidden.example/">Hidden</a></td></tr>`) + emptyMessage, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env, err, reqs := doTestReply(t, "no such result", http.StatusOK, nil, tc.body)
			if len(reqs) != 1 {
				t.Fatalf("received %d requests, want exactly 1", len(reqs))
			}
			if tc.wantEmpty {
				if err != nil {
					t.Fatalf("do: unexpected error: %v", err)
				}
				if env.Query != "no such result" {
					t.Fatalf("query %q, want the submitted text", env.Query)
				}
				checkTestResults(t, env.Results, nil)
				return
			}
			if env != nil {
				t.Fatalf("got envelope %#v, want no envelope", env)
			}
			requireTestKind(t, err, "invalid_response")
		})
	}
}

func TestLiteFailures(t *testing.T) {
	challenge := testFixture(t, "lite-challenge.html")
	empty := `<div class="no-results__message"><h1>No results found for <strong>x</strong></h1></div>`
	challengeForm := `<form id="challenge-form" method="post"></form>`
	challengeModal := `<div class="anomaly-modal__modal"></div>`

	cases := []struct {
		name         string
		status       int
		headers      map[string]string
		body         string
		kind         string
		code         int
		reason       string
		notReason    string
		wantRequests int
	}{
		{
			name: "200 challenge fixture", status: http.StatusOK, body: challenge,
			kind: "invalid_response", reason: wantChallengeReason, wantRequests: 1,
		},
		{
			name: "200 modal only", status: http.StatusOK, body: `<html><body>` + challengeModal + `</body></html>`,
			kind: "invalid_response", reason: wantChallengeReason, wantRequests: 1,
		},
		{
			name: "200 form with organic", status: http.StatusOK, body: testLitePage(challengeForm, testOrganicRow(1)),
			kind: "invalid_response", reason: wantChallengeReason, wantRequests: 1,
		},
		{
			name: "200 challenge with empty text", status: http.StatusOK, body: `<html><body>` + challengeForm + empty + `</body></html>`,
			kind: "invalid_response", reason: wantChallengeReason, wantRequests: 1,
		},
		{
			name: "202 challenge markup", status: http.StatusAccepted, body: challenge,
			kind: "http_error", code: http.StatusAccepted, notReason: wantChallengeReason, wantRequests: 1,
		},
		{
			name: "403", status: http.StatusForbidden, body: "forbidden",
			kind: "http_error", code: http.StatusForbidden, wantRequests: 1,
		},
		{
			name: "429", status: http.StatusTooManyRequests, body: "slow down",
			kind: "http_error", code: http.StatusTooManyRequests, wantRequests: 1,
		},
		{
			name: "500", status: http.StatusInternalServerError, body: "boom",
			kind: "http_error", code: http.StatusInternalServerError, wantRequests: 1,
		},
		{
			name: "relative redirect", status: http.StatusFound, headers: map[string]string{"Location": "/elsewhere"},
			kind: "unexpected_redirect", code: http.StatusFound, wantRequests: 1,
		},
		{
			name: "same-host redirect", status: http.StatusFound, headers: map[string]string{"Location": "https://lite.duckduckgo.com/other"},
			kind: "unexpected_redirect", code: http.StatusFound, wantRequests: 1,
		},
		{
			name: "foreign redirect", status: http.StatusFound, headers: map[string]string{"Location": "https://example.com/other"},
			kind: "unexpected_redirect", code: http.StatusFound, wantRequests: 1,
		},
		{
			name: "malformed redirect location", status: http.StatusTemporaryRedirect, headers: map[string]string{"Location": "%zz"},
			kind: "unexpected_redirect", code: http.StatusTemporaryRedirect, wantRequests: 1,
		},
		{
			name: "only unusable organic candidates", status: http.StatusOK,
			body: testLitePage(
				testLiteRow("http:///missing-host", "Hostless", "bad"),
				testLiteRow("https://user:pass@example.com/x", "Userinfo", "bad"),
				testLiteRow("ftp://files.example/x", "FTP", "bad"),
			),
			kind: "invalid_response", wantRequests: 1,
		},
		{
			name: "only wrapped destinations fail post-decode validation", status: http.StatusOK,
			body: testLitePage(
				testLiteRow("/l/?uddg="+url.QueryEscape("https://user:pass@example.com/x"), "Userinfo", ""),
				testLiteRow("/l/?uddg="+url.QueryEscape("/relative"), "Relative", ""),
				testLiteRow("/l/?uddg="+url.QueryEscape("https://example.com/"+strings.Repeat("é", 4096)), "Overlong", ""),
			),
			kind: "invalid_response", wantRequests: 1,
		},
		{
			name: "unrecognized layout", status: http.StatusOK, body: `<html><body><p>Nothing here.</p></body></html>`,
			kind: "invalid_response", wantRequests: 1,
		},
		{
			name: "JSON body", status: http.StatusOK, body: `{"query":"x","results":[]}`,
			kind: "invalid_response", wantRequests: 1,
		},
		{
			name: "empty body", status: http.StatusOK, body: "",
			kind: "invalid_response", wantRequests: 1,
		},
		{
			name: "organic title contains the empty phrase", status: http.StatusOK,
			body: testLitePage(testLiteRow("https://example.com/kept", "No results found for x", "No results found for x")),
			// This is a success, checked separately below.
			kind: "", wantRequests: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env, err, reqs := doTestReply(t, "Go net/http package", tc.status, tc.headers, tc.body)
			if len(reqs) != tc.wantRequests {
				t.Fatalf("received %d requests, want %d", len(reqs), tc.wantRequests)
			}
			if tc.kind == "" {
				if err != nil {
					t.Fatalf("do: unexpected error: %v", err)
				}
				checkTestResults(t, env.Results, []Result{{
					Title:   "No results found for x",
					URL:     "https://example.com/kept",
					Snippet: "No results found for x",
				}})
				return
			}
			if env != nil {
				t.Fatalf("got envelope %#v, want no envelope", env)
			}
			se := requireTestKind(t, err, tc.kind)
			if tc.code != 0 && se.Status != tc.code {
				t.Fatalf("status %d, want %d", se.Status, tc.code)
			}
			if tc.reason != "" && se.Reason != tc.reason {
				t.Fatalf("reason %q, want %q", se.Reason, tc.reason)
			}
			if tc.notReason != "" && se.Reason == tc.notReason {
				t.Fatalf("reason %q, want no structural challenge diagnostic", se.Reason)
			}
		})
	}
}

func TestBodyFailuresAndCancellation(t *testing.T) {
	t.Run("HTTP/1.1 truncated body", func(t *testing.T) {
		env, err, reqs := runTestHandler(t, context.Background(), "Go net/http package", false, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Content-Length", "1000")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "<html><body>")
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		})
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		se := requireTestKind(t, err, "invalid_response")
		if se.Reason == "" {
			t.Fatal("Reason is empty, want the body-read failure noun")
		}
		if len(reqs) != 1 {
			t.Fatalf("received %d requests, want exactly 1", len(reqs))
		}
	})

	t.Run("closed before headers", func(t *testing.T) {
		env, err, _ := runTestHandler(t, context.Background(), "Go net/http package", false, func(http.ResponseWriter, *http.Request) {
			panic(http.ErrAbortHandler)
		})
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		requireTestKind(t, err, "unreachable")
	})

	t.Run("cancelled before headers", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		env, err, reqs := runTestHandler(t, ctx, "Go net/http package", true, func(_ http.ResponseWriter, r *http.Request) {
			cancel()
			<-r.Context().Done()
		})
		if len(reqs) != 1 {
			t.Fatalf("received %d requests, want exactly 1", len(reqs))
		}
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		requireTestKind(t, err, "unreachable")
	})

	t.Run("cancelled during body read", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cert, roots := testCert(t, "lite.duckduckgo.com")
		rec := &testWireRecorder{}
		done := make(chan struct{})
		srv := startTestServer(t, cert, rec.wrap(func(w http.ResponseWriter, r *http.Request) {
			// More than the advertised HTTP/2 stream window; completion
			// requires the search to have started consuming the body.
			if _, err := io.CopyN(w, testZeroReader{}, 256<<10); err != nil {
				return
			}
			w.(http.Flusher).Flush()
			close(done)
			cancel()
			<-r.Context().Done()
		}), true)
		transport := testTransportFor(t, srv, roots)
		transport.HTTP2 = &http.HTTP2Config{MaxReceiveBufferPerStream: 64 << 10}
		env, err := do(ctx, "Go net/http package", transport)
		reqs := rec.snapshot()
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		requireTestKind(t, err, "unreachable")
		if len(reqs) != 1 {
			t.Fatalf("received %d requests, want exactly 1", len(reqs))
		}
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("server handler did not observe cancellation")
		}
	})

	t.Run("stalled headers until deadline", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		env, err, reqs := runTestHandler(t, ctx, "Go net/http package", true, func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		})
		if env != nil || ctx.Err() != context.DeadlineExceeded || len(reqs) != 1 {
			t.Fatalf("got envelope %v, context %v, %d requests", env, ctx.Err(), len(reqs))
		}
		requireTestKind(t, err, "unreachable")
	})

	t.Run("compressed body over decoded cap", func(t *testing.T) {
		const capBytes = 8 << 20
		env, err, reqs := runTestHandler(t, context.Background(), "Go net/http package", true, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Content-Encoding", "gzip")
			w.WriteHeader(http.StatusOK)
			zw := gzip.NewWriter(w)
			_, _ = io.CopyN(zw, testZeroReader{}, capBytes+1)
			_ = zw.Close()
		})
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		requireTestKind(t, err, "too_large")
		if len(reqs) != 1 {
			t.Fatalf("received %d requests, want exactly 1", len(reqs))
		}
		if got := reqs[0].Header.Get("Accept-Encoding"); got != "gzip" {
			t.Fatalf("Accept-Encoding %q, want Go's gzip", got)
		}
	})
}

// REFUSED_STREAM is retryable by a pooled net/http transport. Use a local
// HTTP/2 peer and count actual stream starts, not only TCP connections.
func TestSearchDoesNotRetryRefusedStream(t *testing.T) {
	cert, roots := testCert(t, "lite.duckduckgo.com")
	listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{http2.NextProtoTLS},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	streams := make(chan int, 1)
	go func() {
		count := 0
		defer func() { streams <- count }()
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
		preface := make([]byte, len(http2.ClientPreface))
		if _, err := io.ReadFull(conn, preface); err != nil || string(preface) != http2.ClientPreface {
			return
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
			case *http2.HeadersFrame:
				count++
				if fr.WriteRSTStream(f.StreamID, http2.ErrCodeRefusedStream) != nil || count > 1 {
					return
				}
			}
		}
	}()

	transport := newDirectTransport()
	transport.TLSClientConfig = &tls.Config{RootCAs: roots}
	defer transport.CloseIdleConnections()
	var dials atomic.Int64
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if dials.Add(1) != 1 || addr != "lite.duckduckgo.com:443" {
			return nil, errors.New("test: unexpected dial")
		}
		return (&net.Dialer{}).DialContext(ctx, network, listener.Addr().String())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	envelope, err := do(ctx, "refused stream", transport)
	if envelope != nil {
		t.Fatalf("got envelope %#v, want no envelope", envelope)
	}
	requireTestKind(t, err, "unreachable")
	select {
	case got := <-streams:
		if got != 1 || dials.Load() != 1 {
			t.Fatalf("got %d streams on %d dials; want one stream, one dial", got, dials.Load())
		}
	case <-time.After(time.Second):
		t.Fatal("the failed connection did not close")
	}
}

type testZeroReader struct{}

func (testZeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func TestDirectRefusesUnexpectedOriginBeforeDial(t *testing.T) {
	for _, target := range []string{
		"http://lite.duckduckgo.com:443/lite/",
		"https://duckduckgo.com/lite/",
		"https://lite.duckduckgo.com.lookalike.invalid/lite/",
		"https://lite.duckduckgo.com:444/lite/",
	} {
		t.Run(target, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, target, nil)
			if err != nil {
				t.Fatal(err)
			}
			transport := newDirectTransport()
			dialed := errors.New("unexpected dial")
			transport.DialContext = func(context.Context, string, string) (net.Conn, error) { return nil, dialed }
			conn, err := openOrigin(req, transport)
			if conn != nil {
				conn.Close()
				t.Fatal("out-of-origin connection succeeded")
			}
			if errors.Is(err, dialed) {
				t.Fatal("out-of-origin request reached the dialer")
			}
			requireTestKind(t, err, "unreachable")
		})
	}
}

func TestTLSPolicy(t *testing.T) {
	body := testFixture(t, "lite-organic.html")
	cases := []struct {
		name     string
		certName string
		trusted  bool
	}{
		{"untrusted certificate", "lite.duckduckgo.com", false},
		{"wrong TLS name", "wrong.example", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cert, roots := testCert(t, tc.certName)
			if !tc.trusted {
				roots = x509.NewCertPool()
			}
			rec := &testWireRecorder{}
			srv := startTestServer(t, cert, rec.wrap(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusOK)
				_, _ = io.WriteString(w, body)
			}), true)
			transport := testTransportFor(t, srv, roots)
			env, err := do(context.Background(), "Go net/http package", transport)
			if env != nil {
				t.Fatalf("got envelope %#v, want no envelope", env)
			}
			requireTestKind(t, err, "unreachable")
		})
	}
}

func TestAmbientProxyEnvironmentIgnored(t *testing.T) {
	trapHits := 0
	var mu sync.Mutex
	trap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		trapHits++
		mu.Unlock()
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(trap.Close)
	for _, name := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		t.Setenv(name, trap.URL)
	}
	t.Setenv("NO_PROXY", "")

	body := testFixture(t, "lite-organic.html")
	cert, roots := testCert(t, "lite.duckduckgo.com")
	rec := &testWireRecorder{}
	srv := startTestServer(t, cert, rec.wrap(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, body)
	}), true)
	transport := testTransportFor(t, srv, roots)

	env, err := do(context.Background(), "Go net/http package", transport)
	if err != nil {
		t.Fatalf("do: unexpected error with ambient proxies set: %v", err)
	}
	checkTestResults(t, env.Results, []Result{
		{Title: "Example HTTP package", URL: "https://docs.example/network/http?lang=en&view=short", Snippet: "Reference for the HTTP client and server."},
		{Title: "Example web guide", URL: "https://tutorial.example/web/guide", Snippet: "A second example covering web requests."},
	})
	if got := len(rec.snapshot()); got != 1 {
		t.Fatalf("received %d requests, want exactly 1", got)
	}
	mu.Lock()
	got := trapHits
	mu.Unlock()
	if got != 0 {
		t.Fatalf("ambient proxy trap received %d requests, want 0", got)
	}
}

func TestErrorsDoNotEchoInput(t *testing.T) {
	const query = "unique-query-marker-7f3a"
	t.Run("redirect location", func(t *testing.T) {
		_, err, _ := doTestReply(t, query, http.StatusFound, map[string]string{"Location": "https://secret.example/location-marker-7f3a"}, "")
		se := requireTestKind(t, err, "unexpected_redirect")
		for _, text := range []string{se.Error(), se.Reason} {
			for _, secret := range []string{query, "location-marker-7f3a", "secret.example"} {
				if strings.Contains(text, secret) {
					t.Fatalf("error text %q echoes %q", text, secret)
				}
			}
		}
	})
	t.Run("response body", func(t *testing.T) {
		_, err, _ := doTestReply(t, query, http.StatusOK, nil, "body-marker-7f3a is not a Lite page")
		se := requireTestKind(t, err, "invalid_response")
		for _, text := range []string{se.Error(), se.Reason} {
			for _, secret := range []string{query, "body-marker-7f3a"} {
				if strings.Contains(text, secret) {
					t.Fatalf("error text %q echoes %q", text, secret)
				}
			}
		}
	})
	t.Run("transport failure", func(t *testing.T) {
		_, err, _ := runTestHandler(t, context.Background(), query, false, func(http.ResponseWriter, *http.Request) {
			panic(http.ErrAbortHandler)
		})
		se := requireTestKind(t, err, "unreachable")
		if strings.Contains(se.Error(), query) {
			t.Fatalf("error %q echoes the query", se.Error())
		}
	})
}

// routeAttemptServer builds one route attempt over its own mapped Lite
// origin, so a rotation test observes which attempt reached which origin.
func routeAttemptServer(t *testing.T, endpoint string, h2 bool, h http.HandlerFunc) (routeAttempt, *testWireRecorder) {
	t.Helper()
	cert, roots := testCert(t, "lite.duckduckgo.com")
	rec := &testWireRecorder{}
	srv := startTestServer(t, cert, rec.wrap(h), h2)
	return routeAttempt{endpoint: endpoint, transport: testTransportFor(t, srv, roots)}, rec
}

// refusedAttempt builds one attempt whose origin dial fails with a real
// connection-refused error, the transport shape of a dead proxy port.
func refusedAttempt(t *testing.T, endpoint string) routeAttempt {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	transport := newDirectTransport()
	if transport == nil {
		t.Fatal("newDirectTransport returned nil")
	}
	transport.TLSClientConfig = &tls.Config{}
	transport.DialContext = func(ctx context.Context, network, dialAddr string) (net.Conn, error) {
		if dialAddr != "lite.duckduckgo.com:443" {
			return nil, fmt.Errorf("test: refusing dial to %q", dialAddr)
		}
		var d net.Dialer
		return d.DialContext(ctx, network, addr)
	}
	t.Cleanup(transport.CloseIdleConnections)
	return routeAttempt{endpoint: endpoint, transport: transport}
}

// untrustedAttempt builds one attempt whose origin presents a certificate
// the attempt's roots do not trust: a TLS verification failure.
func untrustedAttempt(t *testing.T, endpoint string, h http.HandlerFunc) routeAttempt {
	t.Helper()
	cert, _ := testCert(t, "lite.duckduckgo.com")
	emptyRoots := x509.NewCertPool()
	rec := &testWireRecorder{}
	srv := startTestServer(t, cert, rec.wrap(h), true)
	return routeAttempt{endpoint: endpoint, transport: testTransportFor(t, srv, emptyRoots)}
}

// cutBodyHandler serves a 200 whose announced length exceeds what is
// written, then closes: an interrupted otherwise-successful body.
func cutBodyHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", "4096")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, testLitePage(testOrganicRow(1)))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	if hj, ok := w.(http.Hijacker); ok {
		conn, buf, _ := hj.Hijack()
		_ = buf
		conn.Close()
	}
}

// organicHandler serves the organic fixture once per call.
func organicHandler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, testFixture(t, "lite-organic.html"))
	}
}

// A qualifying failure retries the same GET on the next distinct endpoint;
// the winning attempt is reported on the envelope (DESIGN §6).
func TestSearchRouteRotation(t *testing.T) {
	statusReply := func(status int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(status)
		}
	}
	for _, tc := range []struct {
		name   string
		first  http.HandlerFunc
		h2     bool
		wantOK bool
	}{
		{name: "http error status then success", first: statusReply(http.StatusServiceUnavailable)},
		{name: "challenge page then success", first: func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, `<html><body><form id="challenge-form"></form></body></html>`)
		}},
		{name: "unrecognized markup then success", first: func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, `<html><body><p>Nothing here.</p></body></html>`)
		}},
		{name: "unexpected redirect then success", first: func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Location", "https://lite.duckduckgo.com/elsewhere")
			w.WriteHeader(http.StatusFound)
		}},
		{name: "cut body then success", first: cutBodyHandler},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first, firstRec := routeAttemptServer(t, "socks5://first.invalid:1080", true, tc.first)
			second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", true, organicHandler(t))
			env, err := doRoute(context.Background(), "route query", []routeAttempt{first, second})
			if err != nil {
				t.Fatalf("rotation did not recover: %v", err)
			}
			if env.ProxyURL != "socks5://second.invalid:1080" || env.ProxyRotations != 1 {
				t.Fatalf("winning endpoint %q with %d rotations, want the second spelling and 1", env.ProxyURL, env.ProxyRotations)
			}
			if len(firstRec.snapshot()) != 1 || len(secondRec.snapshot()) != 1 {
				t.Fatalf("attempts reached origins %d and %d times, want exactly one each", len(firstRec.snapshot()), len(secondRec.snapshot()))
			}
			if len(env.Results) == 0 {
				t.Fatal("the rotated response produced no results")
			}
		})
	}

	t.Run("transport failure then success", func(t *testing.T) {
		first := refusedAttempt(t, "socks5://first.invalid:1080")
		second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", true, organicHandler(t))
		env, err := doRoute(context.Background(), "route query", []routeAttempt{first, second})
		if err != nil {
			t.Fatalf("rotation did not recover from a dead endpoint: %v", err)
		}
		if env.ProxyURL != "socks5://second.invalid:1080" || env.ProxyRotations != 1 || len(secondRec.snapshot()) != 1 {
			t.Fatalf("unexpected rotation outcome: %q, %d rotations, %d requests", env.ProxyURL, env.ProxyRotations, len(secondRec.snapshot()))
		}
	})

	t.Run("TLS verification failure then success", func(t *testing.T) {
		first := untrustedAttempt(t, "socks5://first.invalid:1080", organicHandler(t))
		second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", true, organicHandler(t))
		env, err := doRoute(context.Background(), "route query", []routeAttempt{first, second})
		if err != nil {
			t.Fatalf("rotation did not recover from a TLS verification failure: %v", err)
		}
		if env.ProxyURL != "socks5://second.invalid:1080" || env.ProxyRotations != 1 || len(secondRec.snapshot()) != 1 {
			t.Fatalf("unexpected rotation outcome: %q, %d rotations, %d requests", env.ProxyURL, env.ProxyRotations, len(secondRec.snapshot()))
		}
	})

	t.Run("exhaustion reports the last attempt's classification", func(t *testing.T) {
		first, firstRec := routeAttemptServer(t, "socks5://a.invalid:1080", true, statusReply(http.StatusServiceUnavailable))
		second, secondRec := routeAttemptServer(t, "socks5://b.invalid:1080", true, statusReply(http.StatusForbidden))
		third, thirdRec := routeAttemptServer(t, "socks5://c.invalid:1080", true, statusReply(http.StatusAccepted))
		env, err := doRoute(context.Background(), "route query", []routeAttempt{first, second, third})
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		se := requireTestKind(t, err, "http_error")
		if se.Status != http.StatusAccepted {
			t.Fatalf("exhaustion reported status %d, want the last attempt's 202", se.Status)
		}
		for _, rec := range []*testWireRecorder{firstRec, secondRec, thirdRec} {
			if len(rec.snapshot()) != 1 {
				t.Fatalf("an attempt was skipped or repeated: %d requests", len(rec.snapshot()))
			}
		}
	})

	t.Run("a single endpoint never rotates", func(t *testing.T) {
		only, onlyRec := routeAttemptServer(t, "socks5://only.invalid:1080", true, statusReply(http.StatusServiceUnavailable))
		env, err := doRoute(context.Background(), "route query", []routeAttempt{only})
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		requireTestKind(t, err, "http_error")
		if len(onlyRec.snapshot()) != 1 {
			t.Fatalf("single endpoint made %d attempts, want exactly one", len(onlyRec.snapshot()))
		}
	})
}

// Failures that are properties of the answer, or an expired budget, never
// rotate (DESIGN §6).
func TestSearchRouteNoRotation(t *testing.T) {
	t.Run("malformed compression", func(t *testing.T) {
		first, firstRec := routeAttemptServer(t, "socks5://first.invalid:1080", true, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Content-Encoding", "gzip")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "this is not gzip data")
		})
		second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", true, organicHandler(t))
		env, err := doRoute(context.Background(), "route query", []routeAttempt{first, second})
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		requireTestKind(t, err, "invalid_response")
		if len(firstRec.snapshot()) != 1 || len(secondRec.snapshot()) != 0 {
			t.Fatalf("decoding failure rotated: %d and %d origin requests", len(firstRec.snapshot()), len(secondRec.snapshot()))
		}
	})

	t.Run("oversized body", func(t *testing.T) {
		first, firstRec := routeAttemptServer(t, "socks5://first.invalid:1080", true, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Content-Encoding", "gzip")
			w.WriteHeader(http.StatusOK)
			zw := gzip.NewWriter(w)
			_, _ = io.CopyN(zw, testZeroReader{}, maxBodyBytes+1)
			_ = zw.Close()
		})
		second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", true, organicHandler(t))
		env, err := doRoute(context.Background(), "route query", []routeAttempt{first, second})
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		requireTestKind(t, err, "too_large")
		if len(firstRec.snapshot()) != 1 || len(secondRec.snapshot()) != 0 {
			t.Fatalf("an oversized body rotated: %d and %d origin requests", len(firstRec.snapshot()), len(secondRec.snapshot()))
		}
	})

	t.Run("recognized empty search page", func(t *testing.T) {
		empty := `<html><body><div class="no-results__message"><h1>No results found for <strong>x</strong></h1></div></body></html>`
		first, firstRec := routeAttemptServer(t, "socks5://first.invalid:1080", true, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, empty)
		})
		second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", true, organicHandler(t))
		env, err := doRoute(context.Background(), "route query", []routeAttempt{first, second})
		if err != nil {
			t.Fatalf("recognized emptiness is a success, not a rotation: %v", err)
		}
		if len(env.Results) != 0 || env.ProxyRotations != 0 || len(firstRec.snapshot()) != 1 || len(secondRec.snapshot()) != 0 {
			t.Fatalf("unexpected empty-search outcome: %#v, %d/%d requests", env, len(firstRec.snapshot()), len(secondRec.snapshot()))
		}
	})

	t.Run("cancellation during a stalled attempt", func(t *testing.T) {
		release := make(chan struct{})
		first, firstRec := routeAttemptServer(t, "socks5://first.invalid:1080", true, func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-release:
			case <-r.Context().Done():
			}
		})
		second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", true, organicHandler(t))
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			for {
				if len(firstRec.snapshot()) > 0 {
					cancel()
					return
				}
				time.Sleep(5 * time.Millisecond)
			}
		}()
		env, err := doRoute(ctx, "route query", []routeAttempt{first, second})
		close(release)
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		requireTestKind(t, err, "unreachable")
		if len(secondRec.snapshot()) != 0 {
			t.Fatal("cancellation started another attempt")
		}
	})

	t.Run("expired budget starts no later attempt", func(t *testing.T) {
		first, firstRec := routeAttemptServer(t, "socks5://first.invalid:1080", true, func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		})
		second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", true, organicHandler(t))
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		env, err := doRoute(ctx, "route query", []routeAttempt{first, second})
		if env != nil || ctx.Err() == nil {
			t.Fatalf("got envelope %v, context %v; want no envelope and an expired budget", env, ctx.Err())
		}
		requireTestKind(t, err, "unreachable")
		if len(firstRec.snapshot()) != 1 || len(secondRec.snapshot()) != 0 {
			t.Fatalf("an expired budget started another attempt: %d/%d requests", len(firstRec.snapshot()), len(secondRec.snapshot()))
		}
	})
}

// The envelope's debug routing fields (DESIGN §6): proxy_url appears only
// when proxied and names the winning attempt; proxy_rotations is always
// present.
func TestSearchEnvelopeRoutingFields(t *testing.T) {
	t.Run("direct omits proxy_url", func(t *testing.T) {
		env, err, _ := runTestHandler(t, context.Background(), "direct query", true, organicHandler(t))
		if err != nil {
			t.Fatal(err)
		}
		if env.ProxyURL != "" || env.ProxyRotations != 0 {
			t.Fatalf("direct envelope carries route metadata: %q, %d", env.ProxyURL, env.ProxyRotations)
		}
		payload, merr := json.Marshal(env)
		if merr != nil {
			t.Fatal(merr)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(payload, &fields); err != nil {
			t.Fatal(err)
		}
		if _, ok := fields["proxy_url"]; ok {
			t.Fatalf("direct payload carries proxy_url: %s", payload)
		}
		if string(fields["proxy_rotations"]) != "0" {
			t.Fatalf("payload proxy_rotations = %s, want 0", fields["proxy_rotations"])
		}
	})

	t.Run("rotated envelope names the winning endpoint", func(t *testing.T) {
		first, _ := routeAttemptServer(t, "socks5://first.invalid:1080", true, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		})
		second, _ := routeAttemptServer(t, "socks5://second.invalid:1080", true, organicHandler(t))
		env, err := doRoute(context.Background(), "route query", []routeAttempt{first, second})
		if err != nil {
			t.Fatal(err)
		}
		if env.ProxyURL != "socks5://second.invalid:1080" || env.ProxyRotations != 1 {
			t.Fatalf("envelope route fields %q and %d, want the second spelling and 1", env.ProxyURL, env.ProxyRotations)
		}
	})
}

func testGzipBytes(t *testing.T, payload string) []byte {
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

// testGzipReply serves the exact gzip bytes with the declared framed length.
// When declared exceeds the bytes written, the connection is closed during
// transfer, the wire shortfall shape.
func testGzipReply(body []byte, declared int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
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
}

func TestSearchGzipBodyOutcomes(t *testing.T) {
	fixtureBody := testFixture(t, "lite-organic.html")
	complete := testGzipBytes(t, fixtureBody)
	truncated := append([]byte(nil), complete[:len(complete)-4]...)
	wantResults := []Result{
		{Title: "Example HTTP package", URL: "https://docs.example/network/http?lang=en&view=short", Snippet: "Reference for the HTTP client and server."},
		{Title: "Example web guide", URL: "https://tutorial.example/web/guide", Snippet: "A second example covering web requests."},
	}
	for _, tc := range []struct {
		name          string
		first         http.HandlerFunc
		wantErrKind   string
		wantReason    string
		wantEndpoint  string
		wantRotations int
		wantFirst     int
		wantSecond    int
	}{
		{
			name: "valid gzip control", first: testGzipReply(complete, len(complete)),
			wantEndpoint: "socks5://first.invalid:1080", wantRotations: 0, wantFirst: 1, wantSecond: 0,
		},
		{
			name: "complete gzip missing four trailer bytes", first: testGzipReply(truncated, len(truncated)),
			wantErrKind: "invalid_response", wantReason: "DuckDuckGo Lite response body could not be read",
			wantFirst: 1, wantSecond: 0,
		},
		{
			name: "gzip four-byte wire shortfall", first: testGzipReply(truncated, len(truncated)+4),
			wantEndpoint: "socks5://second.invalid:1080", wantRotations: 1, wantFirst: 1, wantSecond: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first, firstRec := routeAttemptServer(t, "socks5://first.invalid:1080", false, tc.first)
			second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", false, organicHandler(t))
			env, err := doRoute(context.Background(), "gzip query", []routeAttempt{first, second})
			if tc.wantErrKind != "" {
				if env != nil {
					t.Fatalf("got envelope %#v via %q with %d rotations after %d first and %d alternate GETs, want no envelope (decoder-only failure must not rotate)", env, env.ProxyURL, env.ProxyRotations, len(firstRec.snapshot()), len(secondRec.snapshot()))
				}
				se := requireTestKind(t, err, tc.wantErrKind)
				if se.Reason != tc.wantReason {
					t.Fatalf("reason %q, want %q", se.Reason, tc.wantReason)
				}
			} else {
				if err != nil {
					t.Fatalf("doRoute: unexpected error: %v", err)
				}
				if env.ProxyURL != tc.wantEndpoint || env.ProxyRotations != tc.wantRotations {
					t.Fatalf("winning endpoint %q with %d rotations, want %q with %d", env.ProxyURL, env.ProxyRotations, tc.wantEndpoint, tc.wantRotations)
				}
				checkTestResults(t, env.Results, wantResults)
			}
			if got := len(firstRec.snapshot()); got != tc.wantFirst {
				t.Fatalf("first endpoint received %d GETs, want %d", got, tc.wantFirst)
			}
			if got := len(secondRec.snapshot()); got != tc.wantSecond {
				t.Fatalf("alternate endpoint received %d GETs, want %d", got, tc.wantSecond)
			}
			for _, rec := range []*testWireRecorder{firstRec, secondRec} {
				for _, req := range rec.snapshot() {
					if got := req.Header.Get("Accept-Encoding"); got != "gzip" {
						t.Fatalf("Accept-Encoding %q, want Go's gzip", got)
					}
				}
			}
		})
	}
}

func TestSearchTerminalStatusPrecedesFailingBody(t *testing.T) {
	failingStatus := func(status int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Content-Encoding", "gzip")
			w.WriteHeader(status)
			_, _ = io.WriteString(w, "this is not gzip data")
		}
	}

	t.Run("success through alternate", func(t *testing.T) {
		first, firstRec := routeAttemptServer(t, "socks5://first.invalid:1080", true, failingStatus(http.StatusServiceUnavailable))
		second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", true, organicHandler(t))
		env, err := doRoute(context.Background(), "status query", []routeAttempt{first, second})
		if err != nil {
			t.Fatalf("status rotation did not recover: %v", err)
		}
		if env.ProxyURL != "socks5://second.invalid:1080" || env.ProxyRotations != 1 {
			t.Fatalf("winning endpoint %q with %d rotations, want the alternate with 1", env.ProxyURL, env.ProxyRotations)
		}
		if len(env.Results) == 0 {
			t.Fatal("the alternate response produced no results")
		}
		if len(firstRec.snapshot()) != 1 || len(secondRec.snapshot()) != 1 {
			t.Fatalf("attempts reached origins %d and %d times, want one each", len(firstRec.snapshot()), len(secondRec.snapshot()))
		}
	})

	t.Run("exhaustion reports last status not body", func(t *testing.T) {
		first, firstRec := routeAttemptServer(t, "socks5://first.invalid:1080", true, failingStatus(http.StatusServiceUnavailable))
		second, secondRec := routeAttemptServer(t, "socks5://second.invalid:1080", true, failingStatus(http.StatusTooManyRequests))
		env, err := doRoute(context.Background(), "status query", []routeAttempt{first, second})
		if env != nil {
			t.Fatalf("got envelope %#v, want no envelope", env)
		}
		se := requireTestKind(t, err, "http_error")
		if se.Status != http.StatusTooManyRequests {
			t.Fatalf("exhaustion reported status %d, want the last attempt's 429", se.Status)
		}
		if se.Reason != "" {
			t.Fatalf("reason %q, want no body-read substitution for a terminal status", se.Reason)
		}
		if len(firstRec.snapshot()) != 1 || len(secondRec.snapshot()) != 1 {
			t.Fatalf("attempts reached origins %d and %d times, want one each", len(firstRec.snapshot()), len(secondRec.snapshot()))
		}
	})
}
