---
status: done
---
## State
Base: ad01bb43997b5e0e1d198c0f9b7e587c894d03ad
Done: both rules landed in the two named files; the full gate is green, the five frozen table cases and TestExtractForFourBacktickFenceAtomic with it; no test touched, no commit
Blocked: -
## Work
- read: `work/0203-gfm-tables.writer/job.md`, `work/0203-gfm-tables.writer/log.md`
- read: `internal/read/extract.go` (imports, `articleMarkdown`, `plainBody`), `internal/read/rank.go` (`splitParagraphs`, `packParagraphs`, `fenceStart`, `fenceEnds`, `rankingText`)
- read: `internal/read/extract_test.go` 0201/0202 block (lines 4976-5360: the five frozen cases, `TestExtractForFourBacktickFenceAtomic`, the `tableContentLines`/`tableContentLine`/`isTableDelimiterRow`/`unescapedPipes` helpers and the five fixtures) - to see the exact render each case pins
- read: `work/0201-gfm-tables.drafter/log.md`, `work/0202-fence-atomic.drafter/log.md` - the measured pre/post-fix outputs, so the implementation is matched to measurement rather than guessed
- read: `~/go/pkg/mod/github.com/!johannes!kaufmann/html-to-markdown/v2@v2.5.2/converter/{converter,convert}.go`, `plugin/{base/base,commonmark/commonmark,table/table}.go` - to confirm `NewConverter(opts ...converterOption)`, `WithPlugins`, `(*Converter).ConvertNode(node, opts ...ConvertOptionFunc)`, `NewTablePlugin(opts ...option)`, `WithCellPaddingBehavior`, `CellPaddingBehaviorMinimal` signatures exactly as the job spells them
- read: `internal/read/slug.go` 675-755 (`capBlocks`, `capFenceStart`, `hasFence`) - beyond the job's list: forced by the job's instruction to reuse the existing length-matched helpers and by the fact that `capBlocks`'s comment names `splitParagraphs`' old toggle, so I had to know whether that sentence still holds (see the note below)
- changed: `internal/read/extract.go` - dropped the `html2md "…/html-to-markdown/v2"` import (its only use was `articleMarkdown`) and added `converter`, `plugin/base`, `plugin/commonmark`, `plugin/table`; added the package-level `markdownConverter` built once with base + CommonMark + table at `CellPaddingBehaviorMinimal`, and `articleMarkdown` now calls `markdownConverter.ConvertNode(article.Node)`. `go.mod` untouched: the module is already a direct dependency and the plugin packages ship inside it
- changed: `internal/read/rank.go` - `splitParagraphs` now (a) tracks the fence run by length via `fenceStart`/`fenceEnds` instead of the any-``` toggle, so a four-backtick block is atomic and its inner ``` line plus blank lines are content, and (b) treats a line whose first non-space character is `|` as its own unit: it flushes the running paragraph and emits the line trimmed. Fence handling is tested first, so a row line can neither open a fence nor close one and a row inside a fence stays content. Doc comments of `splitParagraphs` (both rules stated) and `packParagraphs` (rows pack greedily as paragraphs, never cut mid-line) updated; no other function touched
- ran: `go test ./internal/read/ -run 'TestExtractTable|TestExtractForFourBacktickFenceAtomic' -count=1 -v` -> all six PASS (`TestExtractTableMultiline`, `TestExtractTableForRowsChunked`, `TestExtractTableGFM`, `TestExtractTableNoTableProseUnchanged`, `TestExtractTableEscapedPipeRow`, `TestExtractForFourBacktickFenceAtomic`); no frozen case weakened, no assertion edited
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean, no output from vet or gofmt
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> EXIT=0; `internal/cli`, `internal/config`, `internal/egress`, `internal/instance` (14.1s), `internal/read`, `internal/runtime`, `internal/search`, `internal/state` all ok; the four no-test-file packages reported as such
- ran: `find . -type f -newermt '-25 minutes'` plus `ls -l --time-style=full-iso` on the three read-package files -> only `internal/read/extract.go` (14:14:11) and `internal/read/rank.go` (14:14:18) carry my edits; `internal/read/extract_test.go` is stamped 14:12:19, before this job's own job.md (14:13:33), so it is the 0202 drafter's write, not mine. No other path in the repository was written
- ran: no git command of any kind

## Note (for the runner, outside my write scope)
`internal/read/slug.go` line ~686 says `splitParagraphs`' fence tracking is "stricter than" the old toggle and that a four-backtick fence "would close at an inner ``` line and then split at the following blank line". After this job that sentence is stale: `splitParagraphs` now uses the same length-matched test. It is a comment in a file the job does not list, so I left it alone rather than widen `files:`; a one-line comment fix in a follow-up job closes it.
