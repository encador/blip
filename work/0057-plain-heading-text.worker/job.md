---
agent: worker
files:
  - internal/read/slug.go
---

# 0057 — heading plain-text reduction (M3 task 2, re-split tail)

## Why

Task 2's reviews kept finding the same property incomplete on new
inputs: the heading plain-text reduction (0053's title source, 0055's
inline reduction) mis-parses corner cases. That is a split failure, not
a worker failure — each fix job enumerated inputs too narrowly. The
architect re-split the remaining tail into this one task with the
complete spec below, frozen in 9eae9bd: exactly four of those cases
fail against the current implementation; three more pins in the same
commit already pass and must stay green.

## Do

**`internal/read/slug.go`** — the heading plain-text reduction, one
complete spec. Reduction operates on the markdown heading line:

- **Escapes**: `\X` unescapes to `X` for any punctuation X (html2md
  emits these for literal `*`, `_`, `` ` ``, `[`, `]` in source text).
- **Emphasis** (`*`, `_`, `~`): delimiters are dropped only as
  balanced pairs; a lone or mid-word delimiter is literal text
  (after unescaping, a `\*` is always a literal).
- **Code spans**: content between balanced backtick runs keeps its
  inner text (including inner backticks for doubled delimiters); an
  unmatched backtick is literal text.
- **Links and images**: `[label](destination)` and `![alt](dest)`
  reduce to label/alt; the destination is everything up to the
  matching close paren — balanced inner parens and escaped `\)` stay
  inside; a label's escaped `\]` does not close it. An autolink
  `<url>` reduces to its URL text (no angle brackets).
- **Slugs** (`slugify`): letters (`unicode.IsLetter`), digits
  (`unicode.IsDigit`) and marks (`unicode.IsMark`) are kept, joined to
  their neighbours; everything else folds to a single dash. A slug
  that folds to empty — including a heading of only marks — takes the
  id `section`; id uniqueness is the smallest unused `-N` rule already
  implemented.

The frozen cases you must turn green (the only ones currently failing):

`internal/read/extract_test.go`: `TestExtractLoneAsteriskKeptLiteral`,
`TestExtractCodeSpanWithBacktick`, `TestExtractEscapedBracketInLabel`,
`TestExtractBareMarkSlugFallsBack`.

Already green and frozen: `TestExtractUnderscoreHeadingKeptLiteral`,
`TestExtractUnmatchedBacktickKeptLiteral`,
`TestExtractLinkDestinationWithParens`,
`TestExtractHeadingInlineMarkupStripped`,
`TestExtractHeadingTitlesParseCorrectly` ("C#" keeps its hash),
`TestExtractCJKSlug`, `TestExtractCombiningMarksSlug`,
`TestExtractDocumentShape`, `TestExtractDuplicateHeadingIDs`,
`TestExtractIDCollisionSuffixing`.

Out of scope by decision: reference links and undefined-label forms
(html2md never emits them from real HTML), a mark stranded after a
space (kept as written; cosmetic and unconstructible from real
headings without contrived fixtures).

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- No other behaviour: every green case is frozen as it stands; nothing
  beyond your role file.

## Read

- `internal/read/slug.go` — `atxHeading`, `plainHeadingText`,
  `linkLabel`, `slugify`.
- `internal/read/extract_test.go` — the four failing cases and the ten
  green neighbours named above (the `headingPage`/`extractHeading`
  helpers show exactly what html2md emits for each input).
- `work/0056-review-t0055.review/log.md` — the findings, with line
  numbers, this spec answers.

## Write

- `internal/read/slug.go`. Scratch in `/tmp/0057/`. Your own log beside
  this job.

## Done when

- The four named cases are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green.

## Stop if

- A green case must change to make a failing one pass — report it, do
  not trade pins.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
