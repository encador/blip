---
agent: runner
architect: 0287
task: 2
files:
  - work/
---

## Why

M10, task 2 of `work/0287-agent-help.architect/job.md`: the composed
surface from task 1 is on this branch — sections exist, route and
byte-embed — but the sections still carry the old thin texts and the
header a stub; `read`'s section still has none of the semantics agents
miss (per-URL `error.code`, exit 0 on partial), and the golden rules
(bounding never `head`, the stdout/stderr split, the exit table,
configuration) live nowhere. This task pours the content in: the
task's fact lists are the contract, one case per fact, wording free.
One surface correction rides along, the architect's pin: `blip
instance --help up` prints the instance section (uniform routing, no
exceptions — the interim complete-document pin is corrected in
place).


## Do

Run task 2 of `work/0287-agent-help.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0287-agent-help.architect/job.md` - task 2: the contract


## Done when

- task 2's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
