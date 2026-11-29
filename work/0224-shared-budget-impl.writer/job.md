---
agent: writer
files:
  - internal/read/views.go
  - internal/read/slug.go
  - internal/cli/read.go
---

## Why

Architect job 0221 task 1, executed by runner 0222: the cap bounds the
**whole returned payload** (the owner decision, DECISIONS 2026-11-28),
allocated navigation-first — outline first, then the view's `sections`
metadata, then the main field from the remainder — every field reporting
its own omissions through the marker forms; and an explicitly false
view flag selects nothing. The cases are frozen red in commit 114ce25
(drafter 0223): 25 failing tests — 7 new library cases, 3 new CLI
cases, 18 re-measured pins whose numbers the shared budget shifts.

## Do

Turn the 25 frozen cases green without editing any test file. The
settled design (runner decisions, work/0222-shared-budget.runner/log.md):

- **Entry weight** (slug.go, exported to the tests as
  `OutlineWeight`/`OutlineWeightSum` helpers exist in the tests —
  implement the same formula): an outline or section-metadata entry
  weighs `runeCount(id) + runeCount(title) + digits(level) +
  digits(chars)`.
- **Allocation** (views.go): every view draws the outline first by
  entry weight (`capItems`, whole trailing entries drop, dropped-weight
  sum counted), then the view's `sections` metadata entries the same
  way (the full candidate list is fitted before the main field), then
  the main field — content, links or passages — from the remainder
  through the existing cascade unchanged. `--outline` draws the whole
  cap. The default view (today `Extract` in extract.go) gains the same
  outline-first allocation.
- **Markers**: `… M outline entries omitted (C chars)` and
  `… M section entries omitted (C chars)` (C = dropped entries' weight
  sum) appended to content after the main field's cascade content,
  outline marker first, each on its own line; when the outline view's
  content is the marker alone, keep today's shape. Never charged
  against the cap.
- **Flags**: `truncated: true` iff anything was dropped or cut anywhere
  in the payload; `chars` stays `runeCount(content)` alone.
- **Explicit false** (cli/read.go `readView`): selection keys on the
  flag *value* — `--outline=false` and `--links=false` select nothing,
  so `--outline=false --links` is the links view and
  `--outline=false --section x` the section view; mutual exclusion
  counts truthy flags only (`--outline=true --links` stays exit 2);
  the explicit-empty `--section ""` / `--for ""` refusals keep their
  Changed-based form. Also state in readUsageText that `--max-chars 0`
  is the 20000 default.

Scope note (runner decision, 2026-11-28): extract.go is task 4's file,
but the default view's cap composition lives in `Extract` there. You
may make exactly one minimal, strictly-delegating edit to
extract.go: replace `Extract`'s assemble/document tail with a call to a
new `defaultPayload(ex, rawURL, fr, maxChars)` implemented in views.go
that carries the outline-first allocation. No other extract.go change.

Acceptance: the project gate
(`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`)
green — all 25 frozen cases green, nothing else regressed.

## Read

- work/0223-shared-budget-cases.drafter/job.md and log.md — the frozen
  cases, the fixture measurements, the pin corrections with their
  forced numbers
- work/0221-m9-bounded-truths.architect/job.md — task 1 (the
  contract) and its phase-0 DESIGN §7 blocks
- internal/read/views.go, slug.go (capItems, capCascade, joinParts),
  extract.go (Extract, document), internal/cli/read.go (readView)
- the failing tests themselves: `go test ./internal/read/ ./internal/cli/ -count=1`

## Done when

- the project gate is green, all 25 frozen cases included
- the tree carries only your scoped files plus your log; no test edits

## Stop if

- a frozen case cannot be satisfied without contradicting another pin
  (report both pins and the measurements — do not relax either)
