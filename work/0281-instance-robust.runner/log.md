---
status: done
---
## State
Base: 90d1528961a239d3cbe859992c9f265a29a3c0d7
Task: 0221 task 8
Done: delivered — all seven frozen cases green, the review's uncovered edges pinned, the live smoke green, the project gate green at every close
Blocked: -
## Work
- read: work/0281-instance-robust.runner/job.md; work/0221-m9-bounded-truths.architect/job.md (task 8); DESIGN §9; internal/instance/{instance.go,down.go,instance_test.go}; internal/cli/{instance.go,instance_test.go,cli.go}; internal/runtime/fake.go; main.go; the four sub-job logs
- dispatch: 0282 drafter (instance-robust-tests) -> the seven cases transcribed, each measured red for its intended reason; go vet names the missing `cleanupDeadline` var the writer must add (recorded dependency)
- commit: 0152be4 frozen cases for the recreate pull-first order, state deletion, backend comparison, lock, cleanup deadline, help text
- dispatch: 0283 writer (instance-robust) -> all cases green except the wedged-cleanup fixture, which it measured unsatisfiable as frozen (30.374 s: the 30 s readiness poll runs before the cleanup; the case's 2 s allowance closes first) and blocked with the measurement
- dispatch: 0284 drafter (instance-robust-wedge-fix) -> the fixture corrected with a 1 s caller deadline (the TestUpReadinessTimeout idiom), measured 1.30 s green on the implemented tree
- commit: c650a58 the corrected wedge fixture (a wrong case corrected after dispatch — a new test commit)
- commit: 75ea5d3 the writer's implementation (instance.go, down.go, cli/instance.go)
- live smoke (runner, nerdctl, no instance was running): up -> search answered results -> down -> second up printed the same URL exit 0 (idempotent) -> down; machine left clean (no labelled container, no instance.json)
- dispatch: 0285 reviewer (instance-robust, range 0152be4..75ea5d3) -> no findings; five uncovered cases
- triage: cases 1-2 (recreate stop/remove failure edges) and 3-4 (refusal keeps the record, backend check before the stale cold start) pinned; case 5 (down under a dead context) discarded — TestDownRecordedFailureStillCleans already pins the record-always-deleted order and the dead context is one more way a stop fails; down's semantics are the architect's 2026-11-27 pin, not this task's change
- dispatch: 0286 drafter (instance-robust-pins) -> three green pins (recreate stop/remove failure, backend refusal before stale cold start, malformed record kept), each measured
- commit: 8c0418e the review pins
## Decisions
- Cleanup deadline value: 15 s (stop's 5 s budget plus a remove margin), a package-level `var cleanupDeadline` so the frozen case can shorten it — the task left the value to me to measure and pin; the case pins the 15 s default.
- Interrupted-lock exit path: exit 4 `runtime_error`, message naming `instance.lock` and saying the wait was interrupted, nothing changed — the §9 registry is closed and has no better code; recorded here and in the frozen case's message assertion.
- The recreate path pulls first for every recreate reason (settings digest, image label, stopped, unhealthy), not only the two label rows DESIGN names — the contract's principle is that the destructive step never precedes the step that can fail; a single pull, then the rest of the cold start (refactored so the image is not pulled twice).
- Writer scope widened with `internal/instance/down.go` (one line: `acquireLock(ctx)`) — the task's files list named only instance.go/cli/instance.go, but the contract's lock pin covers `up|down` and the call site is required by the signature change.
- The wedged-cleanup frozen case was corrected (not relaxed): its fixture drove Up with context.Background(), so §9's 30 s readiness poll ran before the cleanup and the 2 s elapsed assertion was unsatisfiable (writer measured 30.374 s); the corrected fixture bounds the poll with a 1 s caller deadline and measures the cleanup deadline itself (1.30 s). Every other assertion unchanged; corrected as a new test commit after the writer's dispatch.
- Review case 5 (down's body under a dead caller context) discarded: a composition of already-pinned down semantics (record always deleted, best-effort sweep), not a change this task made.
