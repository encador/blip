---
agent: runner
architect: 0173
task: 4
files:
  - work/
---

## Why

D6 of the measurement run (`~/plans/blip/defects.md`): tables render as one
line — the HN article is 15 097 chars with a single newline, and `--for`
degenerates to a full read (one paragraph, one passage). The measured fix
is the stock table plugin (same module) with minimal cell padding — 93
lines, +825 chars on HN, +187 lines on the Wikipedia comparison table.
The contract is frozen in DESIGN §7's extraction notes and DECISIONS
2026-11-27: GFM tables with minimal cell padding, and `--for` rows as
split units packed under `passageRunes` — your task section is its
implementation. It owns rank.go, where one pre-existing surface was
noted at task 1: `splitParagraphs` toggles fences on any ``` prefix,
blind to four-backtick blocks — the cascade owns its own CommonMark
splitter (capBlocks), and whether you close the `--for` gap or record
the boundary as pre-existing is your decision, measured either way.


## Do

Run task 4 of `work/0173-m8-defects.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0173-m8-defects.architect/job.md` - task 4: the contract


## Done when

- task 4's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
