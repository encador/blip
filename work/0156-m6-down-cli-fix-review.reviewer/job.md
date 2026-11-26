---
agent: reviewer
files: []
---

## Why


## Why

The task-4 fix round (runner 0150): review 0153's accepted
finding — down's sweep aborted at the first backend failure and
the recorded-container branch skipped the state delete and sweep.
Drafter 0154 froze the pins, writer 0155 made the whole down flow
best-effort (first failure remembered, reported once after
everything is attempted).

## Do

Read the patch at `/tmp/0156/diff.patch` (range `be5dedd64ca2e96a5a7a1f1e039fc7d4850c8750..1ac34ea5862397dec736a551f349c8dee3d43cc4`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0156/diff.patch` - the patch under review
- `internal/instance/down.go` - changed by the patch
- internal/instance/instance_test.go - the contract


## Done when
