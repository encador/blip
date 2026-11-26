---
agent: writer
files:
  - internal/instance/instance.go
---

## Why

Review 0139 finding 6, judged real by the runner: `waitReady`'s
egress client is built with a 30 s per-request total
(`healthzCeiling`) while the ceiling is also enforced as a loop
deadline — a request begun just before the deadline can run a
further ~30 s, so a real input under a deadline-less ctx can see
~60 s where DESIGN §9 pins a 30 s ceiling.

## Do

One change in `internal/instance/instance.go`: bound each poll
**attempt** instead of the whole poll. Build the egress client with a
small per-attempt total (e.g. 2 s — the pins require only the 1 s
dial; anything well under the 200 ms interval's accumulated budget
works), keep the 1 s dial timeout, keep the 200 ms interval, and keep
the ceiling where it already is: the loop's deadline plus the caller's
ctx. A slow/hanging healthz answer must end the attempt early and let
the loop's own deadline decide.

Nothing else changes. The whole suite must stay green
(`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`),
including `TestUpReadinessTimeout`, `TestUpUnhealthyRecreates` and
`TestUpHealthzFlakyThenReady` (a healthz that parks longer than the
attempt budget and then answers 200 — check whether any existing
case parks a handler; if the flaky case's 500s answer instantly,
nothing regresses). Do not commit; report per Done when.

## Read

- `internal/instance/instance.go` — `waitReady`
- `internal/instance/instance_test.go` — the readiness cases
- `internal/egress/egress.go` — `NewWithTimeout` (dial, total, hosts)

## Done when

- the attempt budget is bounded, the ceiling is the loop deadline
  (plus ctx), the gate is fully green
- your log records the chosen per-attempt total and why

## Stop if

- a green readiness case depends on an attempt outliving the new
  budget — report the case and its measurement instead of changing it
