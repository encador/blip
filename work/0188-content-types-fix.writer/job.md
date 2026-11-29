---
agent: writer
files:
  - internal/read/extract.go
  - internal/read/slug.go
---

## Why

The review of the content-type branch (task 2 of architect 0173) found
two real defects in the landed code, now pinned as three failing cases
in `internal/read/extract_test.go`. The first is the passthrough
extraction's nil outline (marshals `"outline":null`, violating the
always-present empty-by-default list contract). The second is the
shared cap cascade's heading guard misfiring on a headingless
passthrough preamble: a text/plain body whose first line starts with
`# ` is data, not a section heading, but `capCutOne`'s guard strips it
as one — an over-cap body vanishes entirely (content `""`,
truncated:false, no marker), and a cut body gains an inserted blank
line and uncounted drops.

## Do

Make the three failing pins green, changing only
`internal/read/extract.go` and `internal/read/slug.go`. The pins
(read-only, each comment carries the measured pre-fix facts):

1. `TestExtractContentTypePlainHashLineOverCap` — a `#`-first-line
   text/plain body over the cap must not vanish: content non-empty,
   `truncated:true`, a marker counting the omitted chars, chars ≤
   cap + marker, the first line's leading bytes kept.
2. `TestExtractContentTypePlainHashSingleNewlineCap` — the cut path
   keeps the body's own lines byte-identical (no blank-line
   insertion after a `#` line), the omitted tail counted by the
   marker.
3. `TestExtractContentTypeOutlineAlwaysArray` — a non-markdown
   passthrough extraction marshals `outline` as `[]`, never `null`
   (default view and `--outline`, text/plain and application/json).

Fix shape:

- extract.go: `buildPassthrough`'s default (non-markdown) branch
  leaves `ex.outline` nil — initialize it to an empty `[]Section{}`.
- slug.go: the heading guard belongs to *section items* (chunks
  known to start with a heading); the headingless preamble —
  `capCascade`'s default branch — must be cut without it: paragraphs,
  then lines, then runes, no line privileged and nothing able to
  vanish. Keep the guard for the section-chunk path (the frozen case
  "a section whose heading line alone exceeds the cap drops entire"
  still holds) and for the HTML preamble — the HTML pipeline's
  preamble is headingless by construction (`splitSections` strips
  heading lines into sections), so the default-branch change is
  HTML-neutral; do not change any behaviour the existing suite
  already pins. With the guard gone from the default branch, `ok`
  can be asserted (the rune-cut level always fits).

Project gate at close: `go build ./... && go vet ./... &&
gofmt -l . && go test ./... -count=1` — all green, every frozen case
including the three pins. Your green claim is your development loop;
the runner re-runs it.

## Read

- `internal/read/extract_test.go` — the frozen cases (read-only),
  the three failing pins
- `internal/read/extract.go`, `internal/read/slug.go`
  (`capCascade`, `capCutOne`, `capBlocks`)
- `work/0187-content-types-review.reviewer/log.md` — the findings
- DESIGN §7 (the content-types block, the absolute-cap cascade)

## Done when

- the full gate is green, the three pins included
- only the two named files are changed; no commits (the runner
  commits); the tree has exactly those files plus your log modified
- your log records the fix per pin

## Stop if

- a pin cannot be satisfied without breaking another frozen case —
  report the measured conflict, do not force it
