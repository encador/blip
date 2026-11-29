---
agent: reviewer
files: []
---

## Why

The second fix round of the content-type branch (task 2 of architect
0173): `--for`'s headless preamble passages were getting the section
heading guard (a `# `-first-line passage over the cap vanished to the
marker alone; under it the cut inserted a blank line). The fix routes
each item's nature — `capCascade` takes `firstHeaded`, `passage`
carries `headed` — and an interim fill variant (cutting into the next
line at runes) was deliberately removed: the contract refuses per-view
cap variants, one cascade, whole lines before runes.

## Do

Read the patch at `/tmp/0191/diff.patch` (range `32912ec2c94d1ea8bcb5f52a45b8c96acfa8149c..a2e562e46f1949579b16f46e4e7797d60a5115a`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

The contract sentences this slice bears on:

- One cascade, uniform: whole items drop from the tail first; a single
  remaining item is cut at paragraphs, then whole lines, then runes
  (the rune level only when not even one whole line fits); the marker
  counts what was omitted; `truncated:true` iff anything was dropped
  or cut; `chars` never above cap + marker. No view may vary this.
- The heading guard belongs to items known to start with a heading
  line: a section whose heading line alone exceeds the cap drops
  entire (frozen); a headingless item (the default view's preamble, a
  `--for` preamble passage) privileges no line.
- The HTML pipeline must be unchanged for every existing pin.

Judge especially: every `capCascade`/`capCutOne` caller and the
`firstHeaded` values they pass (assemble, sectionPayload, forPayload,
the default branch); `passage.headed`'s correctness in
`passageChunks`/`sectionPassages`/`packParagraphs` (every passage a
`--for` run can rank, including a heading-only section and an
oversize paragraph); and whether any composed input can still make a
headless item vanish or gain an inserted blank line.

## Read

- `/tmp/0191/diff.patch` - the patch under review
- `internal/read/slug.go` - changed by the patch
- `internal/read/views.go` - changed by the patch
- `internal/read/rank.go` - changed by the patch
- `internal/read/extract_test.go` - the contract, including the pins
  this fix makes green
- `work/0189-content-types-fix-review.reviewer/log.md` - the finding
  this fix answers

## Done when

- every finding carries its evidence and the contract sentence it
  bears on; uncovered in-scope cases are composed, at most five
- your log at work/0191-content-types-fix2-review.reviewer/log.md
  records the findings and the cases

## Stop if

- the patch contradicts the contract — report it with evidence, do
  not propose a redesign
