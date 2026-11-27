---
agent: reviewer
files: []
---

# 0056 — review of fix-forward 0055 (task 2, second round)

## Why

Architect job 0038, task 2: worker 0055 closed the three findings of
review 0054 (plain-text titles and slugs, combining marks, the ATX
escape edge). The patch below is the whole fix diff; you review it
against the frozen contract.

## Do

Review the patch for contract violations and defects: behaviour that
contradicts the frozen tests or the fix rules below, and any regression
in the green pins — especially the new `plainHeadingText` reduction
against the existing title pins.

## Uncovered

Report as `## Uncovered` any case the patch's behaviour implies but no
frozen test pins — name the behaviour and the place in the patch.

## Do not

- Nothing beyond your role file.

## Read

- `/tmp/0055/diff.patch` — the whole fix diff (range 213fb35..9168278:
  `internal/read/slug.go`; the pin corrections 5c110d7 changed only the
  test file and are context, not your patch).
- The tests the patch must satisfy: `internal/read/extract_test.go` —
  `TestExtractHeadingInlineMarkupStripped`,
  `TestExtractCombiningMarksSlug`,
  `TestExtractHeadingTitlesParseCorrectly` (the plain "C#" heading),
  `TestExtractCJKSlug`, `TestExtractDocumentShape`,
  `TestExtractDuplicateHeadingIDs`, `TestExtractIDCollisionSuffixing`.
- `internal/read/slug.go` (for context around the hunks).

The acceptance the architect ran (you do not run it): `go build ./...`,
`go vet ./...`, `gofmt -l .`, `go test ./... -count=1` — fully green.

Fix rules the patch implements: the section `Title` and its slug use
the heading's plain text — inline markdown syntax (links, images,
emphasis, code spans) reduced to its text, escapes resolved;
`slugify` treats combining marks (`unicode.IsMark`) as part of their
base letters. No other behaviour may change.

## Write

- Your own log beside this job; nothing else.

## Done when

- Every finding names a file, a line range in the patch and the contract
  or test it contradicts; every uncovered behaviour is a named case.

## Stop if

- The patch does not apply cleanly to the named range.
