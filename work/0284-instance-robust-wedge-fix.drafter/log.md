---
status: done
---
## State
Base: 0152be4bdb109333640572264c28c6c666c03a12
Done: `TestUpCleanupWedgedStopEndsAtDeadline` (internal/instance/instance_test.go)
  now drives `Up` with `context.WithTimeout(context.Background(), time.Second)`
  + `defer cancel()` — the `TestUpReadinessTimeout` idiom — so the readiness
  poll ends at the caller's 1 s deadline and the case's 300 ms
  `cleanupDeadline` override is what follows; the case is green on the
  implemented tree, measured at elapsed **1.30398962 s**, exit 4
  `start_failed`, leftover `fake-1` still labelled and named in a plain-text
  line after the error object. Every other assertion is unchanged, the rest of
  the package is unchanged and the whole project gate is green.
Blocked: -
## Work
- read: work/0284-instance-robust-wedge-fix.drafter/job.md - the task, files and contract
- read: work/0284-instance-robust-wedge-fix.drafter/log.md - the stamped base, left as written
- read: work/0283-instance-robust.writer/log.md - the 30.374 s measurement that found the fixture defect (the caller's `context.Background()` let §9's 30 s readiness ceiling close 28.7 s after the case's 2 s allowance)
- read: internal/instance/instance_test.go:1420-1540 - `TestUpHealthzFlakyThenReady` and `TestUpReadinessTimeout`, the caller-deadline idiom being adopted
- read: internal/instance/instance_test.go:3120-3253 - `testWedgedStopBackend` (Stop parks on `<-ctx.Done()`, Remove honours its context, the rest is the Fake's) and the frozen wedged-cleanup case
- read: internal/instance/instance_test.go (via grep, `-A 20`): `testWantFailure`, `testStderrLines`, `testStderrError`, `testOnlyLabelled`, `testNoLabelled`, `testAfterObjectLines` - the assertions the case keeps
- changed: internal/instance/instance_test.go - in `TestUpCleanupWedgedStopEndsAtDeadline` only: `Up(context.Background(), ...)` became `Up(ctx, ...)` with `ctx, cancel := context.WithTimeout(context.Background(), time.Second)` and `defer cancel()`; the case comment now states the caller's 1 s deadline bounds the poll and that the cleanup's 300 ms deadline is what ends the cleanup, and that the 5 s select is a hang guard rather than a measurement of the deadline. The `cleanupDeadline` pin (15 s) and 300 ms override, the 5 s guard, the elapsed < 2 s assertion, exit 4 `start_failed`, `testOnlyLabelled` and the after-object naming assertion are all kept verbatim.
- ran: `go vet ./internal/instance` -> clean (the edited file compiles)
- ran: fixture lint, `go test ./internal/instance -run TestUpCleanupWedgedStopEndsAtDeadline -count=1 -v` -> PASS (1.31 s)
- ran: fixture lint with measured facts, via `-overlay` on a /tmp copy adding only a `t.Logf` (tree untouched) -> `LINT elapsed=1.30398962s code=4` stderr `Pulling .../searxng:2026.11.23-a7163d091`, `blip: creating container blip-searxng-501`, `blip: starting container fake-1`, `{"error":{"code":"start_failed","message":"container fake-1 never answered http://127.0.0.1:34251/healthz"}}`, `blip: container fake-1 may have been left behind: the cleanup failed; run 'blip instance down' to remove it` — every fact the case assumes is in the measured output: 1.30 s elapsed (1 s poll + 300 ms cleanup deadline), exit 4 `start_failed`, and the leftover `fake-1` named on a plain-text line after the error object
- ran: project gate `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build OK, vet OK, gofmt empty; cli, config, egress, instance, read, runtime, search, state all `ok` (`internal/instance` 16.0 s), no failures
- note: no git was run; the fixture correction touched only the one case in `internal/instance/instance_test.go`, the writer's uncommitted `internal/instance/instance.go`, `down.go` and `internal/cli/instance.go` were left untouched, and scratch went only to `/tmp/0284-lint/`
