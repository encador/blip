---
agent: worker
files:
  - internal/read/slug.go
---

# 0055 — fix review 0054 findings (task 2, second fix-forward)

## Why

Review 0054 of fix-forward 0053 found the title/slug regression and two
character-classification edges. The architect pinned them in d790e5c,
where exactly three cases fail against the current implementation; five
more pins in the same commit already pass and must stay green. This job
closes the three.

## Do

**`internal/read/slug.go`:**

- The section `Title` and its slug use the heading's **plain text**:
  inline markdown syntax (links, emphasis, code spans) is reduced to
  its text before both the title is recorded and the slug is derived —
  a heading `<a href="…">Docs</a>` is the title "Docs" with id "docs",
  never "[Docs](…)" or "docs-https-example-org-docs". Pinned by
  `TestExtractHeadingInlineMarkupStripped`.
- `slugify` treats combining marks (`unicode.IsMark`) as part of their
  base letters, not separators — "नमस्ते" slugs as one word. Pinned by
  `TestExtractCombiningMarksSlug`.
- The ATX closing-sequence strip handles an escape adjacent to it:
  "## C\# #" → the closing " #" strips, the escaped "\#" survives and
  unescapes — title "C#", id "c". Pinned by
  `TestExtractEscapedHashAdjacentClosing`.

The frozen cases you must turn green (the only ones currently failing):

`internal/read/extract_test.go`: `TestExtractHeadingInlineMarkupStripped`,
`TestExtractCombiningMarksSlug`, `TestExtractEscapedHashAdjacentClosing`.

`TestExtractHeadingTitlesParseCorrectly` (the plain "C#" heading),
`TestExtractCJKSlug`, `TestExtractDocumentShape` and
`TestExtractDuplicateHeadingIDs` must stay green — the plain-text title
source renders all of them identically.

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- No other behaviour: every green case is frozen as it stands; nothing
  beyond your role file.

## Read

- `internal/read/slug.go` — `atxHeading`, `slugify`, the section-title
  assembly.
- `internal/read/extract_test.go` — the three failing cases and the
  green neighbours named above.
- `work/0054-review-t0053.review/log.md` — the findings this job fixes.

## Write

- `internal/read/slug.go`. Scratch in `/tmp/0055/`. Your own log beside
  this job.

## Done when

- The three named cases are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green.

## Stop if

- A green case must change to make a failing one pass — report it, do
  not trade pins.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
