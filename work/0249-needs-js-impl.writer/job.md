---
agent: writer
files:
  - internal/read/extract.go
  - internal/read/model.go
  - internal/cli/read.go
---

## Why

Task 4 of architect job 0221 (runner 0247): the old `needs_js` rule
discards complete short scripted pages with a false message. The
contract (DECISIONS 2026-11-28): a below-threshold body that still has
content returns normally with `needs_js: true` (a fixed bool key on
every URL object, false default); the hard error fires only when the
extracted body is empty or a placeholder shell while scripts exist; the
empty-no-script path stays `empty`; the error message never claims
script-built text for a body blip actually extracted.

## Do

Make the frozen suite green without weakening any pin. The intended
shape (yours to refine within the contract):

- `Document` (model.go) gains `NeedsJS bool \`json:"needs_js"\`` — no
  omitempty, the key is present and false on every URL object,
  passthrough included. Note: the contract's writer file list names
  extract.go and cli/read.go; model.go is added by the runner because
  that is where `Document` lives — it is in your scope, keep the
  model's comment style.
- extract.go, `buildExtraction`'s threshold block: on
  `plainBody(markdown) < bodyThreshold`:
  - the body is empty (`strings.TrimSpace(markdown) == ""`) or a
    placeholder shell — plain prose at most `shellMaxRunes = 20`
    runes, the runner's measured operationalization (loader widgets
    and interstitials measured 0/7/12/14; the shortest real stub
    measured 43) — while `meta.hasScriptSrc` → the `needs_js` error;
    the empty body without scripts stays `empty`; a short non-empty
    unscripted body keeps today's fall-through (returns content).
  - otherwise (content, below threshold, scripted) → the extraction
    carries `needsJS: true` and returns normally; `document()` stamps
    it on the payload so every view (default, outline, section, for,
    links) carries the flag.
- The error message stays honest: the current needs_js message only
  ever fires for an empty or shell body now, so keep it (or tighten
  it), but it must never be reachable for a body with real content.
- `extractionFailure` (the parse/render-failure path) is already
  empty-of-body by construction; leave its script→needs_js shape.
- cli/read.go: expected to need no change — the exit codes are
  unchanged and a flagged URL returns normally through the existing
  single/multi flow. Touch it only if a frozen pin demands it.
- Update the DESIGN-referencing comments in extract.go (the threshold
  block's comment describes the old discard rule — rewrite it to the
  contract). Keep the repo's comment density.

The frozen cases (already committed, extract_test.go and
read_test.go): TestExtractNeedsJSReturnsContent / CleanTwin /
ShellPage / PlaceholderAboveCutReturns, TestExtractNeedsJSThresholdRewritten
(link-heavy prose is now content), TestReadNeedsJS* in the CLI
(including the 20/23-rune boundary pair and the shape assertions), plus
the existing green guards (TestExtractNeedsJS loader, TestExtractEmpty,
TestReadNeedsJSExit, TestReadNeedsJSEmptyExit,
TestExtractViewTaxonomyFiresFirst, TestExtractHeadingWrapperScriptInAnchor).

## Read

- work/0221-m9-bounded-truths.architect/job.md - task 4, the contract
- work/0247-needs-js-returns.runner/job.md - the runner job
- work/0248-needs-js-cases.drafter/log.md - the measured fixtures
- internal/read/extract.go, model.go, views.go; internal/cli/read.go
- DESIGN.md §7 taxonomy row and payload example; DECISIONS 2026-11-28

## Done when

- the frozen suite is green and the full gate passes:
  `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
- your log records what you changed and why, and any measured fact you
  relied on

## Stop if

- a frozen pin cannot be satisfied without contradicting the contract,
  or the contract's shape cannot honor a measured pipeline fact
  (report the measurement)
