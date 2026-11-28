---
agent: writer
files:
  - internal/read/views.go
---

## Why

Reviewer 0225 (runner 0222, architect 0221 task 1) found one defect in
the shared-budget implementation, pinned red by drafter 0226 (commit
eb33d83): a `--links` payload whose outline leaves the links draw
remainder 0 emits a phantom `{"text":"","url":""}` link and a
`… 33 chars omitted` cut marker. The honest shape (frozen pin
`TestExtractLinksViewZeroRemainderNoPhantomEntry`): `links: []`
(non-nil empty), and the whole-links marker `… 1 links omitted
(33 chars)` counting every link — a cut within zero chars produces
nothing, so nothing is emitted and everything is counted.

## Do

Fix `linksPayload` (internal/read/views.go) so a non-positive remainder
takes the whole-links-drop path: no link emitted, the
`… N links omitted (C chars)` marker counting every link (N ≥ 2, or
N = 1 without a second-link clause, matching the existing marker
forms), the outline-entries marker unchanged, `truncated: true`. A
positive remainder keeps today's cut-within behaviour (pinned green).
No test edits; no other file.

Acceptance: the project gate
(`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`)
green, the red pin included, nothing else regressed.

## Read

- internal/read/views.go — linksPayload, the budget type
- internal/read/extract_test.go — the red pin and its probe
  measurement (`/tmp/0226-shared-budget-review-pins.drafter/probe-c.txt`
  if still present), the green remainder pins that must not move
- work/0226-shared-budget-review-pins.drafter/log.md — the measured
  today-shape and the pinned honest shape

## Done when

- the project gate is green, the pin included
- the tree carries only views.go plus your log; no test edits

## Stop if

- the fix would contradict a green pin (report both pins and the
  measurements)
