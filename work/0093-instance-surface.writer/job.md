---
agent: writer
files:
  - internal/search/instance.go
  - internal/testutil/testutil.go
---

# 0093 — the instance client surface: `/healthz`, `/config`, the probe

## Why

Architect job 0091, task 1 of 3 (`work/0091-m5-doctor.architect/`): the
`internal/search` surface `blip doctor` leans on — `Healthz`, `Config`,
`Probe` — plus the fake instance's canned `/healthz` and `/config`
support. The frozen cases in `internal/search/search_test.go` (the
job-0092 section, 13 cases in 11 test funcs) are the whole acceptance;
`search.Do` is frozen as-is and the M2–M4 pins must stay green.

## Do

Replace the compile stubs in `internal/search/instance.go` and the
testutil stubs with real behaviour.

**The client surface** (all three entry points share one shape: build the
endpoint from the base URL, request via `egress.NewRequest` — the UA pin
`blip/<version>` is automatic — client via `egress.NewWithTimeout(dial,
total, host)` with the base URL's hostname as the only allowed host,
`CheckRedirect: http.ErrUseLastResponse` so a 3xx is an answer, never a
followed redirect; the caller's ctx is always honoured — `egress.NewRequest`
carries it and the client's own total never overrides an earlier ctx
deadline; budgets per DESIGN §8, the constants live in this package:
healthz dial 1 s / total 5 s; `/config` and each probe dial 1 s /
total 20 s):

1. `Healthz(ctx, base) bool` — one `GET <base>/healthz`; a usable
   response (2xx) → true; every other outcome — any other status, a 3xx,
   a transport error, a bad base URL — folds into false.
2. `Config(ctx, base) (*InstanceConfig, error)` — one
   `GET <base>/config`; a 2xx body decodes to
   `{Version verbatim, Limiter = limiter.enabled (upstream limiter is an
   object), PublicInstance = public_instance, Engines = [{Name, Enabled}]
   in the body's order}`; every key not in that set is dropped by not
   being decoded (the raw-envelope pattern in search.go). A non-2xx
   (3xx included — never followed), an unusable body (malformed JSON), a
   transport error or a bad base URL → an error (the error text is yours;
   doctor task 2 maps any non-nil error to `config.unreadable`).
3. `Probe(ctx, base, name) ProbeResult` — one
   `GET <base>/search?q=blip-doctor&format=json&engines=<name>` (name via
   `url.Values`, so percent-encoded; **no `time_range` param ever**).
   `LatencyMS` is the whole request's wall time in ms, measured from
   before the request to after the response, ≥ 0 on every path. Then:
   - 2xx: decode the raw envelope; if the probed engine appears in
     `unresponsive_engines` (an entry whose first element is the name) →
     `OK false, Error` the entry's reason **verbatim**, `Results` the raw
     upstream count; otherwise `OK true, Results` the raw upstream result
     count — **never search.Do's 10-cap; do not reuse `Do` for the
     decode** (decode the raw body yourself, or reuse only unexported
     helpers). `Error` empty when ok.
   - Any non-2xx (3xx included, never followed) → `OK false, Error
     "http <status>"`.
   - Transport error → `OK false, Error` the transport error's message;
     a caller ctx deadline surfaces as exactly
     `context deadline exceeded` — a `*url.Error` wraps the ctx error as
     `Get "http://…": context deadline exceeded`, so unwrap
     (e.g. `errors.Is(err, context.DeadlineExceeded)` →
     `context.DeadlineExceeded.Error()`).

**The testutil support** (the exact symbols the frozen tests reference;
keep these names and signatures):

```go
type Engine struct{ Name string; Enabled bool }
func ConfigBody(version string, limiter, publicInstance bool, engines []Engine) string
func (s *SearXNG) RespondHealthz(status int)
func (s *SearXNG) RespondConfig(version string, limiter, publicInstance bool, engines []Engine)
```

- `ConfigBody` renders a SearXNG `/config` response in the `SearchBody`
  idiom: the four payload keys — `version`, `limiter` **as the upstream
  object** (at least `{enabled: <limiter>}`), `public_instance`,
  `engines: [{name, enabled}…]` in slice order — plus UI-only extra keys
  at the top level and per engine (the frozen decode case asserts the
  rendered body carries more than the payload keys and that `limiter` is
  an object with `enabled`).
- `RespondHealthz(status)` installs a canned `/healthz` answering that
  status; `RespondConfig(...)` installs a canned `/config` answering
  `ConfigBody(...)`.
- **Concurrent with `/search`**: installing healthz/config must not
  uninstall a canned `RespondSearch` response, and vice versa — the
  per-path behaviours compose. Measured trap from job 0092: the per-path
  dispatch must key on the endpoint **suffix** (`/search`, `/healthz`,
  `/config`), not the exact path — the M2 pin `TestBaseWithPathPrefix`
  sends `/searx/search` against a base with a path prefix, and
  `RespondSearch` today answers every path.
- `s.Respond` stays the whole-fake, last-writer-wins override it is
  today (the frozen 404/500/302/asleep cases rely on it).
- The recording wrapper is already correct for the new paths — do not
  touch it.

Do not change `search.Do`, `searchURL`, the `*Error` taxonomy or any M2
behaviour; `internal/search/instance.go` may add unexported helpers of
its own but must not alter search.go.

Run the acceptance yourself, as written:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

All 13 frozen cases green, everything else untouched. Record the run in
your log.

## Read

- `internal/search/search_test.go` — the frozen acceptance: the
  job-0092 section (from the "Cases pinned by job 0092" comment) is the
  contract; the earlier sections are the M2 pins that must stay green.
- `internal/search/search.go` — the client idiom to follow:
  `searchURL`'s base-URL handling, `egress.NewWithTimeout` +
  `CheckRedirect`, the raw-envelope decode-with-dropping pattern.
- `internal/search/instance.go` — the stubs you replace; the doc
  comments describe each type's semantics.
- `internal/testutil/testutil.go` — the recording wrapper, `Respond`'s
  single-slot behaviour, `RespondSearch`, the `SearchBody` idiom.
- `internal/egress/egress.go` — `NewWithTimeout`, `NewRequest`.
- `work/0092-instance-surface-tests.drafter/log.md` — the measured
  pipeline facts behind the frozen cases (3xx/ctx/decode/recording).
- `DESIGN.md` §8 — budgets and probe semantics.

## Done when

- All 13 frozen cases pass in `go test ./... -count=1`; the M1–M4 pins
  stay green; `search.Do` is byte-for-byte unchanged.
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean; the tree carries
  only your two files plus your log.

## Stop if

- A frozen case seems wrong or unpassable for a reason this job does not
  cover → `Blocked:` with the case and the run output; never edit a test.
- Any change outside your two files seems required → `Blocked:` naming
  it; the surface decisions are pinned, not yours to widen.
