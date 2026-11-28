---
agent: reviewer
files: []
---

## Why

Runner 0222 (architect 0221 task 1), fix round: reviewer 0225 found
the zero-remainder phantom link in the shared-budget `--links` draw;
drafter 0226 pinned it red; writer 0227 fixed `linksPayload` to take
the whole-links-drop path on a non-positive remainder (no link emitted,
`... N links omitted (C chars)` counting every link, outline marker
unchanged, truncated true). This is the fix diff only.

Contract bars unchanged (DESIGN §7, DECISIONS 2026-11-28): allocation
order fixed, markers never charged, `truncated` the payload's flag,
`chars` content alone, the main field's cascade unchanged within its
remainder; a positive remainder keeps the pinned cut-within behaviour
exactly.

## Do

Read the patch at `/tmp/0228/diff.patch` (range `eb33d8379237940380e6f67caf25e354a2aa615b..752a0c0fbe1d1fdba7cda8403d1f1d58239c5f9e`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0228/diff.patch` - the patch under review
- `internal/read/views.go` - changed by the patch
- internal/read/extract_test.go - the contract


## Done when

- every finding carries reproducible evidence and a constructibility
  note, or is marked unreachable with the reason
- any uncovered case is composed from real pipeline inputs

## Stop if
