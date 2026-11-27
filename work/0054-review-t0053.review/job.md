---
agent: reviewer
files: []
---

# 0054 — review of fix-forward 0053 (task 2 findings)

## Why

Architect job 0038, task 2 fix-forward: worker 0053 closed the findings
of review 0052 (unique slug ids, prose-based threshold, correct ATX
title parsing, assembler edge rules, empty meta handling, plus two
by-rule fixes with no constructible fixture). The patch below is the
whole fix diff; you review it against the frozen contract.

## Do

Review the patch for contract violations and defects: behaviour that
contradicts the frozen tests or the fix rules below, and any regression
in the green pins — especially the title-source change (markdown line
only, backslash escapes unescaped) against `TestExtractDocumentShape`'s
title pin, and the assembler's new branches.

## Uncovered

Report as `## Uncovered` any case the patch's behaviour implies but no
frozen test pins — name the behaviour and the place in the patch.

## Do not

- Nothing beyond your role file.

## Read

- `/tmp/0053/diff.patch` — the whole fix diff (range 55ea942..4701043:
  `internal/read/extract.go`, `internal/read/slug.go`; the fixture
  correction 432bec4 changed only the test file and is context, not
  your patch).
- The tests the patch must satisfy: `internal/read/extract_test.go` —
  the seven cases from 9dcfbad, the corrected
  `TestExtractOversizeFirstSectionMarker`, and all ten original cases.
- `internal/read/extract.go`, `internal/read/slug.go` (for context
  around the hunks).

The acceptance the architect ran (you do not run it): `go build ./...`,
`go vet ./...`, `gofmt -l .`, `go test ./... -count=1` — fully green.

Fix rules the patch implements: slug ids unique within the run (smallest
unused `-N` on collision); `unicode.IsLetter`/`IsDigit` for slugs;
closing ATX sequences stripped only when space-preceded, backslash
escapes unescaped, titles from the section's own markdown heading line;
the assembler returns headingless oversize bodies whole/unmarked/
not-truncated, keeps an oversize first section whole with the dropped
rest counted in the marker, and adds no marker when nothing was
dropped; empty meta values are absent and non-blocking; the
`needs_js`/`empty` threshold measures prose, not markdown syntax;
extraction failures classify by the page's script presence; the
readability base is the userinfo-stripped `FinalURL`. No other
behaviour may change.

## Write

- Your own log beside this job; nothing else.

## Done when

- Every finding names a file, a line range in the patch and the contract
  or test it contradicts; every uncovered behaviour is a named case.

## Stop if

- The patch does not apply cleanly to the named range.
