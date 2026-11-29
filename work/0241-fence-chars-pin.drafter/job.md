---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Task 3's fix (writer job 0240, internal/read/slug.go) is in the tree
and green except for one stale literal: the drafter's case-1/case-2
pins froze `before` at its pre-fix boundary measurement (Chars 109,
beside the fake 51-rune entry and `after` 92). With the fake entry
gone the 4-backtick block cannot sit outside a section — a chunk
runs to the next heading — so it joins the `before` chunk: 109 + 2
separator + 51 = **162** runes (writer measured; content total
unchanged at 257, `checkBodyVerbatim` passes, `after` stays 92,
the block intact in content). The 109 literal is a wrong case value
measured on the broken splitter, not a contract number; the
correction is recorded, never silent.

## Do

In `internal/read/extract_test.go`, correct the `before` section's
Chars literal in `TestExtractFenceFourBacktickHTMLNoFakeEntry` and in
both subtests of `TestExtractFenceFourBacktickMarkdownNoFakeEntry`
from 109 to 162, and update the tests' measured-table comments to
state the boundary (the block joins `before`; total content 257
unchanged). Change nothing else — no assertion may be relaxed: the
fake-entry absence, the intact 4-backtick block, `after` 92, and the
verbatim-body checks all stand exactly as frozen.

Re-measure both tests through the real pipeline after the edit, run
the project gate (`go build ./... && go vet ./... && gofmt -l . &&
go test ./... -count=1`), and record the old pin → new pin in your
log. Do not run git; the runner commits.

## Read

- work/0240-splitter-truths-impl.writer/log.md — the measurement and
  the arithmetic
- internal/read/extract_test.go — the two frozen tests
- work/0238-splitter-truths.runner/log.md — the task record

## Done when

- the two literals read 162 with the boundary stated in the comments,
  the whole suite green at the gate, and the correction recorded

## Stop if

- any other assertion of the two tests moves under the correction
  (report the measurement)
