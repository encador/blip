---
agent: runner
architect: 0123
task: 3
files:
  - work/
---

## Why

M6 task 3 is the milestone's heart: `internal/instance` `up` — the
lock, the embedded settings, the §9 decision table, the cold-start
sequence and `state.Save`. The Backend surface it drives is frozen
(tasks 1–2: docker/podman/nerdctl/Fake all pass the same 40+ pins,
`NotFound`/`ErrNoRuntime` sentinels, the Fake's call log and both port
modes); the fake runtime plus testutil's healthz server carry every
case, no live container needed. The gofrs/flock dependency lands here
(DESIGN §12 pre-approves it). Phase 0 pinned everything the section
could leave open: the blocking lock, the error-code registry, the
readiness poll's egress rule, version=image-ref, the malformed-state
refusal. Task 1's runner left two Fake fidelity fixes for this task
to pin (Pull's progress writer, Create's name conflict) — fold them
into the case list.


## Do

Run task 3 of `work/0123-m6-instance.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0123-m6-instance.architect/job.md` - task 3: the contract


## Done when

- task 3's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
