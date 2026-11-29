---
agent: reviewer
files:
  - internal/read/extract.go
  - internal/read/rank.go
---

## Why

Task 4 of work/0173-m8-defects.architect/job.md (D6): the article
converter gains the stock table plugin (minimal cell padding) and
`--for` gains table rows as split units plus length-matched fence
tracking. The patch is the writer's fix turning the frozen cases green.

## Do

Read the patch at `/tmp/0204/diff.patch` (range `ad01bb43997b5e0e1d198c0f9b7e587c894d03ad..6590d458df428c2eb6a80b04996ec5e86acc8b29`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

The contract (DESIGN §7 extraction notes, DECISIONS 2026-11-27 row 41):
GFM tables via the stock plugin/table at CellPaddingBehaviorMinimal,
same module, no new dependency; inside a table block each row is its
own split unit for `--for`, packed greedily under passageRunes; a fence
stays atomic; a row is never split mid-line. The frozen cases are in
`internal/read/extract_test.go`'s 0201/0202 block
(TestExtractTableMultiline, TestExtractTableForRowsChunked,
TestExtractTableGFM, TestExtractTableNoTableProseUnchanged — the
byte-identical no-table regression guard —
TestExtractTableEscapedPipeRow,
TestExtractForFourBacktickFenceAtomic).

Surfaces worth probing for uncovered corners, with the measured
context the drafter established:

- The plugin is registered at package level (`markdownConverter`) and
  shared by every extraction: non-table pages must be byte-identical
  (measured: the stock plugin is a no-op without a table — case 4).
- `splitParagraphs` order of checks: fence → row line → blank →
  prose. A `|` line inside a fence is content; a row line never opens
  or closes a fence; a row unit is emitted trimmed and alone, so
  `packParagraphs` joins rows into passages with `\n\n` — table shape
  inside one passage is intentionally not preserved (rows are
  paragraph-like units by the frozen contract).
- `fenceStart` rejects a line with a backtick after the opening run
  (html2md's inline code-span shape); `fenceEnds` closes only on a
  run at least as long as the opener.
- A table block in the *default* or *section* view rides slug.go's
  capBlocks/splitSections, which are unchanged — the row split is
  `--for` only, per the contract.

## Read

- `/tmp/0204/diff.patch` - the patch under review
- `internal/read/extract.go` - changed by the patch
- `internal/read/rank.go` - changed by the patch
- `internal/read/extract_test.go` - the contract (0201/0202 block)
- `work/0201-gfm-tables.drafter/log.md`,
  `work/0202-fence-atomic.drafter/log.md` - the measured facts

## Done when

- every frozen case is judged covered or a finding names the gap
  with evidence, and at most five composed uncovered cases are
  reported (a real input each can reach)
- your log records the verdict

## Stop if

- the patch contradicts the contract in a way the frozen cases miss
  (name the input and the measured effect)
