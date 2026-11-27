---
agent: worker
files:
  - internal/read/extract.go
  - internal/read/model.go
  - internal/read/slug.go
  - go.mod
  - go.sum
---

# 0051 — extraction, document model, truncation (M3 task 2, replaces 0050)

## Why

Job 0050 blocked on a contradiction between the job's threshold rule
(inherited from 0038 D3's shorthand: "below 500 chars, no scripts →
`empty`") and the frozen cases, which pin DESIGN §7's actual meaning:
four short-but-real fixtures (91–181 extracted chars, no scripts) must
extract as normal documents. The cases are the contract; this job
carries the corrected rule and decides every choice 0050's log listed
as unpinned. The frozen tests are unchanged (6706237): all 10 cases in
`internal/read/extract_test.go` still fail against the stub
`internal/read/extract.go`. Task 1's fetch engine is done and frozen.

A candidate implementation from 0050's blocked run sits in
`/tmp/0050/repo/internal/read/` (extract/model/slug) and was verified
green against all 10 cases plus the full acceptance in scratch; you may
consult or reuse it — the tree is the source of truth and the frozen
cases decide, not the candidate.

## Do

**The corrected failure rule** (DESIGN §7's meaning, as the cases pin):

- `empty` fires only when the extracted body is whitespace-only —
  nothing extractable.
- `needs_js` fires only when the extracted body is below 500 chars
  **and** the page carries a `<script src>`.
- A body at or above 500 chars is a normal document regardless of
  scripts; a short-but-real body (any non-whitespace content) is a
  normal document too.

Decisions for the choices 0050's log listed (these are the contract):

- Parse with `html.Parse` on the charset-decoded body, then
  `readability.Parser.ParseDocument` (avoids the library's chardet path);
  markdown via `html2md.ConvertNode(article.Node)`.
- A body that cannot be charset-decoded falls back to the raw bytes —
  no new error code; extraction then yields whatever it yields.
- A heading whose slug folds to empty gets the id `section`.
- When the first section alone exceeds the cap it is kept whole, no
  marker (the single-oversize case pins this); the marker is not
  charged against the cap (the default-truncation case's bound pins
  cap + marker).
- Markdown before the first heading stays in `content` and belongs to no
  outline entry.
- Section titles come from the extracted DOM's heading text; the
  markdown heading line is the fallback when the two disagree.

Everything else is as 0050 specified (unchanged): `Extract(rawURL, fr,
maxChars)` with 0 meaning the 20000 default; charset pre-decode via
`charset.NewReader`; the hostile pre-scan bailing at 50,000 start tags
→ `too_large`; the ordered section model with slug ids and
`-2` duplicate suffixes; metadata (`<title>`,
`article:published_time`, `article:modified_time`, `<html lang>`,
Content-Type passthrough, `Extraction: "http"`, `URL` as passed,
`FinalURL` from the FetchResult); `Sections`/`Links` always emitted and
empty; truncation drops sections whole from the end with the exact
marker `… N sections omitted (N chars)`; `Chars` is the rune count of
the final content; the outline always lists every section.

Dependencies: `go get codeberg.org/readeck/go-readability/v2@v2.1.3`
and `github.com/JohannesKaufmann/html-to-markdown/v2@v2.5.2` (the
versions 0050 resolved); keep every existing requirement untouched.

The frozen cases you must turn green (all 10, all currently failing):
`TestExtractDocumentShape`, `TestExtractDuplicateHeadingIDs`,
`TestExtractNeedsJS`, `TestExtractEmpty`, `TestExtractCharsetDecoded`,
`TestExtractHostilePageBails`,
`TestExtractStructuralTruncationDefault`,
`TestExtractStructuralTruncationSmallCap`,
`TestExtractSingleOversizeSection`, `TestExtractMetadataAbsent`.

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- `internal/read/fetch.go` is frozen (task 1) — you do not touch it; no
  CLI wiring (task 3); `paywall` is reserved — never emit it; nothing
  beyond your role file.

## Read

- `internal/read/extract.go` — the stub you replace; the exported
  shapes are the contract.
- `internal/read/extract_test.go` — the 10 cases, including the exact
  marker form and the sentinel-word fixtures.
- `work/0050-extract-model.worker/log.md` — the measured contradiction
  and the API findings (`ParseDocument` vs `Parse`, `ConvertNode`).
- `go.mod` — the dependency ground rules.

## Write

- `internal/read/extract.go` plus the sibling model/slug files as
  listed, `go.mod`/`go.sum`. Scratch in `/tmp/0051/`. Your own log
  beside this job.

## Done when

- The 10 cases above are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green (task 1's
  cases must stay green).
- No `not_implemented` error value remains in the package.

## Stop if

- A frozen test cannot pass without changing `fetch.go` or another
  frozen test — report it, do not fix around it.
- A library cannot deliver what a case pins — report the exact mismatch;
  do not weaken the test or invent a different contract.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
