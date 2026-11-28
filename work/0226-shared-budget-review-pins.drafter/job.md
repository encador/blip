---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Reviewer 0225 (runner 0222, architect 0221 task 1) found one defect and
composed uncovered cases against the shared-budget implementation
(commit e9a72ea). The runner triaged: the finding is real and becomes a
pin; two uncovered cases are not pure compositions of already-pinned
rules and become pins; the rest (a links payload carrying both field
markers; the outline emptied while a matched section is emitted; the
link-whole-below-outline-weight corner) are compositions of rules
already pinned individually (case 6 of the task pins an emptied outline
with markers; the remainder pins cover the link draw) and are recorded,
not pinned.

## Do

Pin, in the M9 section of `internal/read/extract_test.go` following the
existing idioms:

1. **The zero-remainder phantom link (reviewer finding, views.go
   linksPayload).** The runner corrected this case line (the original
   demanded both an exact whole-outline fill and an outline marker -
   mutually exclusive). Pin the cut-outline variant the drafter
   measured: the two-heading page (outline weight 34, entry weights 15
   and 19, one link of 7 text + 26 url = 33), cap 15 - the first entry
   exactly fills the cap, the second drops with its outline marker,
   and the links draw gets remainder 0. Pin the honest shape: `links:
   []` (empty array, not null, **no phantom empty text+url entry**),
   content carrying both `... 1 outline entries omitted (19 chars)`
   and the whole-links marker `... 1 links omitted (33 chars)`
   (assert both fragments by containment; the emission order between a
   field marker and a nothing-produced main field is not
   contract-pinned), `truncated: true`, no taxonomy error. This pin
   fails on the current tree for the phantom-link reason.

2. **The section-entries marker (reviewer uncovered #3).** The
   `--section` view with the outline consuming the cap such that the
   matched section's metadata entry alone does not fit the remainder:
   `sections: []`, content exactly the `… 1 section entries omitted
   (C chars)` marker (outline entries first if the outline was also
   cut), `truncated: true`. The reviewer's concrete sizing
   (`sectionPage`, `--section service`, cap 148: outline weight 132,
   remainder 16, the service entry weighing 17) is a starting point —
   measure the real weights through the pipeline and size to them, and
   pin the exact marker. This may already be green: measure first; pin
   whatever the contract's shape is, green or red, and say which.
3. **The --for entry-draw empty path (reviewer uncovered #5).** A
   `--for` view where the top passage's parent entry does not fit the
   remainder after the outline: `sections: []`, no passage text, content
   the `… M section entries omitted (C chars)` marker alone (outline
   marker first if the outline was cut too), `truncated: true`. No
   `no_match` error — the passage ranked; the budget dropped it.
   Measure, pin green or red, and say which.

Also record in your log (no pins): the three triaged-away compositions
and the reason each is a composition of individually pinned rules.

Freeze: the three pins plus the whole existing suite; run the project
gate and report the failing set (pin 1 must fail; pins 2–3 as
measured). Do not run git; the runner commits.

## Read

- work/0225-shared-budget-review.reviewer/log.md — the finding and the
  composed cases
- work/0223-shared-budget-cases.drafter/log.md — the weight formula,
  the existing fixtures and measured weights (sectionPage's 132/17
  sizing comes from there)
- internal/read/views.go — the budget implementation as it stands
- the M9 section of internal/read/extract_test.go — the idioms and the
  helpers (outlineWeight, pageResult, viewAt)

## Done when

- the three pins exist, each measured through the real pipeline, each
  labelled green or red in your log with the measurement
- the project gate runs with exactly the red pins failing

## Stop if

- a case cannot be built to its shape through the real pipeline —
  report the measurement and what blocked it
