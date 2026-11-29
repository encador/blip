---
agent: runner
architect: 0221
task: 3
files:
  - work/
---

## Why

The section splitter's fence tracking is not CommonMark, and it lies
to the agent on ordinary pages (verification runs 2026-11-28,
reproduced live before drafting; scratch under `/tmp/blip-test/`):

- the contents of a 4-backtick fence become **fake outline entries**
  (the entry `fake-heading-inside-code`, selectable, presented as a
  section) — on an HTML page and on raw markdown both;
- a line-start ```` ```code``` ```` code span toggles the fence state and
  **hides every subsequent real heading** from the outline and
  `--section`;
- four-space-indented code becomes a heading, with its indentation
  stripped by chunk trimming; a markdown preamble's first-line indent
  is lost the same way;
- duplicate-heading id assignment is O(n²): 20 000 repeated headings
  burn ~20 s on a valid 5 MiB / 50k-tag page.

This contradicts the 2026-11-25 DECISIONS entry that recorded the
prefix-toggle's corner as "cosmetic" — phase 0 superseded it with the
CommonMark shape (DESIGN §7 extraction notes, revised 2026-11-28):
a fence opens only on a line-start run of 3+ backticks or tildes with
≤3 leading spaces and nothing but whitespace after the run, closes
only on a run of the same character at least as long; a heading line
carries ≤3 leading spaces; chunk trimming never strips a code line's
indentation; id assignment is linear with assigned ids unchanged.
Task 2's reviewer measured the same span-toggle defect and deferred
it here — this task owns it. The M4 grammar pins (30+) are the
regression bar: the whole suite stays green.

## Do

Run task 3 of `work/0221-m9-bounded-truths.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0221-m9-bounded-truths.architect/job.md` - task 3: the contract


## Done when

- task 3's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
