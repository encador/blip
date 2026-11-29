---
status: done
---
## State
Base: a1c27ca5ab31da73eea473ac217e100f5b6c9db6
Done: All seven cases transcribed into the two test files (5 new tests in
  `internal/instance/instance_test.go`, 2 in `internal/cli/instance_test.go`);
  every case measured against the current tree and red for its intended reason;
  the rest of both packages and the whole suite otherwise green. One commanded
  dependency: case 5 references the package-level `cleanupDeadline` the writer
  must add (`var cleanupDeadline = 15 * time.Second`), so until that lands
  `go vet ./...` fails in `internal/instance` with
  `instance_test.go:3208:5: undefined: cleanupDeadline`; earlier draft line
  numbers in this log were one higher before a fixture line was dropped; `go build ./...` and
  `gofmt -l .` are clean, and with an `-overlay` supplying only that one var
  (no behaviour change) the whole suite runs and only the new cases fail.
Blocked: -
## Work
- read: work/0282-instance-robust-tests.drafter/job.md
- read: work/0282-instance-robust-tests.drafter/log.md
- read: work/0221-m9-bounded-truths.architect/job.md (task 8 section)
- read: DESIGN.md §9 (instance up|down, revised 2026-11-28) and §10
- read: internal/instance/instance.go (Up, flow.run, decide, recreate,
  stopAndRemove, coldStart, cleanup, cleanupCtx, acquireLock)
- read: internal/instance/down.go (Down, downFlow.run)
- read: internal/instance/instance_test.go (whole file: every helper, the
  recreate cases, the lock cases, the ctx-guard and gate backends, the
  after-the-object helpers, the down suite)
- read: internal/cli/instance_test.go (whole file)
- read: internal/cli/instance.go (both usage texts, flag handling)
- read: internal/cli/cli.go (exitNoConfig, codeNoURL, msgNoURL,
  requireInstance, runInstance dispatch)
- read: internal/cli/search.go (failSearch and its codes), internal/cli/search_test.go (isolate)
- read: internal/config/config.go (Resolve: flag > env > state)
- read: internal/state/state.go (Instance, Load, Save, DefaultPath)
- read: internal/runtime/fake.go (Seed/Publish/Fail/Calls/ListByLabel/
  Inspect/Stop/Remove/Pull/Create/Start, short-id listing)
- read: AGENTS.md (repo) and the project instructions

- changed: internal/instance/instance_test.go - added the `gofrs/flock` import
  and the task-8 cases: TestUpRecreatePullFailureKeepsContainer (case 1),
  TestUpFailedPullDeletesStateOfGoneContainer (case 2), TestUpBackendMismatchRefused
  (case 3), TestLockWaitHonoursCallerCancellation with up/down subtests (case 4),
  TestUpCleanupWedgedStopEndsAtDeadline (case 5), plus the helpers
  testHoldInstanceLock, testWantInterruptedLockMessage and the
  testWedgedStopBackend type. Case 5 pins the 15 s `cleanupDeadline` default and
  overrides it to 300 ms.
- changed: internal/cli/instance_test.go - added
  TestInstanceFailedUpLeavesSearchUnconfigured (case 2, the CLI composition: a
  failed up through runCLI, then `search`) and
  TestInstanceURLFlagHelpSaysValidatedNotUsed (case 6, `up --help` and
  `down --help`, both words on the `--url` line).

- ran: gate before starting -> `go build ./... && go vet ./... && gofmt -l . &&
  go test ./... -count=1` green (instance 14.08s, cli 0.23s)
- ran: `go vet -overlay=/tmp/0282-instance-robust-tests/overlay.json
  ./internal/instance` -> VET-OK. The overlay replaces only
  internal/instance/instance.go with a /tmp copy that adds
  `var cleanupDeadline = 15 * time.Second` (no behaviour change); the tree is
  not touched.
- ran: `go test -overlay=<same> ./internal/instance -run <the five new cases> -v`
  -> all five red, measured output per case below.
- ran: `go test -overlay=<same> ./internal/instance ./internal/cli -v`
  -> only the new cases fail; no existing case in either package fails.
- ran: `go test -overlay=<same> ./... -count=1` -> only
  `internal/cli` (2 new cases) and `internal/instance` (5 new cases) fail;
  config, egress, read, runtime, search, state all ok.
- ran: `go build ./...` -> BUILD-OK; `gofmt -l .` -> clean;
  `go vet ./...` -> `internal/instance/instance_test.go:3208:5: undefined:
  cleanupDeadline` (the commanded dependency, see Done).
- ran: after dropping one unused healthz start from case 2's fixture,
  `gofmt -l internal/` clean and the five instance cases re-run -> the same
  five red with the same measured output (stop/remove before the failing pull;
  record survives; podman accepted exit 0; both lock waits exceed 1 s; the
  wedged cleanup exceeds 5 s).
- ran: shell measurement of today's search, no test file in the tree:
  a stale record `{"url":"http://127.0.0.1:1","container_id":"gone-1",...}` in
  an isolated XDG_STATE_HOME, `go run . search test query` with BLIP_SEARXNG_URL
  and SEARXNG_URL unset -> `{"error":{"code":"unreachable","message":"instance
  http://127.0.0.1:1 unreachable"}}`, exit 4. That is the dead-URL answer the
  case-2 CLI pin replaces with the honest `no_url` hint.

### Measured, per fixture (today's tree)

1. Recreate with a failing pull (image-label row; healthy seeded-1 running on
   the healthz port, labels matching, --image testOtherImage, pull injected to
   fail):
   `1 stop calls after a failed recreate pull, want none: [list inspect:seeded-1
   stop:seeded-1 remove:seeded-1 pull:docker.io/searxng/searxng:9.9.9]` — the
   remove precedes the pull, the container is destroyed, only the injected pull
   returns the failure.
2. Failed up, recorded container gone (record `gone-1`, nothing labelled, pull
   failing): `state file .../state/blip/instance.json survives a failed up whose
   recorded container is gone (stat err <nil>)`; exit was already 4 pull_failed.
   CLI composition: the same record survives the failed up through runCLI, and
   search with no BLIP_SEARXNG_URL today answers `unreachable` for the record's
   dead URL (measured above) instead of `no_url`.
3. Recorded backend `podman` against the Fake ("fake"): `exit 0, want 5; stdout
   "http://127.0.0.1:37229\n"; stderr ""` — the mismatch is accepted silently
   and the healthy path prints the URL.
4. Interrupted lock (helper holds $XDG_RUNTIME_DIR/blip/instance.lock via
   gofrs/flock; the command parked 300 ms with an empty Fake call log; context
   then cancelled): `instance up did not return within 1 s of the caller's
   context ending` and the same for down — both block until the helper releases
   (measurement timed out at 1 s, not pinned to a longer wait).
5. Wedged stop in the detached cleanup (healthz 500, Stop blocks on ctx.Done
   then errors, Remove fails on a dead ctx, cleanupDeadline 300 ms):
   `up did not return within 5 s: the detached cleanup has no deadline, the
   wedged stop is still parked` — today the cleanup context is
   `context.WithoutCancel` with no deadline, so the stop never ends.
6. `--url` help: today's line on both commands is
   `      --url string      instance URL (overrides $BLIP_SEARXNG_URL and state)`
   — neither "validated" nor "not used".

### Case 7, the regression check (no edit made)
- The whole existing suite was run: everything outside the new cases is green
  (both packages and the remaining eight).
- Nothing existing pins the destroyed-before-pull order. `testWantRecreate`
  pins only `stop(seeded) < remove(seeded) < create` and never the pull's
  position; the four recreate cases (settings-digest, image-label, stopped,
  stopped-with-short-listed-id) use it and assert no pull order; the unhealthy
  recreate case re-states stop/remove-before-create by hand, again with no pull
  position.
- The only pull-count pins on the cold-start path stay true under a pull-first
  recreate: TestUpColdStart requires exactly one pull of the default image for
  a *cold* start (a recreate row is not that path), and TestUpSettingsWriteFails
  requires zero pulls when the settings write fails before the cold start.
  Neither is a pin the runner needs to correct.

### Notes for the runner
- Case 5 depends on the writer adding `var cleanupDeadline = 15 * time.Second`
  in `internal/instance` (the package in which the test lives); until then that
  package does not compile its tests. The test pins the 15 s default and
  restores it after overriding to 300 ms.
- Case 4's message pin has deliberate latitude: it requires the runtime_error
  message to name the lock file (`instance.lock`) and to say the wait was
  interrupted (`interrupt`, `cancel` or `context` in the message). The runner
  decision names the interrupted lock wait; the exact sentence is the writer's.
- Case 6 pins `validated` and `not used` on the same `--url` help line, as the
  case line requires; a writer phrasing it "unused" would be a wording
  mismatch, not a behaviour one.
- Case 1 is pinned exactly as the case line states it: the image-label recreate
  row. The runner decision that the pull comes first for *every* recreate
  reason (settings digest, stopped, unhealthy) is not turned into further rows
  here, because the case line's fixture ("labels matching") names one row — the
  writer implements all four, the runner decides whether more pins are wanted.
- No case needed `Blocked`.
