---
agent: reviewer
files: []
---

## Why

Second review round of the absolute `--max-chars` cap (runner
`work/0174-abs-cap.runner`): the first round (job 0177) found four
defects; this patch is the fix round (writer 0179) — the
hard-coded `truncated:true`, mid-fence cuts, the four-backtick
split, and the line-cut cost. The fix added ~100 new lines of
fence-tracking logic (`capBlocks`, `capFenceStart`, `capFenceEnd`,
`hasFence`) and a new binary search; this review judges that new
surface against the same frozen contract.

## Do

The cascade contract the patch must honour (as the first round's
job stated it): whole items drop from the tail first; the single
remaining oversize item is cut within — whole trailing paragraphs
(blank-line separated, fences atomic at EVERY level: never cut
inside, an atomic block that does not fit drops whole and is
counted as a dropped paragraph), then lines, then runes exactly at
the cap; a section is never reduced below its heading line (such a
section drops whole and is counted); outline entries are never
cut; a headingless body is preamble-only and rides the same
cascade; `truncated:true` iff anything was dropped or cut; the
marker is never charged against the cap; marker forms
`… N <noun> omitted (C chars)`, the mixed
`… N sections, M paragraphs omitted (C chars)`, and
`… C chars omitted` for a within-item tail cut.

Read the patch, then the named files as hunks need their
surroundings. Judge the change against the frozen cases; every
finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

## Read

- `/tmp/0180/diff.patch` - the patch under review
- `internal/read/slug.go` - changed by the patch
- `internal/read/extract_test.go` - the contract

## Done when

- your log is `status: done`, with `## Findings` and `## Uncovered`
  filled per your role

## Stop if

- the patch is missing, unreadable, or not the range named above
