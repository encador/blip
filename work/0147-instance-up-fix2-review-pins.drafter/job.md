---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Review 0146 of fix round 2 found two real defects and three uncovered
compositions; these are the triage pins for round 3.

## Do

Add these cases to `internal/instance/instance_test.go`, existing
idioms. Measure each: expected red for pins 1 and 2; pin 3 may be
green (coverage of the clamp + ctx propagation) — record which.

1. **Start-failure path names its leftover** (defect: Start fails →
   `removeQuietly` with no stop and no naming line; a refused remove
   leaves a labelled container silently → next `up` adopt_refused
   with no hint): cold start with `fake.Fail("start", err)` and
   `fake.Fail("remove", err)` armed → exit 4 `start_failed` as the
   only JSON object, the created container still labelled, and a
   plain-text line **after** the error object naming it (same
   after-the-object shape as `TestUpCleanupFailureNamesLeftover`).
   Expected red: today the path neither stops nor names.

2. **The leftover line is truthful** (defect: `leftover` is set on a
   stop error and never cleared, so a cleanup whose remove succeeds
   still claims the container "may have been left behind"):
   sub-cases, table-driven where natural:
   a) healthz always 500, short ctx, `Fail("stop")` only (remove
   succeeds) → exit 4 `start_failed`, no labelled container, and
   **no** plain-text line mentioning the created id after the error
   object (assert absence);
   b) post-start inspect failure (`Fail("inspect")`), stop and remove
   succeed → exit 4 `runtime_error`, no labelled container, stderr
   carries the `stopped`/`removed` notices and no leftover line after
   the object;
   c) healthz always 500, short ctx, `Fail("stop", NotFound-shaped)`
   and `Fail("remove", NotFound-shaped)` (errors wrapping
   `runtime.NotFound`) → exit 4 `start_failed`, no labelled
   container, and no `stopped`/`removed`/leftover lines after the
   object (already-gone is not reported).

3. **A hanging healthz under a short ctx** (clamp + caller-deadline
   propagation, possibly already green): healthz handler parks
   (never answers), caller ctx ~1 s → exit 4 `start_failed` within a
   bounded ~1.5 s (assert an upper bound, not exact timing), and the
   created container stopped and removed afterwards.

Keep the tree otherwise green (`go build ./...`, `go vet ./...`,
`gofmt -l .`, all other cases). Do not commit; report the measured
red/green and exact reasons per pin.

## Read

- `work/0146-instance-up-fix2-review.reviewer/log.md` — the findings
- `internal/instance/instance_test.go` — the after-the-object idiom
  from `TestUpCleanupFailureNamesLeftover`, the NotFound-shaped error
  idiom elsewhere in the suite
- `internal/instance/instance.go` — `cleanup`, `leftover`,
  `removeQuietly`, `waitReady`

## Done when

- the cases exist in the file's idioms, red/green measured and stated
- the gate is otherwise green

## Stop if

- a pin cannot be expressed through the Fake — report the conflict
