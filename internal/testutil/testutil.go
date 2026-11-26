// Package testutil is the test-only fake SearXNG. It records every request
// and serves whatever behaviour a test installs with Respond; SearchBody
// renders canned /search responses with the raw, unsanitised fields a real
// instance emits.
//
// /search, /config and /healthz all exist from M5 on.
package testutil

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// jsonstr renders s as a JSON string literal. The raw results carry
// control characters (ANSI, NUL) that must arrive as valid JSON escapes
// (\u001b), not Go %q escapes (\x1b), which encoding/json would reject.
func jsonstr(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(fmt.Sprintf("testutil: cannot marshal %q: %v", s, err))
	}
	return string(b)
}

// Request is one recorded incoming request.
type Request struct {
	Path      string
	Params    url.Values
	UserAgent string
	Header    http.Header
}

// SearXNG is a fake SearXNG instance.
type SearXNG struct {
	// URL is the instance base URL, without a trailing slash.
	URL string

	mu      sync.Mutex
	handler http.HandlerFunc
	seen    []Request
	srv     *httptest.Server
}

// Start launches a fake instance on a loopback port and registers its
// shutdown with t.Cleanup. Before any Respond call it answers 404 to
// everything.
func Start(t *testing.T) *SearXNG {
	t.Helper()
	s := &SearXNG{}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.seen = append(s.seen, Request{
			Path:      r.URL.Path,
			Params:    r.URL.Query(),
			UserAgent: r.Header.Get("User-Agent"),
			Header:    r.Header.Clone(),
		})
		handler := s.handler
		s.mu.Unlock()
		if handler == nil {
			http.NotFound(w, r)
			return
		}
		handler(w, r)
	}))
	t.Cleanup(s.srv.Close)
	s.URL = strings.TrimSuffix(s.srv.URL, "/")
	return s
}

// Respond installs the behaviour for every subsequent request, replacing
// any earlier one.
func (s *SearXNG) Respond(h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handler = h
}

// RespondSearch installs a canned format=json /search response: the echoed
// query (bangs consumed by the instance), raw unsanitised results, and
// unresponsive engines passed through in order.
func (s *SearXNG) RespondSearch(echoedQuery string, results []Result, unresponsive [][]string) {
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, SearchBody(echoedQuery, results, unresponsive))
	})
}

// Requests returns the requests recorded so far, in order.
func (s *SearXNG) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.seen...)
}

// Result is one canned upstream result. The rendered object always carries
// a few UI-only keys (parsed_url, positions, category, template) besides
// these, because a real instance does and the client must drop them.
type Result struct {
	Title         string
	URL           string
	Content       string
	Engines       []string
	Score         float64
	PublishedDate string // upstream "publishedDate"; empty → omitted
}

// SearchBody renders a SearXNG format=json /search response.
func SearchBody(echoedQuery string, results []Result, unresponsive [][]string) string {
	var b strings.Builder
	b.WriteString(`{"query":`)
	b.WriteString(jsonstr(echoedQuery))
	b.WriteString(`,"number_of_results":999,"results":[`)
	for i, r := range results {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"title":`)
		b.WriteString(jsonstr(r.Title))
		b.WriteString(`,"url":`)
		b.WriteString(jsonstr(r.URL))
		b.WriteString(`,"content":`)
		b.WriteString(jsonstr(r.Content))
		b.WriteString(`,"engine":`)
		b.WriteString(jsonstr(strings.Join(r.Engines, ",")))
		b.WriteString(`,"engines":[`)
		for j, e := range r.Engines {
			if j > 0 {
				b.WriteString(",")
			}
			b.WriteString(jsonstr(e))
		}
		b.WriteString(`],"score":`)
		fmt.Fprintf(&b, "%g", r.Score)
		if r.PublishedDate != "" {
			b.WriteString(`,"publishedDate":`)
			b.WriteString(jsonstr(r.PublishedDate))
		}
		b.WriteString(`,"positions":[1],"category":"general","template":"default.html","parsed_url":["https","example.com","/x","","",""]`)
		b.WriteString("}")
	}
	b.WriteString(`],"answers":[],"corrections":[],"infoboxes":[],"suggestions":[],"unresponsive_engines":[`)
	for i, u := range unresponsive {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("[")
		for j, part := range u {
			if j > 0 {
				b.WriteString(",")
			}
			b.WriteString(jsonstr(part))
		}
		b.WriteString("]")
	}
	b.WriteString(`]}`)
	return b.String()
}

// Fill returns n canned results, distinguishable by index.
func Fill(n int) []Result {
	rs := make([]Result, n)
	for i := range rs {
		rs[i] = Result{
			Title:   fmt.Sprintf("title %d", i),
			URL:     fmt.Sprintf("https://example.com/r%d", i),
			Content: fmt.Sprintf("content %d", i),
			Engines: []string{"google"},
			Score:   float64(i + 1),
		}
	}
	return rs
}

// The M5 canned /healthz and /config support: compile stubs only, no
// behaviour, so the frozen cases in internal/search/search_test.go
// build and fail for one intended reason — no canned /healthz or
// /config answer is installed and the default 404 handler answers. The
// task 1 writer implements them.

// Engine is one canned /config engine entry.
type Engine struct {
	Name    string
	Enabled bool
}

// ConfigBody renders a SearXNG /config response. Stub: not implemented.
func ConfigBody(version string, limiter, publicInstance bool, engines []Engine) string {
	return ""
}

// RespondHealthz installs a canned /healthz answer with status. Stub:
// not implemented (installs nothing).
func (s *SearXNG) RespondHealthz(status int) {
}

// RespondConfig installs a canned /config response rendering ConfigBody.
// Stub: not implemented (installs nothing).
func (s *SearXNG) RespondConfig(version string, limiter, publicInstance bool, engines []Engine) {
}
