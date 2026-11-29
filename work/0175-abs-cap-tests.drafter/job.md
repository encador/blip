---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Task 1 of `work/0173-m8-defects.architect/job.md` (runner
`work/0174-abs-cap.runner`): `--max-chars` is not a cap today — a
headingless body is returned whole unmarked, and a single oversize
section is kept whole while the marker claims only the dropped rest.
The contract (DESIGN §7 cap block, flag table, view-payload block;
DECISIONS 2026-11-27 absolute-cap entry) freezes one cascade for
every view. This job transcribes the contract's case list into the
test file, before any implementation exists: the new cases must fail
for their intended reason, and the re-frozen fixtures must fail on
their old keep-it-whole assertions.

## Do

Transcribe the case list below into `internal/read/extract_test.go`
(the view-cap cases live there; there is no views_test.go — the
runner's decision). Follow the file's existing idioms: the
`pageResult`/`outlineView`/`linksView`/`sectionView`/`forView`
helpers, `bigPage`, table-driven where the file already is. One test
function per case, named after the case. The suite is NOT expected
green — every case pins behaviour that does not exist yet.

The cascade, stated once (DESIGN §7 view-payload block; the cases
must not invent per-view variants):

- Whole items drop from the tail first (sections, passages, links;
  outline entries too). Unchanged from today.
- When the single remaining item alone exceeds the cap, it is cut at
  its internal boundaries coarse-to-fine: whole trailing paragraphs
  first (blank-line separated, fenced code blocks atomic), then
  lines, then runes. The marker counts the omitted chars.
- A section is never reduced below its heading line: a section whose
  heading line alone exceeds the cap drops entirely and is counted.
- `truncated: true` iff anything was dropped or cut. The marker is
  never charged against the cap (bounded overshoot), so `chars` never
  exceeds cap + marker length.
- Marker forms: `… N <noun> omitted (C chars)` with the noun
  matching the whole items dropped (sections, paragraphs, links,
  passages); the mixed form `… N sections, M paragraphs omitted
  (C chars)` when both whole sections and within-section paragraphs
  were dropped; and `… C chars omitted` for a within-item tail cut
  that landed at lines or runes.

Case list (each fixture measured through the real pipeline before
pinning — sizes, headinglessness, counts must appear in the measured
output; AGENTS.md's pipeline traps apply):

1. `headingless-multi-paragraph-over-cap` — a headingless body of
   several paragraphs whose total exceeds a small cap: whole
   trailing paragraphs dropped, leading paragraphs kept, content ends
   with `… N paragraphs omitted (C chars)` counting the dropped
   paragraphs, `truncated:true`, `chars` ≤ cap + marker length.
2. `headingless-single-paragraph-over-cap` — a headingless body of
   ONE paragraph of several lines, over the cap: content cut at its
   last line boundary that fits, marker `… C chars omitted`,
   `truncated:true`, chars ≤ cap + marker.
3. `single-line-over-cap` — a headingless single-line body longer
   than the cap: rune cut at the cap, marker `… C chars omitted`,
   `truncated:true`.
4. `oversize-first-section-mixed` — the D2 shape: a preamble, then a
   first section of several paragraphs that with the preamble alone
   exceeds the cap, then further sections: the further sections drop
   whole, the first section's trailing paragraphs drop, the heading
   line and first paragraphs stay, marker exactly
   `… N sections, M paragraphs omitted (C chars)` with N the dropped
   later sections and M the dropped trailing paragraphs, C the total
   omitted chars, `truncated:true`, chars ≤ cap + marker.
5. `heading-line-alone-over-cap` — a page whose one section's heading
   line alone exceeds the cap: the section drops entirely, content is
   just the marker `… 1 sections omitted (C chars)` counting it,
   `truncated:true`, outline still lists the section.
6. `section-view-oversize-match-cut` — `--section` with exactly one
   matched section that alone exceeds the cap: within-section
   trailing paragraphs dropped (never a whole-section keep), the
   heading line kept, marker `… M paragraphs omitted (C chars)` (or
   the line/rune form if the cut lands there), `truncated:true`,
   chars ≤ cap + marker.
7. `links-view-single-link-over-cap` — `--links` with one link whose
   text+url alone exceeds the cap: the entry is rune-cut so the kept
   entry's text+url ≤ cap, content carries `… C chars omitted`
   counting the cut, `truncated:true`. (The runner's decision: the
   cut lands on the text first, the URL kept whole whenever it fits
   alongside any text; a URL alone over the cap is rune-cut with the
   text emptied. Fixture: a link whose TEXT alone exceeds the cap,
   so the URL survives whole — assert the URL is intact and the text
   cut.)
8. `exactly-at-cap` — a body whose joined content lands exactly at
   the cap (measure it): `truncated:false`, no marker, content whole
   (regression pin).
9. Re-freeze the existing keep-it-whole fixtures — each currently
   pins the defect and must be rewritten to the cascade, measured
   first; every other existing truncation fixture stays unchanged
   and green:
   - `TestExtractHeadinglessOversizePage` — today pins a headingless
     body returned whole unmarked; re-freeze to case 1/3 behaviour
     (its 30000-rune single-paragraph body at the 20000 default cuts
     at lines, marker `… C chars omitted`, `truncated:true`).
   - `TestExtractSingleOversizeSection` — today pins a single
     oversize section kept whole with no marker; re-freeze to the
     within-section cut (its section is one paragraph, so the cut
     lands at lines: heading `## S1` kept, `end1` dropped, marker
     `… C chars omitted`, `truncated:true`).
   - `TestExtractOversizeFirstSectionMarker` — today keeps the first
     section whole and counts only the tail section; re-freeze to
     case 4's mixed marker `… 1 sections, M paragraphs omitted
     (C chars)` — its first section is a single paragraph, so if the
     paragraph cut lands at lines the marker may be the
     `… 1 sections omitted (C chars)` + tail-cut form instead:
     measure it, and pin the mixed form only if trailing paragraphs
     actually drop (add paragraphs to the fixture so they do).
   - `TestExtractOversizePreambleOneSection` — today returns an
     oversize preamble whole unmarked; re-freeze: preamble paragraphs
     cut by the cascade (its preamble is one paragraph → line cut),
     the short section dropped and counted (mixed form
     `… 1 sections omitted` plus the tail cut — measure and pin the
     exact marker), `truncated:true`, chars ≤ cap + marker.
   - `TestExtractOutlineViewFirstItemExceeds` — outline entries are
     never cut, so a first entry alone over the cap drops entirely:
     outline empty, marker `… 3 sections omitted (C chars)` counting
     all three entries, `truncated:true`.
   - `TestExtractLinksViewFirstItemExceeds` — the first link (41
     chars) alone exceeds a 30-char cap: it is rune-cut to 30 chars
     (text first — its URL `http://example.org/l1` is 24 chars, so
     the text is cut to 6), the other four links dropped, content
     carries the links marker for the four dropped plus the
     `… C chars omitted` tail cut — measure and pin the exact
     composed form, `truncated:true`.
   - `TestExtractSectionFirstItemExceeds` — re-freeze to case 6: the
     `service` section (79 chars alone, cap 50) is cut within, never
     kept whole; the `setup` match drops whole and counts;
     `truncated:true`.
   - `TestExtractForSmallCap` — today's whole-passage drop stays,
     but check the corner: if the top passage alone exceeded the cap
     it would be cut within; this fixture's passage fits, so the
     test stays as-is (verify green).

Measure every fixture through the real pipeline (a scratch main or
test run under `/tmp/0175-abs-cap-tests/`) before pinning: the sizes,
paragraph counts, marker strings and `chars` values asserted must be
the measured ones, not computed by hand. Record the lint output per
fixture in your log.

## Read

- `work/0173-m8-defects.architect/job.md` - task 1 (the contract
  and its case list)
- `DESIGN.md` §7 cap block, flag table, view-payload block
- `DECISIONS.md` 2026-11-27 absolute-cap entry
- `internal/read/extract_test.go` - the file you extend and the
  helpers' idioms
- `internal/read/slug.go`, `internal/read/views.go` - today's
  keep-it-whole behaviour you are pinning away
- `AGENTS.md` (project root) - the pipeline traps for fixtures

## Done when

- the file compiles and every case runs
- each case fails for its intended reason (or is a regression pin
  that is green), recorded in your log
- every fixture's measured facts appear in its assertions
- your log is `status: done`

## Stop if

- a case cannot be produced by any fixture through the real pipeline
- the case list leaves an expected outcome you cannot measure
