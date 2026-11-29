---
agent: runner
architect: 0221
task: 4
files:
  - work/
---

## Why

The old `needs_js` rule (plain body < 500 runes ∧ any `<script src>`
exists) discards complete short pages and answers with a demonstrably
false message: the A/B fixture — one 300-rune complete article, with
and without an analytics script tag — returns the content for the
plain one and exit 3 `"the page has almost no text; its content is
built by scripts"` for the scripted one, content and all
(`~/plans/blip/stress-test.md` R3, reproduced 2026-11-28). Release
notes, status pages, package stubs: the whole class lost, the only
recovery another tool.

Phase 0 pinned the owner decision (user, 2026-11-28; DESIGN §7 taxonomy
row + payload key; DECISIONS entry): the error never discards
extracted content — a below-threshold body that still has content
returns normally (exit 0) with `needs_js: true` (a fixed bool key on
every URL object, false default); the hard error fires only when the
extracted body is empty or a placeholder shell while scripts exist,
and its message never claims script-built text for a body blip
actually extracted. The flag is the escalation hint for the planned
chromedp browser path (a future version — not this milestone). This
task makes the code match that contract. Note: task 1's writer made
one strictly-delegating edit in extract.go (Extract → defaultPayload);
the threshold half of that file is yours.

## Do

Run task 4 of `work/0221-m9-bounded-truths.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0221-m9-bounded-truths.architect/job.md` - task 4: the contract


## Done when

- task 4's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
