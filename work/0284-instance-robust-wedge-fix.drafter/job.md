---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

The wedged-cleanup case of task 8 (`TestUpCleanupWedgedStopEndsAtDeadline`, frozen by job 0282) has a fixture defect the writer's run measured (work/0283-instance-robust.writer/log.md, `Blocked:`): it drives `Up` with `context.Background()` against a healthz-500 server, so §9's 30 s readiness ceiling runs *before* the cleanup is entered — the deadline behaviour is correct but starts 28.7 s after the case's 2 s elapsed allowance closes. The implemented tree measures 30.374 s. The case's subject is the cleanup deadline, not the readiness poll, so the fixture needs the caller deadline the `TestUpReadinessTimeout` shape already uses: with `context.WithTimeout(context.Background(), time.Second)` the same fixture measures ~1.3 s on the implemented tree (1 s poll + the case's 300 ms `cleanupDeadline` override), exit 4 `start_failed`, the leftover still labelled and named after the error object. Correct the fixture; the assertions stay what they were.

## Do

Edit only `TestUpCleanupWedgedStopEndsAtDeadline` in `internal/instance/instance_test.go`:
- replace the `context.Background()` call with `context.WithTimeout(context.Background(), time.Second)` (with its `defer cancel()`), the `TestUpReadinessTimeout` idiom, so the readiness poll ends at the caller's 1 s deadline and the cleanup's 300 ms deadline is what follows;
- call `Up` synchronously with that context (the goroutine/done-channel shape is no longer needed once the run is bounded, but keeping it is fine if you prefer — measure either way);
- keep every other assertion: `cleanupDeadline` pinned 15 s and overridden to 300 ms in the test, elapsed < 2 s, exit 4 `start_failed`, leftover still labelled, named on stderr after the error object;
- update the case's comment so it states the caller deadline bounds the poll (do not let the comment claim the 5 s guard measures the deadline alone).

Then measure: the case passes on the implemented tree in ~1.3–1.5 s; record the elapsed time in your log. Nothing else in the file changes — the rest of the suite must stay exactly as it is.

## Read

- `internal/instance/instance_test.go` — `TestUpCleanupWedgedStopEndsAtDeadline` and `TestUpReadinessTimeout` (the deadline idiom)
- `work/0283-instance-robust.writer/log.md` — the measurement that found the defect

## Done when

- The corrected case is green on the implemented tree, measured, the rest of the package unchanged and green, the tree carrying only this file and your log.

## Stop if

- The corrected fixture still cannot reach the cleanup within 2 s — write the measured elapsed and the call state in `Blocked:` and stop.
