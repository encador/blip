---
agent: reviewer
files: []
---

## Why

Task 3's fix loop, round 1: the review of the splitter change
(work/0242) found the CRLF seam; the fix (work/0244) landed as a
single predicate in `splitFenceEnds` — the closer's tail test now
admits `\r` alongside spaces and tabs. This review judges that fix
before the task closes. Measured library behaviour the corner depends
on: a CRLF body reaches `splitSections` with its `\r` intact on the
passthrough path (`decodePassthrough` keeps it; the HTML path renders
LF); the opener already tolerates a trailing `\r` (its info string
carries no backtick either way); headings reach `atxHeading`
`TrimSpace`'d, so `## Top\r` was already a heading pre-fix.

## Do

Read the patch at `/tmp/0245/diff.patch` (range `b0ae326ceb1b2f510412e21791924f700e7b759f..1c149b92562dbc99837c61debc4f9af30d347dfa`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

The frozen pin: `TestExtractMarkdownCRLFCloser` (both subtests —
`text/markdown` and the sniff-passing `text/plain`) asserts outline
`[top, after]`, both `--section`-selectable, `## hidden inside` no
entry; chunk sizes deliberately unpinned because content lines are
kept verbatim, so the closer's `\r` stays in its chunk (a measured,
accepted 67-vs-66-rune consequence of the trim rule). The contract
seam: the closer takes ≤3 leading spaces, the same mark, run ≥
opener, then only whitespace — and a CR at line end is the body's
line-ending convention, not content. Guard rails: trailing text
still keeps the fence open; a shorter run is still content; the
opener's no-backtick info rule is untouched; `trimBlankLines` and
`headingCandidate` untouched.

Compose corners through the real pipeline around the change: a CRLF
opener with an LF closer; a closer carrying spaces then CR; a CR in
the middle of a closer's tail (` ``` x\r `); a lone-CR line ending a
body without a newline; the interplay with `capBlocks`' own fence
tracking on the same CRLF body (out of scope to change, but a
wrong signal there is worth naming if the cap cascade now disagrees
with the splitter on where a CRLF fence ends).

## Read

- `/tmp/0245/diff.patch` - the patch under review
- `internal/read/slug.go` - changed by the patch
- `internal/read/extract_test.go` - the frozen CRLF pin and the
  task's other cases
- `internal/read/extract.go` - decodePassthrough, the sniff
- work/0244-crlf-closer-fix.writer/log.md - the fix's measurements

## Done when

- every finding carries its evidence, and every in-scope uncovered
  case is stated as a composed input through the real pipeline
- the acceptance gate is judged on the tree as it stands

## Stop if

- the patch crosses a scope line the contract forbids (name it)
