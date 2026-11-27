---
status: done
---
## State
Base: 373f3c4862ed65faa07bc2fcf2d1656257100f11
Done: the absolute cap cascade is in place and shared by every view; all 14
  previously-failing pins are green, no test file was touched, the project gate
  is green, the `return full, false` unmarked headingless path is gone (one
  occurrence left, the cap-satisfied branch of `assemble`, commented as such)
  and no keep-it-whole comment survives in slug.go/views.go/extract.go.
Blocked: -
## Work
- read: work/0176-abs-cap-impl.writer/job.md, work/0176-abs-cap-impl.writer/log.md
- read: work/0173-m8-defects.architect/job.md (contract, task 1 and its cases)
- read: DESIGN.md §7 (flag table, truncation-marker block, content-types, view-payload/cap block) and DECISIONS.md (2026-11-27 absolute-cap entry)
- read: internal/read/slug.go, internal/read/views.go, internal/read/extract.go
- read: internal/read/extract_test.go (the frozen pins; read-only, unchanged)
- read: internal/read/rank.go - beyond `## Read`: needed to know what a `--for` item text is (heading line + packed paragraphs for a section passage, whole paragraphs for a preamble passage) and that splitParagraphs/firstLine are the paragraph and fence primitives to reuse
- changed: internal/read/slug.go - `assemble` rewritten onto one shared cascade (`capCascade`, `capResult`, `capCutOne`, `splitHeadingLine`, `joinedWidth`, `runeChars`); the headingless `return full, false` path and every keep-it-whole comment deleted; sections drop from the tail, then the first kept section/preamble is cut paragraphs -> lines -> runes, a heading line never cut (an item whose heading line alone exceeds the cap drops whole), and the marker lines are composed whole-item first, tail-cut last
- changed: internal/read/views.go - `capItems` (outline) now only selects entries and never keeps the first whole; `capJoined` deleted (its keep-it-whole rule died with the rest); `--section`/`--for` ride `capCascade`; `--links` cut its first entry text-first via the new `cutLink` (URL intact whenever it fits, URL rune-cut when alone over the cap), the dropped tail counted, both marker lines emitted
- changed: internal/read/extract.go - `Extract`'s doc comment only: it no longer claims truncation is whole-section-only
- ran: `go test ./internal/read/ -count=1` before the change -> 14 failures, all the intended pins (TestExtractSingleOversizeSection, TestExtractOversizeFirstSectionMarker, TestExtractHeadinglessOversizePage, TestExtractOversizePreambleOneSection, TestExtractOutlineViewFirstItemExceeds, TestExtractLinksViewFirstItemExceeds, TestExtractSectionFirstItemExceeds, TestExtractHeadinglessMultiParagraphOverCap, TestExtractHeadinglessSingleParagraphOverCap, TestExtractSingleLineOverCap, TestExtractOversizeFirstSectionMixed, TestExtractHeadingLineAloneOverCap, TestExtractSectionViewOversizeMatchCut, TestExtractLinksViewSingleLinkOverCap)
- ran: `go test ./internal/read/ -count=1 -run '<the 14 pins>|TestExtractExactlyAtCap' -v` -> PASS 15/15
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> exit 0, gofmt printed nothing; ok cli/config/egress/instance/read/runtime/search/state, 157 PASS lines in internal/read
- ran: `grep -n "return full, false" internal/read/slug.go` -> one hit, slug.go:459, the `runeCount(full) <= maxChars` branch ("The whole body fits the cap: nothing was dropped or cut"); no unmarked early path remains
- ran: `grep -rn "keep it whole|kept it whole|kept whole|rather than cut|keep.*whole" internal/read/{slug,views,extract}.go` -> no matches

Notes on two corners the pins decide, recorded because they are not obvious:
- Whole-item selection keeps `capJoined`'s frozen measurement, which charges the
  body's terminator newline (TestExtractForJoinChargeBoundary: 139 keeps both
  68-rune passages, 138 drops the second), while the cut budget measures the
  content without that terminator (the 20000-rune pins require exactly 20000
  kept at a 20000 cap). The cascade keeps each convention where its pin sits.
- The composed markers (whole-item line + tail-cut line) are emitted as one
  part, lines separated by a single newline: `checkCapBound`/`markerRegion` in
  the frozen test file collect trailing "… "-led lines contiguously, so a blank
  line between them would hide the whole-item line from the bound.
- Unpinned corner taken: when whole sections dropped *and* the oversized
  preamble then drops paragraphs whole, the two are folded into the mixed
  "… N sections, M paragraphs omitted (C chars)" form, so at most two marker
  lines ever appear.
