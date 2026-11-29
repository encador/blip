---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

The second review round (job 0180) over the absolute-cap fix
returned one finding and four uncovered cases. The runner's triage,
each measured through the real pipeline:

- the finding (prose lines directly above a fence line in ONE
  block, dropped together by the `hasFence` early return) is
  unreachable: html2md always separates a paragraph from a code
  fence with a blank line, so the pipeline's markdown never puts
  lead prose and a fence opener in one block — discarded, not
  pinned;
- uncovered 1 (preamble fence + short section, default view)
  measured GREEN — the mixed marker `… 1 sections, 1 paragraphs
  omitted (C chars)` with no fence line emitted;
- uncovered 4 (hard-broken lines cut at a line boundary, trailing
  fence paragraph dropped whole) measured GREEN — the composed
  two-line marker;
- uncovered 3 (two sections whose joined content lands exactly at
  the cap by the cascade's fit measure) measured RED: the last
  section is dropped whole with `truncated:true` — the same
  one-newline terminator gap the first round's
  `TestExtractExactAtJoinedWidthCap` pinned, one level up, in the
  item-fit measure.

This job transcribes the three pin-worthy cases into the test file.

## Do

Append to `internal/read/extract_test.go`, in the job-0175/0178
section's idioms. One test per case, measured sizes in comments;
`/tmp/0181-abs-cap-fix-review-pins/` scratch. All three expected
outcomes below were measured by the runner (probe transcripts in
the runner log) — verify each with your own measurement and pin
the measured values:

1. `preamble-fence-default-view` — a headingless preamble that is
   one oversize fenced code block (~1120 runes), then one short
   `## Tiny` section, cap 400. Expected (measured green): no fence
   line in the content, content is just the mixed marker
   `… 1 sections, 1 paragraphs omitted (1158 chars)` (C the fence
   plus the section chunk), `truncated:true`, outline still lists
   the section. Regression pin — must stay green.
2. `lines-cut-and-fence-dropped` — a `## Tail` section whose first
   paragraph is three hard-broken `<br>` lines (~60 runes each),
   then, after a blank line, a small fenced code block; cap 100
   admits the heading plus the first line only. Expected (measured
   green): heading + the first line kept, the trailing two lines
   cut, the fence block dropped whole, and the composed marker as
   TWO separate trailing lines — `… 1 paragraphs omitted (F chars)`
   counting the fence block, then `… X chars omitted` counting the
   cut lines (pin the measured F and X). Regression pin.
3. `two-sections-exactly-at-cap` — two sections whose chunks
   measure A and B runes with A+2+B exactly the cap (the runner's
   probe: chunk A 101 runes, chunk B 97, cap 198). Expected:
   NOTHING dropped — the full content, no marker, `truncated:false`
   (the one-newline terminator is the accepted overshoot). Today
   the last section drops whole with `truncated:true`: the pin
   fails for its intended reason.

For case 3, size the fixture from YOUR measurement of the pipeline
output (chunk sizes change with the heading text you choose) so
that the joined content lands exactly on the cap by the cascade's
fit measure; assert `truncated:false`, no `…` in the content, both
sections' text present, and `chars` = the measured joined width
plus the terminator.

## Read

- `work/0180-abs-cap-fix-review.reviewer/log.md` - the round's
  findings and uncovered cases
- `internal/read/extract_test.go` - the pins and helpers
- `internal/read/slug.go` - `capCascade` (the `whole` fit measure),
  `capCutOne`, `joinedWidth`
- `DESIGN.md` §7 cap block, view-payload block

## Done when

- the file compiles and every case runs
- cases 1 and 2 are green regression pins, case 3 fails for its
  intended reason, recorded in your log
- your log is `status: done`

## Stop if

- a fixture cannot land exactly on the cap after measurement
- a measured output contradicts the expected outcome above
