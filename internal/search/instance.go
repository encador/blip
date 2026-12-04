package search

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/encador/blip/internal/egress"
)

// The M5 doctor instance surface (DESIGN §8): one GET /healthz, one GET
// /config and one per-engine probe search. All three share the search
// client's shape — the base URL's host is the egress rule's only allowed
// host, a 3xx is an answer and never a followed redirect, and the caller's
// ctx is honoured because it rides on the request while the client's own
// total only applies when nothing earlier ends the call.

// The doctor budgets (DESIGN §8), the client's own bounds; the constants
// live here because the surface does.
const (
	healthzDialTimeout  = 1 * time.Second
	healthzTotalTimeout = 5 * time.Second
	configDialTimeout   = 1 * time.Second
	configTotalTimeout  = 20 * time.Second
	probeDialTimeout    = 1 * time.Second
	probeTotalTimeout   = 20 * time.Second
)

// maxEchoRunes caps every probe's Error (DESIGN §8), the transport message
// included — that message embeds the request URL, which carries the engine
// name, so an unbounded error would echo an over-cap name. The name itself
// is the engine's identity and is never capped here; doctor caps only the
// value it emits as engines[].name.
const maxEchoRunes = 500

// InstanceEngine is one /config engine entry: name and enabled only;
// every other upstream key is dropped by not being decoded. Name is the
// exact decoded value (DESIGN §8): selection, request construction, and
// unresponsive matching use it in full, and doctor caps only the display.
type InstanceEngine struct {
	Name    string
	Enabled bool
}

// InstanceConfig is the decoded /config payload: version verbatim,
// limiter.enabled (upstream limiter is an object), public_instance, and
// the engine list in the body's order.
type InstanceConfig struct {
	Version        string
	Limiter        bool
	PublicInstance bool
	Engines        []InstanceEngine
}

// ProbeResult is one per-engine probe: OK is request-level (2xx with the
// engine absent from unresponsive_engines), Results the raw upstream
// count (no cap), Error the unresponsive reason, else "http <status>" or
// the transport error, capped at 500 runes because doctor echoes it
// (DESIGN §8), LatencyMS the whole request's wall time.
type ProbeResult struct {
	OK        bool
	Results   int
	Error     string
	LatencyMS int
}

// rawInstanceConfig is the subset of the upstream /config response the
// client reads; every other key is dropped by not being decoded (the
// same envelope pattern as rawEnvelope). Limiter is an object upstream,
// whose enabled field is the payload bool.
type rawInstanceConfig struct {
	Version string `json:"version"`
	Limiter struct {
		Enabled bool `json:"enabled"`
	} `json:"limiter"`
	PublicInstance bool `json:"public_instance"`
	Engines        []struct {
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	} `json:"engines"`
}

// Healthz reports whether the instance answered /healthz with a usable
// status. Every failure folds into false.
func Healthz(ctx context.Context, base string) bool {
	endpoint, host, err := instanceURL(base, "/healthz", nil)
	if err != nil {
		return false
	}

	resp, err := instanceGet(ctx, endpoint, host, healthzDialTimeout, healthzTotalTimeout)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode >= 200 && resp.StatusCode <= 299
}

// Config fetches and decodes the instance's /config. A usable answer is
// 2xx, decodable JSON and `engines` present as a non-null array; a non-2xx
// (3xx included, never followed), a body over the 8 MiB cap, a body missing
// any of those, a transport error or a bad base URL is an error (the CLI
// folds any of them into config.unreadable). The three scalars decode as
// found: absent means their zero value, never an error.
func Config(ctx context.Context, base string) (*InstanceConfig, error) {
	endpoint, host, err := instanceURL(base, "/config", nil)
	if err != nil {
		return nil, err
	}

	resp, err := instanceGet(ctx, endpoint, host, configDialTimeout, configTotalTimeout)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("search: /config answered http %d", resp.StatusCode)
	}

	body, tooLarge, err := readBounded(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("search: reading /config: %w", err)
	}
	if tooLarge {
		return nil, fmt.Errorf("search: /config body over the %d MiB cap", maxBodyBytes>>20)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, fmt.Errorf("search: /config is not usable JSON: %w", err)
	}

	// The engines key is probed on the raw object, the resultsValue
	// precedent: encoding/json matches struct fields case-insensitively, so
	// {"Engines": []} would decode cleanly. Usability requires the upstream
	// spelling, and the key present as a non-null array.
	enginesRaw, present := fields["engines"]
	if !present || !usableEngines(enginesRaw) {
		return nil, fmt.Errorf("search: /config carries no engines key as a non-null array")
	}

	var raw rawInstanceConfig
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("search: /config is not usable JSON: %w", err)
	}

	cfg := &InstanceConfig{
		Version:        raw.Version,
		Limiter:        raw.Limiter.Enabled,
		PublicInstance: raw.PublicInstance,
		Engines:        make([]InstanceEngine, 0, len(raw.Engines)),
	}
	for _, e := range raw.Engines {
		cfg.Engines = append(cfg.Engines, InstanceEngine{Name: e.Name, Enabled: e.Enabled})
	}
	return cfg, nil
}

// usableEngines reports whether the /config engines value can hold an
// engine list: the key must be present (not a nil RawMessage) and must not
// be JSON null, which unmarshals cleanly but carries no list. A wrongly
// shaped value is rejected by the caller's unmarshal.
func usableEngines(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

// Probe runs one per-engine probe search: GET /search with q=blip-doctor,
// format=json and engines=<name>, and no time_range ever. OK is
// request-level; Results is the raw upstream count, never search.Do's cap.
func Probe(ctx context.Context, base, name string) (res ProbeResult) {
	start := time.Now()
	defer func() {
		// The echo bound on the way out covers every failure path below,
		// the unresponsive reason and the "http <status>" included.
		res.Error, _ = capRunes(res.Error, maxEchoRunes)
		ms := int(time.Since(start).Milliseconds())
		if ms < 0 {
			ms = 0
		}
		res.LatencyMS = ms
	}()

	values := url.Values{}
	values.Set("q", "blip-doctor")
	values.Set("format", "json")
	values.Set("engines", name)

	endpoint, host, err := instanceURL(base, "/search", values)
	if err != nil {
		res.Error = err.Error()
		return res
	}

	resp, err := instanceGet(ctx, endpoint, host, probeDialTimeout, probeTotalTimeout)
	if err != nil {
		res.Error = transportMessage(err)
		return res
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		res.Error = fmt.Sprintf("http %d", resp.StatusCode)
		return res
	}

	body, tooLarge, err := readBounded(resp.Body)
	if err != nil {
		res.Error = transportMessage(err)
		return res
	}
	if tooLarge {
		res.Error = fmt.Sprintf("search: /search response body over the %d MiB cap", maxBodyBytes>>20)
		return res
	}

	// The raw body, decoded for the two fields the probe needs: the raw
	// result list (counted, never capped or sanitised) and the instance's
	// own unresponsive list. search.Do would cap at 10 and is not reused.
	var raw struct {
		UnresponsiveEngines [][]string        `json:"unresponsive_engines"`
		Results             []json.RawMessage `json:"results"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		res.Error = fmt.Sprintf("search: unusable /search response: %v", err)
		return res
	}

	res.Results = len(raw.Results)
	for _, entry := range raw.UnresponsiveEngines {
		if len(entry) == 0 || entry[0] != name {
			continue
		}
		// The reason is passed through verbatim; an entry without one is
		// an unreported failure, not an ok probe.
		if len(entry) > 1 {
			res.Error = entry[1]
		}
		return res
	}
	res.OK = true
	return res
}

// Preflight checks that the instance answers a format=json search at all
// (DESIGN §8): one GET /search?q=blip-doctor&format=json with no engines
// parameter. A 403 is KindFormatRefused; any other non-2xx (3xx included,
// never followed) is KindHTTPError; a transport error, a bad base URL or a
// 2xx body that is over the 8 MiB cap or fails the results-key checks below
// is KindUnreachable.
// Usability reuses search.Do's results steps verbatim, and nothing else: the
// raw results-key probe, so a body without the upstream results spelling, or
// a null one, is a failure, and then the unmarshal of that raw value into
// []rawResult — search.Do's own results decode — so a wrongly shaped value
// ({"results":5}) and an entry no search result can be ({"results":[1,"x"]})
// are failures too. That narrower scope is deliberate: search.Do's
// rawEnvelope decode, which additionally rejects a 2xx whose
// unresponsive_engines or query is wrongly shaped, is not mirrored here, so
// such a body passes the preflight. The preflight never checks
// unresponsive_engines, and never caps or sanitises: the decoded list is
// discarded, only its decodability matters.
func Preflight(ctx context.Context, base string) error {
	values := url.Values{}
	values.Set("q", "blip-doctor")
	values.Set("format", "json")

	endpoint, host, err := instanceURL(base, "/search", values)
	if err != nil {
		return &Error{Kind: KindUnreachable}
	}

	resp, err := instanceGet(ctx, endpoint, host, probeDialTimeout, probeTotalTimeout)
	if err != nil {
		return &Error{Kind: KindUnreachable}
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusForbidden:
		return &Error{Kind: KindFormatRefused}
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return &Error{Kind: KindHTTPError, Status: resp.StatusCode}
	}

	body, tooLarge, err := readBounded(resp.Body)
	if err != nil || tooLarge {
		return &Error{Kind: KindUnreachable}
	}
	resultsRaw, ok := resultsValue(body)
	if !ok {
		return &Error{Kind: KindUnreachable}
	}
	// search.Do's results decode, verbatim: the same []rawResult target, so a
	// non-list value and an entry-level type error both fail here exactly as
	// they fail search.Do. The decoded list is discarded; only its
	// decodability matters.
	var results []rawResult
	if err := json.Unmarshal(resultsRaw, &results); err != nil {
		return &Error{Kind: KindUnreachable}
	}
	return nil
}

// readBounded reads one instance response body, the search.Do pattern: at
// most maxBodyBytes+1 bytes, so reaching the extra byte means the body is
// over the cap and the rest is abandoned unread. The bound cuts, it does not
// error: an at-cap body comes back whole.
func readBounded(body io.Reader) (b []byte, tooLarge bool, err error) {
	b, err = io.ReadAll(io.LimitReader(body, maxBodyBytes+1))
	if err != nil {
		return nil, false, err
	}
	return b, len(b) > maxBodyBytes, nil
}

// instanceURL builds <base><path> with values as the query and returns the
// instance host the egress rule is built from. The base rules are
// searchURL's: http or https only, a host is required, and a trailing
// slash on the base does not double up.
func instanceURL(base, path string, values url.Values) (endpoint, host string, err error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", "", errBadScheme
	}
	if u.Hostname() == "" {
		return "", "", errNoHost
	}

	u.Path = strings.TrimSuffix(u.Path, "/") + path
	if values == nil {
		u.RawQuery = ""
	} else {
		u.RawQuery = values.Encode()
	}
	u.Fragment = ""

	return u.String(), u.Hostname(), nil
}

// instanceGet performs one GET with the instance client: the base URL's
// host is the only allowed host, the request carries the caller's ctx and
// blip's User-Agent, and a 3xx is returned as a response, never followed.
func instanceGet(ctx context.Context, endpoint, host string, dial, total time.Duration) (*http.Response, error) {
	req, err := egress.NewRequest(ctx, http.MethodGet, endpoint)
	if err != nil {
		return nil, err
	}

	client := egress.NewWithTimeout(dial, total, host)
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	return client.Do(req)
}

// transportMessage renders a request failure for the probe. A *url.Error
// wraps the ctx error as `Get "http://…": context deadline exceeded`, so
// the caller's deadline surfaces as exactly its own text. The egress
// client's own total budget expiry satisfies errors.Is(err,
// context.DeadlineExceeded) too (net/http transport.go, client.go), so it
// renders the same way: the budget is a deadline. Every other transport
// error keeps the message it was given.
func transportMessage(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded.Error()
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled.Error()
	}
	return err.Error()
}
