---
agent: worker
files:
  - internal/read/extract.go
  - internal/read/model.go
  - internal/read/slug.go
  - go.mod
  - go.sum
---

# 0050 — extraction, document model, truncation (M3 task 2)

## Why

Architect job 0038, task 2. The frozen tests are committed (6706237):
10 cases in `internal/read/extract_test.go` all fail against the stub
`internal/read/extract.go` you are replacing. Task 1's fetch engine
(`internal/read/fetch.go`) is done and frozen — you do not touch it.

## Do

Replace `internal/read/extract.go` wholesale (split into the sibling
files named in `files:` as you see fit — the exported shapes stay
exactly as the stub declares them, the tests import them):

- `Extract(rawURL string, fr *FetchResult, maxChars int) (*Document,
  error)`. `maxChars` of 0 means the default **20000**; a value below 0
  is not your concern (the CLI validates, task 3).
- Pipeline: charset pre-decode the body (`charset.NewReader` on the
  response Content-Type / `<meta charset>`), then the hostile-page
  pre-scan with `html.NewTokenizer` counting start tags — bail at
  **50,000** with `too_large`; then main-content extraction with
  `codeberg.org/readeck/go-readability/v2` (feed it the decoded HTML,
  avoiding its chardet path), then the document model from the article
  node, then markdown via
  `github.com/JohannesKaufmann/html-to-markdown/v2` (`ConvertNode` per
  section subtree, or the whole article then split — your call, the
  tests pin the output not the mechanism).
- Document model: an ordered section list — every heading in the
  extracted main content starts a section; the section's `Chars` is the
  char count of its markdown; `ID` is the slug of the heading title
  (lowercase, non-alphanumerics folded to single dashes) with a numeric
  suffix on duplicates (`service`, `service-2`); `Level` is the heading
  level; `Title` the heading text.
- Metadata: `Title` from the page `<title>`; `Published` from
  `<meta property="article:published_time">` (string) or null;
  `Modified` from `<meta property="article:modified_time">` or null;
  `Lang` from `<html lang>` or ""; `ContentType` passes through
  `FetchResult.ContentType`; `Extraction` is the constant `"http"`;
  `URL` is the rawURL as passed; `FinalURL` from `FetchResult.FinalURL`.
- Body thresholds: extracted markdown body below **500 chars** with a
  `<script src>` present in the page → `needs_js`; below 500 with no
  scripts → `empty`. A body at or above 500 chars is a normal document
  regardless of scripts. (`paywall` is reserved — never emit it.)
- Structural truncation (`--max-chars`, default 20000): sections are
  dropped **whole from the end** until the remaining content fits the
  cap; if the first section alone exceeds the cap it is kept whole
  (never a mid-sentence cut) and no marker is added; when sections were
  dropped, the marker `… N sections omitted (N chars)` is appended (N =
  dropped sections, N chars = their combined char count). `Truncated`
  is true exactly when the page exceeded the cap. The **outline always
  lists every section** — kept and omitted. `Chars` is the rune count of
  the final content. `Sections` and `Links` stay empty (M4 populates
  them); the keys are pinned as always emitted via JSON marshalling.
- Dependencies: add the two modules to `go.mod`/`go.sum` (`go get` them;
  keep every existing requirement untouched).

The frozen cases you must turn green (all 10 in
`internal/read/extract_test.go`, all currently failing):
`TestExtractDocumentShape`, `TestExtractDuplicateHeadingIDs`,
`TestExtractNeedsJS`, `TestExtractEmpty`, `TestExtractCharsetDecoded`,
`TestExtractHostilePageBails`,
`TestExtractStructuralTruncationDefault`,
`TestExtractStructuralTruncationSmallCap`,
`TestExtractSingleOversizeSection`, `TestExtractMetadataAbsent`.

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- `internal/read/fetch.go` is frozen (task 1, reviewed green) — you do
  not touch it; no CLI wiring (task 3); nothing beyond your role file.

## Read

- `internal/read/extract.go` — the stub you replace; its doc comments
  and the exported shapes are the contract.
- `internal/read/fetch.go` — `FetchResult` (your input) and `Error` (your
  failure type).
- `internal/read/extract_test.go` — the 10 cases, including the exact
  marker form `… N sections omitted (N chars)` and the sentinel-word
  fixtures that pin whole-section dropping.
- `internal/read/fetch_test.go` — `fetchErr`, `pageResult` idioms
  already used by the suite.
- `go.mod` — the dependency ground rules (stdlib first, no vendor).

## Write

- `internal/read/extract.go` plus the sibling model/slug files as
  listed, `go.mod`/`go.sum`. Scratch in `/tmp/0050/`. Your own log
  beside this job.

## Done when

- The 10 cases above are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green (task 1's
  cases must stay green).
- No `not_implemented` error value remains in the package.

## Stop if

- A frozen test cannot pass without changing `fetch.go` or another
  frozen test — report it, do not fix around it.
- A library cannot deliver what a case pins (e.g. the extraction library
  cannot expose per-heading nodes, or the markdown converter mangles
  the pinned fixtures) — report the exact mismatch; do not weaken the
  test or invent a different contract.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
