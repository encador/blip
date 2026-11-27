---
agent: reviewer
files: []
---

# 0058 — review of re-split task 0057 (heading plain-text reduction)

## Why

Architect job 0038, task 2 re-split after three rounds of the same
finding: worker 0057 implemented the complete heading plain-text
reduction spec. The patch below is the whole task diff; you review it
against the frozen contract. This round's spec was written to be
exhaustive — the eleven cases in `internal/read/extract_test.go` from
commits 9eae9bd and earlier cover the enumerated inputs.

## Do

Review the patch for contract violations and defects: behaviour that
contradicts the frozen tests or the reduction spec below, and any
regression in the green pins.

## Uncovered

Report as `## Uncovered` any case the patch's behaviour implies but no
frozen test pins — name the behaviour and the place in the patch.

## Do not

- Nothing beyond your role file.

## Read

- `/tmp/0057/diff.patch` — the whole task diff (range 18c47b6..86e0712:
  `internal/read/slug.go`).
- The tests the patch must satisfy: `internal/read/extract_test.go` —
  the four cases from 9eae9bd (`TestExtractLoneAsteriskKeptLiteral`,
  `TestExtractCodeSpanWithBacktick`, `TestExtractEscapedBracketInLabel`,
  `TestExtractBareMarkSlugFallsBack`) and the green neighbours
  (`TestExtractUnderscoreHeadingKeptLiteral`,
  `TestExtractUnmatchedBacktickKeptLiteral`,
  `TestExtractLinkDestinationWithParens`,
  `TestExtractHeadingInlineMarkupStripped`,
  `TestExtractHeadingTitlesParseCorrectly`, `TestExtractCJKSlug`,
  `TestExtractCombiningMarksSlug`, `TestExtractDocumentShape`,
  `TestExtractDuplicateHeadingIDs`, `TestExtractIDCollisionSuffixing`).
- `internal/read/slug.go` (for context around the hunks).

The acceptance the architect ran (you do not run it): `go build ./...`,
`go vet ./...`, `gofmt -l .`, `go test ./... -count=1` — fully green.

Reduction spec the patch implements: `\X` unescapes; emphasis (`*`,
`_`, `~`) drops only balanced same-character pairs; code spans pair
equal-length backtick runs and keep their inner text; link and image
labels reduce to their text (escaped `\]` does not close, destinations
scan balanced parens and escaped `\)`), autolinks reduce to their URL;
slugs keep letters, digits and marks with everything else folding to a
single dash, the empty slug falling back to `section` and uniqueness
via the smallest unused `-N`. Out of scope by decision: reference
links and undefined labels (html2md never emits them), marks stranded
after a space. No other behaviour may change.

## Write

- Your own log beside this job; nothing else.

## Done when

- Every finding names a file, a line range in the patch and the contract
  or test it contradicts; every uncovered behaviour is a named case.

## Stop if

- The patch does not apply cleanly to the named range.
