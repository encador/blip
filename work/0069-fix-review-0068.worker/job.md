---
agent: worker
milestone: M4 — read views (job 0063, task 1 second fix-forward)
files:
  - internal/read/extract.go
---

# 0069 — fix review 0068's control-byte defect

## Why

Review 0068 found one defect in fix 0067: `rawScheme` stops at the
first control byte, so `java&#x09;script:alert(1)` — an ASCII tab a
browser strips inside URLs — loses its scheme and the anchor is kept
verbatim, regressing the non-http(s) skip list. The frozen case
`TestExtractLinksControlByteSchemeDropped` (`internal/read/extract_test.go`)
fails against the current code; the four sibling pins around it are
already green.

## Do

Classify an unparseable href before the verbatim rule, per DESIGN §7's
links bullet (DECISIONS 2026-11-25):

1. Strip ASCII tab, LF and CR from the href (WHATWG URL normalization —
   a consumer's URL parser does the same, so `java\tscript:` is a live
   `javascript:` target).
2. If the stripped href starts with a scheme run
   (`[A-Za-z][A-Za-z0-9+.-]*:`): http(s) case-folded → keep **as
   written** (the raw href, unstripped — the verbatim rule's frozen
   shape); anything else → skip.
3. If it does not start with a scheme run: skip when the raw href
   carries any other ASCII control byte (C0 `\x00`–`\x1f` or `\x7f`)
   — a smuggle or corruption marker, never clean data; otherwise it is
   a clean relative href → keep as written (the frozen `/deal%2` pin).

The parseable-href path is unchanged: fragment-only, non-http(s) and
empty-text anchors are skipped exactly as the frozen cases pin.

Also correct the parenthetical in `articleLink`'s comment: `url.Parse`
refuses an href for more than a malformed escape (control bytes,
invalid hosts, bad fragment escapes) — review 0068's second finding.

## Read

- `internal/read/extract_test.go` — the failing frozen case
  `TestExtractLinksControlByteSchemeDropped` (the contract for the
  fix), the green siblings
  `TestExtractLinksUnparseableFTPDropped`,
  `TestExtractLinksInArticleNavKept`,
  `TestExtractLinksInArticleAsideDropped`,
  `TestExtractLinksUppercaseSchemeKeptAsWritten`, and the original
  `TestExtractLinksMalformedHrefKept` (the `/deal%2` pin must stay
  green).
- `internal/read/extract.go` — `articleLink`, `rawScheme`,
  `httpScheme`, `articleLinks`.
- `DESIGN.md` §7 links bullet and the two `DECISIONS.md` 2026-11-25
  verbatim-href entries — the rule being implemented.
- `net/url`'s scheme grammar in the Go stdlib source when the scheme
  run's judgement depends on it.

## Write

- `internal/read/extract.go` and the own log at
  `work/0069-fix-review-0068.worker/log.md`. Nothing else: no test
  edits, no other files, no commits.

## Done when

- `TestExtractLinksControlByteSchemeDropped` is green and stays
  green alongside every frozen link pin (`go test
  ./internal/read/ -count=1`), the full suite is green, and
  `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- The classification cannot satisfy one frozen pin without breaking
  another — stop with the measured evidence; do not trade pins.

## Do not

- Behaviour beyond the classification and the comment parenthetical.
  Test edits of any kind.
