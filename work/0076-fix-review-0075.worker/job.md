---
agent: worker
milestone: M4 — read views (job 0063, task 2 fix-forward)
files:
  - internal/read/rank.go
  - internal/read/views.go
  - internal/read/extract.go
---

# 0076 — fix review 0075's accepted findings

## Why

Review 0075 found four defects in task 2's delivered code (all
accepted, all with a failing frozen pin in
`internal/read/extract_test.go`); the fifth finding — mid-fence
paragraph splits — only manifests when greedy packing cannot rejoin
the halves, and its strengthened pin fails the same way.

## Do

- **Fences are atomic units.** `splitParagraphs`
  (`internal/read/rank.go`) splits at every blank line without
  tracking fenced code blocks, so a blank line inside a fence cuts it
  mid-fence — masked when the halves repack under 900, exposed when
  they cannot (the frozen `TestExtractForFenceNeverSplit` fails with
  an unbalanced fence). Track fences the way M3's `splitSections`
  (`internal/read/slug.go`) does: a fenced block is one paragraph
  unit, never split, kept whole even over 900 (the oversize-paragraph
  rule).
- **The preamble packs.** `buildPassages` appends the preamble whole;
  an oversize preamble is one passage above the cap the sections obey.
  Pack its paragraphs at blank lines to ≤900 exactly like a section's
  (heading-less passages, empty parent entry). The frozen
  `TestExtractForPreamblePacks` fails today (all three paragraphs in
  one passage) and pins the packed outcome.
- **The section cap charges the joins.** `sectionPayload`
  (`internal/read/views.go`) weighs matched sections by chunk chars
  alone, so a no-drop boundary emits joined content over the cap with
  `truncated: false` (90+79 = 169 fits 170; the join is 171). M3's
  `assemble` measures the joined candidate — do the same for the
  section content (the frozen `TestExtractSectionCapChargesJoins`
  pins the drop at 170). The `--for` content cap has the same gap
  (`forPayload`): measure the joined passages the same way. The
  outline and links caps are weight-based and correct as they are —
  their items live in arrays, not in joined content; do not change
  them.
- **A heading-only section is a passage.** `buildPassages` skips a
  section whose chunk is only its heading line, so a query naming it
  answers `no_match` on a page that has it (the frozen
  `TestExtractForHeadingOnlySectionRankable`). The heading is the
  section's text: emit the heading-only passage.
- **Link destinations never score.** Tokenization runs over the
  markdown source, so `[label](http://…)` yields URL terms; the
  ranking text is the passage's **plain text** — link labels score,
  destinations never (M3's `plainBody`/`stripLinkTargets` precedent,
  `internal/read/extract.go`). The frozen
  `TestExtractForLinkTargetsNeverScore` pins both sides: `zebra` in a
  destination → `no_match`; `label` in the label text → match. Apply
  the strip at tokenization time only — the emitted passage content
  stays markdown.

## Read

- `internal/read/extract_test.go` — the five failing frozen cases
  (the contract) and the five green sibling pins around them.
- `internal/read/rank.go` — `splitParagraphs`, `buildPassages`,
  `rankPassages`, the tokenizer; `internal/read/views.go` —
  `sectionPayload`, `forPayload`, `capItems`; `internal/read/
  extract.go` — `stripLinkTargets`; `internal/read/slug.go` —
  `splitSections`' fence tracking and `assemble`'s joined
  measurement (the patterns to follow).

## Write

- `internal/read/rank.go`, `internal/read/views.go`,
  `internal/read/extract.go` only if the strip needs a seam there,
  and the own log at `work/0076-fix-review-0075.worker/log.md`.
  Nothing else: no test edits, no other files, no commits.

## Done when

- The five failing frozen cases are green, the full suite (task 1
  and task 2's other pins included) is green, and
  `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- One fix cannot satisfy a frozen pin without breaking another —
  stop with the measured evidence; do not trade pins.

## Do not

- The outline and links caps (weight-based, correct). Behaviour beyond
  the five named points. Test edits of any kind.
