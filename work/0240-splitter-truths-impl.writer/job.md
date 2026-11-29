---
agent: writer
files:
  - internal/read/slug.go
---

## Why

Architect job 0221, task 3. The section splitter's fence tracking is
not CommonMark and lies on ordinary pages (measured, task 3's `## Why`
in work/0221-m9-bounded-truths.architect/job.md): a 4-backtick fence's
contents become fake outline entries; a line-start ```` ```code``` ````
span hides every subsequent real heading; four-space-indented code
becomes a heading with its indent stripped by chunk trimming; a
markdown preamble's first-line indent is lost; duplicate-heading id
assignment is O(n²) — 19.4 s measured on the 20 000-duplicate
fixture this tree now carries.

The cases are frozen and committed (d76214c): five tests red for
their intended reasons, the duplicates test green on ids, everything
else green. The contract and the runner's settled decisions follow.

## Do

Make `splitSections`, `atxHeading`'s call sites in it, the
preamble/chunk trimming and `idSink` in `internal/read/slug.go`
satisfy the frozen cases, changing nothing else. Exactly:

- **Fence tracking, CommonMark shape, local to splitSections.** A
  fence opens only on a raw line with ≤3 leading spaces (a leading
  tab disqualifies — CommonMark counts it as 4 columns), then a run
  of 3+ backticks or tildes, then a remainder free of backticks (the
  info string; both marks — rank.go's `fenceStart` precedent, and the
  rule that makes a line-start ```` ```code``` ```` span never a
  fence). It closes only on a raw line with ≤3 leading spaces, the
  same character repeated at least as long, and only spaces/tabs
  after the run (extract.go `fenceEnds`' shape). While a fence is
  open, no line is a heading. Do NOT change `rank.go`, `capBlocks`,
  `capFenceStart`, `capFenceEnd` or any other caller's fence
  semantics — the classifier is splitSections' own.
- **Heading indent bound.** A line is a heading candidate only with
  ≤3 leading spaces (leading tab disqualifies); `atxHeading` itself
  is otherwise unchanged, as are `splitHeadingLine` and every other
  consumer.
- **Trim.** Replace the `strings.TrimSpace` on the preamble, each
  chunk, and the headingless body with a blank-line-only trim: drop
  leading and trailing whitespace-only lines, keep every content
  line verbatim — a code line's indentation is never stripped, and
  the preamble's first-line indent survives. An entirely
  whitespace-only span trims to "".
- **id sink, linear.** Replace the rescan loop with a per-base
  counter plus the used set: the first occurrence keeps the base,
  the n-th takes `base-(n+1)`; on a cross-base collision (a heading
  whose own slug equals another base's suffixed form) advance that
  base's counter until the candidate is unused, so assigned ids are
  identical to the old loop's (`same`, `same-2`, … in document
  order). The 20 000-duplicate fixture must complete in the test
  run near-linearly (today 19.4 s; the suite's own runtime is the
  bar).

The frozen cases, by name in `internal/read/extract_test.go`:

- TestExtractFenceFourBacktickHTMLNoFakeEntry
- TestExtractFenceFourBacktickMarkdownNoFakeEntry (both subtests)
- TestExtractMarkdownLineStartSpanNotAFence
- TestExtractMarkdownIndentedHeadingIsCode
- TestExtractMarkdownPreambleIndentKept
- TestExtractMarkdownDuplicateHeadingIds (green today; must stay
  green and fast)

Acceptance: the project gate
(`go build ./... && go vet ./... && gofmt -l . && go test ./...
-count=1`) fully green — the five red tests pass and no existing pin
moves. Comment prose in the file's existing style: the fence comment
supersedes the old toggle description; say the CommonMark shape and
why the info-string rule keeps ```` ```code``` ```` a span.

## Read

- work/0221-m9-bounded-truths.architect/job.md — task 3 (the
  contract)
- work/0238-splitter-truths.runner/log.md — the settled decisions
  above, including the info-string opener ruling and why
- internal/read/slug.go — splitSections, atxHeading, newIDSink,
  the trim sites; capFenceStart/capFenceEnd/capBlocks (out of scope)
- internal/read/rank.go — fenceStart/fenceEnds (the precedent, out
  of scope)
- internal/read/extract_test.go — the six frozen tests

## Done when

- the project gate is fully green, the five frozen tests pass for
  their intended outcome, the duplicates fixture runs near-linearly,
  and no pin outside the named tests has moved

## Stop if

- an existing frozen pin cannot be kept green alongside the new
  cases (report the two measurements — the runner decides, no silent
  correction)
- slug.go cannot carry the whole change (report what else the
  contract would force)
