---
agent: drafter
files:
  - internal/instance/instance_test.go
  - internal/cli/instance_test.go
---

## Why

Task 8 of architect job 0221 (`work/0221-m9-bounded-truths.architect/job.md`, read in full, task 8's section) fixes three measured robustness defects in the instance commands plus one help-text gap (`~/plans/blip/stress-test.md` R4/R5/R9, H3). The contract decisions are settled (DESIGN §9, revised 2026-11-28): the recreate path pulls the image (verifying it exists) **before** stop/remove; a failed `up` that has already removed the recorded container — or whose recorded container is already gone — deletes `instance.json` (no state record outlives its container; `state_mismatch` refusals never touch the record); `decide()` compares the recorded backend with the runtime in effect → exit 5 `state_mismatch` with the `down` hint; lock acquisition honours the caller's context (a parked `up`/`down` exits promptly on SIGINT/SIGTERM); the detached cleanup carries its own deadline (15 s, runner decision — the stop's 5 s budget plus a remove margin).

Runner decisions you transcribe as given, because the cases below already pin them:
- the interrupted-lock exit path is exit 4 `runtime_error` (the closed registry has no better code; the message names the interrupted lock wait and states no changes were made);
- the recreate path pulls first for **every** recreate reason (settings digest, image label, stopped, unhealthy), not only the two label rows — the contract's principle is that the destructive step never precedes the step that can fail.

You write only the failing tests — red is the deliverable. Run the project gate first and confirm it is green before you start.

## Do

Write the tests for these cases, in the two files' existing idioms (in-package `internal/instance` suite: seeded Fakes, call-log assertions, `testWantFailure`; `internal/cli` suite: `testCLIIsolate`, `runCLI`, the `InstanceBackend` seam). Measure every fixture through the real pipeline before pinning — run the case against the current tree and record today's behaviour in your log (today the recreate destroys before the pull, the backend is never compared, the lock is uninterruptible, the cleanup has no deadline, and the help text says nothing about validated-and-not-used).

Cases:

1. **Recreate with a failing pull** (`internal/instance`): a healthy recorded container (labels matching, image label = the pinned default) and `UpOptions{Image: testOtherImage}` with `fake.Fail("pull", …)` → exit 4 `pull_failed`, the recorded container is **still running**, the state record is **still in place**, and the call log carries **no stop and no remove** (measure today: stop and remove happen first, the container is destroyed).
2. **A failed `up` after the recorded container is gone** (`internal/instance` + `internal/cli`): state record naming an id the backend does not know, no labelled container, pull failing → exit 4 `pull_failed` and `instance.json` is **deleted** (measure today: it survives). Then the CLI-level composition in `internal/cli/instance_test.go`: the same stale-record fixture, a failed `up` through `runCLI`, then `search` in the same isolated environment (no `BLIP_SEARXNG_URL`) → exit 4 with the `no_url` hint — measure what search reports today (a dead URL, `unreachable`) and pin the honest hint. Note the `no_url` message and code are the CLI constants `no_url` / `msgNoURL` in `internal/cli/cli.go`.
3. **Recorded backend mismatch** (`internal/instance`): a state record with `Backend: "podman"` against the Fake (name "fake") → exit 5 `state_mismatch`, the message carries the `blip instance down` hint, zero mutation calls, the record left in place (a `Backend: "fake"` record stays accepted — the existing suite already covers that shape implicitly; make the mismatch row explicit).
4. **Interruptible lock** (`internal/instance`): a helper holds the flock on the isolated lock path (XDG_RUNTIME_DIR points inside the temp tree; `gofrs/flock` the same file), `Up` (and `Down`, one case each) parks on the lock, the caller's context is cancelled → the command returns **within 1 s** with exit 4 and the `runtime_error` code whose message names the interrupted lock wait, no backend call at all (the injected Fake's call log is empty), nothing mutated. Use a live `context.WithCancel` and cancel after the parked command is observed (a 100–300 ms sleep or a poll). Measure today: the command blocks until the helper releases (timeout the measurement, do not pin it).
5. **Wedged stop in the detached cleanup** (`internal/instance`): the cleanup context deadline is a package-level constant the writer will add (`cleanupDeadline`, 15 s pinned value; the test may temporarily override the package-level var the writer introduces — coordinate by writing the test against a `var cleanupDeadline = 15 * time.Second` the writer must add, and note that dependency in your log). Fixture: healthz 500 (the cold start fails its poll), a Stop that blocks until its context is done and then returns an error (extend the existing `testCtxGuardBackend` idiom), `cleanupDeadline` set to ~300 ms in the test → `Up` returns at the deadline (assert elapsed < ~2 s), exit 4 `start_failed`, and the leftover container is named on stderr after the error object, still labelled. Measure today: the wedged stop blocks forever (timeout the measurement at a few seconds, do not pin).
6. **`--url` help text** (`internal/cli/instance_test.go`): `instance up --help` and `instance down --help` → the `--url` line describes it as validated and not used (pin both words present on the `--url` line; the wording is the writer's, e.g. "validated, not used"). Today neither help text says it.
7. **Regression**: the whole existing decision-table suite (idempotent up, short-id rows, adopt refusal, state mismatch rows, recreate orders, down sweep, lock serialisation) stays green — run it and confirm nothing existing pins the destroyed-before-pull order (check `testWantRecreate` and the recreate cases; if an existing pin asserts the pull only after remove or a single pull count on the recreate path, note it in your log — the runner decides the correction, you do not edit the assertion).

Where a case needs a fact that does not exist yet (the `cleanupDeadline` var), write the test against the shape the writer will add exactly as described above; every other case measures only real behaviour.

## Read

- `work/0221-m9-bounded-truths.architect/job.md` — task 8, the contract
- DESIGN §9 (revised 2026-11-28) — the recreate order, the state-deletion rule, the context-aware lock, the cleanup deadline
- `internal/instance/instance.go` — `Up`, `flow.run`, `decide`, `recreate`, `coldStart`, `cleanup`, `acquireLock`
- `internal/instance/down.go` — `Down`'s lock call
- `internal/instance/instance_test.go` — every idiom the cases reuse
- `internal/cli/instance_test.go`, `internal/cli/cli.go` (`msgNoURL`, `runCLI`), `internal/cli/search_test.go`'s isolate
- `internal/state` — `state.Instance`, `state.Save`
- AGENTS.md

## Done when

- The new cases are pinned, each failing for its intended reason, the rest of both packages and the project gate otherwise green (the new cases red), the tree carrying only the two test files' changes and your log.

## Stop if

- a fixture cannot be produced through the real pipeline as the case describes, or an existing pin asserts the pre-fix order the contract supersedes — write the case name, the measured output and the pin in `Blocked:` and stop.
