---
agent: reviewer
files: []
---

## Why

Task 8 of architect job 0221 (read `work/0221-m9-bounded-truths.architect/job.md`, task 8's section, in full — it is the contract this patch executes): the instance commands' robustness — the recreate path pulled nothing before destroying a healthy container (a typo'd `--image` killed the instance and left a lying state record), the recorded backend was never compared with the runtime in effect, SIGTERM could not interrupt a parked `up`/`down` on the lock, the detached cleanup had no deadline, and the `--url` help text said "overrides $BLIP_SEARXNG_URL and state" when the flag is validated and never used. DESIGN §9, revised 2026-11-28, is the settled design.

Settled decisions the patch correctly embodies (do not reopen them): the recreate path pulls first for every recreate reason; a failed `up` whose recorded container is already gone (removed by the flow, or NotFound with no labelled leftovers) deletes `instance.json` while refusals (`state_mismatch`, `adopt_refused`) never touch it; the interrupted lock wait is exit 4 `runtime_error` (the closed registry has no better code) naming `instance.lock`; the cleanup deadline is 15 s; the lock retry interval is 100 ms; nerdctl-only stands.

Measured evidence you may lean on (the runner's live smoke on the real daemon, after the patch): `instance up` cold-started (pinned image, container `blip-searxng-501`), `search` answered results over the running instance, `down` stopped+removed and left no labelled container and no `instance.json`, a second consecutive `up` printed the same URL with exit 0 (idempotent, no recreate), and a final `down` left the machine clean. The wedge fixture's 30.4 s→1.3 s measurement is in `work/0283-instance-robust.writer/log.md` (`Blocked:`) and `work/0284-instance-robust-wedge-fix.drafter/log.md`: the frozen case drove `Up` with `context.Background()`, so §9's 30 s readiness poll ran before the cleanup; the corrected fixture bounds the poll with a 1 s caller deadline (the `TestUpReadinessTimeout` idiom) and measures the cleanup deadline itself.

Judge the patch: the contract above, the frozen cases in the two test files (the task-8 sections), and DESIGN §9 as the bar. Every finding needs evidence — a case the patch cannot produce, an in-scope behaviour the frozen cases miss, or a defect the measured facts contradict. Compose up to five uncovered cases from what you find; discard nothing silently.

## Do

Read the patch at `/tmp/0285/diff.patch` (range `0152be4bdb109333640572264c28c6c666c03a12..75ea5d39ec24087aad07f6aefb1d8499189448a2`). Judge the change against the frozen cases; every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

Pay particular attention to:
- the state-deletion rule's edges: does any failure path leave a record whose container is gone (the lying state R4 measured), and does any refusal path delete a record it must keep? Consider the recreate's stop/remove failing *after* the pull succeeded, the `state.Save` failure inside `createStartWait`, and the malformed-record path;
- the lock loop: every directory in the candidate list, a caller context that dies between `TryLockContext` attempts, and whether `Up`'s pre-lock work (image default, backend detection) can mutate or report before the interruption;
- the cleanup deadline interacting with `f.leftover` truthfulness: a deadline-cancelled remove must still name the leftover, a deadline that fires during a successful stop must not misreport;
- the backend comparison's placement: a `Backend: "fake"` record against the Fake stays accepted, a `podman` record is refused with the down hint — and no existing green case may have been silently narrowed.

## Read

- `/tmp/0285/diff.patch` - the patch under review
- `work/0221-m9-bounded-truths.architect/job.md` - task 8, the contract
- DESIGN §9 (revised 2026-11-28) - the settled design
- `internal/instance/instance.go` - changed by the patch
- `internal/instance/down.go` - changed by the patch
- `internal/cli/instance.go` - changed by the patch
- internal/instance/instance_test.go, internal/cli/instance_test.go - the contract (the task-8 sections and every existing pin the patch must not narrow)

## Done when

- every finding carries its evidence, and your log names the five-or-fewer composed cases with their inputs and the measured or derivable outcome.
