---
agent: runner
architect: 0221
task: 8
files:
  - work/
---

## Why

Three measured defects in the instance commands' robustness
(`~/plans/blip/stress-test.md` R4/R5/R9; R4's sequence and R5's
decision table read against the code, the lock probe measured):

- `instance up --image <typo>` stops and removes the healthy
  container, then the pull fails — leaving `instance.json` recording a
  container that no longer exists, so `search` reports the dead URL as
  `unreachable` instead of the honest exit-4 `no_url` hint, and the
  next `up` must discover the stale record;
- `decide()` checks only that the recorded backend is non-empty — a
  `podman` record is silently accepted (or cold-started over,
  orphaning the container in the other runtime); §9's disagreement row
  is unimplemented;
- SIGTERM cannot stop a parked `instance up|down` waiting on the lock
  (SIGKILL required) while `read`/`search`/`doctor` all exit in ~1.5 s —
  the blocking `flock` takes no context and `signal.NotifyContext`
  suppresses default termination; the detached cleanup runs on
  `context.WithoutCancel` with no deadline, so a wedged `nerdctl` is
  equally uninterruptible.

Phase 0 pinned the contract (DESIGN §9, revised 2026-11-28): the
recreate path pulls the image (verifying it exists) **before**
stop/remove; a failed `up` that has already removed the recorded
container deletes `instance.json`; the recorded backend is compared
with the runtime in effect → `state_mismatch` (5); lock acquisition
honours the caller's context (interruptible); the detached cleanup
carries its own deadline. This task also lands the `--url` help-text
fix (validated-and-not-used, per §3's global-flag contract). The
runner may run one live smoke (`up` → `search` → `down` → idempotent
`up`) on nerdctl — no instance is currently running on this machine.
Do not smoke the typo'd-image destroy path against the live instance
beyond what the Fake pins; the Fake covers it.

## Do

Run task 8 of `work/0221-m9-bounded-truths.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0221-m9-bounded-truths.architect/job.md` - task 8: the contract


## Done when

- task 8's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
