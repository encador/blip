---
agent: writer
files:
  - internal/instance/instance.go
---

## Why

The second fix round of task 3: review 0143's triaged findings, pinned
red in drafter 0144. Only `internal/instance/instance.go` changes.

## Do

Make the two red pins green and fold in the runner-approved ceiling
clamp. Nothing else changes.

1. **Started-container failure paths stop before removing**
   (`TestUpPostStartInspectFailureCleansUp`): after a successful
   Start, every failure path (post-start Inspect error, HostPort<=0)
   currently removes a *running* container with no stop first — a
   real daemon answers 409 and the container leaks to the next `up`'s
   adopt_refused. Route those paths through the best-effort
   stop-then-remove cleanup (`cleanup`, on the cancellation-proof
   context) instead of `removeQuietly`. The Start-failure path keeps
   `removeQuietly` (the container never started; remove of a stopped
   container is fine). Assert via the call log: stop, then remove.

2. **Cleanup failure is named** (`TestUpCleanupFailureNamesLeftover`):
   when the best-effort cleanup's stop or remove fails, emit one
   plain-text stderr line naming the leftover container id (after the
   failure is decided, before/after the error object — the pin
   requires a naming line **after** the JSON error object on stderr).
   Clean failures keep emitting the existing stop/removed notices.

3. **Ceiling clamp** (runner-approved, no pin — the 30 s ceiling has
   no cheap wall-clock test): `waitReady`'s deadline is checked only
   between attempts, so an attempt begun at ~29.9 s can end near
   32 s. Bound each attempt by the earlier of the 2 s attempt budget
   and the remaining ceiling (e.g. a per-attempt context deadline
   derived from the loop deadline), keeping the caller's ctx
   honoured and the 1 s dial unchanged.

Run the whole-tree gate after: `go build ./... && go vet ./... &&
gofmt -l . && go test ./... -count=1` fully green — the two pins
turn green, nothing regresses. Do not commit; report per Done when.

## Read

- `internal/instance/instance_test.go` — the two red pins
- `internal/instance/instance.go` — coldStart, cleanup, waitReady
- `work/0143-instance-up-fix-review.reviewer/log.md`,
  `work/0144-instance-up-fix-review-pins.drafter/log.md`

## Done when

- both pins green, gate fully green, no other behaviour changed
- your log records the fix per point

## Stop if

- a green case would have to change — report the contradiction
