---
status: done
---
## State
Base: 5291cca77d88a7ad174f18c6a4e69840bdb33fde
Done: all four pins green (TestUpCleanupBestEffort, TestUpCleanupSurvivesCancelledContext, TestUpSettingsModeOnRewrite, TestUpStoppedVanishedPortRecreates); pin 5 still green; whole-tree gate clean (build, vet, gofmt, `go test ./... -count=1` fully green)
Blocked: -
## Work
- read: work/0141-instance-up-review-fix.writer/job.md
- read: work/0139-instance-up-review.reviewer/log.md (findings 1-4, the defects)
- read: work/0140-instance-up-review-pins.drafter/log.md (measured red reasons)
- read: internal/instance/instance.go (482 lines, in full)
- read: internal/instance/instance_test.go (lines 142-424 helpers, 430-1248 cases, 1249-1440 the five pins) - to check which green assertions touch the changed paths (call counts, stderr line shape, settings mode/mtime, state_mismatch cases) before editing
- read: internal/runtime/fake.go (lines 1-120, 254-300) - Fake Stop/Remove and the failure injection, to know what the cleanup fix must produce
- read: go.mod (first lines) + grep for WithoutCancel - confirm Go 1.27.3, so context.WithoutCancel is available
- changed: internal/instance/instance.go - pin 4: the state-url-port comparison in `decide` is gated on `container.Running`, so a stopped container (whose HostPort reads 0 on a real daemon) falls through to the labels/liveness path and recreates; a running container with a differing port still exits 5 state_mismatch (case 5's "state url port differs" stays green)
- changed: internal/instance/instance.go - pins 1+2: new `cleanupCtx()` (context.WithoutCancel of the flow's ctx) and new `cleanup(id)` that stops and then removes best-effort - an ignored stop error no longer skips the remove, and both calls run on the cancellation-proof ctx; the readiness-failure path and the save-failure path now call it instead of `_ = f.stopAndRemove(id)`
- changed: internal/instance/instance.go - pin 2 for the remaining post-failure path: `removeQuietly` (start/inspect/no-port failures) now removes on `cleanupCtx()`; still remove-only, still silent about a failed removal
- changed: internal/instance/instance.go - pin 3: `writeSettings` keeps the compare-before-write but now chmods the file to 0644 after a rewrite, because os.WriteFile's mode applies only at create; equal bytes still return before any write/chmod (case 10's untouched-mtime assertion holds)
- deliberate non-changes: the recreate path keeps `stopAndRemove` and its early return (a real stop/remove failure there is runtime_error); the registry, the lock, waitReady and the cold-start order are untouched
- ran: go test ./internal/instance/ -count=1 (baseline, before editing) -> FAIL, exactly the four pins red (1271 labelled [fake-1] want none; 1346 labelled [fake-1] want none; 1377 mode 600 want 0644; 1403 exit 5 state_mismatch port 0), pin 5 passing
- ran: gofmt -l . && go build ./... && go vet ./... -> empty/clean (GATE-PRE-OK printed)
- ran: go test ./internal/instance/ -count=1 -> ok 8.768s (all instance cases green)
- ran: go test ./internal/instance/ -count=1 -run '<the five pins>' -v -> PASS x5 (cleanup best-effort, cancelled-ctx cleanup, settings mode, stopped vanished port, settings_write)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build/vet/gofmt clean; cli config egress instance read runtime search state all ok, instance 8.766s, no failures
## Fixes per pin

1. TestUpCleanupBestEffort (instance.go, coldStart readiness branch + new `cleanup`)
   `cleanup` stops with the §9 timeout and removes unconditionally; both
   errors are ignored (they run only where another failure is reported). The
   stressed stop fails once and the remove still happens, so no labelled
   container survives: the case's one-stop assertion and testNoLabelled both
   hold. `recreate` still routes through `stopAndRemove`, so the decided
   mutation path still reports a real stop/remove failure as runtime_error.

2. TestUpCleanupSurvivesCancelledContext (instance.go, `cleanupCtx`)
   Every post-failure cleanup (readiness failure, save failure, and
   removeQuietly's start/inspect/no-port paths) runs on
   `context.WithoutCancel(f.ctx)`. testCtxGuardBackend answers a dead ctx
   before the call, so only the detach lets the Fake see stop and remove; the
   caller's ctx is still expired when Up returns, as the case asserts.

3. TestUpSettingsModeOnRewrite (instance.go, `writeSettings`)
   After a rewriting `os.WriteFile`, `os.Chmod(path, 0o644)` enforces §10's
   mode on the pre-existing file. The equal-bytes short-circuit is before the
   write, so no chmod and no mtime move on the unchanged path (case 3, case
   10).

4. TestUpStoppedVanishedPortRecreates (instance.go, `decide`)
   The port comparison is `container.Running && (!ok || port != container.HostPort)`.
   A stopped container with HostPort 0 now reaches `!container.Running` and
   recreates (stop, remove, cold start, exit 0 with the new URL); a running
   container whose state url port differs is still exit 5 state_mismatch.
