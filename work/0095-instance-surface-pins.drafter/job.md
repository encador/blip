---
agent: drafter
files:
  - internal/search/search_test.go
---

# 0095 — transcribe review 0094's uncovered cases into pins

## Why

Review 0094 (`work/0094-instance-surface-review.reviewer/`) of the task 1
diff (job 0091) returned five composed uncovered cases. Four are in-scope
compositions of already-pinned rules and become pins; the fifth (a probe
of a 2xx `{}` body) is **discarded** — it would contradict the phase-0
pin that probe ok is request-level (2xx and the engine absent from
`unresponsive_engines`), and is escalated to the architect instead. Your
job is the four pins, appended to the job-0092 section of
`internal/search/search_test.go` in its idiom.

## Do

Write these four cases, run them, and confirm all green (they pin
behaviour the current implementation should already satisfy — if any is
red, report it red with the run output and change nothing else):

1. **`probe unresponsive other engine`** — a canned `/search` whose
   `unresponsive_engines` lists a *different* engine (e.g. google
   suspended) while the probe names another (e.g. brave): `OK` true,
   `Error` empty, `Results` the raw count. The unresponsive check is by
   name; an entry for another engine never fails this probe.
2. **`instance surface 302`** — a 302 + Location (a third-party engine
   URL, as `TestExternalBangIsNeverFollowed` uses) for each of
   `Healthz` and `Config` on separate fakes: `Healthz` false, `Config`
   error, and exactly one recorded request each (`/healthz`, `/config`)
   — the redirect is never followed on any entry point.
3. **`instance surface path prefix`** — base `s.URL + "/searx"` with
   `RespondHealthz(200)`, `RespondConfig(...)` and `RespondSearch(...)`
   all installed: `Healthz` true, `Config` decodes its payload, `Probe`
   ok; the recorded request paths are `/searx/healthz`, `/searx/config`,
   `/searx/search` in call order. The entry points and the fake's
   per-path answers must both honour a base with a path prefix (the
   suffix-keying rule behind `TestBaseWithPathPrefix`).
4. **`instance surface bad base`** — no dial, ever: `Healthz` on a
   non-http(s) base (e.g. `ftp://127.0.0.1:1`) → false with zero
   recorded requests; `Config` on a hostless base (e.g. `http://`) →
   error, zero requests; `Probe` on the hostless base → `OK` false,
   `Error` non-empty, zero requests. Pin the shapes (false / error /
   non-empty), not exact error texts — the base-validation texts are the
   writer's, not contract.

Reuse the job-0092 helpers (`onlyRequest`, the `testutil.Engine` /
`RespondConfig` idioms) rather than inventing new ones; a small
table or per-case funcs, your call in the file's idiom. Run

    go test ./internal/search/ -count=1 && go test ./... -count=1

and record the run. Only `internal/search/search_test.go` and your log
change; do not commit.

## Read

- `work/0094-instance-surface-review.reviewer/log.md` — the findings and
  uncovered cases you are transcribing (cases 2–5 of its Uncovered
  list).
- `internal/search/search_test.go` — the job-0092 section: the helpers
  and idioms to extend.
- `internal/search/instance.go`, `internal/testutil/testutil.go` — the
  implementation the pins run against.

## Done when

- The four pins are in the file, all green in the full gate
  (`go build ./...`, `go vet ./...`, `gofmt -l .` clean, `go test ./... -count=1`).
- Your log records the run and any surprise (a red pin is a report, not
  something to work around).

## Stop if

- A pin cannot be made green without changing code → `Blocked:` with the
  red output; that names a fix job, never an edit of yours.
