---
agent: writer
files:
  - internal/read/slug.go
---

## Why

Whole-item fitting in `capCascade` re-joins and recounts each growing prefix; whole-paragraph fitting in `capCutOne` does it for shrinking prefixes. The public baseline is behaviorally correct and the two large pins are frozen green; repeated work, not the shared cap, is the problem.

## Do

Optimize only `internal/read/slug.go`: `capCascade`, `capCutOne` and directly related width/join code. Measure each part by rune width without rebuilding or recounting candidate prefixes; assemble the chosen result, not all candidates. Keep the original cut and omission counts, preamble/heading priority, blank-line joins, atomicity, shared budget, and final-LF distinction: `capCascade` currently measures whole candidates like `joinParts` (ignore whitespace-only parts; two separator runes, plus trailing LF only for nonempty text); `capCutOne` candidates are checked without the outer final LF. Account for the extra blank line from any emitted preamble/heading. Within-one-paragraph line/rune fallback behavior is preserved, not a separate optimization project. If simplifying `assemble`, preserve its exact uncut path semantics. Do not touch fence recognition or any other Task 2 code. Do not commit.

Runner scope review: simplify the initial draft before candidate commit. Keep original line/rune fallback algorithm and restore its string-based candidate checks as a small adapter over the new width-based fit (`fitsWidth(partWidth(candidate))`, or equivalent); do not introduce line prefix sums or separate reimplementations of whitespace checks for those fallbacks. The preamble can still be premeasured once. Prefer one simple join-width accumulator for outer fit, reused by `joinedWidth`/`joinedTotal` where practical; a zero width implies no emitted text. For paragraphs avoid allocating two width slices when one (or a running sum and omission count) suffices. Keep the established final-LF distinction exactly. No changes outside `slug.go`.

## Read

- `internal/read/slug.go` — assemble, capCascade, capCutOne, joinedWidth, joinParts and adjacent helpers.
- `internal/read/extract_test.go` — `TestExtractLinearCapKeepsWholeParagraph`, `TestExtractLinearCapKeepsWholeSections`, `TestExtractTwoSectionsExactlyAtCap`, `TestExtractHeadinglessMultiParagraphOverCap` and existing fallback, mixed marker, UTF-8 and shared budget pins; all frozen.

## Done when

Whole-section and whole-paragraph scans are linear; `go build ./...`, `go vet ./...`, empty `gofmt -l .`, `go test ./... -count=1`; runner independently measures same-machine public benchmarks and fresh non-race loopback CLI (<3 s per exact fixture with expected decoded payload and empty stderr).

## Stop if

A frozen pin requires changes, or the work needs changes beyond the scoped fit calculation.
