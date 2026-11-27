---
agent: reviewer
files: []
---

## Why

Task 1 of the M8 defect fixes (the absolute `--max-chars` cap,
runner `work/0174-abs-cap.runner`): the patch replaces the
keep-it-whole truncation — a headingless body returned whole
unmarked, a single oversize item kept whole in every view — with one
cascade shared by every view: whole items drop from the tail first,
then the single remaining oversize item is cut at paragraphs, lines,
runes, markers counting what was omitted. The pins in
`internal/read/extract_test.go` are the frozen contract.

## Do

The cascade contract the patch must honour, so you can judge drift:
whole items drop from the tail first; a single remaining item alone
over the cap is cut within (whole trailing paragraphs, blank-line
separated, fences atomic, then lines, then runes exactly at the cap);
a section is never reduced below its heading line (such a section
drops whole and is counted); outline entries are never cut; a
headingless body is preamble-only and rides the same cascade;
`truncated:true` iff anything was dropped or cut; the marker is
never charged against the cap (chars ≤ cap + marker); marker forms
`… N <noun> omitted (C chars)`, the mixed
`… N sections, M paragraphs omitted (C chars)`, and
`… C chars omitted` for a within-item tail cut. In the `--links`
view a single link over cap is cut text-first with the URL kept
whole whenever it fits.

Read the patch, then the named files as hunks need their
surroundings. Judge the change against the frozen cases; every
finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

## Read

- `/tmp/0177/diff.patch` - the patch under review
- `internal/read/slug.go` - changed by the patch
- `internal/read/views.go` - changed by the patch
- `internal/read/extract.go` - changed by the patch
- internal/read/extract_test.go - the contract

## Done when

- your log is `status: done`, with `## Findings` and `## Uncovered`
  filled per your role

## Stop if

- the patch is missing, unreadable, or not the range named above
