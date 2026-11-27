---
agent: writer
files:
  - internal/instance/instance.go
---

## Why

The third fix round of task 3: review 0146's triaged pins (drafter
0147), red on the current tree. Only `internal/instance/instance.go`
changes.

## Do

Two fixes, nothing else:

1. **The Start-failure path names its leftover**
   (`TestUpStartFailureNamesLeftover`): after Create succeeds and
   Start fails, the flow currently removes quietly with no stop and
   no naming line — a refused remove leaves a labelled container
   silently. Route the Start-failure path through the best-effort
   `cleanup` (stop then remove, cancellation-proof ctx, leftover
   naming after the error object) like the other post-create failure
   paths. A stop of a never-started container is harmless.

2. **The leftover line is truthful**
   (`TestUpCleanupLeftoverIsTruthful`): `leftover` is set on a stop
   error and never cleared — a cleanup whose remove then succeeds
   still claims the container "may have been left behind". Clear it
   when the remove succeeds (or answers NotFound); set it only when
   the stop **and** the remove both leave the container behind, and
   keep NotFound on either op silent (no stopped/removed/leftover
   line) as the already-green rows pin.

Run the whole-tree gate after: `go build ./... && go vet ./... &&
gofmt -l . && go test ./... -count=1` fully green — the two pins
green, every other case unchanged. Do not commit; report per Done
when.

## Read

- `internal/instance/instance_test.go` — the two red pins and the
  green coverage rows that must stay green
- `internal/instance/instance.go` — `cleanup`, `leftover`,
  `removeQuietly`, coldStart's failure paths
- `work/0146-instance-up-fix2-review.reviewer/log.md`,
  `work/0147-instance-up-fix2-review-pins.drafter/log.md`

## Done when

- both pins green, gate fully green, no other behaviour changed
- your log records the fix per point

## Stop if

- a green row would have to change — report the contradiction
