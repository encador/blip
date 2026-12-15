---
agent: writer
mode: tests
files:
  - internal/read/extract_test.go
---

## Why

M26 Task 1 extraction test freeze. The CLI freeze is already committed and
reviewed. Remove ranking-only tests while retaining independent default,
section, outline, links, fence, and cap behavior from any mixed cases.

## Do

- Change only `internal/read/extract_test.go`. Use public Extract/ExtractView
  boundaries; no newly required API seam. Move outline/model assertions to
  explicit outline view, pairing with default/section calls where needed to
  retain independent content assertions. Array-only absence of `content`/`chars`
  is a JSON rule, not a zero-value assertion on the Go Document; don't access
  those Go fields on array-only views. Adapt old always-on array assertions,
  but keep assertions decoding JSON that distinguish omission and `[]`.
- Migrate budgets and comments from outline-first to selected-data-only.
  Preserve reason and outcome for independent structural truncation cases:
  calibrate new cap using measured old outline weight where isolating the
  same cascade; compare exact fit, marker content/count, heading/fence
  atomicity and empty/capped controls. Caps/expectations should be validated
  through the actual old pipeline (e.g. generous old view for entries, and
  old cap plus its measured outline weight for same selected-data outcome).
  Do not change production code, even temporarily; scratch probes under
  `/tmp/0466/` are allowed. Do not add stale ranking references.
- Preserve existing section behavior: selected metadata prefix draws first,
  emitted metadata pairs with the chunks that survive the content cascade,
  and a cut first chunk still keeps its entry. No outline drawn/emitted.
  Array-only views have no marker prose; link entries cost label+URL runes,
  never clip/skip a non-fitting link; outline prefix weights stay unchanged.
  Retire only assertions whose behavior is now gone. Reconcile fixtures and
  helpers shared with surviving cases, including table, fence, passthrough
  and performance-boundary cases; no expansion outside Task 1.
- Log expected red test names/reasons at this freeze and green controls.
  A known fixture clipping/mismatch without measured explanation is not an
  intended red. Runner will independently run this package at freeze.

## Read

- `work/0465-read-views-and-redirects.architect/job.md` — Task 1 only.
- `internal/read/{extract_test,extract,model,rank,slug,views}.go`.
- `internal/cli/read_test.go` for the existing CLI exact-key and fixture pins.

## Done when

`go test ./internal/read -count=1` compiles and fails only for explained Task 1
reds on this base; unchanged controls pass and gofmt is clean. Leave the
patch uncommitted. Only your allowed path and log may change.

## Stop if

A fixture or expectation cannot be justified through the real pipeline or
work requires changing a path outside the exact tests allowlist.
