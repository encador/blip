---
agent: reviewer
files: []
---

# 0052 — review of task 0051 (extraction, document model, truncation)

## Why

Architect job 0038, task 2: worker 0051 implemented extraction to the
document model, markdown rendering and structural truncation. The patch
below is the whole task diff; you review it against the frozen
contract. Task 1's fetch engine is frozen and only appears in the patch
as context if at all.

## Do

Review the patch for contract violations and defects: behaviour that
contradicts the frozen tests or the task rules below, and anything that
would break the rest of the suite. Pay attention to the truncation
arithmetic (the marker outside the cap), the failure rule ordering, and
the new dependencies' usage per the dependency ground rules (stdlib
first, no vendor).

## Uncovered

Report as `## Uncovered` any case the patch's behaviour implies but no
frozen test pins — name the behaviour and the place in the patch.

## Do not

- Nothing beyond your role file.

## Read

- `/tmp/0051/diff.patch` — the whole task diff (range 8cb74df..1b9dba8:
  `go.mod`, `go.sum`, `internal/read/extract.go`, `internal/read/model.go`,
  `internal/read/slug.go`).
- The tests the patch must satisfy: `internal/read/extract_test.go` (all
  10 cases) and, for regressions, `internal/read/fetch_test.go` and
  `internal/egress/egress_test.go`.
- The source files the patch touches (for context around the hunks).

The acceptance the architect ran (you do not run it): `go build ./...`,
`go vet ./...`, `gofmt -l .`, `go test ./... -count=1` — fully green.

Task rules the patch implements: `empty` only for a whitespace-only
body; `needs_js` only below 500 chars with a `<script src>`; charset
pre-decode with a raw-bytes fallback on decode failure; hostile
pre-scan bailing at 50,000 start tags → `too_large`; slug ids with `-2`
duplicate suffixes, slug-empty → `section`; metadata from `<title>`,
`article:published_time`, `article:modified_time`, `<html lang>`,
Content-Type passthrough, `Extraction: "http"`, `URL` as passed,
`FinalURL` from the FetchResult; truncation drops sections whole from
the end, the exact marker `… N sections omitted (N chars)` kept outside
the cap, the first-section-exceeds case kept whole with no marker; the
outline always lists every section; `Sections`/`Links` always emitted
and empty; `Chars` is the rune count of the final content; markdown
before the first heading stays in content unowned by the outline;
section titles from the DOM heading text with the markdown line as
fallback; `paywall` reserved — never emitted.

## Write

- Your own log beside this job; nothing else.

## Done when

- Every finding names a file, a line range in the patch and the contract
  or test it contradicts; every uncovered behaviour is a named case.

## Stop if

- The patch does not apply cleanly to the named range.
