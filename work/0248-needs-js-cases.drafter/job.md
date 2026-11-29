---
agent: drafter
files:
  - internal/read/extract_test.go
  - internal/cli/read_test.go
---

## Why

Task 4 of architect job 0221 (runner 0247): the old `needs_js` rule
(plain body < 500 runes ∧ any `<script src>`) discards complete short
pages with a false message. The settled contract (DECISIONS 2026-11-28,
DESIGN §7 taxonomy row): a below-threshold body that still has content
returns normally (exit 0) with `needs_js: true` — a fixed bool key on
every URL object, false default; the hard error (exit 3 `needs_js`) fires
only when the extracted body is empty or a placeholder shell while the
page carries scripts; the message never claims script-built text for a
body blip actually extracted.

## Do

Write the frozen cases below into the two test files, joining the
existing idioms (readPage/runCLI/decodeErr/decodeReadArray in
internal/cli/read_test.go; pageResult/fetchErr in
internal/read/extract_test.go). Measure every fixture through the real
pipeline first (`go test` with the case in place against today's code)
and pin what the pipeline actually produces — never assume. Every new
case must fail today for its intended reason except where noted; the
whole suite otherwise green is not required (the existing
TestExtractNeedsJSPlainTextThreshold is expected to flip red — see
below). Report each case's measured status in your log.

Cases:

1. The A/B article, ~300 runes of prose plus a `<script src>` in head →
   exit 0, the article's content present, `needs_js: true` on the URL
   object. CLI-level (read_test.go) and an extract-level twin
   (extract_test.go) asserting `doc.NeedsJS == true` and non-empty
   content.
2. The same article with the script tag removed → exit 0,
   `needs_js: false`, content identical to case 1's.
3. A shell page — `<article></article>` plus `<script src>` — and the
   existing loader fixture (`<div id="root">Loading</div>` + script):
   both exit 3 `needs_js` (extract-level: the taxonomy error). These
   stay green today; pin them as guards of the error path.
4. An empty page with no script → exit 3 `empty` (extract-level,
   stays green today).
5. Multi-URL CLI: the flagged short article beside a clean ordinary
   page → exit 0, array with both entries in input order, the flagged
   entry `needs_js: true`, the clean one `false`.
6. Shape: the `needs_js` key is present and false on an ordinary page,
   single-URL and multi-URL (decode the JSON as map/array-of-maps and
   assert key presence and value).

Plus two runner decisions to pin (measured through the pipeline,
scratch probes welcome):

7. Placeholder-shell operationalization (the contract leaves it to the
   runner): the extracted body is a placeholder shell when its plain
   prose (plainBody semantics) is at most 20 runes — loader widgets and
   interstitials measured 0, 7, 12, 14; the shortest real stub measured
   43 ("Please enable JavaScript to view this page." is content, not a
   shell: it returns flagged). Pin one fixture per side near the cut:
   a 20-plain-rune scripted body → exit 3 `needs_js`; a 21+-plain-rune
   scripted body → exit 0 with `needs_js: true` (e.g. a one-sentence
   stub). Measure the exact rune counts your fixtures produce and pin
   the measured values.
8. Correction of an existing pin, forced by the contract, not a silent
   relaxation: TestExtractNeedsJSPlainTextThreshold (extract_test.go,
   the link-heavy short-prose page) currently expects the `needs_js`
   error. Under the contract its ~220 runes of real prose are content:
   rewrite the case to assert exit-path success with `needs_js: true`
   and the prose present, and note the correction in the test's
   comment and your log.

Cases 1, 2, 5, 6, 7 (content side) and 8 must be red today for their
intended reason (missing key / wrong exit / wrong classification);
cases 3, 4 and 7's shell side stay green. Do not touch any source
file; tests only.

## Read

- work/0221-m9-bounded-truths.architect/job.md - task 4, the contract
- work/0247-needs-js-returns.runner/job.md - the runner job
- internal/read/extract.go - buildExtraction's threshold block today
- internal/read/model.go - Document, where the needs_js key will live
- DESIGN.md §7 taxonomy row and payload example; DECISIONS 2026-11-28

## Done when

- the two test files carry the frozen cases, each fixture measured
  through the real pipeline
- every new case red today for its intended reason except the
  green-today guards (3, 4, 7 shell side)
- `go build ./... && go vet ./... && gofmt -l .` clean (the suite runs
  red by design; only the intended cases may fail)
- your log records each case's measured status and the pin correction

## Stop if

- a fixture cannot be produced through the real pipeline, or the
  measured facts contradict a case's assumption (report the measurement)
