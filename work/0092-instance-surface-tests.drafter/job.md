---
agent: drafter
files:
  - internal/search/search_test.go
---

# 0092 — freeze the instance client surface tests (job 0091, task 1)

## Why

Architect job 0091 (`work/0091-m5-doctor.architect/`), task 1 of 3: the
`internal/search` instance surface doctor leans on — `Healthz`, `Config`,
`Probe` — plus testutil's `/healthz` and `/config` support. Before any
writer dispatches, the frozen acceptance must exist, and every fact the
cases assume must be measured through the real pipeline (the 0063 lesson
measured in probe job 0065; this time it is your first step, not a
separate job). The entry points do not exist yet: the runner adds compile
stubs that panic `"search: not implemented"` after you return, so the
suite compiles and every frozen case fails on the stub for that reason.

## Do

**Measure first, in scratch `/tmp/0092/`** (a scratch Go module with the
repo's `go.mod`/`go.sum` copied, plus `internal/egress` and
`internal/build` copied in so the probe uses the real egress client), and
report the measured facts the frozen cases assume:

- A 3xx served by an httptest server, fetched with
  `egress.NewWithTimeout(1s, 5s, host)` and
  `CheckRedirect: http.ErrUseLastResponse`: does `client.Do` return the
  3xx response with a nil error (no follow-up dial)?
- A handler asleep 500 ms, fetched through the same client with a caller
  ctx cancelled at ~50 ms: does the call return promptly (well under the
  1 s dial budget), and what exactly is the error text (the frozen probe
  case pins `context deadline exceeded` in `ProbeResult.Error`)?
- The same sleeping handler against a `/config`-shaped call: confirm the
  ctx deadline wins over the client's own 20 s total.
- `encoding/json` decode of a `/config`-shaped body carrying extra keys
  at every level (top level and per engine): confirm unknown keys are
  silently dropped and engine order is preserved.
- The existing testutil recording wrapper (read it, do not modify it):
  confirm a `/healthz` or `/config` request is recorded with Path,
  Params and UserAgent exactly as `/search` is.

Nothing repo-side is written by the probe — scratch only.

**Then write the frozen cases** into `internal/search/search_test.go`,
appending to the existing file in its idiom (helpers at top of the new
section, one test func per case or per coherent group, table-driven where
the shape repeats). The frozen case list, by name:

1. `healthz 200` → `Healthz` returns true.
2. `healthz 404` → false.
3. `healthz asleep` — a handler asleep past a 50 ms caller ctx → false,
   and fast: the call returns in well under a second (ctx honoured, no
   budget wait). Bound the elapsed time in the assertion.
4. `config decode` — from a body carrying extra keys at every level:
   version verbatim, `limiter.enabled` (the payload bool is the nested
   field, upstream `limiter` is an object), `public_instance`, engines
   `[{name, enabled}]` in the body's order, order preserved.
5. `config 404` → error; `config malformed` JSON → error (one case or
   two, your call).
6. `config asleep` past a short caller ctx → error.
7. `probe request shape` — recorded request to `/search` carries
   `q=blip-doctor`, `format=json`, `engines=<name>`, UA `blip/dev`, and
   **no `time_range`** (assert its absence, not just its value).
8. `probe 200 with 15 results` → `OK` true, `Results` exactly 15 — the
   raw upstream count, never search.Do's 10-cap.
9. `probe 200 with the engine in unresponsive_engines` → `OK` false,
   `Error` the reason **verbatim**.
10. `probe 500` → `OK` false, `Error` `"http 500"`.
11. `probe 302` → `OK` false, never followed (no second request recorded),
    `Error` `"http 302"`.
12. `probe asleep` past a short caller ctx → `OK` false, `Error`
    `"context deadline exceeded"`.
13. `probe latency_ms` — `LatencyMS >= 0` on both an ok and a failed
    probe.

**Testutil API you may reference (and thereby freeze):** the cases above
need canned `/healthz` and `/config` support that does not exist yet, and
the writer (job 0093) must implement exactly what your tests reference.
Design it in the `SearchBody` idiom — canned body renderers as pure
functions plus small installers on `*SearXNG` — and record in your log the
exact symbols and signatures you chose, because the runner's compile
stubs must match them. Requirements pinned by the task:

- A canned healthz by status code.
- A canned `/config` body renderer whose per-engine entries carry a few
  extra keys (so decoding must drop them), and whose limiter is the
  upstream object shape.
- Servable **concurrently with `/search`**: installing the healthz/config
  behaviour must not uninstall a `RespondSearch` canned response (a
  single slot handler that replaces the previous one fails this — either
  per-path installers that compose or one installer covering all three
  paths).
- The existing `s.Respond` stays available for the asleep/302/500 cases
  and remains last-writer-wins for whole-fake override.

Do not reference anything else that does not exist: the three entry
points' shapes are pinned (`Healthz(ctx, base) bool`,
`Config(ctx, base) (*InstanceConfig, error)` with
`{Version string; Limiter bool; PublicInstance bool; Engines []E}` where
`E` is `{Name, Enabled}`, and `Probe(ctx, base, name) ProbeResult` with
`{OK bool; Results int; Error string; LatencyMS int}`) — reference them
exactly; the engine element type name is the writer's, so never name the
type itself, only its `.Name`/`.Enabled` fields through `InstanceConfig`.

Freeze honesty: with the panic stubs in place every case above must fail
for the intended reason — none may pass trivially. After writing, run

    go test ./internal/search/ -count=1 && go test ./... -count=1

expecting a compile failure naming the missing symbols (the stubs do not
exist yet — the runner adds them from your log's symbol list); confirm
by inspection that no case can pass against a stub that returns
`false`, `nil, error`, or a zero `ProbeResult` without real behaviour.
Report which cases would trivially pass against such value stubs, if
any — that report decides the stub shape.

## Read

- `work/0091-m5-doctor.architect/job.md` — the task 1 section: the entry
  point shapes, budgets, testutil requirements and this same case list.
- `internal/search/search.go` and `internal/search/search_test.go` — the
  client idiom and the test idioms you must extend (helpers, canned
  bodies, error taxonomy assertions).
- `internal/testutil/testutil.go` — the fake: recording wrapper, `Respond`
  slot, `RespondSearch`, `SearchBody` — the idiom the new canned support
  must follow.
- `internal/egress/egress.go` — `NewWithTimeout`, `NewRequest` (the UA
  pin), for the scratch probe.
- `DESIGN.md` §8 — the budgets (healthz dial 1 s / total 5 s; `/config`
  and probes dial 1 s / total 20 s) and the probe semantics your cases
  encode.

## Done when

- The scratch probe has measured every fact above, reported in your log
  with the numbers.
- `internal/search/search_test.go` carries all 13 cases in the file's
  existing idiom, compiling against the pinned surface plus the testutil
  symbols your log names exactly.
- Your log lists: the measured facts, the exact new testutil symbols you
  referenced (names and signatures), any case list point you found
  unsatisfiable or ambiguous (report it — do not relax or invent), and
  the freeze-honesty report.

## Stop if

- A measured fact contradicts a frozen case (e.g. the ctx deadline does
  not surface as `context deadline exceeded`, or a 3xx is followed despite
  `ErrUseLastResponse`) → stop, name the measurement, write nothing.
- The case list needs a decision the job does not cover → report it in
  the log under Blocked; never invent contract.
