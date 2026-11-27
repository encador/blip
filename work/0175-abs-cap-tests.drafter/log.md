---
status: done
---
## State
Base: 83ca2ef85aaf97b40f155c3778b450563c898990
Done: the case list transcribed into `internal/read/extract_test.go` - 8 new
  test functions (cases 1-8, one per case, named after it) in a new
  job-0175 section, plus the 8 keep-it-whole fixtures of case 9 re-frozen
  to the cascade; every fixture measured through the real pipeline first
  (numbers below), all 16 cases run, 14 red for the intended reason, 2
  green regression pins. `go build ./... && go vet ./... && gofmt -l .`
  clean; `go test ./... -count=1` red only in `internal/read`, only on the
  14 pins: 143 PASS lines in that package (142 pre-existing tests plus the
  one green new pin, case 8) and every other package ok.
  Satisfiability lint: a reference cascade in a /tmp copy makes the whole
  read package green (all 14 pins included), so no pin is unreachable.
  Residual, stated so the reviewer can judge it: the two composed markers
  (9d preamble cut + section dropped, 9f link cut + 4 links dropped)
  pin both marker fragments with their measured counts, but not their
  order/joining - the contract names no composed form, so the separator
  is the writer's.
Blocked: -
## Work
- read: work/0175-abs-cap-tests.drafter/job.md
- read: work/0175-abs-cap-tests.drafter/log.md (scaffold)
- read: work/0173-m8-defects.architect/job.md (whole file; task 1 = the contract)
- read: work/0174-abs-cap.runner/job.md (the runner owns the open decisions)
- read: DESIGN.md (§7 cap block, marker paragraph, content-types and
  view-payload blocks - lines 213, 244-335; via grep for cap/truncat/omitted)
- read: DECISIONS.md (2026-11-27 absolute-cap entry and its neighbours)
- read: internal/read/extract_test.go (all 2338 lines: helpers `pageResult`,
  `bigPage`, `outlineView`, `linksView`, `sectionView`, `forView`, and every
  truncation fixture)
- read: internal/read/extract.go (Extract, buildExtraction, the thresholds,
  `plainBody`, `runeCount`)
- read: internal/read/slug.go (splitSections, atxHeading, assemble, joinParts)
- read: internal/read/views.go (outlinePayload, linksPayload, sectionPayload,
  forPayload, capItems, capJoined, omissionMarker)
- read: AGENTS.md (project: the gate and the measured pipeline traps)
- read: /home/pi.guest/.pi/agent/skills/jobs/SKILL.md (log/status conventions)
- read: work/0133-m6-nerdctl-review-pins.drafter/log.md,
  work/0137-instance-up-tests.drafter/log.md (block/status precedent)
- changed: internal/read/extract_test.go - added the `regexp` import and a
  job-0175 section at the end (marker regexps `reMixedMarker`,
  `reItemsMarker`, `reTailCutMarker`; helpers `markerMatch`, `markerRegion`,
  `checkCapBound`, `shortContent`; fixtures `headinglessNotesPage`,
  `multiLineParagraphPage`, `mixedFirstSectionPage`, `oversizeHeading` +
  `oversizeHeadingPage`, `narrowSectionPage`, `longTextLinkPage`,
  `exactFitPage`, `oversizeFirstSectionPage`) with the 8 new cases:
  `TestExtractHeadinglessMultiParagraphOverCap`,
  `TestExtractHeadinglessSingleParagraphOverCap`,
  `TestExtractSingleLineOverCap`, `TestExtractOversizeFirstSectionMixed`,
  `TestExtractHeadingLineAloneOverCap`,
  `TestExtractSectionViewOversizeMatchCut`,
  `TestExtractLinksViewSingleLinkOverCap`, `TestExtractExactlyAtCap`
- changed: internal/read/extract_test.go - re-froze the eight keep-it-whole
  fixtures: `TestExtractHeadinglessOversizePage` (rune cut at the cap),
  `TestExtractSingleOversizeSection` (heading kept, paragraph cut, no
  keep-whole), `TestExtractOversizeFirstSectionMarker` (fixture gains two
  paragraphs so the trailing two drop whole -> mixed marker),
  `TestExtractOversizePreambleOneSection` (section dropped + preamble rune
  cut), `TestExtractOutlineViewFirstItemExceeds` (outline empty, all three
  entries counted), `TestExtractLinksViewFirstItemExceeds` (text-first cut to
  9, URL intact, composed marker), `TestExtractSectionFirstItemExceeds`
  (service cut within, setup dropped and counted). `TestExtractForSmallCap`
  is untouched and green (its passage fits; not a keep-whole path).
- ran: `go test -overlay=/tmp/0175-abs-cap-tests/overlay.json ./internal/read/
  -run TestLintAllFixtures -v` -> PASS, the measured facts per fixture below
  (overlay keeps the lint file in /tmp; nothing scratch ever landed in the
  tree)
- ran: `go test ./internal/read/ -count=1 -v` (fixture caps as pinned) ->
  157 test functions, 143 PASS / 14 FAIL; the 14 are exactly the new and
  re-frozen cases, each failing on the old keep-it-whole/no-marker
  behaviour (reasons below)
- ran: `go build ./... && go vet ./... && gofmt -l .` -> exit 0, no output
- ran: `go test ./... -count=1` -> FAIL only `internal/read`; `internal/cli`,
  `internal/config`, `internal/egress`, `internal/fetch`, `internal/instance`,
  `internal/runtime`, `internal/search`, `internal/state` ok
- ran: reference-cascade lint (scratch copy
  `/tmp/0175-abs-cap-tests/ref`, not committed; cascade written in its
  `slug.go`/`views.go` only, the draft's test file copied in) `go test
  ./internal/read/ -count=1` -> `ok` (0.054s): the whole read package green
  with all 14 pins, i.e. every assertion is reachable by a plain
  implementation of the cascade. Re-run after the last assertion edit
  (case 1's "content ends with the marker" suffix check): still `ok`
- ran: final re-run of the gate after that edit -> `build`/`vet`/`gofmt -l`
  clean (GATE_PREFIX_OK), `go test ./...`: every package ok except
  `internal/read`, whose only FAIL lines are the same 14 pins

## Measured fixtures (real pipeline, probe 0175)

Cap 0 means "whole content", used to measure; the pinned cap follows.

| fixture | measured facts | pinned cap | measured at that cap (today) |
|---|---|---|---|
| case 1 `headinglessNotesPage` | headingless, 5 paragraphs 163/147/167/149/134 runes, 769 joined | 400 | whole, `truncated=false` (defect) |
| case 2 `multiLineParagraphPage` | ONE paragraph, 6 lines 68/64/65/65/64/61 (hard-break spaces), 392 runes; first three lines 199 | 199 | whole (defect) |
| case 3 single line | one 1500-rune line, headingless | 1000 | whole (defect) |
| case 4 `mixedFirstSectionPage` | preamble 152; outlines `volume-one`=485, `tail-section`=69, `last-section`=75; parts 152/13/116/116/116/116/15/52/15/58; 788 joined | 450 | first section whole + `… 2 sections omitted (144 chars)` (defect) |
| case 5 `oversizeHeadingPage` | one heading-only section, `## `+heading = 138 runes, outline chars 138 | 50 | heading returned whole, `truncated=true`, no marker (defect) |
| case 6 `narrowSectionPage` | `cut-here` chunk 276 (heading 11, paragraphs 89/89/81), `other` 66 | 120 | chunk whole, unmarked (defect) |
| case 7 `longTextLinkPage` | one link: text 60 runes, url `http://example.org/kept` 23 runes | 30 | link whole, `truncated=false`, content empty (defect) |
| case 8 `exactFitPage` | 3 paragraphs 63/69/69, joined content exactly 206 runes incl. trailing newline | 206 | `truncated=false`, content whole (green) |
| 9a headingless 30000 | one paragraph, one 30000-rune line | 20000 | whole (defect) |
| 9b `bigPage(1,25000)` | one section, chunk 25006 = `## S1` (5) + one 24999-rune line | 20000 | whole, `truncated=true`, no marker (defect) |
| 9c `oversizeFirstSectionPage` | preamble 200; `big`=41027 (paragraphs 18005/18005/5005), `tail`=30; 41263 joined | 20000 | whole + `… 1 sections omitted (30 chars)` (defect) |
| 9d oversize preamble | preamble one 25000-rune line; `only` chunk 14 (`## Only` + `short`) | 20000 | whole, unmarked (defect) |
| 9e `bigPage(3,3000)` outline | three entries, 3006 runes each (9018 total) | 1000 | first entry kept whole + `… 2 sections omitted (6012 chars)` (defect) |
| 9f `linksCapPage` links | five links, each 20 text + 21 url = 41 runes (164 the four) | 30 | first link whole + `… 4 links omitted (164 chars)` (defect) |
| 9g `sectionPage` section | `service`=90, `setup`=79 (document order service first) | 50 | service whole + `… 1 sections omitted (79 chars)` (defect) |
| 9h `forTiesPage` | two 68-rune tied passages | 120 | one kept, one dropped, marker (green, untouched) |

Measured-corrections to the job text (measurement wins, as the job says):
- 9a/9b/9d are "line cuts" in the job text, but each body is one line, so
  the cascade descends to runes; the markers pinned are the rune-cut form
  (`… 10000 chars omitted`, a `… C chars omitted`, `… 5000 chars omitted`).
- 9f: the job quotes `http://example.org/l1` as 24 runes and "text cut to 6";
  measured 21 runes, so the 20-rune text is cut to 9 and 11 runes are omitted.
- 9g: the job quotes service at 79 runes; measured 90 (setup is the 79).

## Case results (repo tree, `go test ./internal/read/ -count=1`)

Red for the intended reason - the old code keeps the item whole / returns the
headingless body unmarked, so `truncated` or `content` is wrong at the first
assertion:

- case 1 `TestExtractHeadinglessMultiParagraphOverCap` - `truncated=false`.
- case 2 `TestExtractHeadinglessSingleParagraphOverCap` - `truncated=false`.
- case 3 `TestExtractSingleLineOverCap` - `truncated=false`.
- case 4 `TestExtractOversizeFirstSectionMixed` - V1P3 kept whole (old
  whole-section marker `… 2 sections omitted (144 chars)`).
- case 5 `TestExtractHeadingLineAloneOverCap` - heading-line section returned,
  no marker.
- case 6 `TestExtractSectionViewOversizeMatchCut` - NarrowP2 kept whole.
- case 7 `TestExtractLinksViewSingleLinkOverCap` - 60-rune text kept whole.
- 9a `TestExtractHeadinglessOversizePage` - `truncated=false`.
- 9b `TestExtractSingleOversizeSection` - `end1` kept whole.
- 9c `TestExtractOversizeFirstSectionMarker` - `end2` kept whole, no mixed form.
- 9d `TestExtractOversizePreambleOneSection` - 25000-rune preamble whole.
- 9e `TestExtractOutlineViewFirstItemExceeds` - first entry kept whole.
- 9f `TestExtractLinksViewFirstItemExceeds` - 20-rune text kept whole.
- 9g `TestExtractSectionFirstItemExceeds` - service kept whole.

Green regression pins:

- case 8 `TestExtractExactlyAtCap` - `truncated=false`, `chars=206`, whole.
- 9h `TestExtractForSmallCap` - untouched, green.

## Residual (for the reviewer)

The contract (DESIGN §7 marker forms) names no form for "whole items dropped
AND a within-item line/rune tail cut", only the three forms and the mixed
sections-plus-paragraphs form. Two re-frozen cases hit it:
- 9d: `… 1 sections omitted (14 chars)` plus `… 5000 chars omitted`;
- 9f: `… 4 links omitted (164 chars)` plus `… 11 chars omitted`.
Both fragments and their counts are pinned exactly, transcribing the job's
"the mixed form `… 1 sections omitted` plus the tail cut" / "the links marker
for the four dropped plus the `… C chars omitted` tail cut"; their order and
separator are left to the writer. Every other marker assertion is exact,
including `doc.Content` byte for byte in case 5 and 7
(`… 1 sections omitted (138 chars)\n`, `… 53 chars omitted\n`) and
`… 3 sections omitted (9018 chars)\n` in 9e.
