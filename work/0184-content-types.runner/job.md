---
agent: runner
architect: 0173
task: 2
files:
  - work/
---

## Why

D4/D5 of the measurement run (`~/plans/blip/defects.md`): blip never
branches on Content-Type, so plain text, raw markdown and JSON go through
the HTML pipeline — every newline lost, markdown punctuation escaped
(`\#`, `node\_id`), and a 787 KB PDF arrives as markdown `content` with
exit 0. The contract is already narrowed (DESIGN §7 content-types block,
§5 exit table, §7 taxonomy row, DECISIONS 2026-11-27): the branch keys
on the declared media type, non-HTML `text/*` and `application/json`
pass through verbatim on the task-1 cap cascade, `text/markdown` feeds
its own headings into the section model, everything else refuses
`unsupported_type` — your task section is that contract's
implementation, riding the cascade task 1 just landed.


## Do

Run task 2 of `work/0173-m8-defects.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0173-m8-defects.architect/job.md` - task 2: the contract


## Done when

- task 2's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
