---
agent: writer
files:
  - internal/read/extract.go
  - internal/read/slug.go
  - internal/read/rank.go
---

## Why

Initial implementation green on original pins, but measured review finds bare-CRLF ATX sniff regression, trimming renders a two-CR invalid closer as a valid closer in a headed passage, and new broad block-indent preservation changes ordinary prose packing and cap. The review pins freeze all four failures and two green controls.

## Do

In allowed source scope restore one trailing CR removal for ATX classification inside `markdownSniff` (not from original passed to the shared fence recognition or content). Fix `firstLine` body handling and cap/packing block edge trimming so recognized fences retain classification-relevant data, including two trailing CRs on a would-be closer, valid delimiter indent, and literal indentation on retained non-fence backtick/tilde marker lines. Preserve prior TrimSpace behavior for unrelated prose blocks (including packing/cap omission and rank output) and GFM pipe rows. Keep one raw fence opener/closer; any trimming choice must not be a second classifier for open/close. Preserve heading metadata/cap policy, inline handling and `needs_js`, no new parser. Keep it tight; no test edits, no commit.

## Read

- `internal/read/{extract,slug,rank}.go` (`markdownSniff`, `firstLine`, `splitParagraphs`, `capBlocks`, `hasFence`, `fenceOpen`/`fenceClose`).
- `internal/read/extract_test.go`: failing `TestExtractRawLineFence{CRLFPlainSniff,CRLFCloserFor,IndentedProseCap,IndentedProseFor}`; green `TestExtractRawLineFence{IndentedCloserInside,IndentedFenceCap}`; original frozen `TestExtractRawLineFence*` and `TestReadForRawLineFenceQueries` in `internal/cli/read_test.go`.

## Done when

Full gate clean (`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`, any formatting output fails), all frozen tests green and source audit shows no new recognition path. Log exact evidence and scope.

## Stop if

A fix would require a change outside scope or disturb a pre-existing pin outside the named fence corrections.
