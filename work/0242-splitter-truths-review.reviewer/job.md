---
agent: reviewer
files: []
---

## Why

Architect job 0221, task 3 (the section splitter's CommonMark truths)
has been implemented and pinned; this review judges the patch before
the task closes. The contract's settled shape is in DESIGN §7's
extraction notes and the runner's log; the corner the implementation
had to reconcile — the opener's info string — is recorded there too:
the opener takes a run of 3+ backticks or tildes, ≤3 leading spaces
(no leading tab), and an info string free of backticks (CommonMark's
own no-backtick rule, the one that keeps a line-start ```code```
span a span); the close takes the same mark, run ≥ opener, only
spaces/tabs after. Measured library behaviour the constructibility of
any corner depends on: html2md emits bare ``` fences with no info
string on the HTML path, and answers an embedded triple-backtick
fence inside a `<pre>` with a four-backtick run; html2md escapes
literal backticks and answers embedded code fences with longer
backtick runs, never tildes.

## Do

Read the patch at `/tmp/0242/diff.patch` (range `98bab49d5e4a05c564df64012fb0a0a71843fa87..7a35459ac78e3f82c7d973e0426d94ee021ffa5e`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

The contract, in full (work/0221-m9-bounded-truths.architect/job.md,
task 3; work/0238-splitter-truths.runner/log.md's decisions):

- `splitSections` tracks fences the CommonMark way: opener ≤3 leading
  spaces (tab disqualifies), run of 3+ backticks or tildes, info
  string free of backticks; closer same mark, run at least as long,
  spaces/tabs only after; no line inside a fence is a heading.
- A heading line carries ≤3 leading spaces — deeper indentation is
  code; `atxHeading`'s own shape is unchanged for every other caller.
- Chunk/preamble trimming never strips a code line's indentation:
  blank-line-only trim, content lines verbatim, whitespace-only span
  trims to "".
- `idSink` is linear: a per-base counter plus the used set, assigned
  ids identical to the old rescan loop's (same, same-2, … in document
  order), cross-base collisions advancing the counter.
- Scope: `internal/read/slug.go` only for the implementation; the test
  file's one literal correction (before Chars 109 → 162) is a recorded
  pin correction, not a relaxed case. `rank.go`, `capBlocks`,
  `capFenceStart/End`, `fenceStart/fenceEnds`, and every other fence
  consumer keep their own semantics untouched.
- The frozen cases: TestExtractFenceFourBacktickHTMLNoFakeEntry,
  TestExtractFenceFourBacktickMarkdownNoFakeEntry (both subtests),
  TestExtractMarkdownLineStartSpanNotAFence,
  TestExtractMarkdownIndentedHeadingIsCode,
  TestExtractMarkdownPreambleIndentKept,
  TestExtractDuplicateHeadingFarmIDs (ids stable, near-linear).
- Regression bar: the whole existing suite, the M4 grammar pins
  included, stays green.

Judge especially the seams the patch could get wrong without a test
failing: cross-base id collisions resuming correctly; a tilde fence
whose info string carries a backtick (rejected by design, the
fenceStart precedent — the pin tolerance is the package's existing
behaviour, not CommonMark's tilde rule); the heading-line indent
inside a chunk surviving trimBlankLines; the closer's "at least as
long" against a longer-than-opener closing run; an opener at exactly
3 spaces vs 4; the headingless body's trim; `capCutOne`'s
splitHeadingLine interplay with an indented heading line (≤3 spaces
kept verbatim in a chunk).

## Read

- `/tmp/0242/diff.patch` - the patch under review
- `internal/read/slug.go` - changed by the patch
- `internal/read/extract_test.go` - changed by the patch; the frozen
  cases and every existing outline/section/fence pin
- `internal/read/rank.go`, `internal/read/extract.go` - the
  untouched fence consumers and the splitSections call sites
- work/0238-splitter-truths.runner/log.md - the settled decisions
- DESIGN.md §7 extraction notes (2026-11-28 revision)

## Done when

- every finding carries its evidence, and every in-scope uncovered
  case is stated as a composed input through the real pipeline
- the acceptance gate is judged on the tree as it stands

## Stop if

- the patch crosses a scope line the contract forbids (name it)
