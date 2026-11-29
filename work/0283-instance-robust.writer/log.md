---
status: done
---
## State
Base: 0152be4bdb109333640572264c28c6c666c03a12
Done: every item of `## Do` 1-5 is implemented in the three writer files:
  recreate pulls the image first for every recreate reason and the cold start
  that follows does not pull a second time; a failed up whose recorded
  container is confirmed gone deletes `instance.json` (recreate after
  stop/remove, or NotFound with no labelled leftovers), while pull failure and
  the state_mismatch/adopt_refused refusals never touch the record; `decide`
  compares the recorded backend with `f.backend.Name()` before resolving the
  container; `acquireLock(ctx)` is a 100 ms TryLock loop naming `instance.lock`
  in its interrupted message, and `Down` passes its context; the detached
  cleanup runs on `context.WithoutCancel` + `context.WithTimeout(cleanupDeadline)`
  with `var cleanupDeadline = 15 * time.Second`; both `--url` help lines say
  validated, not used. Six of the seven frozen cases are green (all five in
  `internal/instance` except the wedged-cleanup case, plus both CLI cases); the
  project gate is green except `TestUpCleanupWedgedStopEndsAtDeadline`, whose
  fixture cannot reach the behaviour it asserts (below).
Blocked: `TestUpCleanupWedgedStopEndsAtDeadline` (internal/instance/instance_test.go:3206)
  is unsatisfiable as frozen, independent of the implementation. Its fixture
  starts the cold start against a `RespondHealthz(500)` server with
  `context.Background()` as the caller's context, so the readiness poll runs
  §9's full 30 s ceiling before the cleanup is entered at all; the case guards
  with `time.After(5 * time.Second)` and then asserts `elapsed < 2s`. Measured
  on the implemented tree with a 60 s scratch wait: Up returns at
  **30.374 s** (30 s ceiling + the 300 ms cleanup deadline), exit 4
  `start_failed`, the produced container still labelled and named on stderr
  after the error object — i.e. the deadline behaviour the case exists for is
  correct, but it starts 28.7 s after the case's 2 s allowance closes. Making
  the case pass as written needs one of: (a) the readiness poll bounded by
  `cleanupDeadline` — contradicts DESIGN §9 "200 ms poll, 30 s ceiling" and the
  job's own description of `cleanupDeadline` as "the stop's 5 s budget plus a
  remove margin"; (b) an edit to the frozen test — forbidden. A corrected
  fixture needs only a caller deadline so the poll ends quickly, e.g. the one
  `TestUpReadinessTimeout` already uses: with `context.WithTimeout(..., time.Second)`
  plus the case's own 300 ms `cleanupDeadline` override, the implemented tree
  measures 1.305 s, exit 4 `start_failed`, `leftover=fake-1` still labelled and
  named in a plain-text line after the error object. Question for the architect:
  re-freeze the case with a ~1 s caller context (or state which of the two
  constraints is relaxed)?
## Work
- read: work/0283-instance-robust.writer/job.md - the task, files and contract
- read: work/0283-instance-robust.writer/log.md - the stamped base
- read: work/0221-m9-bounded-truths.architect/job.md - task 8 section (the contract the job transcribes)
- read: DESIGN.md:566-680 - §9 (instance up|down, revised 2026-11-28): recreate order, state-deletion rule, backend comparison, lock pin, cleanup deadline, 30 s readiness ceiling
- read: internal/instance/instance.go - Up, flow, run, decide, recreate, stopAndRemove, coldStart, cleanup, cleanupCtx, acquireLock
- read: internal/instance/down.go - Down's acquireLock call site
- read: internal/cli/instance.go - both usage texts
- read: internal/instance/instance_test.go - the task-8 section at the end (the five frozen cases and the new helpers) plus the existing idioms they reuse: testNewInstanceEnv, testSeedBlip, testWriteState, testRunUp, testWantFailure, testWantNoMutations, testWantRecreate, testOnlyLabelled, testNoLabelled, testAfterObjectLines, testCreatedID, the cleanup pins (1698-2270) and the recreate pins (969-1191)
- read: internal/cli/instance_test.go:710-798 - the two CLI frozen cases
- read: internal/runtime/fake.go - Name, Seed, Publish, Fail, Pull, ListByLabel, Inspect (the fixtures' measured surface)
- read: internal/testutil/searxng.go (via grep) - RespondHealthz/Respond/respondPath, to confirm the 500 fixture's dispatch
- read: $(go env GOMODCACHE)/github.com/gofrs/flock*/flock.go - TryLockContext/tryCtx, the retry loop's cancellation shape
- read: work/0281-instance-robust.runner/log.md and work/0282-instance-robust-tests.drafter/{job.md,log.md} (beyond `## Read`) - to see how the frozen cases were measured and whether the drafter had run the wedged fixture past its poll; the drafter's log records only the 5 s timeout, so the 30 s poll was never measured there
- changed: internal/instance/instance.go - `acquireLock(ctx)` is a TryLock loop (`lockRetryInterval` 100 ms) that returns an interrupted `instance.lock` message when the caller's context ends, and `Up` passes `ctx`; `decide` compares `inst.Backend` with `f.backend.Name()` before Inspect and refuses a mismatch as exit 5 `state_mismatch` with the `blip instance down` hint; `recreate` calls the new `f.pull()` before `stopAndRemove`, sets `f.recordedGone` once the recorded container is gone and continues through `coldStartAfterPull` (settings, create/start/wait/state) with no second pull; `coldStart` is now settings → `pull()` → `createStartWait()`, the three split out so the order is explicit; `flow.recordedGone` makes `Up` call the new best-effort `deleteState()` before rendering any failure that follows the container's disappearance; `cleanupCtx` returns `context.WithTimeout(context.WithoutCancel(f.ctx), cleanupDeadline)` and `cleanup` defers its cancel; `var cleanupDeadline = 15 * time.Second` added beside the other §9 budgets
- changed: internal/instance/down.go - one line: `acquireLock(ctx)`
- changed: internal/cli/instance.go - both usage texts' `--url` line is now `instance URL (validated, not used by this command)`
- ran: before touching anything, `go build ./...` -> BUILD-OK (the test package did not compile: `instance_test.go:3208:5: undefined: cleanupDeadline`, the commanded dependency)
- ran: `go test ./internal/instance -run '<the four cases needing no var>'` before the change, via an `-overlay` adding only `var cleanupDeadline` (a /tmp copy, tree untouched) -> case 1 fails `1 stop calls after a failed recreate pull, want none: [list inspect:seeded-1 stop:seeded-1 remove:seeded-1 pull:...9.9.9]`; case 2 fails `state file ... survives a failed up whose recorded container is gone`; case 3 fails `exit 0, want 5`; case 4 fails `instance up/down did not return within 1 s of the caller's context ending`; case 5 fails `up did not return within 5 s: the detached cleanup has no deadline`. Each red for the reason its change addresses
- ran: `go test ./internal/instance -run 'TestUpRecreatePullFailureKeepsContainer|TestUpFailedPullDeletesStateOfGoneContainer|TestUpBackendMismatchRefused|TestLockWaitHonoursCallerCancellation' -count=1 -v` after the change -> all PASS (lock case 0.61 s, up and down subtests 0.30 s each)
- ran: `go test ./internal/cli -run 'TestInstanceFailedUpLeavesSearchUnconfigured|TestInstanceURLFlagHelpSaysValidatedNotUsed' -count=1 -v` -> all PASS (both help subtests)
- ran: scratch overlay test (in /tmp only, `zz_measure_test.go` mapped by `go test -overlay`) for the successful settings-digest recreate -> `calls=[list inspect:seeded-1 pull:...2026.11.23-a7163d091 stop:seeded-1 remove:seeded-1 create:blip-searxng-501 start:fake-1 inspect:fake-1] pulls=1`: pull once, before the destructive step
- ran: scratch overlay test for the wedged cleanup with the case's 300 ms `cleanupDeadline` and a 1 s caller deadline -> exit 4 `start_failed`, elapsed 1.305 s, `leftover=fake-1` still labelled and named after the error object: the deadline path works
- ran: scratch overlay test reproducing the frozen wedged fixture verbatim (healthz 500, `context.Background()`) with a 60 s wait -> exit 4 `start_failed`, elapsed 30.374 s, leftover named: the failure is the fixture's readiness poll, not the cleanup
- ran: `go test ./internal/instance -run TestUpCleanupWedgedStopEndsAtDeadline -count=1 -v` -> FAIL `up did not return within 5 s: the detached cleanup has no deadline, the wedged stop is still parked` (5.01 s), the single blocked case
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build OK, vet OK, gofmt clean; cli, config, egress, read, runtime, search, state all ok; `internal/instance` FAIL only on `TestUpCleanupWedgedStopEndsAtDeadline` (19.7 s package run). No existing pin regressed: every other decision-table, recreate, cleanup and down case stays green
- note: no git was run; no test was edited, added, deleted or skipped; the tree carries only the three job files and this log
