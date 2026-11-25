---
status: done
---

## State

Done: `fenceStart` (internal/read/rank.go:262) now treats a line whose
opening run of ≥3 backticks/tildes is followed by another backtick on the
same line as prose, not a fence. The pin's first half is green (`zebra`
→ `no_match`) and the four green fence pins stay green;
`go build ./... && go vet ./... && gofmt -l .` is clean.

Blocked: `TestExtractForLineStartSpanIsNotAFence`
(internal/read/extract_test.go:2140) fails at line 2157
(`doc.Sections[0].ID != "markup"`), and no change to `fenceStart` can
make it pass. Readability removes the fixture's `<h2>Markup</h2>` as a
title duplicate of `<title>Markup Tutorial</title>` *before* the markdown
conversion, so the extracted markdown has no `## Markup` heading at all:
the match is a preamble passage with `ID: ""`. Measured below.

Question for the architect: change the fixture's `<title>` (only) —
e.g. to `Syntax Notes` — so readability keeps the h2? With that single
change I measured both assertions passing (zebra `no_match`, section
`markup`).

## Work

- read: work/0083-line-start-span.worker/job.md
- read: internal/read/rank.go — `fenceStart`, `fenceEnds`,
  `stripDestinations`, `rankingText`, `splitParagraphs` (the job's
  ## Read list).
- read: internal/read/extract_test.go:1638
  (`TestExtractForFenceNeverSplit`), :1941 (`TestExtractForLongFenceAtomic`),
  :2003 (`TestExtractForLongFenceWithBlankLineAtomic`), :2140
  (`TestExtractForLineStartSpanIsNotAFence`) and :2120-2240 for the
  neighbouring span pins.
- read: internal/read/slug.go:74-125 — `splitSections`; needed to confirm
  it, not `fenceStart`, is where a heading could be lost, and that the
  job's "do not change" is respected.
- read: internal/read/extract.go:60-130, 320-380 — `buildExtraction`,
  `articleMarkdown`, `plainBody`; beyond ## Read, because the failing ID
  assertion had to be traced to where the heading disappears.
- read: internal/read/model.go:7-12 — `Section` field order, to decode
  the `%v` of `sections [{ 0  121}]` (ID "", Level 0, Title "", Chars 121
  = heading-less preamble passage).
- read: go.mod — module path and readability dependency version.
- read: $(go env GOMODCACHE)/codeberg.org/readeck/go-readability/v2@v2.1.3/parser.go:800-830
  and :2410-2450 — `headerDuplicatesTitle` and its call site; this is the
  upstream cause of the blocked assertion.
- changed: internal/read/rank.go — `fenceStart` gained the "no further
  backtick after the opening run" condition (`n >= 3 &&
  !strings.ContainsRune(t[n:], '`')`) plus the reason in its doc comment;
  the line-start span is now ordinary text for `rankingText`, so
  `stripDestinations` runs on it and the span scanner consumes its own
  delimiters. No other function touched (`splitSections`,
  `splitParagraphs` left as-is per the job).
- ran: `go test ./internal/read/ -run TestExtractForLineStartSpanIsNotAFence -count=1`
  before the change → `FAIL extract_test.go:2150: error is not *read.Error:
  <nil>` (zebra scored, the fence swallowed the rest of the passage).
- ran: same command after the change → `FAIL extract_test.go:2157:
  sections [{ 0  121}], want the label match`: the first assertion now
  passes, the second cannot (no `markup` section exists in the artifact).
- ran: `go test ./internal/read/ -run
  'TestExtractForLineStartSpanIsNotAFence|TestExtractForFenceNeverSplit|TestExtractForLongFenceAtomic|TestExtractForLongFenceWithBlankLineAtomic|TestExtractForSpanWithInnerTick|TestExtractForFourTickSpanMidLine' -count=1 -v`
  → only `TestExtractForLineStartSpanIsNotAFence` fails, at :2157; the
  fence and span pins PASS.
- ran: `go build ./... && go vet ./... && gofmt -l .` → clean, no output.
- ran: `go test ./... -count=1` → every package ok except
  internal/read, whose only failure is
  `TestExtractForLineStartSpanIsNotAFence` at extract_test.go:2157.
- evidence (measured, not inferred): a scratch program in package `read`
  (materialised only via `go test -overlay`, so no repo file was created;
  sources under /tmp/0083-line-start-span.worker/) printed the article
  node for four variants. `<title>Markup Tutorial</title>` +
  `<h2>Markup</h2>` → node is
  `<article><p><code>```</code> opens a fence …</p></article>` (no h2);
  `<title>Spans Tutorial</title>` + `<h2>Markup</h2>` → h2 kept;
  `<title>Markup Tutorial</title>` + `<h2>Spans</h2>` → h2 kept;
  `<title>Totally Different</title>` + `<h2>Markup</h2>` → h2 kept. The
  rule is parser.go:2419-2426: an h1/h2 whose `textSimilarity` to the
  article title exceeds 0.75 is removed (call site parser.go:819), and
  "Markup" vs "Markup Tutorial" is above it. Consequence: in the frozen
  fixture the heading never reaches `splitSections`, so `ID: "markup"`
  is unreachable — the assertion is a fixture defect, not a `rank.go`
  defect.
- measured candidate fix for the architect: identical fixture with
  `<title>Syntax Notes</title>` only → `ExtractView(..., "zebra")` gives
  `no_match: no passage matched "zebra"`, and `forView(..., "docs")`
  gives `sections=[{ID:markup Level:2 Title:Markup Chars:132}]`. Both
  frozen assertions are then satisfied by the rank.go change above.
- measured residual, out of scope and deliberately not changed: the same
  line-start span line still toggles `splitSections` (slug.go:94-96) and
  `splitParagraphs` (rank.go:138) by prefix, so on a page where another
  heading follows it, that heading is swallowed: with
  `h2 Markup / p <code>```</code> … / h2 Later / p …` the extraction
  reports `preamble="" sections=1` and the one chunk contains both
  `## Markup` and `## Later`. The job's ## Do forbids touching those two
  functions; recorded here so a later job can decide.
