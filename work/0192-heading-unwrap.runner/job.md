---
agent: runner
architect: 0173
task: 3
files:
  - work/
---

## Why

D3 of the measurement run (`~/plans/blip/defects.md`): go-readability's
`cleanConditionally` removes any div whose only text sits inside a
heading, so GitHub's `div.markdown-heading` wrappers (heading plus a
fragment anchor) die with their headings — 27 source headings, 0 in the
article, and every view flag returns nothing on GitHub blob pages. The
measured fix is a DOM unwrap before readability (restores 15 real headings
on the corpus URL). The contract is frozen in DESIGN §7's extraction
notes and DECISIONS 2026-11-27: one generic transform, no class names,
no site list — your task section is its implementation.


## Do

Run task 3 of `work/0173-m8-defects.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0173-m8-defects.architect/job.md` - task 3: the contract


## Done when

- task 3's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
