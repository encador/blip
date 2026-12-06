---
agent: writer
files:
  - internal/read/extract.go
  - internal/read/slug.go
  - internal/read/rank.go
---

## Why

Base has 12 intended reds: tilde info with backticks fools sections and ranking; a same-length would-be closer with text breaks packing/scoring; an indented non-fence consumes prose during cap splitting. Existing project checks and the negative control pass.

## Do

Implement one raw-line opener/closer across `markdownSniff`, `splitSections`, `splitParagraphs`, `rankingText`, `capBlocks` and `hasFence`/`capCutOne`. Opener: 0–3 ASCII spaces (no leading tab), then 3+ identical backticks or tildes; later backticks disqualify backtick info only. Closer: same indentation rule, mark and at least opening length, then only spaces/tabs; ignore exactly one line-ending CR for classification, not as delimiter content normalization. Keep delimited blocks atomic (including unclosed fences through their end of input), code tokenizable, and outside ordinary inline link destinations excluded. Keep raw indentation/whitespace relevant to classification wherever the blocks are passed onward; trimming must not turn retained indented markers into fences or strip a disqualifying closer suffix. Preserve ATX, line-start inline code, GFM row packing, HTML fences, and existing cap/budget math/behavior except for the fence corrections. Preserve the `plainBody` needs_js heuristic (its prefix skip is not a Markdown fence recognizer for these views). No new parser, file, dependency, branch for media types, or network change. Source scope only, no commits.

## Read

- `internal/read/{extract,slug,rank}.go`; Task 2 in `work/0308-read-bounds-and-fences.architect/job.md`.
- Frozen: `TestExtractRawLineFenceMarkdownViews`, `TestExtractRawLineFencePlainSniff`, `TestExtractRawLineFenceIndentedMarkerCap` in `internal/read/extract_test.go`; `TestReadForRawLineFenceQueries` in `internal/cli/read_test.go`.

## Done when

All frozen tests and project gate green: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` (any gofmt output fails). Audit the six named consumers for competing recognizers. Runner will perform fresh CLI smoke. Log changes and evidence.

## Stop if

A required fix exceeds scope or changes an existing pin outside the fence corrections; record evidence, do not edit tests.
