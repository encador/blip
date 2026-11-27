---
agent: runner
architect: 0163
task: 1
files:
  - work/
---

## Why

M7 (approved as job 0163) narrows blip to one managed runtime: the
docker and podman backends are deleted with their Engine API client
and their socket-detection machinery, `--runtime` is removed from
`up`/`down` (any value becomes pflag's unknown flag, exit 2), `Detect`
becomes a parameterless `nerdctl`-in-PATH lookup, and the Fake's
default listing flips to nerdctl's short-id wire (`ShortIDs` deleted).
The contract is already frozen — the architect committed the DESIGN
§2/§9/§12 edits, the DECISIONS entry and the PLAN M7 row (393abc6)
before this dispatch — so the task section in job 0163 is the whole
plan: its contract decisions are not open questions, its case list
(10 lines) is what the drafter freezes red (plus re-measuring every
affected existing fixture through the real pipeline), and its
greps+gate are the acceptance. The state record's `backend` fixture
values in `state_test.go`/`doctor_test.go` are data, not runtime
names — leave them.


## Do

Run task 1 of `work/0163-m7-single-runtime.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0163-m7-single-runtime.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
