---
agent: reviewer
milestone: M4 — read views (job 0063, task 1 review)
files: []
---

# 0066 — review task 1 (views plumbing, outline + links)

## Why

Architect job 0063, task 1 was delivered in commit `abf5cc0` (worker
0064). The frozen cases in `internal/read/extract_test.go` are the
contract; this review judges the diff against them.

## Do

Read the patch at `/tmp/0064/diff.patch` (range `28b35ad..abf5cc0`,
files `internal/read/extract.go`, `internal/read/views.go`). Judge:

- The extraction artifact: does the refactor keep `Extract`'s observable
  behaviour (the M3 pins in `internal/read/extract_test.go` and
  `internal/cli/read_test.go` are the contract, never restate what they
  pin), and are the kept pieces (section chunks, article links) built
  from the readability article node the way the frozen view cases
  measure them?
- The views: outline and links payloads per the frozen cases; the
  whole-item cap, the first-item-exceeds rule, the marker forms, the
  fragment-only detection on the raw href (probe 0065 measured
  readability leaves `#…` hrefs unresolved).
- Coverage: any in-scope case the frozen tests leave uncovered — name
  each; a failing in-scope case rejects the run.
- Anything the patch does that no frozen case asks for, and any
  behaviour change to the default view (M3's pins are the boundary).

Findings are advisory; report them with the evidence (file, line,
reasoning). Do not fix anything; do not edit files.

## Read

- `/tmp/0064/diff.patch` — the patch under review, range
  `28b35ad..abf5cc0`.
- `internal/read/extract.go`, `internal/read/views.go`,
  `internal/read/model.go`, `internal/read/slug.go` — the source the
  patch touches, in full.
- `internal/read/extract_test.go` — the frozen cases (the contract).
- The readability module source in the module cache
  (`codeberg.org/readeck/go-readability/v2`, version per `go.mod`) when
  a hunk's judgement depends on what the library does to anchors,
  hrefs or the article node.

## Done when

- A report in the own log at `work/0066-review-t0064.review/log.md`:
  every finding with evidence, every uncovered in-scope case named,
  and an explicit statement of whether the patch satisfies the frozen
  cases without changing the default view.
