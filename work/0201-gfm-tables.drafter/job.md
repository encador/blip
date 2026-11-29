---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Task 4 of work/0173-m8-defects.architect/job.md (D6): today the article
converter renders HTML tables as one line (measured HN: 15 097 chars, 0
newlines), so `--for` degenerates to a full read. The contract is frozen
in DESIGN §7's extraction notes and DECISIONS 2026-11-27 (row 41): GFM
tables via the stock `plugin/table` of the html-to-markdown module with
`CellPaddingBehaviorMinimal`, and inside a table block each row is its
own `--for` split unit, packed greedily under passageRunes; a fence stays
atomic; a row is never split mid-line.

## Do

Write failing-behaviour test cases in `internal/read/extract_test.go`
only — no source changes. Fixtures are HTML pages measured through
`read.Extract` (package boundary, `pageResult` idiom already in the
file). Measure each fixture through the real pipeline before pinning:
run `go test ./internal/read/ -run '<YourTests>'` and print the actual
`doc.Content` / passage outputs (t.Log or a scratch main) so the
assertions pin measured text, not assumed text. Known traps (AGENTS.md):
go-readability strips headings similar to the page title; html2md
escapes literal backticks and percent-encodes parentheses in link
destinations.

Cases, each its own test function in the file's existing idiom:

1. `TestExtractTableMultiline` — an HN-style layout `<table>` (a row
   of several `<td>`s, plain cells, no `<th>`) inside a section: the
   body is multi-line, one row per line, cells separated — assert on
   measured content (e.g. each `<td>`'s text present, content contains
   a newline, no `<table` markup). Today this fails: content is one
   line.
2. `TestExtractTableForRowsChunked` — the same fixture via
   `Extract(..., read.ForView?)` — check how the existing `--for`
   tests invoke the view (e.g. TestExtractForViewOversizePassageCut)
   — with rows long enough that several must pack: assert passages are
   row-groups ≤ 900 runes, never the whole page as one passage, and
   each row line intact (never split mid-line). Today fails (one
   passage).
3. `TestExtractTableGFM` — a Wikipedia-style data table (`<thead>`/
   `<th>` + several `<tr>`): content carries a GFM table — delimiter
   row (`---` between pipes) present, one row per line.
4. `TestExtractTableNoTableProseUnchanged` — a prose+code fixture
   (paragraphs and a fenced block, no table): byte-identical to
   today's output — pin the exact measured content string. Must stay
   green now (regression guard).
5. `TestExtractTableEscapedPipeRow` — a cell containing a literal `|`
   (as `|` or `&#124;` in HTML): the rendered row escapes it (`\|`) and
   the row-line detection must not split mid-row — assert the row is
   one line containing the escaped pipe.

Report back: the measured fixture outputs (the exact content strings
you pinned from), the test names, and the freeze run — every case
failing for its intended reason (cases 1,2,3,5; case 4 green), the rest
of the package green. Do not commit.

## Read

- `work/0173-m8-defects.architect/job.md` — task 4 section (the
  contract, line ~269)
- `internal/read/extract_test.go` — the idiom, and the existing `--for`
  and content-type tests
- `internal/read/rank.go` — passageRunes = 900, packParagraphs,
  splitParagraphs (the `--for` surface under change)
- `DESIGN.md` §7 extraction notes; DECISIONS.md 2026-11-27 row on
  tables
- AGENTS.md — pipeline traps

## Done when

- the five cases exist in `internal/read/extract_test.go`, each pinned
  from a measured run through the real pipeline
- the suite freeze is reported: 1,2,3,5 red for the intended reasons,
  4 green, package otherwise green
- nothing outside the test file changed and nothing is committed

## Stop if

- a fixture cannot be made to reach the asserted behaviour even with
  the change specified (report the measured output), or the measured
  pipeline mangles a fixture so the case cannot be pinned as written
