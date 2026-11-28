---
agent: drafter
files:
  - internal/read/extract_test.go
  - internal/cli/read_test.go
---

## Why

Architect job 0221, task 1: the output budget is shared, not per-field
(the owner decision, DECISIONS 2026-11-28). Today `--max-chars` bounds
`content` alone: `--links --max-chars 1` on a 5000-heading fixture
returns 398 035 bytes with `chars: 0`, `truncated: false`, because every
array rides outside the cap; `--outline` is truncated by the referenced
body's chars (5 of 60 entries at the default cap on the 60-section
asyncio page) while the default view discloses its whole outline for
free. The task pins the new contract before any writer cycle: the cap
bounds the whole returned payload, allocated navigation-first, every
field reporting its own omissions through the marker forms. A small
view-flag fix rides along: an explicitly false flag selects nothing
(`--outline=false --links` is the links view, exit 0 — today exit 2).

The implementation decisions are settled by the runner (recorded in
work/0222-shared-budget.runner/log.md); pin against them:

- **Entry weight.** An outline entry weighs its own serialized chars:
  `runeCount(id) + runeCount(title) + decimal digits of level + decimal
  digits of chars`. A `sections` metadata entry (the view's `sections`
  array) weighs the same formula over its own four fields.
- **Allocation.** Every view: the outline draws first (whole trailing
  entries drop, weight-sum charged), then the view's `sections`
  metadata entries (same rule), then the main field — content, links or
  passages — takes the remainder through the existing cascade
  unchanged. `--outline`'s payload is the outline alone, so it draws the
  whole cap.
- **Markers.** Every field reports its own omissions in `content`:
  `… M outline entries omitted (C chars)` and `… M section entries
  omitted (C chars)` join the existing forms; C is the dropped entries'
  weight sum. When the main field still produces content, its cascade
  markers stay inside that content and the field markers are appended
  after it, each on its own line, outline entries first, then section
  entries. When the outline is the whole payload (`--outline`), the
  marker alone is the content, as today. The marker is never charged
  against the cap.
- **Flags.** `truncated: true` iff anything was dropped or cut anywhere
  in the payload. `chars` measures `content` alone (markers included, as
  today: `chars` ≤ cap + markers' own length). `--max-chars 0` is the
  20000 default (already pinned; leave that pin).

## Do

Write the task-1 cases of architect job 0221 (its `job.md`, task 1
section) into the two test files, following the existing idioms
(table-driven where the neighbours are, the `pageResult`/`bigPage`
helpers in extract_test.go, the `readPage`/`decodeReadArray` helpers in
read_test.go).

The ten cases:

1. **CLI bound.** A 5000-heading fixture served through `readPage`,
   `--links --max-chars 1` → total stdout bounded: a few hundred bytes
   (measure and pin an explicit byte ceiling well under, say, 2000),
   outline empty with an `… 5000 outline entries omitted` marker in
   content, `truncated: true`, exit 0. Today 398 035 bytes,
   `truncated: false` — the pin must fail on today's tree for that
   reason. The fixture must stay within the pipeline's own guards
   (5 MiB body / 50 000 start tags): 5000 headings plus a short
   paragraph each is fine; measure the real stdout first.
2. **Default view, same fixture, cap 1** → outline-first allocation:
   content's markers name both the outline entries omitted and the
   content/sections omitted, `truncated: true`.
3. **`--outline --max-chars 20000` on a 60-section asyncio-shaped
   page** (real headings, prose under each) → all 60 entries,
   `truncated: false` (entry weights ~2.4 KB total; today 5 entries
   because the cap charged each entry's referenced body chars). Measure
   the entry weight sum on the real pipeline output and pin
   `len(outline) == 60` plus `truncated: false`.
4. **`--outline --max-chars 1000` on the same page** → whole trailing
   entries dropped, an `… M outline entries omitted (C chars)` marker,
   `truncated: true`; the outline keeps every entry that fits by the
   weight formula (compute M from the formula, then confirm by
   measurement once the budget exists — pin the formula's count). Never
   an empty outline without a marker for a document that has headings.
5. **Asyncio-shaped page, default view, cap 20000** → outline intact
   (all 60), content ≈ cap − outline-weight-sum through the cascade,
   `chars` ≤ cap + marker.
6. **Heading-farm pressure:** a page whose outline weight alone exceeds
   the cap (e.g. the 5000-heading fixture, default view, cap 500) →
   trailing outline entries dropped and marked, content says what
   remains in the remainder, both markers present.
7. **`--links` view:** links take the remainder after the outline; a
   single link alone over the remainder is cut within it (the existing
   cascade pin, re-derived against the remainder — pin the boundary by
   measurement of the formula-derived remainder).
8. **Explicit false:** `--outline=false --links` → the links view,
   exit 0 (today exit 2); `--outline=false --section <heading>` → the
   section view, exit 0. And `--outline=true --links` still exit 2
   (truthy flags stay exclusive), `--outline=false` alone → the default
   view, exit 0.
9. **`--max-chars 0`** → the 20000 default: already pinned at the CLI
   (TestReadMaxCharsZeroIsDefault); re-measure it green and add the
   outline-budget dimension only if it needs one (a page whose outline
   fits 20000 but not a smaller cap).
10. **Regression re-measure.** Run the whole suite and re-measure every
    existing view-cap fixture: a pin whose exact numbers the shared
    budget shifts (outline now charged before content on every view;
    outline entries weighed by entry chars, not section chars) is
    corrected in place to the contract's numbers — each correction
    recorded in your log as old pin → new pin with the measurement that
    forced it. A pin the new contract keeps must stay byte-identical.
    `chars` counts `content` only — check every pin that reads it.

Every new case fails for its intended reason on the untouched tree
(398 KB / exit 2 / 5-of-60 entries), everything else green at freeze.
Run the project gate. Commit the test changes on this branch with the
drafter job's own scaffold commit.

## Read

- work/0221-m9-bounded-truths.architect/job.md — task 1 section (the
  contract), and DESIGN §7's cap block, view-flags block and
  "View payloads and cap composition" block.
- work/0222-shared-budget.runner/log.md — the runner's settled
  decisions (entry weight, marker order).
- internal/read/extract_test.go, internal/cli/read_test.go — the
  idioms, and every existing cap/view pin.
- AGENTS.md's fixture traps: measure every fixture through the real
  pipeline before pinning (go-readability strips headings similar to
  the page title — a 5000-heading fixture's repeated headings must
  survive; check with one probe run before writing 5000 assertions).

## Done when

- the ten cases exist and every new case fails on the untouched tree
  for its intended reason; the rest of the suite is green
- the project gate runs (`go build ./... && go vet ./... &&
  gofmt -l . && go test ./... -count=1`) with only the new cases failing
- every pin correction from case 10 is listed in your log with the
  measurement

## Stop if

- a fixture cannot be built to the case's shape through the real
  pipeline (report the measurement)
- a frozen M8 acceptance number cannot be re-derived under the shared
  budget at all (report both numbers — that is the runner's escalation,
  not a pin to relax)
