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
	"strconv"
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
	paths   map[string]http.HandlerFunc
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
		if handler == nil {
			handler = s.pathHandler(r.URL.Path)
		}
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
// any earlier one, including the per-path answers RespondSearch,
// RespondHealthz and RespondConfig install.
func (s *SearXNG) Respond(h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handler = h
}

// respondPath installs the answer for the requests whose path ends in
// suffix, leaving the other endpoints and any Respond override alone: the
// per-path answers compose with each other.
func (s *SearXNG) respondPath(suffix string, h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.paths == nil {
		s.paths = make(map[string]http.HandlerFunc)
	}
	s.paths[suffix] = h
}

// pathHandler returns the per-path answer for path, or nil. The caller
// holds s.mu. Dispatch keys on the endpoint suffix, not the exact path: a
// base with a path prefix sends /searx/search, and every per-path
// installer answers the endpoint, wherever the base puts it.
func (s *SearXNG) pathHandler(path string) http.HandlerFunc {
	for suffix, h := range s.paths {
		if strings.HasSuffix(path, suffix) {
			return h
		}
	}
	return nil
}

// RespondSearch installs a canned format=json /search response: the echoed
// query (bangs consumed by the instance), raw unsanitised results, and
// unresponsive engines passed through in order. A canned /healthz or
// /config stays installed.
func (s *SearXNG) RespondSearch(echoedQuery string, results []Result, unresponsive [][]string) {
	s.respondPath("/search", func(w http.ResponseWriter, r *http.Request) {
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

// The M5 canned /healthz and /config support, next to /search: each path's
// answer is installed on its own, so doctor's three requests all answer at
// once.

// Engine is one canned /config engine entry.
type Engine struct {
	Name    string
	Enabled bool
}

// ConfigBody renders a SearXNG /config response: the version verbatim, the
// upstream limiter object (whose enabled field is the payload bool),
// public_instance, and the engine list, each entry {name, enabled} in the
// given order. It also carries what the client must drop by not decoding
// it: top-level extras (brand, default_locale, search), botdetection on the
// limiter object, and per-engine extras (categories, tokens, paging,
// safe_search).
func ConfigBody(version string, limiter, publicInstance bool, engines []Engine) string {
	var b strings.Builder
	b.WriteString(`{"version":`)
	b.WriteString(jsonstr(version))
	b.WriteString(`,"limiter":{"enabled":`)
	b.WriteString(strconv.FormatBool(limiter))
	b.WriteString(`,"botdetection":true}`)
	b.WriteString(`,"public_instance":`)
	b.WriteString(strconv.FormatBool(publicInstance))
	b.WriteString(`,"brand":{"docs_url":"https://docs.searxng.org"},"default_locale":"en","search":{"safe_search":0}`)
	b.WriteString(`,"engines":[`)
	for i, e := range engines {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"name":`)
		b.WriteString(jsonstr(e.Name))
		b.WriteString(`,"enabled":`)
		b.WriteString(strconv.FormatBool(e.Enabled))
		b.WriteString(`,"categories":["general"],"tokens":[],"paging":true,"safe_search":0`)
		b.WriteString("}")
	}
	b.WriteString(`]}`)
	return b.String()
}

// RespondHealthz installs a canned /healthz answer with status, leaving a
// canned /search or /config in place.
func (s *SearXNG) RespondHealthz(status int) {
	s.respondPath("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
	})
}

// RespondConfig installs a canned /config response rendering ConfigBody,
// leaving a canned /search or /healthz in place.
func (s *SearXNG) RespondConfig(version string, limiter, publicInstance bool, engines []Engine) {
	s.respondPath("/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, ConfigBody(version, limiter, publicInstance, engines))
	})
}
