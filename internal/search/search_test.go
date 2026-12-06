package search_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/encador/blip/internal/search"
	"github.com/encador/blip/internal/testutil"
)

// canned asks the fake for the standard three-result response to a
// consumed bang.
func canned(s *testutil.SearXNG) {
	s.RespondSearch("nerdctl", []testutil.Result{
		{Title: "nerdctl", URL: "https://example.com/nerdctl", Content: "Docker-compatible CLI for containerd.", Engines: []string{"google"}, Score: 3.2},
		{Title: "nerdctl docs", URL: "https://example.com/docs", Content: "Docs.", Engines: []string{"duckduckgo", "bing"}, Score: 1.5, PublishedDate: "2024-01-02T03:04:05Z"},
		{Title: "nerdctl repo", URL: "https://example.com/repo", Content: "Source.", Engines: []string{"github"}, Score: 1.1},
	}, [][]string{{"brave", "Suspended: too many requests"}})
}

// okDo runs a search expected to succeed and returns the envelope.
func okDo(t *testing.T, base string, p search.Params) *search.Envelope {
	t.Helper()
	env, err := search.Do(context.Background(), base, p)
	if err != nil {
		t.Fatalf("search.Do: unexpected error: %v", err)
	}
	if env == nil {
		t.Fatal("search.Do returned no envelope (stub)")
	}
	return env
}

// failedKind asserts that a search failed with the kind the contract names.
// The kind is compared as a string, so a case pinned before the kind exists
// compiles today and fails on the value, not on a missing constant.
func failedKind(t *testing.T, err error, want string) *search.Error {
	t.Helper()
	if err == nil {
		t.Fatalf("no error, want %q", want)
	}
	var se *search.Error
	if !errors.As(err, &se) {
		t.Fatalf("error %T, want *search.Error carrying %q", err, want)
	}
	if string(se.Kind) != want {
		t.Fatalf("kind %q, want %q", se.Kind, want)
	}
	return se
}

func TestRequestShape(t *testing.T) {
	s := testutil.Start(t)
	canned(s)
	base := s.URL

	for _, tt := range []struct {
		name      string
		query     string
		timeRange string
	}{
		{"verbatim bangs and unicode", ":fr !wp Wau Holland über", ""},
		{"time_range present", "nerdctl", "day"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			before := len(s.Requests())
			if _, err := search.Do(context.Background(), base, search.Params{Query: tt.query, TimeRange: tt.timeRange}); err != nil {
				t.Fatalf("search.Do: unexpected error: %v", err)
			}
			seen := s.Requests()
			if len(seen) != before+1 {
				t.Fatalf("sent %d new requests, want exactly 1", len(seen)-before)
			}
			r := seen[len(seen)-1]
			if r.Path != "/search" {
				t.Fatalf("request path %q, want /search", r.Path)
			}
			if got := r.Params.Get("q"); got != tt.query {
				t.Fatalf("q param %q, want the query verbatim %q", got, tt.query)
			}
			if got := r.Params.Get("format"); got != "json" {
				t.Fatalf("format param %q, want json", got)
			}
			wantRange := tt.timeRange
			if got := r.Params.Get("time_range"); got != wantRange {
				t.Fatalf("time_range param %q, want %q (sent only when the flag is set)", got, wantRange)
			}
			if r.UserAgent != "blip/dev" {
				t.Fatalf("User-Agent %q, want blip/<version>", r.UserAgent)
			}
		})
	}
}

func TestEnvelopeShapeAndKeys(t *testing.T) {
	s := testutil.Start(t)
	canned(s)

	env := okDo(t, s.URL, search.Params{Query: "!gh nerdctl"})

	if env.Schema != 1 {
		t.Fatalf("schema %d, want 1", env.Schema)
	}
	// The envelope's query is the instance's echo (bangs consumed), not
	// the sent text.
	if env.Query != "nerdctl" {
		t.Fatalf("query %q, want the echoed %q", env.Query, "nerdctl")
	}
	if len(env.Results) != 3 {
		t.Fatalf("%d results, want 3", len(env.Results))
	}
	r := env.Results[0]
	if r.Title != "nerdctl" || r.URL != "https://example.com/nerdctl" || r.Content != "Docker-compatible CLI for containerd." {
		t.Fatalf("result 0 = %+v", r)
	}
	if r.Engines[0] != "google" {
		t.Fatalf("result 0 engines = %v", r.Engines)
	}
	if r.Published != nil {
		t.Fatalf("published = %v, want null when upstream omits publishedDate", r.Published)
	}
	if env.Results[1].Published != "2024-01-02T03:04:05Z" {
		t.Fatalf("published = %v, want upstream publishedDate passed through", env.Results[1].Published)
	}
	want := [][]string{{"brave", "Suspended: too many requests"}}
	if len(env.UnresponsiveEngines) != 1 || env.UnresponsiveEngines[0][0] != want[0][0] || env.UnresponsiveEngines[0][1] != want[0][1] {
		t.Fatalf("unresponsive_engines = %v, want %v passed through unmodified", env.UnresponsiveEngines, want)
	}

	// The emitted JSON carries exactly the six result keys — the fake's
	// UI-only keys (positions, category, template, parsed_url, engine)
	// must be gone, and the envelope exactly the five envelope keys.
	blob, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(blob, &out); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	wantKeys := []string{"schema", "query", "results", "unresponsive_engines", "unknown_bangs"}
	if len(out) != len(wantKeys) {
		t.Fatalf("envelope keys = %v, want exactly %v", out, wantKeys)
	}
	for _, k := range wantKeys {
		if _, ok := out[k]; !ok {
			t.Fatalf("envelope key %q missing; got %v", k, out)
		}
	}
	var r0 map[string]any
	if res, ok := out["results"].([]any); !ok || len(res) != 3 {
		t.Fatalf("results in JSON: %v", out["results"])
	} else {
		r0 = res[0].(map[string]any)
		wantResKeys := []string{"title", "url", "content", "truncated", "engines", "published"}
		if len(r0) != len(wantResKeys) {
			t.Fatalf("result keys = %v, want exactly %v", r0, wantResKeys)
		}
		for _, k := range wantResKeys {
			if _, ok := r0[k]; !ok {
				t.Fatalf("result key %q missing; got %v", k, r0)
			}
		}
		if _, ok := r0["positions"]; ok {
			t.Fatal("UI-only key positions survived into the result")
		}
	}
}

func TestSanitising(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("x", []testutil.Result{{
		Title:   "Title &amp; more",
		URL:     "https://example.com/x",
		Content: "Some <b>bold</b> \x1b[31mred\x1b[0m &amp; text with a bell \x07 and a NUL \x00.",
		Engines: []string{"google"},
	}}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})

	if env.Results[0].Title != "Title & more" {
		t.Fatalf("title %q, want HTML entities decoded", env.Results[0].Title)
	}
	want := "Some bold red & text with a bell  and a NUL ."
	if env.Results[0].Content != want {
		t.Fatalf("content %q, want tags stripped, ANSI escapes and control characters stripped, entities decoded: %q", env.Results[0].Content, want)
	}
	if env.Results[0].Truncated {
		t.Fatal("truncated = true for a short snippet, want false")
	}
}

func TestContentCapIsFiveHundredRunes(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("x", []testutil.Result{
		{Title: "t", URL: "https://example.com/a", Content: strings.Repeat("a", 600)},
		{Title: "t", URL: "https://example.com/b", Content: strings.Repeat("é", 501)},
		{Title: "t", URL: "https://example.com/c", Content: strings.Repeat("c", 500)},
	}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})

	if got := len([]rune(env.Results[0].Content)); got != 500 {
		t.Fatalf("600-char content capped to %d runes, want 500", got)
	}
	if !env.Results[0].Truncated {
		t.Fatal("600-char content: truncated = false, want true")
	}
	if got := len([]rune(env.Results[1].Content)); got != 500 {
		t.Fatalf("cap must count runes: 501 é became %d runes, want 500 (bytes would be 1000)", got)
	}
	if !env.Results[1].Truncated {
		t.Fatal("501-rune content: truncated = false, want true")
	}
	if got := len([]rune(env.Results[2].Content)); got != 500 {
		t.Fatalf("exactly-500 content changed to %d runes, want untouched 500", got)
	}
	if env.Results[2].Truncated {
		t.Fatal("exactly-500 content: truncated = true, want false")
	}
}

func TestLimitSlicesClientSide(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("x", testutil.Fill(12), nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})
	if len(env.Results) != 10 {
		t.Fatalf("default limit: %d results, want 10", len(env.Results))
	}

	env = okDo(t, s.URL, search.Params{Query: "x", Limit: 5})
	if len(env.Results) != 5 {
		t.Fatalf("--limit 5: %d results, want 5", len(env.Results))
	}

	env = okDo(t, s.URL, search.Params{Query: "x", Limit: 50})
	if len(env.Results) != 12 {
		t.Fatalf("limit above available: %d results, want all 12", len(env.Results))
	}
}

func TestExternalBangIsNeverFollowed(t *testing.T) {
	s := testutil.Start(t)
	const target = "https://duckduckgo.com/?q=x"
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", target)
		w.WriteHeader(http.StatusFound)
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "!!g x"})
	if err == nil {
		t.Fatal("3xx response: no error, want external_bang")
	}
	var se *search.Error
	if !errors.As(err, &se) {
		t.Fatalf("error %T, want *search.Error", err)
	}
	if se.Kind != search.KindExternalBang {
		t.Fatalf("kind %q, want external_bang", se.Kind)
	}
	if se.Target != target {
		t.Fatalf("target %q, want the Location %q", se.Target, target)
	}
	// The redirect is never followed: no second dial, ever.
	if n := len(s.Requests()); n != 1 {
		t.Fatalf("%d requests after a 3xx, want exactly 1 (redirect never followed, target host never dialled)", n)
	}
}

func TestFormatRefusedOn403(t *testing.T) {
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("<html><body>403</body></html>"))
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	if err == nil {
		t.Fatal("403 response: no error, want format_refused")
	}
	var se *search.Error
	if !errors.As(err, &se) {
		t.Fatalf("error %T, want *search.Error", err)
	}
	if se.Kind != search.KindFormatRefused {
		t.Fatalf("kind %q, want format_refused (html-only instance)", se.Kind)
	}
}

func TestHTTPErrorCarriesStatus(t *testing.T) {
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	if err == nil {
		t.Fatal("500 response: no error, want http_error")
	}
	var se *search.Error
	if !errors.As(err, &se) {
		t.Fatalf("error %T, want *search.Error", err)
	}
	if se.Kind != search.KindHTTPError {
		t.Fatalf("kind %q, want http_error", se.Kind)
	}
	if se.Status != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", se.Status)
	}
}

func TestUnreachable(t *testing.T) {
	// A port that is open and then closed: nothing listens there.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := l.Addr().String()
	l.Close()

	_, err = search.Do(context.Background(), "http://"+addr, search.Params{Query: "x"})
	if err == nil {
		t.Fatal("closed port: no error, want unreachable")
	}
	var se *search.Error
	if !errors.As(err, &se) {
		t.Fatalf("error %T, want *search.Error", err)
	}
	if se.Kind != search.KindUnreachable {
		t.Fatalf("kind %q, want unreachable", se.Kind)
	}
}

func TestUnknownBangsFromEchoedQuery(t *testing.T) {
	s := testutil.Start(t)
	// The instance consumed "!wp" and ":fr" but not the typos.
	s.RespondSearch("!gihub nerdctl :zz !gihub", []testutil.Result{
		{Title: "t", URL: "https://example.com/x", Content: "c", Engines: []string{"wikipedia"}},
	}, nil)

	env := okDo(t, s.URL, search.Params{Query: "!gihub nerdctl :zz !gihub !wp :fr"})

	want := []string{"!gihub", ":zz"}
	if len(env.UnknownBangs) != len(want) {
		t.Fatalf("unknown_bangs = %v, want %v (order of appearance, deduplicated)", env.UnknownBangs, want)
	}
	for i := range want {
		if env.UnknownBangs[i] != want[i] {
			t.Fatalf("unknown_bangs = %v, want %v", env.UnknownBangs, want)
		}
	}
}

func TestZeroResults(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("zzz", nil, nil)

	env := okDo(t, s.URL, search.Params{Query: "zzz"})

	if env.Results == nil {
		t.Fatal("results is nil, want an empty (non-nil) slice")
	}
	if len(env.Results) != 0 {
		t.Fatalf("%d results, want 0", len(env.Results))
	}
}

// Cases pinned by review 0016 for the task 1 diff.

func TestBaseWithPathPrefix(t *testing.T) {
	for _, base := range []string{
		"http://127.0.0.1:1/searx", // placeholder, replaced below
	} {
		_ = base
	}
	s := testutil.Start(t)
	s.RespondSearch("x", []testutil.Result{{Title: "t", URL: "https://example.com/x", Content: "c", Engines: []string{"google"}}}, nil)

	for _, base := range []string{s.URL + "/searx", s.URL + "/searx/", s.URL + "/"} {
		env := okDo(t, base, search.Params{Query: "x"})
		if len(env.Results) != 1 {
			t.Fatalf("base %q: %d results, want 1", base, len(env.Results))
		}
		seen := s.Requests()
		last := seen[len(seen)-1]
		wantPath := "/searx/search"
		if base == s.URL+"/" {
			wantPath = "/search"
		}
		if last.Path != wantPath {
			t.Fatalf("base %q: request path %q, want %q", base, last.Path, wantPath)
		}
		if last.Params.Get("q") != "x" || last.Params.Get("format") != "json" {
			t.Fatalf("base %q: params %v", base, last.Params)
		}
	}
}

func TestHTMLOnly200IsInvalidResponse(t *testing.T) {
	// The instance answered; the body is not a format=json search response.
	// That is invalid_response, never unreachable (DESIGN §6, 2026-11-28).
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<html><body>not json</body></html>"))
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	failedKind(t, err, "invalid_response")
}

func TestNonSearchJSON200IsInvalidResponse(t *testing.T) {
	for _, body := range []string{"{}", "null", `{"query":"x"}`} {
		s := testutil.Start(t)
		s.Respond(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, body)
		})

		_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
		if err == nil {
			t.Fatalf("200 body %s: no error, want invalid_response (a usable search response carries results)", body)
		}
		failedKind(t, err, "invalid_response")
	}
}

func TestEmptyListsMarshalledNeverNull(t *testing.T) {
	s := testutil.Start(t)
	// No engines on the result, no unresponsive_engines, no bangs left.
	s.RespondSearch("x", []testutil.Result{{Title: "t", URL: "https://example.com/x", Content: "c"}}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})
	blob, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(blob, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got, ok := out["unresponsive_engines"].([]any); !ok || got == nil {
		t.Fatalf("unresponsive_engines marshalled as %T, want []", out["unresponsive_engines"])
	}
	if got, ok := out["unknown_bangs"].([]any); !ok || got == nil {
		t.Fatalf("unknown_bangs marshalled as %T, want []", out["unknown_bangs"])
	}
	res := out["results"].([]any)
	r0 := res[0].(map[string]any)
	if got, ok := r0["engines"].([]any); !ok || got == nil {
		t.Fatalf("result engines marshalled as %T, want []", r0["engines"])
	}

	// The zero-results envelope too: results itself never null.
	s2 := testutil.Start(t)
	s2.RespondSearch("zzz", nil, nil)
	env2 := okDo(t, s2.URL, search.Params{Query: "zzz"})
	blob2, err := json.Marshal(env2)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(blob2), `"results":[]`) {
		t.Fatalf("zero results marshalled %s, want results:[] never null", blob2)
	}
}

func TestSanitiseOrder(t *testing.T) {
	s := testutil.Start(t)
	// 120 runes of tags + 480 runes of text: after sanitising the content
	// is 480 runes, under the cap, so not truncated. The cap counts the
	// sanitised text, not the raw field.
	s.RespondSearch("x", []testutil.Result{
		{Title: "t", URL: "https://example.com/a", Content: strings.Repeat("<b>", 40) + strings.Repeat("x", 480)},
		{Title: "t", URL: "https://example.com/b", Content: "&lt;b&gt;x"},
	}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})

	if got := env.Results[0].Content; got != strings.Repeat("x", 480) {
		t.Fatalf("content after tag strip is %d runes, want exactly the 480 x's (cap applies to sanitised text)", len([]rune(got)))
	}
	if env.Results[0].Truncated {
		t.Fatal("480 sanitised runes: truncated = true, want false")
	}
	// An escaped tag is visible text: tags are stripped before entities
	// are decoded, and decoding must not resurrect markup for stripping.
	if got := env.Results[1].Content; got != "<b>x" {
		t.Fatalf("escaped-tag content %q, want the decoded literal %q", got, "<b>x")
	}
}

func TestTagWithQuotedGTStrips(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("x", []testutil.Result{{
		Title:   "t",
		URL:     "https://example.com/x",
		Content: `See <a title="a>b">link</a> here`,
		Engines: []string{"google"},
	}}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})
	if want := "See link here"; env.Results[0].Content != want {
		t.Fatalf("content %q, want %q (a quoted > is part of the tag, not text)", env.Results[0].Content, want)
	}
}

func TestC1CSIIsStripped(t *testing.T) {
	s := testutil.Start(t)
	// U+009B is the 8-bit C1 form of CSI; the whole escape sequence,
	// parameters and terminator, must go, not just the control rune.
	s.RespondSearch("x", []testutil.Result{{
		Title:   "t",
		URL:     "https://example.com/x",
		Content: "fl\u009b31mred text",
		Engines: []string{"google"},
	}}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})
	if want := "flred text"; env.Results[0].Content != want {
		t.Fatalf("content %q, want %q (C1 CSI sequence stripped with its parameters)", env.Results[0].Content, want)
	}
}

// Cases pinned by review 0018 for the fix-forward 0017 diff.

func TestResultsNullIsInvalidResponse(t *testing.T) {
	// The key is present but null: an instance anomaly, not an empty
	// search. blip distinguishes "no results" (exit 3) from "the body is
	// not a usable search response" (exit 5, invalid_response); a null
	// results value is the latter.
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"query":"x","results":null}`)
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	if err == nil {
		t.Fatal(`200 with "results":null: no error, want invalid_response`)
	}
	failedKind(t, err, "invalid_response")
}

func TestResultsWrongShapeIsInvalidResponse(t *testing.T) {
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"query":"x","results":5}`)
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	if err == nil {
		t.Fatal(`200 with "results":5: no error, want invalid_response`)
	}
	failedKind(t, err, "invalid_response")
}

func TestBareAngleBracketStaysVisible(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("x", []testutil.Result{{
		Title:   "t",
		URL:     "https://example.com/x",
		Content: "a < b and 3 < 5",
		Engines: []string{"google"},
	}}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})
	if want := "a < b and 3 < 5"; env.Results[0].Content != want {
		t.Fatalf("content %q, want %q (a < that does not start a tag is text)", env.Results[0].Content, want)
	}
}

func TestCommentStrippedWithInnerGT(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("x", []testutil.Result{{
		Title:   "t",
		URL:     "https://example.com/x",
		Content: "x<!-- a > b -->y",
		Engines: []string{"google"},
	}}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})
	if want := "xy"; env.Results[0].Content != want {
		t.Fatalf("content %q, want %q (a comment, quoted > included, is not text)", env.Results[0].Content, want)
	}
}

func TestEntityDecodeIsSinglePass(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("x", []testutil.Result{{
		Title:   "t",
		URL:     "https://example.com/x",
		Content: "&amp;lt;b&amp;gt;x",
		Engines: []string{"google"},
	}}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})
	if want := "&lt;b&gt;x"; env.Results[0].Content != want {
		t.Fatalf("content %q, want %q (entities decode once, not recursively)", env.Results[0].Content, want)
	}
}

func TestUnterminatedCSISwallowsTail(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("x", []testutil.Result{{
		Title:   "t",
		URL:     "https://example.com/x",
		Content: "fl\u009b31",
		Engines: []string{"google"},
	}}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})
	// Terminal semantics: an unterminated CSI consumes to the end of the
	// text, so its parameters never leak into the snippet.
	if want := "fl"; env.Results[0].Content != want {
		t.Fatalf("content %q, want %q (unterminated CSI swallows its tail)", env.Results[0].Content, want)
	}
}

// Cases pinned by review 0020 for the fix-forward 0019 diff.

func TestUnterminatedCSIConsumesTrailingText(t *testing.T) {
	for _, tt := range []struct {
		name    string
		content string
		want    string
	}{
		// A non-class rune after the parameters is not a final byte:
		// terminal semantics consume to the end, they do not stop and
		// resume text mid-sequence.
		{"c1 with non-ascii tail", "fl\u009b31é après", "fl"},
		{"esc with non-ascii tail", "a\x1b[31文b", "a"},
		{"esc unterminated at end", "fl\x1b[31", "fl"},
		// Entities decode before the ANSI pass, so the escaped form of
		// the same tail must go too.
		{"c1 with entity tail", "fl\u009b31&#233;", "fl"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := testutil.Start(t)
			s.RespondSearch("x", []testutil.Result{{
				Title: "t", URL: "https://example.com/x",
				Content: tt.content, Engines: []string{"google"},
			}}, nil)
			env := okDo(t, s.URL, search.Params{Query: "x"})
			if env.Results[0].Content != tt.want {
				t.Fatalf("content %q, want %q (unterminated CSI consumes its tail)", env.Results[0].Content, tt.want)
			}
		})
	}
}

func TestResultsKeyIsCaseSensitive(t *testing.T) {
	// encoding/json matches field names case-insensitively; a response
	// spelling "Results" is not a SearXNG format=json response, and
	// usability requires the upstream key as the instance writes it. A 2xx
	// whose body is not a usable search response is invalid_response, never
	// unreachable (DESIGN §6, 2026-11-28).
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"query":"x","Results":[]}`)
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	if err == nil {
		t.Fatal(`200 with "Results": no error, want invalid_response (not the upstream key)`)
	}
	failedKind(t, err, "invalid_response")
}

func TestWhitespaceAroundNullResultsIsInvalidResponse(t *testing.T) {
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, "{\"query\":\"x\",\"results\":\n null }")
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	if err == nil {
		t.Fatal("200 with whitespace-padded null results: no error, want invalid_response")
	}
	failedKind(t, err, "invalid_response")
}

// Cases pinned by review 0022 for the fix-forward 0021 diff.

func TestTrailingJunkAfterJSONIsInvalidResponse(t *testing.T) {
	// The body is read once and unmarshalled strictly: one JSON value is
	// the whole response, and bytes after it mean the instance did not
	// answer a clean format=json response — invalid_response, not
	// unreachable.
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"query":"x","results":[]}junk`)
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	if err == nil {
		t.Fatal("200 with trailing junk after the JSON value: no error, want invalid_response")
	}
	failedKind(t, err, "invalid_response")
}

func TestEntityEncodedIntroducerStrips(t *testing.T) {
	// Entities decode before the ANSI pass, so an entity-encoded ESC
	// introduces a real CSI sequence.
	s := testutil.Start(t)
	s.RespondSearch("x", []testutil.Result{{
		Title: "t", URL: "https://example.com/x",
		Content: "fl&#27;[31é après", Engines: []string{"google"},
	}}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})
	if want := "fl"; env.Results[0].Content != want {
		t.Fatalf("content %q, want %q (entity-encoded introducer strips as CSI)", env.Results[0].Content, want)
	}
}

func TestTerminatedC1KeepsMultibyteText(t *testing.T) {
	// The consume-to-end tail only applies to an unterminated sequence:
	// a terminated one strips exactly itself and multibyte text after
	// the final byte survives.
	s := testutil.Start(t)
	s.RespondSearch("x", []testutil.Result{{
		Title: "t", URL: "https://example.com/x",
		Content: "fl\u009b31mé après", Engines: []string{"google"},
	}}, nil)

	env := okDo(t, s.URL, search.Params{Query: "x"})
	if want := "flé après"; env.Results[0].Content != want {
		t.Fatalf("content %q, want %q (terminated C1 strips exactly itself)", env.Results[0].Content, want)
	}
}

func TestShortBodyIsInvalidResponse(t *testing.T) {
	// The transport lies about Content-Length and closes early: the body
	// read fails, so the instance answered but the body is not a usable
	// search response — invalid_response, not unreachable.
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.Write([]byte(`{"query":"x","results":[`))
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	if err == nil {
		t.Fatal("short body: no error, want invalid_response")
	}
	failedKind(t, err, "invalid_response")
}

// Cases pinned by job 0092 for the M5 task 1 diff: the instance surface
// doctor leans on — /healthz, /config and the per-engine probe.

// shortCtxTimeout is the caller's ctx for the asleep cases: short enough
// that no client budget (1 s dial, 5 s / 20 s totals) can be what ends the
// call.
const shortCtxTimeout = 50 * time.Millisecond

// ctxHonourBound bounds a call whose caller ctx expires at shortCtxTimeout.
// It is far under the 1 s dial budget: a client that honours its ctx
// returns in tens of milliseconds, one that waits for a budget does not.
const ctxHonourBound = 500 * time.Millisecond

// shortCtx returns a context that expires after shortCtxTimeout.
func shortCtx(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), shortCtxTimeout)
	t.Cleanup(cancel)
	return ctx
}

// asleep is a handler that sleeps for d before answering: only the caller's
// ctx can end the call in time.
func asleep(d time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(d)
		fmt.Fprint(w, "{}")
	}
}

// onlyRequest fails unless exactly one request was recorded, to path. Every
// frozen call below must have reached its endpoint; the fake records a
// request before the handler runs, so an aborted call is counted too.
func onlyRequest(t *testing.T, s *testutil.SearXNG, path string) testutil.Request {
	t.Helper()
	seen := s.Requests()
	if len(seen) != 1 {
		t.Fatalf("%d requests recorded, want exactly 1 to %s", len(seen), path)
	}
	if seen[0].Path != path {
		t.Fatalf("request path %q, want %q", seen[0].Path, path)
	}
	return seen[0]
}

func TestHealthzStatusCodes(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		want   bool
	}{
		{"200", http.StatusOK, true},
		{"404", http.StatusNotFound, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := testutil.Start(t)
			s.RespondHealthz(tt.status)

			if got := search.Healthz(context.Background(), s.URL); got != tt.want {
				t.Fatalf("healthz %d: Healthz = %v, want %v", tt.status, got, tt.want)
			}
			onlyRequest(t, s, "/healthz")
		})
	}
}

func TestHealthzAsleep(t *testing.T) {
	s := testutil.Start(t)
	s.Respond(asleep(500 * time.Millisecond))

	ctx := shortCtx(t)
	start := time.Now()
	got := search.Healthz(ctx, s.URL)
	elapsed := time.Since(start)

	if got {
		t.Fatal("asleep /healthz: Healthz = true, want false")
	}
	if elapsed >= ctxHonourBound {
		t.Fatalf("asleep /healthz: Healthz took %v, want well under a second (the caller's ctx ends the call, not a budget)", elapsed)
	}
	onlyRequest(t, s, "/healthz")
}

func TestConfigDecode(t *testing.T) {
	engines := []testutil.Engine{
		{Name: "brave", Enabled: true},
		{Name: "duckduckgo", Enabled: false},
		{Name: "wikipedia", Enabled: true},
	}
	s := testutil.Start(t)
	// /search stays canned: doctor installs /healthz and /config next to the
	// search response, and all three paths must answer at once.
	s.RespondSearch("blip-doctor", testutil.Fill(1), nil)
	s.RespondHealthz(http.StatusOK)
	s.RespondConfig("2024.11.1+5f1c2d9", true, true, engines)

	// The canned body carries extra keys at the top level and per engine,
	// with limiter in the upstream object shape; the client must drop the
	// extras by not decoding them.
	body := testutil.ConfigBody("2024.11.1+5f1c2d9", true, true, engines)
	var top map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &top); err != nil {
		t.Fatalf("config body is not a JSON object: %v", err)
	}
	if len(top) <= 4 {
		t.Fatalf("config body carries %d top-level keys, want the four payload keys plus extras: %s", len(top), body)
	}
	var limiter map[string]json.RawMessage
	if err := json.Unmarshal(top["limiter"], &limiter); err != nil {
		t.Fatalf("config body limiter is not an object (upstream shape): %v", err)
	}
	if _, ok := limiter["enabled"]; !ok {
		t.Fatalf("config body limiter has no enabled key: %v", limiter)
	}
	var perEngine []map[string]json.RawMessage
	if err := json.Unmarshal(top["engines"], &perEngine); err != nil {
		t.Fatalf("config body engines: %v", err)
	}
	for i, e := range perEngine {
		if len(e) <= 2 {
			t.Fatalf("config body engine %d carries %d keys, want name/enabled plus extras: %v", i, len(e), e)
		}
	}

	cfg, err := search.Config(context.Background(), s.URL)
	if err != nil {
		t.Fatalf("search.Config: unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatal("search.Config returned no config (stub)")
	}
	if cfg.Version != "2024.11.1+5f1c2d9" {
		t.Fatalf("version %q, want /config's version verbatim", cfg.Version)
	}
	if !cfg.Limiter {
		t.Fatal("limiter = false, want /config's limiter.enabled (upstream limiter is an object, the payload bool is the nested field)")
	}
	if !cfg.PublicInstance {
		t.Fatal("public_instance = false, want /config's bool")
	}
	if len(cfg.Engines) != len(engines) {
		t.Fatalf("%d engines, want %d", len(cfg.Engines), len(engines))
	}
	for i, want := range engines {
		if cfg.Engines[i].Name != want.Name || cfg.Engines[i].Enabled != want.Enabled {
			t.Fatalf("engine %d = {%q, %v}, want {%q, %v} in the body's order", i,
				cfg.Engines[i].Name, cfg.Engines[i].Enabled, want.Name, want.Enabled)
		}
	}
	onlyRequest(t, s, "/config")
}

func TestConfigErrors(t *testing.T) {
	for _, tt := range []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"404", func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		}},
		{"malformed json", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"version":"2024.11.1`)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := testutil.Start(t)
			s.Respond(tt.handler)

			if _, err := search.Config(context.Background(), s.URL); err == nil {
				t.Fatalf("config %s: no error, want error", tt.name)
			}
			onlyRequest(t, s, "/config")
		})
	}
}

func TestConfigAsleep(t *testing.T) {
	s := testutil.Start(t)
	s.Respond(asleep(500 * time.Millisecond))

	if _, err := search.Config(shortCtx(t), s.URL); err == nil {
		t.Fatal("asleep /config: no error, want error (the caller's ctx is honoured)")
	}
	onlyRequest(t, s, "/config")
}

// Cases pinned by job 0096 from review 0094: a usable /config carries the
// engines key as a non-null array (DESIGN §8, DECISIONS 2026-11-25);
// version, limiter and public_instance decode as found. The bodies are
// hand-written, never testutil.ConfigBody: the point is the absence or the
// nullness of the engines key, which ConfigBody always renders.

func TestConfigUsabilityErrors(t *testing.T) {
	for _, tt := range []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"config 200 body {}", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{}`)
		}},
		{`config 200 {"engines": null}`, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"engines": null}`)
		}},
		// Review 0098's uncovered cases, pinned by job 0099: the literal
		// lowercase key, the null that present scalars must not rescue,
		// whitespace around null, and the whole body being null.
		{`config 200 {"Engines": [{"name":"brave","enabled":true}]}`, func(w http.ResponseWriter, r *http.Request) {
			// encoding/json matches struct fields case-insensitively, so the
			// case-variant spelling decodes cleanly; usability requires the
			// upstream key, which only the raw-object probe enforces.
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"Engines":[{"name":"brave","enabled":true}]}`)
		}},
		{`config 200 scalars present, {"engines": null}`, func(w http.ResponseWriter, r *http.Request) {
			// Present scalars must not rescue a null engines key.
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"version":"2024.11.1+5f1c2d9","limiter":{"enabled":true},"public_instance":true,"engines":null}`)
		}},
		{`config 200 {"engines": whitespace-padded null}`, func(w http.ResponseWriter, r *http.Request) {
			// usableEngines trims before comparing with null, mirroring
			// TestWhitespaceAroundNullResultsIsUnreachable for Do's results.
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, "{\"engines\":\n null }")
		}},
		{`config 200 top-level null`, func(w http.ResponseWriter, r *http.Request) {
			// Unmarshalling null into the raw-object map leaves it nil with no
			// error, so the engines key is absent: not a zero-value success.
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `null`)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := testutil.Start(t)
			s.Respond(tt.handler)

			if _, err := search.Config(context.Background(), s.URL); err == nil {
				t.Fatalf("%s: no error, want error (/config without engines as a non-null array is not usable)", tt.name)
			}
			onlyRequest(t, s, "/config")
		})
	}
}

func TestConfigUsabilityDecode(t *testing.T) {
	for _, tt := range []struct {
		name    string
		handler http.HandlerFunc
		engines []search.InstanceEngine
	}{
		{
			name: "config 200 engines present, scalars absent",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"engines":[{"name":"brave","enabled":true},{"name":"duckduckgo","enabled":false},{"name":"wikipedia","enabled":true}]}`)
			},
			engines: []search.InstanceEngine{
				{Name: "brave", Enabled: true},
				{Name: "duckduckgo", Enabled: false},
				{Name: "wikipedia", Enabled: true},
			},
		},
		{
			name: `config 200 {"engines": []}`,
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"engines": []}`)
			},
			engines: []search.InstanceEngine{},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := testutil.Start(t)
			s.Respond(tt.handler)

			cfg, err := search.Config(context.Background(), s.URL)
			if err != nil {
				t.Fatalf("%s: unexpected error: %v (engines as a non-null array is usable; absent scalars decode as zero)", tt.name, err)
			}
			if cfg == nil {
				t.Fatalf("%s: search.Config returned no config, want the decoded payload", tt.name)
			}
			if cfg.Version != "" {
				t.Fatalf("%s: version %q, want \"\" (the body carries no version key)", tt.name, cfg.Version)
			}
			if cfg.Limiter {
				t.Fatalf("%s: limiter = true, want false (the body carries no limiter key)", tt.name)
			}
			if cfg.PublicInstance {
				t.Fatalf("%s: public_instance = true, want false (the body carries no public_instance key)", tt.name)
			}
			if len(cfg.Engines) != len(tt.engines) {
				t.Fatalf("%s: %d engines, want %d", tt.name, len(cfg.Engines), len(tt.engines))
			}
			for i, want := range tt.engines {
				if cfg.Engines[i].Name != want.Name || cfg.Engines[i].Enabled != want.Enabled {
					t.Fatalf("%s: engine %d = {%q, %v}, want {%q, %v} in the body's order", tt.name, i,
						cfg.Engines[i].Name, cfg.Engines[i].Enabled, want.Name, want.Enabled)
				}
			}
		})
	}
}

func TestProbeRequestShape(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("blip-doctor", testutil.Fill(1), nil)

	_ = search.Probe(context.Background(), s.URL, "brave")
	r := onlyRequest(t, s, "/search")

	if got := r.Params.Get("q"); got != "blip-doctor" {
		t.Fatalf("q param %q, want blip-doctor", got)
	}
	if got := r.Params.Get("format"); got != "json" {
		t.Fatalf("format param %q, want json", got)
	}
	if got := r.Params.Get("engines"); got != "brave" {
		t.Fatalf("engines param %q, want the probed engine name", got)
	}
	if r.UserAgent != "blip/dev" {
		t.Fatalf("User-Agent %q, want blip/<version>", r.UserAgent)
	}
	// A probe carries no time range: the param is absent, not merely empty.
	if _, ok := r.Params["time_range"]; ok {
		t.Fatalf("time_range param present (%q), want absent", r.Params.Get("time_range"))
	}
}

func TestProbeCountsRawResults(t *testing.T) {
	s := testutil.Start(t)
	s.RespondSearch("blip-doctor", testutil.Fill(15), nil)
	// Installing the canned /healthz and /config after the /search response
	// must not uninstall it: the fake serves all three paths at once.
	s.RespondHealthz(http.StatusOK)
	s.RespondConfig("2024.11.1+5f1c2d9", true, true, []testutil.Engine{{Name: "brave", Enabled: true}})

	res := search.Probe(context.Background(), s.URL, "brave")
	if !res.OK {
		t.Fatalf("probe of a 200 search response: OK = false, want true (error %q)", res.Error)
	}
	if res.Results != 15 {
		t.Fatalf("results = %d, want the raw upstream 15 (the probe never applies search.Do's 10 cap)", res.Results)
	}
	onlyRequest(t, s, "/search")
}

func TestProbeUnresponsiveEngineReason(t *testing.T) {
	s := testutil.Start(t)
	const reason = "Suspended: too many requests"
	s.RespondSearch("blip-doctor", testutil.Fill(1), [][]string{{"brave", reason}})

	res := search.Probe(context.Background(), s.URL, "brave")
	if res.OK {
		t.Fatal("probe of an unresponsive engine: OK = true, want false")
	}
	if res.Error != reason {
		t.Fatalf("error %q, want the unresponsive reason verbatim %q", res.Error, reason)
	}
	onlyRequest(t, s, "/search")
}

func TestProbeHTTPError(t *testing.T) {
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	res := search.Probe(context.Background(), s.URL, "brave")
	if res.OK {
		t.Fatal("probe of a 500: OK = true, want false")
	}
	if res.Error != "http 500" {
		t.Fatalf("error %q, want %q", res.Error, "http 500")
	}
	onlyRequest(t, s, "/search")
}

func TestProbe302NeverFollowed(t *testing.T) {
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "https://duckduckgo.com/?q=blip-doctor")
		w.WriteHeader(http.StatusFound)
	})

	res := search.Probe(context.Background(), s.URL, "brave")
	if res.OK {
		t.Fatal("probe of a 302: OK = true, want false")
	}
	if res.Error != "http 302" {
		t.Fatalf("error %q, want %q", res.Error, "http 302")
	}
	// The redirect is never followed: no second dial, ever.
	onlyRequest(t, s, "/search")
}

func TestProbeAsleep(t *testing.T) {
	s := testutil.Start(t)
	s.Respond(asleep(500 * time.Millisecond))

	res := search.Probe(shortCtx(t), s.URL, "brave")
	if res.OK {
		t.Fatal("asleep /search: OK = true, want false")
	}
	if res.Error != "context deadline exceeded" {
		t.Fatalf("error %q, want %q", res.Error, "context deadline exceeded")
	}
	onlyRequest(t, s, "/search")
}

func TestProbeLatencyMS(t *testing.T) {
	okFake := testutil.Start(t)
	okFake.RespondSearch("blip-doctor", testutil.Fill(1), nil)
	ok := search.Probe(context.Background(), okFake.URL, "brave")
	if !ok.OK {
		t.Fatalf("canned 200: OK = false, want true (error %q); the ok half needs a real ok probe", ok.Error)
	}
	if ok.LatencyMS < 0 {
		t.Fatalf("ok probe: latency_ms = %d, want >= 0", ok.LatencyMS)
	}
	onlyRequest(t, okFake, "/search")

	failFake := testutil.Start(t)
	failFake.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	failed := search.Probe(context.Background(), failFake.URL, "brave")
	if failed.OK {
		t.Fatal("500: OK = true, want false; the failed half needs a real failed probe")
	}
	if failed.LatencyMS < 0 {
		t.Fatalf("failed probe: latency_ms = %d, want >= 0", failed.LatencyMS)
	}
	onlyRequest(t, failFake, "/search")
}

// Cases pinned by job 0095 from review 0094's uncovered list: compositions
// of the job-0092 rules on the instance surface.

func TestProbeUnresponsiveOtherEngine(t *testing.T) {
	s := testutil.Start(t)
	// Another engine is unresponsive; the probe names brave. The check is by
	// name, so the entry never fails this probe.
	s.RespondSearch("blip-doctor", testutil.Fill(3), [][]string{{"google", "Suspended: too many requests"}})

	res := search.Probe(context.Background(), s.URL, "brave")
	if !res.OK {
		t.Fatalf("probe with another engine unresponsive: OK = false, want true (error %q)", res.Error)
	}
	if res.Error != "" {
		t.Fatalf("error %q, want empty: google's unresponsive entry is not brave's", res.Error)
	}
	if res.Results != 3 {
		t.Fatalf("results = %d, want the raw upstream 3", res.Results)
	}
	onlyRequest(t, s, "/search")
}

func TestInstanceSurface302(t *testing.T) {
	const target = "https://duckduckgo.com/?q=blip-doctor"
	redirect := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", target)
		w.WriteHeader(http.StatusFound)
	}

	t.Run("healthz", func(t *testing.T) {
		s := testutil.Start(t)
		s.Respond(redirect)

		if search.Healthz(context.Background(), s.URL) {
			t.Fatal("302 /healthz: Healthz = true, want false")
		}
		onlyRequest(t, s, "/healthz")
	})

	t.Run("config", func(t *testing.T) {
		s := testutil.Start(t)
		s.Respond(redirect)

		if _, err := search.Config(context.Background(), s.URL); err == nil {
			t.Fatal("302 /config: no error, want error")
		}
		onlyRequest(t, s, "/config")
	})
}

func TestInstanceSurfacePathPrefix(t *testing.T) {
	s := testutil.Start(t)
	engines := []testutil.Engine{
		{Name: "brave", Enabled: true},
		{Name: "google", Enabled: false},
	}
	s.RespondHealthz(http.StatusOK)
	s.RespondConfig("2024.11.1+5f1c2d9", true, true, engines)
	s.RespondSearch("blip-doctor", testutil.Fill(1), nil)
	base := s.URL + "/searx"

	if !search.Healthz(context.Background(), base) {
		t.Fatal("prefixed /healthz: Healthz = false, want true")
	}
	cfg, err := search.Config(context.Background(), base)
	if err != nil {
		t.Fatalf("prefixed /config: unexpected error: %v", err)
	}
	if cfg.Version != "2024.11.1+5f1c2d9" {
		t.Fatalf("version %q, want /config's version verbatim", cfg.Version)
	}
	if len(cfg.Engines) != len(engines) {
		t.Fatalf("%d engines, want %d", len(cfg.Engines), len(engines))
	}
	res := search.Probe(context.Background(), base, "brave")
	if !res.OK {
		t.Fatalf("prefixed /search: OK = false, want true (error %q)", res.Error)
	}

	seen := s.Requests()
	want := []string{"/searx/healthz", "/searx/config", "/searx/search"}
	if len(seen) != len(want) {
		t.Fatalf("%d requests recorded, want %d in call order", len(seen), len(want))
	}
	for i, path := range want {
		if seen[i].Path != path {
			t.Fatalf("request %d path %q, want %q", i, seen[i].Path, path)
		}
	}
}

func TestInstanceSurfaceBadBase(t *testing.T) {
	s := testutil.Start(t)
	// The fake's own host under a non-http(s) scheme: a dial would be
	// recorded, so the zero-request assertion is real.
	ftpBase := "ftp://" + strings.TrimPrefix(s.URL, "http://")
	const hostless = "http://"

	if search.Healthz(context.Background(), ftpBase) {
		t.Fatal("non-http(s) base: Healthz = true, want false")
	}
	if seen := s.Requests(); len(seen) != 0 {
		t.Fatalf("non-http(s) base: %d requests recorded, want none", len(seen))
	}

	if _, err := search.Config(context.Background(), hostless); err == nil {
		t.Fatal("hostless base: Config error = nil, want error")
	}
	if seen := s.Requests(); len(seen) != 0 {
		t.Fatalf("hostless base: %d requests recorded, want none", len(seen))
	}

	res := search.Probe(context.Background(), hostless, "brave")
	if res.OK {
		t.Fatal("hostless base: OK = true, want false")
	}
	if res.Error == "" {
		t.Fatal("hostless base: error empty, want non-empty")
	}
	if seen := s.Requests(); len(seen) != 0 {
		t.Fatalf("hostless base: %d requests recorded, want none", len(seen))
	}
}

// Cases pinned by job 0277 for the M9 task 7 diff (DESIGN §8, revised
// 2026-11-28): the doctor instance surface's body and echo bounds. The wire
// shapes were measured through the real pipeline before pinning: the over-cap
// fixtures are valid bodies today (they decode), so the failures below are the
// missing bound, not a malformed shape.

// doctorCap is the instance-facing body cap (maxBodyBytes in search.go,
// unexported from this external test package). doctorEchoRunes is the bound on
// both echoed engine fields, engines[].name and engines[].error.
const (
	doctorCap       = 8 << 20
	doctorEchoRunes = 500
)

func TestConfigBodyOverCapIsUnusable(t *testing.T) {
	// A valid /config over the 8 MiB cap is not a success: the CLI maps the
	// error to config.unreadable and omits the probe-only keys.
	s := testutil.Start(t)
	body := testutil.ConfigBody(strings.Repeat("v", doctorCap+1024), false, false,
		[]testutil.Engine{{Name: "brave", Enabled: true}})
	t.Logf("fixture: %d-byte valid /config, %d bytes over the 8 MiB cap", len(body), len(body)-doctorCap)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})

	cfg, err := search.Config(context.Background(), s.URL)
	if err == nil {
		t.Fatal("a /config over the 8 MiB cap: no error, want an error (not a success)")
	}
	if cfg != nil {
		t.Fatal("a /config over the 8 MiB cap returned a config alongside the error, want nil")
	}
	onlyRequest(t, s, "/config")
}

func TestPreflightBodyOverCapIsUnreachable(t *testing.T) {
	// A body over the cap is one more way a 2xx body is unusable for the
	// preflight: search.unavailable, the existing KindUnreachable. The
	// fixture carries the results key, so today it passes the results-key
	// check; the missing bound is what this pin measures.
	s := testutil.Start(t)
	body := `{"query":"blip-doctor","results":[{"title":"t","url":"https://example.com/x","content":"` +
		strings.Repeat("a", doctorCap+1024) + `"}]}`
	t.Logf("fixture: %d-byte valid /search body, %d bytes over the 8 MiB cap", len(body), len(body)-doctorCap)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})

	err := search.Preflight(context.Background(), s.URL)
	failedKind(t, err, "unreachable")
	onlyRequest(t, s, "/search")
}

func TestProbeBodyOverCapIsNotOK(t *testing.T) {
	// A per-engine probe body over the cap is not ok, and its error names the
	// cap. The wording is the writer's; the structure is the pin.
	s := testutil.Start(t)
	body := `{"query":"blip-doctor","results":[{"title":"t","url":"https://example.com/x","content":"` +
		strings.Repeat("a", doctorCap+1024) + `"}]}`
	t.Logf("fixture: %d-byte valid /search body, %d bytes over the 8 MiB cap", len(body), len(body)-doctorCap)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})

	res := search.Probe(context.Background(), s.URL, "brave")
	if res.OK {
		t.Fatal("a probe body over the 8 MiB cap: OK = true, want false")
	}
	if !strings.Contains(res.Error, "8 MiB") {
		t.Fatalf("probe error %q does not name the 8 MiB cap", res.Error)
	}
	onlyRequest(t, s, "/search")
}

func TestConfigEngineNameAtCapKeepsFullName(t *testing.T) {
	// A huge engine name rides in a /config body exactly at the cap, so the
	// body bound cuts nothing here. The name is the engine's identity, not its
	// display value: Config returns it complete, and the 500-rune cap belongs
	// to doctor's emitted engines[].name alone (DESIGN §8, revised for M14).
	s := testutil.Start(t)
	base := testutil.ConfigBody("", false, false, []testutil.Engine{{Name: "", Enabled: true}})
	name := "engine-" + strings.Repeat("n", doctorCap-len(base)-len("engine-"))
	body := testutil.ConfigBody("", false, false, []testutil.Engine{{Name: name, Enabled: true}})
	if len(body) != doctorCap {
		t.Fatalf("fixture: %d-byte /config, want exactly the 8 MiB cap (%d)", len(body), doctorCap)
	}
	t.Logf("fixture: %d-rune engine name, %d-byte /config exactly at the 8 MiB cap", len([]rune(name)), len(body))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})

	cfg, err := search.Config(context.Background(), s.URL)
	if err != nil {
		t.Fatalf("at-cap /config: unexpected error: %v (the bound cuts, it does not error)", err)
	}
	if len(cfg.Engines) != 1 {
		t.Fatalf("%d engines, want 1", len(cfg.Engines))
	}
	got := cfg.Engines[0].Name
	if got != name {
		t.Fatalf("engine name returned as %d runes (prefix %.20q), want the upstream name complete (%d runes)",
			len([]rune(got)), got, len([]rune(name)))
	}
	if !cfg.Engines[0].Enabled {
		t.Fatal("enabled = false, want the upstream true")
	}
	onlyRequest(t, s, "/config")
}

func TestProbeUnresponsiveReasonCappedAtFiveHundredRunes(t *testing.T) {
	// The reason rides in a probe body exactly at the cap: the body bound cuts
	// nothing, the error echo alone is capped at 500 runes.
	s := testutil.Start(t)
	results := []testutil.Result{{
		Title: "t", URL: "https://example.com/x", Content: "c", Engines: []string{"google"},
	}}
	base := testutil.SearchBody("blip-doctor", results, [][]string{{"brave", ""}})
	reason := "Suspended: " + strings.Repeat("r", doctorCap-len(base)-len("Suspended: "))
	body := testutil.SearchBody("blip-doctor", results, [][]string{{"brave", reason}})
	if len(body) != doctorCap {
		t.Fatalf("fixture: %d-byte /search body, want exactly the 8 MiB cap (%d)", len(body), doctorCap)
	}
	t.Logf("fixture: %d-rune unresponsive reason, %d-byte /search body exactly at the 8 MiB cap", len([]rune(reason)), len(body))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})

	res := search.Probe(context.Background(), s.URL, "brave")
	if res.OK {
		t.Fatal("a probe naming the engine unresponsive: OK = true, want false")
	}
	want := string([]rune(reason)[:doctorEchoRunes])
	if res.Error != want {
		t.Fatalf("error echoed as %d runes, want exactly the reason's first %d runes",
			len([]rune(res.Error)), doctorEchoRunes)
	}
	onlyRequest(t, s, "/search")
}

func TestProbeTransportErrorBoundedAtFiveHundredRunes(t *testing.T) {
	// An unreachable instance whose URL embeds an over-cap engine name: the
	// transport error is the double echo, so it is bounded at 500 runes.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := l.Addr().String()
	l.Close()

	name := strings.Repeat("e", doctorCap)
	res := search.Probe(context.Background(), "http://"+addr, name)
	if res.OK {
		t.Fatal("unreachable instance: OK = true, want false")
	}
	t.Logf("fixture: %d-rune engine name in the URL; measured transport error %d runes",
		len([]rune(name)), utf8.RuneCountInString(res.Error))
	if res.Error == "" {
		t.Fatal("unreachable instance: error empty, want the transport error")
	}
	if got := utf8.RuneCountInString(res.Error); got > doctorEchoRunes {
		t.Fatalf("transport error %d runes, want at most %d (the URL's engine-name echo is bounded)", got, doctorEchoRunes)
	}
}

func TestConfigAtCapStillDecodes(t *testing.T) {
	// The bound cuts, it does not error: a minimal valid /config padded to
	// exactly 8 MiB still decodes.
	s := testutil.Start(t)
	base := testutil.ConfigBody("", false, false, []testutil.Engine{{Name: "brave", Enabled: true}})
	version := strings.Repeat("v", doctorCap-len(base))
	body := testutil.ConfigBody(version, false, false, []testutil.Engine{{Name: "brave", Enabled: true}})
	if len(body) != doctorCap {
		t.Fatalf("fixture: %d-byte /config, want exactly the 8 MiB cap (%d)", len(body), doctorCap)
	}
	t.Logf("fixture: %d-byte /config exactly at the 8 MiB cap (%d-rune version)", len(body), len([]rune(version)))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})

	cfg, err := search.Config(context.Background(), s.URL)
	if err != nil {
		t.Fatalf("at-cap /config: unexpected error: %v (the bound cuts, it does not error)", err)
	}
	if cfg.Version != version {
		t.Fatalf("version echoed as %d runes, want the upstream %d runes", len([]rune(cfg.Version)), len([]rune(version)))
	}
	if len(cfg.Engines) != 1 || cfg.Engines[0].Name != "brave" {
		t.Fatalf("engines = %+v, want the one short upstream engine", cfg.Engines)
	}
	onlyRequest(t, s, "/config")
}

// Cases pinned by job 0280 from reviewer job 0279's uncovered list:
// compositions of the same body and echo bounds that the 0277 pins above
// measure one at a time.

func TestProbeReasonCappedByRunesNotBytes(t *testing.T) {
	// A 600-rune reason of two-byte runes: the echo is the first 500 runes,
	// 1000 bytes, still valid UTF-8. A byte-based cut at 500 or 1000 bytes
	// would leave 250 runes or split a rune, so this pins the unit too.
	s := testutil.Start(t)
	reason := strings.Repeat("é", 600)
	body := testutil.SearchBody("blip-doctor", testutil.Fill(1), [][]string{{"brave", reason}})
	if len(body) > doctorCap {
		t.Fatalf("fixture: %d-byte /search body, want under the 8 MiB cap (%d)", len(body), doctorCap)
	}
	t.Logf("fixture: %d-byte /search body under the 8 MiB cap, %d-rune (%d-byte) reason",
		len(body), len([]rune(reason)), len(reason))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})

	res := search.Probe(context.Background(), s.URL, "brave")
	if res.OK {
		t.Fatal("a probe naming the engine unresponsive: OK = true, want false")
	}
	t.Logf("measured: error %d runes / %d bytes, valid UTF-8 %v",
		len([]rune(res.Error)), len(res.Error), utf8.ValidString(res.Error))
	want := string([]rune(reason)[:doctorEchoRunes])
	if res.Error != want {
		t.Fatalf("error echoed as %d runes, want exactly the reason's first %d runes",
			len([]rune(res.Error)), doctorEchoRunes)
	}
	if got := len([]rune(res.Error)); got != doctorEchoRunes {
		t.Fatalf("error is %d runes, want %d", got, doctorEchoRunes)
	}
	if got := len(res.Error); got != 2*doctorEchoRunes {
		t.Fatalf("error is %d bytes, want %d (500 two-byte runes)", got, 2*doctorEchoRunes)
	}
	if !utf8.ValidString(res.Error) {
		t.Fatal("error is not valid UTF-8: the cut split a rune")
	}
	onlyRequest(t, s, "/search")
}

func TestConfigTwoEnginesKeepFullNames(t *testing.T) {
	// A 501-rune name in the first of two engines: the list keeps the body's
	// order, both names arrive complete with their enabled bits, and the
	// second entry is untouched — the long name is one rune over the display
	// cap, so Config must not clip it; the short "brave" is the control and
	// shares no prefix with it.
	s := testutil.Start(t)
	overCap := strings.Repeat("n", 501)
	engines := []testutil.Engine{
		{Name: overCap, Enabled: true},
		{Name: "brave", Enabled: false},
	}
	body := testutil.ConfigBody("", false, false, engines)
	t.Logf("fixture: %d-byte /config under the 8 MiB cap, engines[0].name %d runes, engines[1] {%q, false}",
		len(body), len([]rune(overCap)), "brave")
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})

	cfg, err := search.Config(context.Background(), s.URL)
	if err != nil {
		t.Fatalf("/config with a 501-rune name: unexpected error: %v", err)
	}
	if len(cfg.Engines) != 2 {
		t.Fatalf("%d engines, want 2 in the body's order", len(cfg.Engines))
	}
	if got := cfg.Engines[0].Name; got != overCap {
		t.Fatalf("engines[0].name returned as %d runes, want the upstream name complete (%d runes)",
			len([]rune(got)), len([]rune(overCap)))
	}
	if !cfg.Engines[0].Enabled {
		t.Fatal("engines[0].enabled = false, want the upstream true")
	}
	if cfg.Engines[1].Name != "brave" || cfg.Engines[1].Enabled {
		t.Fatalf("engines[1] = {%q, %v}, want {\"brave\", false} unchanged",
			cfg.Engines[1].Name, cfg.Engines[1].Enabled)
	}
	onlyRequest(t, s, "/config")
}

func TestProbeBodyOverCapPrecedesUnresponsiveReason(t *testing.T) {
	// The body bound is read before the unresponsive decode: a body over the
	// cap that also names the probed engine is a cap failure, not the reason.
	s := testutil.Start(t)
	results := []testutil.Result{{
		Title: "t", URL: "https://example.com/x",
		Content: strings.Repeat("a", doctorCap+1024), Engines: []string{"google"},
	}}
	body := testutil.SearchBody("blip-doctor", results, [][]string{{"brave", "Suspended"}})
	if len(body) <= doctorCap {
		t.Fatalf("fixture: %d-byte /search body, want over the 8 MiB cap (%d)", len(body), doctorCap)
	}
	t.Logf("fixture: %d-byte valid /search body, %d bytes over the 8 MiB cap, unresponsive_engines [brave, Suspended]",
		len(body), len(body)-doctorCap)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})

	res := search.Probe(context.Background(), s.URL, "brave")
	if res.OK {
		t.Fatal("a probe body over the 8 MiB cap: OK = true, want false")
	}
	t.Logf("measured: error %q", res.Error)
	if !strings.Contains(res.Error, "8 MiB") {
		t.Fatalf("probe error %q does not name the 8 MiB cap", res.Error)
	}
	if strings.Contains(res.Error, "Suspended") {
		t.Fatalf("probe error %q carries the unresponsive reason; the body bound precedes the unresponsive decode", res.Error)
	}
	onlyRequest(t, s, "/search")
}

func TestPreflightAndProbeAtCapStillSucceed(t *testing.T) {
	// The bound cuts, it does not error: one valid /search body padded to
	// exactly 8 MiB passes both surfaces (the at-cap decode was pinned only
	// for /config above).
	results := []testutil.Result{{
		Title: "t", URL: "https://example.com/x", Content: "", Engines: []string{"google"},
	}}
	base := testutil.SearchBody("blip-doctor", results, nil)
	results[0].Content = strings.Repeat("a", doctorCap-len(base))
	body := testutil.SearchBody("blip-doctor", results, nil)
	if len(body) != doctorCap {
		t.Fatalf("fixture: %d-byte /search body, want exactly the 8 MiB cap (%d)", len(body), doctorCap)
	}
	t.Logf("fixture: %d-byte valid /search body exactly at the 8 MiB cap, one result", len(body))

	pre := testutil.Start(t)
	pre.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})
	if err := search.Preflight(context.Background(), pre.URL); err != nil {
		t.Fatalf("at-cap /search preflight: unexpected error: %v (the bound cuts, it does not error)", err)
	}
	onlyRequest(t, pre, "/search")

	probe := testutil.Start(t)
	probe.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})
	res := search.Probe(context.Background(), probe.URL, "brave")
	t.Logf("measured: preflight error nil, probe ok=%v results=%d error=%q", res.OK, res.Results, res.Error)
	if !res.OK {
		t.Fatalf("at-cap /search probe: OK = false (error %q), want true", res.Error)
	}
	if res.Results != 1 {
		t.Fatalf("results = %d, want the body's one result", res.Results)
	}
	onlyRequest(t, probe, "/search")
}

func TestProbeMatchesUncappedEngineName(t *testing.T) {
	// The unresponsive match uses the name as requested; only the echoed
	// Error is capped. A 600-rune name with the short reason "Suspended"
	// must fail the probe with exactly that reason.
	s := testutil.Start(t)
	name := strings.Repeat("e", 600)
	body := testutil.SearchBody("blip-doctor", testutil.Fill(1), [][]string{{name, "Suspended"}})
	t.Logf("fixture: %d-rune engine name, %d-byte /search body under the 8 MiB cap listing it as unresponsive",
		len([]rune(name)), len(body))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	})

	res := search.Probe(context.Background(), s.URL, name)
	if res.OK {
		t.Fatal("a probe naming the engine unresponsive: OK = true, want false")
	}
	t.Logf("measured: error %q (%d runes)", res.Error, len([]rune(res.Error)))
	if res.Error != "Suspended" {
		t.Fatalf("error %q, want the unresponsive reason verbatim %q", res.Error, "Suspended")
	}
	seen := onlyRequest(t, s, "/search")
	t.Logf("fixture: the probe sent engines=%d runes, matching the body's entry",
		len([]rune(seen.Params.Get("engines"))))
}

// Cases pinned by job 0212 from architect job 0173 task 6 (D10/D11): the
// envelope's result set is exactly six keys — score is deleted, not
// renamed, the array position is the rank — and a result whose url is not
// a parseable http(s) URL with a non-empty host is dropped before limit
// slicing, so a drop never consumes the limit (DESIGN §6, DECISIONS
// 2026-11-27).

// hostlessResult is one canned result whose upstream url is set verbatim:
// the fake passes the url through, exactly as a real instance sends the
// brave-shell class.
func hostlessResult(url string) testutil.Result {
	return testutil.Result{Title: "shell", URL: url, Content: "hostless shell", Engines: []string{"brave"}}
}

func TestHostlessResultsEmptyEnvelope(t *testing.T) {
	s := testutil.Start(t)
	// Ten results, every url outside the rule: the brave-shell class, the
	// empty url, a host under a non-http(s) scheme, a relative path and a
	// protocol-relative url. The exit-3 half of the case is the CLI's — it
	// already exits 3 when the envelope carries no results — so this pins
	// the empty envelope.
	shells := []string{
		"http:///go/v1/dest?x=1",
		"http:///go/v1/dest?x=2",
		"https:///go/v1/dest?x=3",
		"http://",
		"https://",
		"",
		"ftp://example.com/x",
		"/path",
		"//example.com/x",
		"mailto:agent@example.com",
	}
	rs := make([]testutil.Result, len(shells))
	for i, u := range shells {
		rs[i] = hostlessResult(u)
	}
	s.RespondSearch("!brave nerdctl", rs, nil)

	env := okDo(t, s.URL, search.Params{Query: "!brave nerdctl"})

	if env.Results == nil {
		t.Fatal("every result dropped: results is nil, want an empty (non-nil) slice")
	}
	if len(env.Results) != 0 {
		t.Fatalf("%d results survived, want all 10 hostless shells dropped", len(env.Results))
	}

	blob, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(blob, &out); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	res, ok := out["results"].([]any)
	if !ok || len(res) != 0 {
		t.Fatalf("results marshalled as %#v, want an empty array", out["results"])
	}
	if !strings.Contains(string(blob), `"results":[]`) {
		t.Fatalf("envelope marshals %s, want results:[]", blob)
	}
}

func TestHostlessResultDroppedAmongGood(t *testing.T) {
	s := testutil.Start(t)
	good := testutil.Fill(3)
	s.RespondSearch("nerdctl", []testutil.Result{
		good[0],
		hostlessResult("http:///go/v1/dest?x=1"),
		good[1],
		good[2],
	}, nil)

	env := okDo(t, s.URL, search.Params{Query: "nerdctl"})

	if len(env.Results) != len(good) {
		t.Fatalf("%d results, want the %d good ones (the hostless shell dropped)", len(env.Results), len(good))
	}
	for i, want := range good {
		if env.Results[i].URL != want.URL || env.Results[i].Title != want.Title {
			t.Fatalf("result %d = {%q, %q}, want the good result {%q, %q} in upstream order", i,
				env.Results[i].Title, env.Results[i].URL, want.Title, want.URL)
		}
	}
}

func TestDropDoesNotConsumeLimit(t *testing.T) {
	s := testutil.Start(t)
	good := testutil.Fill(4)
	// The hostless shell is first upstream: without the pre-limit drop it
	// would take one of the three slots.
	rs := append([]testutil.Result{hostlessResult("http:///go/v1/dest?x=1")}, good...)
	s.RespondSearch("nerdctl", rs, nil)

	env := okDo(t, s.URL, search.Params{Query: "nerdctl", Limit: 3})

	want := good[:3]
	if len(env.Results) != len(want) {
		t.Fatalf("--limit 3 with one dropped among four good: %d results, want exactly %d (a drop never consumes the limit)", len(env.Results), len(want))
	}
	for i, w := range want {
		if env.Results[i].URL != w.URL || env.Results[i].Title != w.Title {
			t.Fatalf("--limit 3 result %d = {%q, %q}, want the good result {%q, %q} in upstream order", i,
				env.Results[i].Title, env.Results[i].URL, w.Title, w.URL)
		}
	}
}

func TestResultKeySetExactlySix(t *testing.T) {
	s := testutil.Start(t)
	canned(s)

	env := okDo(t, s.URL, search.Params{Query: "!gh nerdctl"})

	blob, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(blob, &out); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	res, ok := out["results"].([]any)
	if !ok || len(res) != 3 {
		t.Fatalf("results in JSON: %#v, want the three canned results", out["results"])
	}
	want := []string{"title", "url", "content", "truncated", "engines", "published"}
	sort.Strings(want)
	for i, raw := range res {
		r, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("result %d in JSON: %T, want an object", i, raw)
		}
		if _, ok := r["score"]; ok {
			t.Fatalf("result %d carries a score key (%v); score is deleted, not renamed — the array position is the rank", i, r)
		}
		got := make([]string, 0, len(r))
		for k := range r {
			got = append(got, k)
		}
		sort.Strings(got)
		if !slices.Equal(got, want) {
			t.Fatalf("result %d keys = %v, want exactly %v", i, got, want)
		}
	}
}

// Cases pinned by job 0215 from review 0214's uncovered list: the drop and
// limit rules of job 0212 measured through the cases the suite left out.

func TestDefaultLimitWithPreLimitDrop(t *testing.T) {
	s := testutil.Start(t)
	good := testutil.Fill(11)
	// The hostless shell is first upstream: the default limit's ten slots
	// are filled from the eleven good results, never by the drop.
	rs := append([]testutil.Result{hostlessResult("http:///go/v1/dest?x=1")}, good...)
	s.RespondSearch("nerdctl", rs, nil)

	env := okDo(t, s.URL, search.Params{Query: "nerdctl"})

	want := good[:10]
	if len(env.Results) != len(want) {
		t.Fatalf("default limit with one drop among eleven good: %d results, want exactly %d", len(env.Results), len(want))
	}
	for i, w := range want {
		if env.Results[i].URL != w.URL || env.Results[i].Title != w.Title {
			t.Fatalf("result %d = {%q, %q}, want the good result {%q, %q} in upstream order", i,
				env.Results[i].Title, env.Results[i].URL, w.Title, w.URL)
		}
	}
}

func TestDropPredicateShapes(t *testing.T) {
	// The three url shapes the hostless shell list misses: userinfo with an
	// empty host, a port-only authority (Hostname empty), and a url that
	// does not parse at all. Each is dropped as one result; an unparseable
	// url is not an unreachable whole search.
	for _, tt := range []struct {
		name string
		url  string
	}{
		{"userinfo empty host", "https://user:pw@/go/x"},
		{"port-only authority", "http://:8080/x"},
		{"unparseable host", "https://exa mple.com/x"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := testutil.Start(t)
			good := testutil.Fill(2)
			s.RespondSearch("nerdctl", []testutil.Result{good[0], hostlessResult(tt.url), good[1]}, nil)

			env := okDo(t, s.URL, search.Params{Query: "nerdctl"})

			if len(env.Results) != len(good) {
				t.Fatalf("%s among two good: %d results, want the two good ones (one result dropped)", tt.name, len(env.Results))
			}
			for i, w := range good {
				if env.Results[i].URL != w.URL || env.Results[i].Title != w.Title {
					t.Fatalf("%s: result %d = {%q, %q}, want the good result {%q, %q} in upstream order", tt.name, i,
						env.Results[i].Title, env.Results[i].URL, w.Title, w.URL)
				}
			}
		})
	}
}

func TestStringScoreIsNotASearchFailure(t *testing.T) {
	s := testutil.Start(t)
	// The fake's SearchBody renders score as a number, so the body is
	// hand-written in the same shape; rawResult never decodes score, so a
	// string there is dropped like every other unknown key.
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"query":"nerdctl","number_of_results":999,"results":[`+
			`{"title":"good","url":"https://example.com/good","content":"good","engine":"google","engines":["google"],"score":3.2,"positions":[1],"category":"general","template":"default.html","parsed_url":["https","example.com","/good","","",""]},`+
			`{"title":"odd score","url":"https://example.com/odd","content":"odd","engine":"brave","engines":["brave"],"score":"n/a","positions":[2],"category":"general","template":"default.html","parsed_url":["https","example.com","/odd","","",""]}`+
			`],"answers":[],"corrections":[],"infoboxes":[],"suggestions":[],"unresponsive_engines":[]}`)
	})

	env := okDo(t, s.URL, search.Params{Query: "nerdctl"})

	wantURLs := []string{"https://example.com/good", "https://example.com/odd"}
	if len(env.Results) != len(wantURLs) {
		t.Fatalf(`a string score: %d results, want both %d (a non-numeric score is not a search failure)`, len(env.Results), len(wantURLs))
	}
	for i, want := range wantURLs {
		if env.Results[i].URL != want {
			t.Fatalf("result %d url = %q, want %q in upstream order", i, env.Results[i].URL, want)
		}
	}

	blob, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(blob, &out); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	res, ok := out["results"].([]any)
	if !ok || len(res) != len(wantURLs) {
		t.Fatalf("results in JSON: %#v, want both results", out["results"])
	}
	want := []string{"title", "url", "content", "truncated", "engines", "published"}
	sort.Strings(want)
	for i, raw := range res {
		r, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("result %d in JSON: %T, want an object", i, raw)
		}
		if _, ok := r["score"]; ok {
			t.Fatalf("result %d carries a score key (%v); score is deleted from the envelope", i, r)
		}
		got := make([]string, 0, len(r))
		for k := range r {
			got = append(got, k)
		}
		sort.Strings(got)
		if !slices.Equal(got, want) {
			t.Fatalf("result %d keys = %v, want exactly %v", i, got, want)
		}
	}
}

// Cases pinned by job 0270 for the M9 task 6 diff (DESIGN §6, 2026-11-28):
// the instance-facing body cap, the instance's own redirect, and the
// envelope's field bounds. Every oversized-field fixture stays under the
// 8 MiB body cap — an oversized field rides inside the largest body the cap
// admits, because a body over the cap is itself too_large.

func TestSameOriginRedirectIsUnexpectedRedirect(t *testing.T) {
	// The instance redirecting is not a `!!` bang: a relative Location is
	// unexpected_redirect (4) and is never followed.
	s := testutil.Start(t)
	const target = "/search2?q=x"
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", target)
		w.WriteHeader(http.StatusFound)
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	failedKind(t, err, "unexpected_redirect")
	if n := len(s.Requests()); n != 1 {
		t.Fatalf("%d requests after a same-origin 302, want exactly 1 (the target is not followed)", n)
	}
}

func TestBodyOverCapIsTooLarge(t *testing.T) {
	// A valid search response over the 8 MiB cap is refused rather than
	// decoded: too_large (5), never a parsed envelope.
	s := testutil.Start(t)
	body := `{"query":"x","results":[{"title":"t","url":"https://example.com/x","content":"` +
		strings.Repeat("a", (8<<20)+1024) + `"}]}`
	t.Logf("fixture: %d-byte valid /search body, %d bytes over the 8 MiB cap", len(body), len(body)-(8<<20))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	})

	_, err := search.Do(context.Background(), s.URL, search.Params{Query: "x"})
	failedKind(t, err, "too_large")
}

// bodyFieldRunes is the size of an oversized result field in the envelope
// cases: as large as the field can be while the whole response still fits
// the 8 MiB body cap (the JSON wrapper adds a few hundred bytes).
const bodyFieldRunes = (8 << 20) - (64 << 10)

func TestTitleCappedAtFiveHundredRunes(t *testing.T) {
	s := testutil.Start(t)
	fixture := testutil.SearchBody("x", []testutil.Result{{
		Title:   strings.Repeat("t", bodyFieldRunes),
		URL:     "https://example.com/x",
		Content: "c",
		Engines: []string{"google"},
	}}, nil)
	t.Logf("fixture: %d-rune title, %d-byte /search body (under the 8 MiB cap)", bodyFieldRunes, len(fixture))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(fixture))
	})

	env := okDo(t, s.URL, search.Params{Query: "x"})

	if got := len([]rune(env.Results[0].Title)); got != 500 {
		t.Fatalf("oversized title capped to %d runes, want 500", got)
	}
	if !env.Results[0].Truncated {
		t.Fatal("oversized title: truncated = false, want true (the flag covers title as well as content)")
	}
	if env.Results[0].Content != "c" {
		t.Fatalf("content %q, want the short content untouched", env.Results[0].Content)
	}
}

func TestOversizedResultURLDroppedBeforeLimit(t *testing.T) {
	// A url over 4096 runes is dropped by the usability rule before the
	// limit is sliced: the oversized result consumes no slot.
	s := testutil.Start(t)
	oversized := "https://example.com/" + strings.Repeat("u", bodyFieldRunes)
	fillers := testutil.Fill(10)
	upstream := append([]testutil.Result{{Title: "oversized", URL: oversized, Content: "c", Engines: []string{"google"}}}, fillers...)
	fixture := testutil.SearchBody("x", upstream, nil)
	t.Logf("fixture: %d-rune url, %d-byte /search body, %d fillers", len([]rune(oversized)), len(fixture), len(fillers))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(fixture))
	})

	env := okDo(t, s.URL, search.Params{Query: "x", Limit: 10})

	if len(env.Results) != len(fillers) {
		t.Fatalf("%d results, want the %d fillers: the dropped result consumes no limit slot", len(env.Results), len(fillers))
	}
	for i, want := range fillers {
		if env.Results[i].URL != want.URL || env.Results[i].Title != want.Title {
			t.Fatalf("result %d = {%q, %d-rune url}, want the filler {%q, %q} in upstream order", i,
				env.Results[i].Title, len([]rune(env.Results[i].URL)), want.Title, want.URL)
		}
	}
}

func TestPublishedPassesScalarsOnly(t *testing.T) {
	// published is upstream "publishedDate" passed through as a JSON scalar
	// only: a number and a short string survive, an array or an object is
	// null.
	s := testutil.Start(t)
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"query":"x","results":[`+
			`{"title":"num","url":"https://example.com/num","content":"c","engines":["google"],"publishedDate":42},`+
			`{"title":"str","url":"https://example.com/str","content":"c","engines":["google"],"publishedDate":"2024-01-02"},`+
			`{"title":"arr","url":"https://example.com/arr","content":"c","engines":["google"],"publishedDate":[1,2]},`+
			`{"title":"obj","url":"https://example.com/obj","content":"c","engines":["google"],"publishedDate":{"y":2024}}`+
			`]}`)
	})

	env := okDo(t, s.URL, search.Params{Query: "x"})

	if len(env.Results) != 4 {
		t.Fatalf("%d results, want 4", len(env.Results))
	}
	// The envelope's JSON is the contract: a scalar passes through as it
	// arrived, an array or an object is null.
	blob, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	var out struct {
		Results []struct {
			Published json.RawMessage `json:"published"`
		} `json:"results"`
	}
	if err := json.Unmarshal(blob, &out); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	want := []string{"42", `"2024-01-02"`, "null", "null"}
	for i, w := range want {
		got := string(out.Results[i].Published)
		if got != w {
			t.Fatalf("result %d published marshals as %s, want %s (a JSON scalar passes through; an array or object is null)", i, got, w)
		}
	}
}

func TestOversizedPublishedStringIsNull(t *testing.T) {
	s := testutil.Start(t)
	fixture := testutil.SearchBody("x", []testutil.Result{{
		Title:         "t",
		URL:           "https://example.com/x",
		Content:       "c",
		Engines:       []string{"google"},
		PublishedDate: strings.Repeat("p", bodyFieldRunes),
	}}, nil)
	t.Logf("fixture: %d-rune published string, %d-byte /search body (under the 8 MiB cap)", bodyFieldRunes, len(fixture))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(fixture))
	})

	env := okDo(t, s.URL, search.Params{Query: "x"})

	if got := env.Results[0].Published; got != nil {
		s, _ := got.(string)
		t.Fatalf("an oversized published string stays a %T of %d runes, want null", got, len([]rune(s)))
	}
	if env.Results[0].Title != "t" || env.Results[0].Content != "c" {
		t.Fatalf("result = {%q, %q}, want the rest of the result untouched", env.Results[0].Title, env.Results[0].Content)
	}
}

func TestUnresponsiveEnginesEmittedWhole(t *testing.T) {
	// 20 000 small entries are well under the 8 MiB body cap: the array is
	// passed through whole, bounded by the body cap and not truncated by the
	// stderr warning cap.
	s := testutil.Start(t)
	entries := make([][]string, 20000)
	for i := range entries {
		entries[i] = []string{fmt.Sprintf("engine%d", i), "Suspended"}
	}
	fixture := testutil.SearchBody("x", []testutil.Result{{Title: "t", URL: "https://example.com/x", Content: "c", Engines: []string{"google"}}}, entries)
	t.Logf("fixture: %d unresponsive_engines entries, %d-byte /search body (under the 8 MiB cap)", len(entries), len(fixture))
	s.Respond(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(fixture))
	})

	env := okDo(t, s.URL, search.Params{Query: "x"})

	if len(env.UnresponsiveEngines) != len(entries) {
		t.Fatalf("unresponsive_engines carries %d entries, want all %d (bounded by the body cap)", len(env.UnresponsiveEngines), len(entries))
	}
}
