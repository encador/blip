---
agent: worker
files:
  - internal/read/extract.go
  - internal/read/slug.go
  - internal/read/model.go
---

# 0053 — fix review 0052 findings (task 2 fix-forward)

## Why

Review 0052 of task 0051 found defects in the slug dedupe, the
truncation assembler, the title parsing and the failure-rule ordering.
The architect pinned seven of them in 9dcfbad, where exactly those
seven fail against the current implementation; one more (the
undeclared-charset case) already passes and must stay green. Two
further accepted findings have no constructible fixture and are fixed
by rule below with the command as their acceptance. Nothing else
changes.

## Do

**`internal/read/slug.go`:**

- Slug ids are **unique within the run**: when a slug (with or without
  a natural suffix) collides with an id already assigned, take the
  smallest unused numeric suffix (`-2`, `-3`, …) instead. Pinned by
  `TestExtractIDCollisionSuffixing` (Service, Service 2, Service →
  service, service-2, service-3).
- `isLetter`/`isDigit` use the stdlib `unicode.IsLetter`/`IsDigit` —
  CJK, Arabic, Hebrew letters and non-ASCII digits are letters, not
  separators. Pinned by `TestExtractCJKSlug`.
- ATX closing sequences are stripped only when preceded by a space
  ("## C#" keeps "C#"); section titles come from the section's own
  markdown heading line (this supersedes the DOM-text-primary rule —
  the alignment cliff disappears when there is only one source).
  Pinned by `TestExtractHeadingTitlesParseCorrectly`.
- The truncation assembler: when the preamble plus the first section
  exceed the cap and more sections follow, the first section is kept
  whole and the dropped rest is counted in the marker (the
  no-marker rule applies only when nothing was dropped). Pinned by
  `TestExtractOversizeFirstSectionMarker`. A headingless body has no
  structural boundary: return it whole, `Truncated` false, no marker.
  Pinned by `TestExtractHeadinglessOversizePage`.

**`internal/read/extract.go`:**

- An empty `<meta … content="">` value is absent (null), and does not
  block a later non-empty tag. Pinned by
  `TestExtractEmptyMetaContentIgnored`.
- The `needs_js`/`empty` threshold measures the extracted **prose**
  (markdown syntax, link URLs, heading marks and blank lines collapsed
  away), not the raw markdown length. Pinned by
  `TestExtractNeedsJSPlainTextThreshold`.
- By rule, no fixture constructible (acceptance is the command plus
  no regression):
  - When extraction itself fails (a parse/conversion error), classify
    by the page's script presence: `<script src>` present → `needs_js`,
    else `empty` — `empty` never fires for a page with real content.
  - The readability base URL is the **userinfo-stripped `FinalURL`**
    (`fr.FinalURL`), not the raw named URL, so a credentialed named URL
    can never leak into resolved link targets. State in your log
    whether the markdown converter renders relative hrefs verbatim
    (then no M3 behaviour changes) or resolves them against the base
    (then the pin that matters arrives with M4's `--links`).

The frozen cases you must turn green (the only ones currently failing):

`internal/read/extract_test.go`: `TestExtractIDCollisionSuffixing`,
`TestExtractOversizeFirstSectionMarker`,
`TestExtractHeadingTitlesParseCorrectly`, `TestExtractCJKSlug`,
`TestExtractHeadinglessOversizePage`,
`TestExtractEmptyMetaContentIgnored`,
`TestExtractNeedsJSPlainTextThreshold`.

`TestExtractCharsetDefaultUTF8` already passes and must stay green, as
must all ten original cases and `TestExtractDocumentShape`'s
`Title == "Sample Page"` (the markdown-line title source renders it
identically).

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- `internal/read/fetch.go` is frozen; no CLI wiring; `paywall` reserved;
  nothing beyond your role file.

## Read

- `internal/read/slug.go` and `internal/read/extract.go` — the code the
  findings name.
- `internal/read/extract_test.go` — the seven failing cases and the
  green neighbours.
- `work/0052-review-t0051.review/log.md` — the findings, with line
  numbers, that this job fixes.

## Write

- `internal/read/extract.go`, `internal/read/slug.go`,
  `internal/read/model.go` (only if a shape truly must move). Scratch
  in `/tmp/0053/`. Your own log beside this job.

## Done when

- The seven named cases are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green.

## Stop if

- A green case must change to make a failing one pass — report it, do
  not trade pins.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
