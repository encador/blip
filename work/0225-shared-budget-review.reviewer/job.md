---
agent: reviewer
files: []
---

## Why

Runner 0222 (architect 0221 task 1) made `--max-chars` bound the whole
returned payload, allocated navigation-first (outline, then sections
metadata, then the main field from the remainder), with
outline/section-entries omission markers, and made an explicitly false
view flag select nothing. The frozen cases live in
`internal/read/extract_test.go` and `internal/cli/read_test.go`
(drafter 0223, commit 114ce25; the diff's one-line test edit is the
runner's in-place correction of a drafter transcription slip — the noun
line of TestExtractOutlineViewSmallCap, restored to the correction the
drafter's own log records).

Contract bars that must hold (DESIGN §7, DECISIONS 2026-11-28): the cap
bounds the whole payload on every view; allocation order is fixed
(entries before main field); the marker is never charged; `truncated`
is the payload's flag; `chars` measures content alone; the main field's
cascade is unchanged within its remainder. Per-field caps, an outline
exemption, or a `needs_js` change are refused by the plan — this task
does not touch them.

## Do

Read the patch at `/tmp/0225/diff.patch` (range `114ce259121973368531e1897c0e27edd8e49e58..e9a72eac6b91066fa3b625d1bc8adb74c6185c88`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0225/diff.patch` - the patch under review
- `internal/read/views.go` - changed by the patch
- `internal/read/slug.go` - changed by the patch
- `internal/cli/read.go` - changed by the patch
- `internal/read/extract.go` - changed by the patch
- internal/read/extract_test.go,internal/cli/read_test.go - the contract


## Done when

- every finding carries reproducible evidence and a constructibility
  note (how a real input reaches it), or is marked unreachable with the
  reason
- up to five uncovered cases are composed, each constructible from real
  pipeline inputs

## Stop if
