---
agent: writer
files:
  - internal/instance/instance.go
  - internal/instance/down.go
  - internal/cli/instance.go
---

## Why

Task 8 of architect job 0221 (`work/0221-m9-bounded-truths.architect/job.md`, read in full, task 8's section) fixes the instance commands' robustness: the recreate path destroys a healthy container before the step that can fail (a typo'd `--image` kills the instance and leaves a lying state record), the recorded backend is never compared with the runtime in effect, SIGTERM cannot stop a parked `up`/`down` waiting on the lock, and the detached cleanup has no deadline. The contract is DESIGN §9, revised 2026-11-28; the frozen cases are in `internal/instance/instance_test.go` (the task-8 section at the file's end) and `internal/cli/instance_test.go` (`TestInstanceFailedUpLeavesSearchUnconfigured`, `TestInstanceURLFlagHelpSaysValidatedNotUsed`) — red today, and your run turns them green. Note `internal/instance/down.go` is in your scope for the `acquireLock` call site only (`Down` passes its context); everything else lands in `internal/instance/instance.go`.

Contract decisions, settled, transcribed here so you do not re-derive them:
- The recreate path pulls the image first — for **every** recreate reason (settings digest, image label, stopped, unhealthy) — then stop/remove, then the rest of the cold start **without a second pull** (the pull already verified the image; refactor so the shared path does not pull twice).
- A failed `up` that has already removed the recorded container — or whose recorded container is already gone (NotFound, no labelled leftovers) — deletes `instance.json` before returning; a state_mismatch/adopt_refused refusal never touches the record; a recreate-pull failure (container intact) keeps the record.
- `decide()` compares the recorded backend with the runtime in effect (`f.backend.Name()`), before the container resolution: a differing backend is exit 5 `state_mismatch` whose message carries the `blip instance down` hint.
- Lock acquisition honours the caller's context (TryLock loop, short interval — 100 ms is the shape); an interrupted wait is exit 4 `runtime_error` whose message names `instance.lock` and says the wait was interrupted/cancelled (the closed registry has no better code).
- The detached cleanup carries a deadline: `var cleanupDeadline = 15 * time.Second` (the stop's 5 s budget plus a remove margin), package-level so the frozen test can override it; the cleanup context is `context.WithoutCancel` + `context.WithTimeout(deadline)`.
- Both help texts describe `--url` as validated, not used (e.g. `--url string      instance URL (validated, not used by this command)` — the exact sentence is yours, both words must appear on the line).

## Do

1. Read the frozen cases in full and run them; confirm each fails for the reason your change addresses.
2. `internal/instance/instance.go`:
   - `acquireLock(ctx)` — context-aware TryLock loop; `Up` and `Down` pass their caller's context; the interrupted wait is rendered as exit 4 `runtime_error` naming `instance.lock`.
   - `decide` — compare `inst.Backend` with `f.backend.Name()` → exit 5 `state_mismatch` with the down hint.
   - `recreate` — pull first (exit 4 `pull_failed` before any mutation), then stop/remove, then the create/start/wait state sequence without a second pull. A pull failure leaves the container and its record intact (no state deletion: the recorded container still exists).
   - state deletion — once the recorded container is confirmed gone (removed by the flow, or NotFound with no labelled leftovers when the flow commits to the cold start), any subsequent failure of the `up` deletes `instance.json` before the error is returned; a best-effort delete whose own error is ignored or noted plainly (the run already failed; the message still wins). The `state_mismatch` and `adopt_refused` paths never delete.
   - `cleanup` — deadline: `cleanupCtx` is `context.WithoutCancel(f.ctx)` wrapped in `context.WithTimeout(cleanupDeadline)`; add `var cleanupDeadline = 15 * time.Second`.
3. `internal/instance/down.go` — pass `ctx` to `acquireLock`.
4. `internal/cli/instance.go` — both usage strings' `--url` line states validated, not used.
5. Run the project gate (`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`) until green; run the two instance packages' suites individually while iterating.

Do not edit, add, delete or skip any test. The frozen cases are the acceptance; the existing suite is the regression bar — every existing pin stays green.

## Read

- `work/0221-m9-bounded-truths.architect/job.md` — task 8, the contract
- DESIGN §9 (revised 2026-11-28)
- `internal/instance/instance_test.go` — the task-8 section at the end, plus every existing idiom
- `internal/instance/instance.go` — `Up`, `flow.run`, `decide`, `recreate`, `coldStart`, `cleanup`, `acquireLock`
- `internal/instance/down.go` — the `acquireLock` call site
- `internal/cli/instance_test.go` — the two CLI cases
- AGENTS.md

## Done when

- The project gate is green, every frozen case included; the tree carries only the three files above and your log.

## Stop if

- A frozen case cannot be satisfied without breaking an existing pin or contradicting DESIGN §9 — write the case, the measured behaviour and the pin in `Blocked:` and stop.
