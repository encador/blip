---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Reviewer 0228 (fix round of runner 0222, architect 0221 task 1) found
no defects and composed four uncovered cases. The runner triaged: the
negative-cap case is unreachable through the real pipeline (the CLI
refuses `--max-chars < 0`, pinned TestReadBadMaxCharsRefused), and the
exact-outline-fill and five-links variants are pure permutations of
rules already pinned (exact fit -> no marker, zero-remainder ->
whole-links marker). One case is a genuine unguarded corner and gets
the representative pin.

## Do

Pin, in the M9 section of `internal/read/extract_test.go` following
the existing idioms: **the silent zero-remainder with nothing to drop**
(reviewer case 4). A page with headings and no anchors, `--links`,
cap exactly the outline weight sum: outline whole (no outline marker),
`links: []` non-nil, content empty (NO links-omitted marker - there is
nothing to drop), `chars: 0`, `truncated: false`. Measure the outline
weight through the real pipeline first and size the cap to it
exactly. Expect green on the current tree; if it measures red, report
the measurement and pin the contract shape (nothing dropped anywhere ->
no marker, truncated false).

Also record in your log the three triaged-away cases with their
reasons (verbatim from the reviewer's list, plus the triage reason).

Freeze: run the project gate; the pin plus the whole suite. Do not run
git; the runner commits.


## Read

- work/0228-shared-budget-fix-review.reviewer/log.md - the composed
  cases
- internal/read/views.go - linksPayload's three-way switch
- the M9 section of internal/read/extract_test.go - the idioms, the
  zeroRemainderPage fixture (reuse it if its shape fits, else build a
  no-anchor variant)

## Done when

- the pin exists, measured through the real pipeline, labelled green
  or red with the measurement
- the triaged-away cases are recorded with reasons
- the project gate runs

## Stop if

- the case cannot be built through the real pipeline - report the
  measurement


## Stop if
