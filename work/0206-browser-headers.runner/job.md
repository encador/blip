---
agent: runner
architect: 0173
task: 5
files:
  - work/
---

## Why

D8 of the measurement run (`~/plans/blip/defects.md`) plus this
session's 8-site × three-shape probe: all measured access wins are
header-level — medium, npmjs and a Cloudflare-fronted site go 403→200 on
the header set alone, over Go's own TLS; no corpus site gates on the TLS
fingerprint; the composite discord wall is the browser boundary, not
chased. The user decision (2026-11-27) reversed the honest-UA line for
maximum acceptance, and the contract is frozen in DESIGN §7's UA
paragraph and §11's fingerprint note, DECISIONS 2026-11-27: headers
only, the pinned Chrome UA exactly once in the tree (egress), blip's
UA stays on instance-facing requests.


## Do

Run task 5 of `work/0173-m8-defects.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0173-m8-defects.architect/job.md` - task 5: the contract


## Done when

- task 5's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
