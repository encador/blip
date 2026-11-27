---
agent: writer
files:
  - internal/read/extract.go
  - internal/read/rank.go
---

## Why

Task 4 of work/0173-m8-defects.architect/job.md (D6, contract frozen in
DESIGN §7's extraction notes and DECISIONS 2026-11-27 row 41): tables
render as one line today and `--for` degenerates to a full read. The
tests are frozen and red (commits b833737, ad01bb4); this job turns
them green without touching any other file.

## Do

`internal/read/extract.go` — `articleMarkdown` (line ~554): replace the
`html2md.ConvertNode(article.Node)` call with a converter built once
(package-level var, the module is already a direct dependency; no new
import in go.mod) as:

    conv := converter.NewConverter(converter.WithPlugins(
        base.NewBasePlugin(),
        commonmark.NewCommonmarkPlugin(),
        table.NewTablePlugin(table.WithCellPaddingBehavior(table.CellPaddingBehaviorMinimal)),
    ))

and call `conv.ConvertNode(article.Node, opts...)`. Imports:
`github.com/JohannesKaufmann/html-to-markdown/v2/converter`, `.../plugin/base`,
`.../plugin/commonmark`, `.../plugin/table` (drop the `html2md` import
alias if it becomes unused elsewhere in the file — check first). Nothing
else in the file changes: the passthrough branch and the markdown-ATX
branch never reach articleMarkdown, and non-table output must stay
byte-identical (the frozen prose guard pins it).

`internal/read/rank.go` — `splitParagraphs` (line ~187):

1. **Table rows as split units.** A line whose first non-space
   character is `|` — a table row line — flushes the current paragraph
   and is emitted as its own unit (trim the line; skip it if
   whitespace-only). Consecutive row lines become consecutive units,
   which `packParagraphs` then packs greedily under passageRunes like
   paragraphs; a row is never cut mid-line because a unit is never cut.
   A table block inside a fence is content (rule 2 applies first), and
   a row line never opens or closes a fence.
2. **Fence tracking by length (runner decision, pinned by
   TestExtractForFourBacktickFenceAtomic).** Replace the any-```
   -prefix toggle with the existing length-matched helpers in this
   file: `fenceStart(line)` returns the opening run (3+ backticks or
   tildes, no further backtick in the line — the html2md code-span
   shape stays prose), `fenceEnds(line, run)` closes only on a run at
   least as long. Track the opening run; a four-backtick block is
   atomic like a three-backtick one, its inner ``` line and its blank
   lines are content.

Update the doc comments of `splitParagraphs` (and `packParagraphs` if
its fence sentence needs it) to state both rules. Keep every other
function and the package idiom untouched.

## Read

- `internal/read/extract_test.go`, the 0201/0202 block — the five
  frozen cases and their measured outputs:
  - TestExtractTableMultiline, TestExtractTableGFM,
    TestExtractTableEscapedPipeRow (the stock plugin's render),
  - TestExtractTableForRowsChunked (row units packed under 900),
  - TestExtractTableNoTableProseUnchanged (byte-identical no-table
    output — regression guard, green today, must stay green),
  - TestExtractForFourBacktickFenceAtomic (fence atomic over the cap).
- `internal/read/rank.go` — splitParagraphs, packParagraphs,
  fenceStart, fenceEnds (exact semantics in their comments)
- `~/go/pkg/mod/github.com/!johannes!kaufmann/html-to-markdown/v2@v2.5.2/`
  — converter.NewConverter, plugin/table (NewTablePlugin,
  WithCellPaddingBehavior, CellPaddingBehaviorMinimal)
- `work/0201-gfm-tables.drafter/log.md`,
  `work/0202-fence-atomic.drafter/log.md` — the measured facts

## Done when

- `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  is fully green — the five frozen cases included
- exactly the two named files (plus your log) changed, nothing else,
  no new commits

## Stop if

- the frozen cases cannot all be satisfied together — report which
  assertion and the measured output, do not weaken a frozen case
