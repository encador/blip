package search

import (
	"context"
	"errors"
)

// The M5 doctor instance surface (DESIGN §8): compile stubs only, no
// behaviour. They exist so the frozen cases in search_test.go build
// and fail for one intended reason — the surface is not implemented
// (the cases' recording assertions fail against a stub that never
// dials). The task 1 writer replaces this file with the real client.

// InstanceEngine is one /config engine entry: name and enabled only;
// every other upstream key is dropped by not being decoded.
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
// count (no cap), Error the unresponsive reason verbatim, else
// "http <status>" or the transport error, LatencyMS the whole request's
// wall time.
type ProbeResult struct {
	OK        bool
	Results   int
	Error     string
	LatencyMS int
}

// Healthz reports whether the instance answered /healthz with a usable
// status. Every failure folds into false. Stub: not implemented.
func Healthz(ctx context.Context, base string) bool {
	return false
}

// Config fetches and decodes the instance's /config. Stub: not
// implemented.
func Config(ctx context.Context, base string) (*InstanceConfig, error) {
	return nil, errors.New("search: not implemented")
}

// Probe runs one per-engine probe search. Stub: not implemented.
func Probe(ctx context.Context, base, name string) ProbeResult {
	return ProbeResult{}
}
