---
agent: reviewer
files: []
---

## Why

The fix round of the content-type branch (task 2 of architect 0173):
two defects the first review found were fixed — the passthrough
extraction's nil outline (marshalling `"outline":null`) and the cap
cascade's heading guard misfiring on a headingless passthrough
preamble (a `#`-first-line text/plain body over the cap vanished
entirely). The cascade change touches code the HTML path shares, so
this slice judges exactly that risk.

## Do

Read the patch at `/tmp/0189/diff.patch` (range `24b74ab5a3e2dd0e49830725a49ea0192a53948..b41bbd282f685479ef0c01a3b14bd3f7c501a6a`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

The contract sentences this slice bears on:

- The cap cascade is absolute and shared: whole items drop first, a
  single remaining item is cut at paragraphs, then lines, then runes,
  the marker counting what was omitted, `truncated:true` iff anything
  was dropped or cut, `chars` never above cap + marker.
- The heading guard belongs to section items only: "a section whose
  heading line alone exceeds the cap drops entirely" (frozen), and a
  headingless body (the default view's preamble) rides the same
  cascade with no line privileged.
- The passthrough branch emits non-HTML text verbatim; its outline is
  always-present and empty-by-default (`[]`, never `null`).
- The HTML pipeline must be unchanged for every existing pin: the HTML
  preamble is headingless by construction (`splitSections` strips
  heading lines into sections), so the default-branch loss of the
  guard is claimed HTML-neutral — judge that claim.

Judge especially the `headed` parameter's call sites (every
`capCutOne` caller, in `capCascade` and anywhere else in slug.go or
views.go that cut items), the `ok` assertion reasoning on the
default branch (can any input make the rune level not fit — an empty
preamble, a zero cap?), and the outline initialization's placement.

## Read

- `/tmp/0189/diff.patch` - the patch under review
- `internal/read/extract.go` - changed by the patch
- `internal/read/slug.go` - changed by the patch
- `internal/read/extract_test.go` - the contract, including the
  three pins this fix makes green
- `work/0187-content-types-review.reviewer/log.md` - the findings
  this fix answers
- DESIGN.md §7 — the absolute-cap cascade and the content-types block

## Done when

- every finding carries its evidence and the contract sentence it
  bears on; uncovered in-scope cases are composed, at most five
- your log at work/0189-content-types-fix-review.reviewer/log.md
  records the findings and the cases

## Stop if

- the patch contradicts the contract — report it with evidence, do
  not propose a redesign
