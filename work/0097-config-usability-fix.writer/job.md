---
agent: writer
files:
  - internal/search/instance.go
  - internal/testutil/testutil.go
---

# 0097 — /config engines-key usability fix (job 0091, task 1b)

## Why

Architect job 0091 (`work/0091-m5-doctor.architect/`), task 1b: the
review-0094 usability fix on the accepted task-1 instance surface.
The frozen pins already exist (commit cda94f5, cases below) and fail
on today's code for exactly the intended reason; your job makes them
green without touching anything else.

## Do

**The fix — `Config` in `internal/search/instance.go`:** after the 2xx
check and after decoding the body as JSON, require the body's `engines`
key present as a non-null array before decoding it as a usable config.
Follow the M2 precedent verbatim in shape (`resultsValue` /
`usableResults` in `internal/search/search.go`): unmarshal the raw body
into a `map[string]json.RawMessage`, look up the **literal lowercase**
`engines` key (encoding/json matches struct fields case-insensitively —
`{"Engines": []}` must not pass — so the struct decode alone cannot
enforce this), and reject a missing key or a `null` value. A 2xx body
without a usable `engines` key is an error (the CLI maps it to
`config.unreadable` in a later task; here a non-nil error is all the
contract requires — an error message in the file's existing idiom, e.g.
alongside `search: /config is not usable JSON`). `{"engines": []}` is
usable — the key present and non-null is enough; zero candidates is an
honest diagnosis. The three scalars (`version`, `limiter.enabled`,
`public_instance`) decode as found — absent means zero values, never an
error. Keep the existing checks (bad base, transport error, non-2xx,
undecodable JSON) as they are, in their order.

**`Probe` is unchanged.** Request-level ok (2xx, engine absent from
`unresponsive_engines`) is pinned contract (DESIGN §8, DECISIONS
2026-11-25): do not add any body-usability check to it, and do not
reorder its logic.

**Three comment corrections riding the same diff** (behaviour is
already correct in each — the comments lie or lag):

1. `testutil.ConfigBody`'s doc comment still ends "Stub: not
   implemented." It is implemented; the comment must describe what the
   renderer actually produces (a canned SearXNG /config body: version,
   the upstream limiter object with `enabled`, `public_instance`,
   top-level and per-engine extra keys the client must drop, and the
   engine list).
2. `transportMessage`'s comment in `internal/search/instance.go` claims
   "every other transport error keeps the message it was given" — but
   the egress client's own 20 s total budget expiry also satisfies
   `errors.Is(err, context.DeadlineExceeded)` (review 0094, measured
   against net/http transport.go:2956, client.go:749), so it renders as
   `context deadline exceeded` too. The behaviour is correct — the
   budget is a deadline — the comment must say so instead of claiming
   an exception that does not exist.
3. `Config`'s doc comment must state the engines-required rule, which
   becomes true with your change (a usable /config answer is 2xx,
   decodable JSON, and `engines` present as a non-null array).

Nothing else: `search.Do` and its M2 pins stay untouched, the test
file is not yours to edit, and no contract file (DESIGN/DECISIONS/
PLAN) is yours to touch.

## Read

- `work/0091-m5-doctor.architect/job.md` — the task 1b section (the
  whole task contract).
- `internal/search/instance.go` — the code you change: `Config`,
  `rawInstanceConfig`, `transportMessage`.
- `internal/search/search.go` — `resultsValue`/`usableResults`, the
  raw-object probe precedent to mirror.
- `internal/testutil/testutil.go` — `ConfigBody` (comment 1).
- `internal/search/search_test.go` — the frozen cases, read-only: the
  four `TestConfigUsability*` cases are your acceptance, and the rest
  of the file is the regression suite you must not break.

## Done when

- All four frozen cases green:
  `TestConfigUsabilityErrors/config 200 body {}`,
  `TestConfigUsabilityErrors/config 200 {"engines": null}` (both →
  error, one recorded request to `/config` each),
  `TestConfigUsabilityDecode/config 200 engines present, scalars
  absent`, `TestConfigUsabilityDecode/config 200 {"engines": []}`.
- The full gate green, run as written:
  `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  (tree clean; `internal/search` and `internal/testutil` are your only
  touched files, and testutil only in a comment).
- All 21 task-1 pins and every M2 pin green untouched.

## Stop if

- The frozen cases prove unsatisfiable against the real pipeline →
  stop, name the measurement in the log under Blocked; never relax a
  pin.
- The task needs a decision this job does not cover → report it under
  Blocked; never invent contract.
