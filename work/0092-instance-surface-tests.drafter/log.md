---
status: working
---
## State
Base: 42105ffd284bc3f4253a222c29e3a9c531a39b58
Done: every measured fact recorded below with its numbers; all 13 frozen cases appended to internal/search/search_test.go (lines 763-1083) in the file's idiom; frozen suite linted twice — panic stubs → every case fails on the stub, reference implementation → suite green; freeze-honesty report below says which cases would pass against value stubs and why none now can.
Blocked: -
## Work
- read: work/0092-instance-surface-tests.drafter/job.md; work/0092-instance-surface-tests.drafter/log.md; work/0091-m5-doctor.architect/job.md (task 1 section); DESIGN.md §8; internal/search/search.go; internal/search/search_test.go; internal/testutil/testutil.go; internal/egress/egress.go; go.mod; AGENTS.md (project)
- changed: internal/search/search_test.go — appended the job-0092 section (+321 lines, 43 test funcs total): helpers `shortCtxTimeout`, `ctxHonourBound`, `shortCtx`, `asleep`, `onlyRequest`, then the 13 cases as 11 test funcs; added the `time` import. No other repo file touched (verified: testutil.go and egress.go byte-identical to the copies taken before any work).
- ran: `go test -run . -v -count=1 ./...` in scratch /tmp/0092 → 8 measurement tests PASS, measured facts below
- ran: scratch /tmp/0092 `TestLint*` (config-body + aborted-call recording lint) → PASS, numbers below
- ran: scratch /tmp/0092/lint (repo copy + panic stubs) `go test ./internal/search/` → panic "search: not implemented" from search.Healthz at case 1, i.e. the stub fails the frozen cases as intended
- ran: scratch /tmp/0092/lint with value stubs (false / `nil, errors.New(...)` / zero ProbeResult) `go test ./internal/search/ -v` → all 13 case groups FAIL (11 funcs, 13 cases); failure lines listed under Freeze honesty
- ran: scratch /tmp/0092/lint with a reference instance.go `go test ./internal/search/ -count=1` → ok 1.539s; then the gate `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` → green, all M2–M4 pins included (TestBaseWithPathPrefix green with suffix-keyed per-path dispatch)
- ran: repo `go test ./internal/search/ -count=1` → build failed naming exactly the missing symbols (list under New symbols); `go build ./...` still OK; `gofmt -l internal/search/` empty

## Measured facts (scratch /tmp/0092, real egress client + real testutil)

Scratch module: repo go.mod/go.sum + copies of internal/egress, internal/build, internal/search, internal/testutil. Client built exactly as the surface must build it: `egress.NewWithTimeout(dial, total, u.Hostname())` + `CheckRedirect: http.ErrUseLastResponse`; requests via `egress.NewRequest`.

- **3xx, not followed** (M1): httptest answers 302 + Location `https://duckduckgo.com/?q=x`, client total 20 s → `client.Do` returns `resp.StatusCode=302` with `err=<nil>`; handler hits **1**. So the 3xx branch is reached as a response, never as an error and never followed. Case 11's `Error "http 302"` and "no second request" are producible.
- **sleeping handler + 50 ms caller ctx** (M2/M3): handler sleeps 500 ms. total 5 s → returned after **51.44 ms**; total 20 s → **50.34 ms**. `err.Error()` = `Get "http://127.0.0.1:<port>/healthz": context deadline exceeded`; the wrapped `*url.Error.Err.Error()` = **`context deadline exceeded`** exactly; `errors.Is(err, context.DeadlineExceeded)` true, `Timeout()` true. So (a) the call is prompt — 50 ms, not the 1 s dial budget, not the 5 s/20 s totals; (b) the ctx deadline wins over the client's own 20 s total (M3 = the total-20 s row); (c) the exact text the frozen probe case pins is what a `*url.Error` unwrap yields, so no contradiction with case 12. A raw `err.Error()` is *not* that text — the writer must unwrap, which the pin forces.
- **aborted calls are still recorded** (lint, real testutil): after the ctx expiry the fake has **requests=1** for `/healthz` (elapsed 52.28 ms) and **requests=1** for `/search` (elapsed 50.43 ms, params `map[engines:[brave] format:[json] q:[blip-doctor]]`). The handler records before it sleeps, so the asleep cases can pin their path.
- **/config decode with extras at every level** (M4 + config-body lint): reference rendering 670 bytes: 6 top-level keys (`version`, `limiter`, `public_instance` + `brand`, `default_locale`, `search`), `limiter` an object (`enabled`, `botdetection`), each engine 6 keys (`name`, `enabled` + `categories`, `tokens`, `paging`, `safe_search`). Decoding with the pinned field set gives version `"2024.11.1+abc"` verbatim, `limiter.enabled=true`, `public_instance=true`, engines `brave:true, duckduckgo:false, wikipedia:true` — **body order preserved**, every unknown key dropped silently. Lint on the wrong shape: `{"limiter":true}` fails with `json: cannot unmarshal bool into Go struct field .limiter of type struct { Enabled bool ... }`, so the nested shape is genuinely pinned.
- **recording covers /healthz and /config exactly as /search** (M5): requests recorded in order `/healthz`, `/config`, `/search` — Path for all three, `Params` empty for the first two and `map[engines:[brave] format:[json] q:[blip-doctor]]` for `/search`, `UserAgent="blip/dev"` for all three, `time_range` absent from the map (not just empty). Uninstalled paths answer 404 and are still recorded.
- **15 results, raw vs capped** (M6): `SearchBody(Fill(15))` renders **15** raw `results` (3708 bytes); `search.Do` on the same fixture returns **10** (its cap). So case 8's 15 is the raw count and is distinguishable from Do's envelope.
- **unresponsive shape** (M7): body carries `unresponsive_engines: [["brave","Suspended: too many requests"]]`, results 1 → the verbatim reason is `Suspended: too many requests`.
- **latency** (M8): elapsed measured around the call, handler sleep 0 → **0 ms**, sleep 120 ms → **121 ms**; never negative, and it reflects the whole request.

## New testutil symbols referenced (freeze; the runner's stubs and job 0093's writer must match exactly)

In `internal/testutil`:

```go
// Engine is one canned /config engine entry.
type Engine struct {
    Name    string
    Enabled bool
}

// ConfigBody renders a SearXNG /config response: payload meaning in,
// upstream shape out (limiter is an object), UI-only extra keys at the
// top level and per engine.
func ConfigBody(version string, limiter, publicInstance bool, engines []Engine) string

// RespondHealthz installs a canned /healthz answer with status.
func (s *SearXNG) RespondHealthz(status int)

// RespondConfig installs a canned /config response rendering ConfigBody.
func (s *SearXNG) RespondConfig(version string, limiter, publicInstance bool, engines []Engine)
```

That is the whole new testutil surface the tests reference. Nothing else.

## Pinned search surface the tests reference (names used; no new type named by the tests)

```go
func Healthz(ctx context.Context, base string) bool
func Config(ctx context.Context, base string) (*InstanceConfig, error)
func Probe(ctx context.Context, base, name string) ProbeResult
```

`InstanceConfig{Version string; Limiter bool; PublicInstance bool; Engines []E}` and `ProbeResult{OK bool; Results int; Error string; LatencyMS int}` are pinned by field access only — the tests never name `InstanceConfig`, `ProbeResult`, or the engine element type `E`, only `.Name`/`.Enabled` through `cfg.Engines`. Lint used `InstanceEngine` as the element name and compiled; the writer's name is free.

## Ran, per fixture / case (measured facts vs case lines)

| case | fixture measured | case line satisfied |
|---|---|---|
| 1 healthz 200 | `RespondHealthz(200)`, 1 request to /healthz | `Healthz` true |
| 2 healthz 404 | `RespondHealthz(404)`, 1 request to /healthz | false |
| 3 healthz asleep | `Respond(asleep(500ms))`, ctx 50 ms, measured 50-52 ms, request recorded | false + `elapsed < 500ms` |
| 4 config decode | `ConfigBody` 670-byte rendering measured to carry extras at top/per-engine and limiter object; decode order brave,duckduckgo,wikipedia | version verbatim, limiter true, public_instance true, 3 engines in body order |
| 5 config 404 / malformed | `Respond` 404 and a truncated body; measured `json.Unmarshal` error on `{"version":"2024.11.1` | error, 1 request to /config each |
| 6 config asleep | same sleeping handler, ctx 50 ms | error, 1 request to /config |
| 7 probe request shape | real client + `egress.NewRequest`; recorded `q=blip-doctor`, `format=json`, `engines=brave`, UA `blip/dev`, `time_range` absent, path /search | all present/absent as pinned |
| 8 probe 15 results | `SearchBody(Fill(15))` measured 15 raw; `search.Do` measured 10 | OK true, Results 15 |
| 9 unresponsive engine | measured body `[["brave","Suspended: too many requests"]]` | OK false, Error verbatim |
| 10 probe 500 | whole-fake 500 | OK false, `http 500` |
| 11 probe 302 | measured resp 302/nil err/1 hit | OK false, `http 302`, 1 request |
| 12 probe asleep | measured unwrapped text `context deadline exceeded` | OK false, that exact text |
| 13 latency_ms | measured 0 ms and 121 ms, never negative | `>= 0` on the ok and the failed probe |

## Decisions the job left to me (recorded, not invented contract)

- Cases 1+2 and the two case-5 rows are table-driven (the shape repeats); healthz 200/404 → `TestHealthzStatusCodes` (subtests `200`, `404`), config 404/malformed → `TestConfigErrors` (the job said "one case or two, your call").
- Case 7 discards the `ProbeResult` (`_ =`): it pins the request shape only, so that case cannot and does not say what the probe answered.
- **Recording assertions in every case** (`onlyRequest`: exactly one request, to the case's path). Measured (M5 + aborted-call lint) that the fake records before the handler runs, so this is deterministic even for the ctx-aborted cases. Added because it is what makes the value-stub report below non-trivial; it also transcribes "the recording wrapper covers /healthz and /config exactly as /search".
- Case 4 asserts the *rendered* `ConfigBody` really carries extra keys at top level and per engine and that `limiter` is an object with `enabled`. Without that, "decoding drops unknown keys" is never exercised — a ConfigBody without extras would silently weaken the case. Extra keys are measured generically (`len(keys) > payload keys`), so the writer's choice of extras is free; the limiter check only requires an object with `enabled` (the job requires object shape, not extras, in limiter).
- Case 8 is where the concurrency requirement is pinned: `RespondSearch` is installed first, then `RespondHealthz`, then `RespondConfig`, and the probe must still get the 15-result body. A single-slot handler that replaces would fail there (case 4 installs all three too, but only calls `/config`, so it cannot catch the replacement).
- `RespondHealthz` is installer-only: healthz has no payload to render, so no pure `HealthzBody` renderer is referenced. The body content of a canned healthz is unspecified by the cases — the writer may send an empty body.
- `Respond`, not a per-path installer, carries the 404 / malformed / asleep / 500 / 302 fixtures: the job keeps `Respond` as the whole-fake, last-writer-wins override, and none of those fixtures installs anything else.
- Writer trap, measured: per-path dispatch must key on the endpoint **suffix** (`/search`, `/healthz`, `/config`), not the exact path. `RespondSearch` today answers every path, and the frozen `TestBaseWithPathPrefix` pin sends `/searx/search`; in the lint copy, suffix keying kept every M2 pin green. Exact-path keying would break `TestBaseWithPathPrefix`.

## Freeze honesty

- Against the runner's panic stubs (`panic("search: not implemented")`): every case fails on the stub, measured — the run panics inside `search.Healthz` from case 1, and the remaining cases compile against the pinned surface and reach the same stub. None passes.
- Against **value stubs** — `Healthz → false`, `Config → nil, error`, `Probe → zero ProbeResult` — measured: all 13 case groups fail (11 funcs; failures at search_test.go lines 824, 826, 846, 892, 938, 950, 958, 988, 1006, 1022, 1039, 1054, 1064). Without the `onlyRequest` assertions the following would have passed trivially and are the reason the assertion exists: case 2 (a `false` stub), case 3 (a `false` stub is also instant, so it passes the time bound too), case 5 (a `nil, error` stub satisfies "error"), and the failed half of case 13 (a zero `ProbeResult` is `OK:false, LatencyMS:0`, satisfying `>= 0`). Now each fails on "0 requests recorded, want exactly 1 to <path>".
- Case 7 is the one case a *request-making* stub with a zero result could pass; that is its stated scope (request shape only), and the runner's panic stubs do not reach it.
- Consequence for the stub shape: compile stubs may return anything, because they panic; if anyone replaces them with value stubs, the freeze above shows the suite is not weakened except for case 7's request-shape scope.

## Blocked

- None. Every case in the list is producible from the measured pipeline; no case was relaxed and no assertion was invented beyond what its case line states.
