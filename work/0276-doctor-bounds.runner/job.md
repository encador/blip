---
agent: runner
architect: 0221
task: 7
files:
  - work/
---

## Why

Doctor's instance-facing work is unbounded and its payload echoes
whatever the instance says, whole (verification run B, 2026-11-28,
measured against a mock):

- a 64 MiB `/config` body cost **355 MiB peak RSS** to emit a 254-byte
  diagnosis — `/config`, the preflight and each engine probe read
  their response with `io.ReadAll`, no cap;
- an 8 MiB engine name echoed to **16 MB of stdout** (the name twice:
  once as the echoed name, once embedded in the transport error's
  URL); an 8 MiB unresponsive reason echoed whole into
  `engines[].error`.

Phase 0 pinned the contract (DESIGN §8, revised 2026-11-28): every
instance-facing response body caps at 8 MiB, mapping to the existing
unusable-body findings for each step (`config.unreadable` for
`/config`, `search.unavailable` for the preflight, the engine's
`error` for a probe); `engines[].name` and `engines[].error` echo
capped at 500 runes; no total deadline across engines (stated, not
enforced). Task 6 just landed the same body-cap pattern in
`internal/search/search.go` — this task mirrors it in `instance.go`
for the three doctor endpoints and caps the echoes.

## Do

Run task 7 of `work/0221-m9-bounded-truths.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0221-m9-bounded-truths.architect/job.md` - task 7: the contract


## Done when

- task 7's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
