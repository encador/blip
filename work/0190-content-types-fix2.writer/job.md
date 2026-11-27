---
agent: writer
files:
  - internal/read/slug.go
  - internal/read/views.go
  - internal/read/rank.go
---

## Why

The second review slice of the content-type branch (task 2 of
architect 0173) found the heading-guard fix incomplete: `capCascade`'s
within-item cut (its case 2) passes `headed=true` unconditionally, but
`forPayload`'s items are ranked passages, and the preamble's passages
are headless (`packParagraphs("", ex.preamble)` in rank.go) — they
carry no heading line, so a text/plain passage whose own first line
starts with `# ` is data, not a heading. Over the cap such a passage
vanishes (marker-only content); under it the cut path inserts a blank
line. Two pins are failing; one composition pin is already green and
must stay so.

## Do

Make the two failing pins green, changing only
`internal/read/slug.go`, `internal/read/views.go`,
`internal/read/rank.go`. The pins (read-only, each comment carries
the measured pre-fix facts):

1. `TestExtractContentTypePlainForHeadlessHashLineOverCap` — `--for`
   on text/plain, headless top passage, `# `-first line over the
   cap: the passage is cut within (paragraphs, lines, runes), content
   non-empty starting with the `# ` line's leading bytes,
   `truncated:true`, marker counting the omitted chars, the parent
   section entry still reported.
2. `TestExtractContentTypePlainForHeadlessHashSingleNewlineCap` —
   the cut path keeps the passage's own lines byte-identical (no
   blank-line insertion after a short `# ` line), the omitted tail
   counted.
3. `TestExtractContentTypeMarkdownSectionHeadingOverCap` — green
   composition pin; must stay green.

Fix shape (the design is decided — implement it):

- `capCascade`'s case 2 is the only place an item is ever cut within,
  and it always cuts `items[0]`; give it the item's nature: add a
  `firstHeaded bool` parameter to `capCascade` (the section-item
  callers pass true) and route it to `capCutOne`.
- `assemble` and `sectionPayload` pass `true` — their items are
  section chunks, known to start with a heading line; the frozen
  "a section whose heading line alone exceeds the cap drops entirely"
  behaviour (and the composition pin 3) still holds.
- rank.go's `passage` gains a `headed bool` (or equivalent): section
  passages carry their heading line (`packParagraphs(heading, body)`),
  preamble passages are headless; `forPayload` passes
  `ranked[0]`'s nature to `capCascade`.
- HTML neutrality: the HTML preamble's headless passages behave as
  today (a headless HTML passage starting with `# ` cannot exist —
  html2md escapes literal `#` lines); do not change any behaviour the
  existing suite pins.

Project gate at close: `go build ./... && go vet ./... &&
gofmt -l . && go test ./... -count=1` — all green, every frozen case
including the pins. Your green claim is your development loop; the
runner re-runs it.

## Read

- `internal/read/extract_test.go` — the frozen cases (read-only),
  the two failing pins
- `internal/read/slug.go` (`capCascade`, `capCutOne`),
  `internal/read/views.go` (`assemble` callers: `sectionPayload`,
  `forPayload`), `internal/read/rank.go` (`passage`, `passageChunks`,
  `packParagraphs`)
- `work/0189-content-types-fix-review.reviewer/log.md` — the finding
- DESIGN §7 — the absolute-cap cascade and the content-types block

## Done when

- the full gate is green, the two pins included and the composition
  pin still green
- only the three named files are changed; no commits (the runner
  commits); the tree has exactly those files plus your log modified
- your log records the fix per pin

## Stop if

- a pin cannot be satisfied without breaking another frozen case —
  report the measured conflict, do not force it
