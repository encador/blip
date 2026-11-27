---
agent: writer
files:
  - internal/read/slug.go
  - internal/read/views.go
  - internal/read/extract.go
---

## Why

Task 1 of `work/0173-m8-defects.architect/job.md` (runner
`work/0174-abs-cap.runner`): `--max-chars` is not a cap today. A
headingless body is returned whole unmarked (`slug.go` `assemble`
returns early when `len(sections) == 0`), and a single oversize item
is kept whole while the marker claims only the dropped rest — the
same keep-it-whole rule sits in `capItems` and `capJoined`
(`views.go`), so every view inherits the lie. The frozen contract
(DESIGN §7 cap block, flag table, view-payload block; DECISIONS
2026-11-27 absolute-cap entry) replaces all of it with one cascade
shared by every view. The pins are already frozen in
`internal/read/extract_test.go` (job 0175, runner commit 373f3c4):
14 cases fail for their intended reason today; your job makes them
green without touching a test.

## Do

Replace the keep-it-whole truncation with the absolute cap cascade:

**The cascade, once, shared by every view** (no per-view variants):

1. Whole items drop from the tail first — sections, passages,
   links; outline entries too. This is today's rule and stays.
2. When the single remaining item alone exceeds the cap, cut it at
   its internal boundaries coarse-to-fine: drop whole trailing
   paragraphs (blank-line separated, fenced code blocks atomic —
   `splitSections`' fence tracking is the precedent); if one
   paragraph remains over cap, cut at its last line boundary that
   fits; if one line remains over cap, rune-cut exactly at the cap.
3. A section is never reduced below its heading line: a section
   whose heading line alone exceeds the cap drops entirely and its
   whole chunk is counted (pin `TestExtractHeadingLineAloneOverCap`).
4. `truncated: true` iff anything was dropped or cut; the marker is
   never charged against the cap (bounded overshoot), so the
   content's rune count never exceeds cap + marker length + the
   joining newlines.

**Marker forms** (DESIGN §7):

- `… N <noun> omitted (C chars)` — noun per the whole items dropped
  (sections, paragraphs, links, passages), C the total omitted
  chars. Today's form, reused.
- `… N sections, M paragraphs omitted (C chars)` — the mixed form
  when whole sections AND within-section whole paragraphs dropped;
  C counts both together.
- `… C chars omitted` — a within-item tail cut that landed at lines
  or runes.
- Composed case, whole items dropped AND a line/rune tail cut (the
  contract defines no single form for this): two marker lines, the
  whole-item form first, the tail-cut form last, joined like any
  other part (`TestExtractOversizePreambleOneSection` and
  `TestExtractLinksViewFirstItemExceeds` pin both fragments by
  containment; keep the whole-item fragment's exact text intact).

**Per view** (the pins are the exact contract for each):

- Default (`assemble`, slug.go): preamble + sections. Sections
  drop whole from the tail (unchanged); if the kept prefix is empty
  — preamble plus first section over cap — the first section is cut
  within (heading line kept, trailing paragraphs dropped, mixed
  marker if later sections also dropped:
  `TestExtractOversizeFirstSectionMarker`,
  `TestExtractOversizeFirstSectionMixed`); if ALL sections drop and
  the preamble alone exceeds the cap, the preamble rides the
  paragraph→line→rune cascade
  (`TestExtractOversizePreambleOneSection`); a headingless page is
  preamble-only and rides the same cascade
  (`TestExtractHeadinglessMultiParagraphOverCap`,
  `TestExtractHeadinglessSingleParagraphOverCap`,
  `TestExtractSingleLineOverCap`,
  `TestExtractHeadinglessOversizePage`,
  `TestExtractExactlyAtCap`). The `return full, false` early path
  for a headingless over-cap body is deleted (task acceptance greps
  for no unmarked such path).
- `--outline` (views.go): entries are never cut; the cap selects
  entries — when not even the first entry fits, every entry drops
  and the marker counts them
  (`TestExtractOutlineViewFirstItemExceeds`).
- `--section`: a single matched section alone over cap is cut
  within it — heading line kept, trailing paragraphs dropped,
  `… M paragraphs omitted (C chars)` — never kept whole
  (`TestExtractSectionViewOversizeMatchCut`,
  `TestExtractSectionFirstItemExceeds`).
- `--for`: a single passage alone over cap is cut within it by the
  same cascade (`capJoined`'s keep-it-whole rule dies with the
  rest). Existing whole-passage drop pins stay green.
- `--links`: a single link alone over cap is cut — the cut lands on
  the TEXT first, the URL kept whole whenever it fits alongside any
  text; a URL alone over the cap is rune-cut with the text emptied
  (`TestExtractLinksViewSingleLinkOverCap`,
  `TestExtractLinksViewFirstItemExceeds`: 30-char cap, text cut to
  9 over the 21-rune URL, tail-cut marker `… 11 chars omitted`).

Keep the marker's exact texts byte-stable for the unchanged pins
(`… 2 sections omitted (6000 chars)`-style whole-item markers,
`… 1 links omitted (41 chars)`). Every comment that says an oversize
item is kept whole rather than cut is deleted or rewritten — the task
acceptance greps `slug.go`/`views.go` for no surviving
"kept whole"-style comment.

Suggested shape (yours to refine within `files:`): one cascade
helper in `slug.go` or `views.go` that takes the joined items and
does drop-tail / cut-within, `assemble` delegating to it for the
default view, `capItems`/`capJoined` reworked onto it. Paragraph
splitting must treat fenced code blocks as atomic (the fence
tracker in `splitSections` is the precedent; hard-break lines
inside a paragraph are lines — `multiLineParagraphPage`'s
`<br>`-breaks arrive as separate lines in the markdown).

## Read

- `work/0173-m8-defects.architect/job.md` - task 1, the contract
- `DESIGN.md` §7 - cap block, flag table, view-payload block
- `DECISIONS.md` 2026-11-27 absolute-cap entry
- `internal/read/slug.go` - `assemble`, `joinParts`, `splitSections`
  (the fence tracker), `mdSection`
- `internal/read/views.go` - `capItems`, `capJoined`,
  `outlinePayload`, `linksPayload`, `sectionPayload`, `forPayload`
- `internal/read/extract.go` - `Extract` (the `assemble` call sites)
- `internal/read/extract_test.go` - the frozen pins; read-only

## Done when

- the project gate is green: `go build ./... && go vet ./... &&
  gofmt -l . && go test ./... -count=1`
- all 14 previously-failing pins pass and every previously-green
  test stays green
- `grep -n "return full, false" internal/read/slug.go` shows no
  unmarked early path in `assemble`, and no keep-it-whole comment
  survives in `slug.go`/`views.go`
- your log is `status: done` with the gate output recorded

## Stop if

- a pin cannot be made green without changing it
- the cascade needs a path outside `files:`
- two pins contradict each other (measure both, report the exact
  conflict)
