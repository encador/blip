---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

The M7 review (work/0169) found one real uncovered case: the Fake's
Stop/Start/Remove look up the exact stored key only, while
ListByLabel now answers 12-char prefixes unconditionally. `down`'s
label sweep passes the listed short id straight to Stop/Remove; with
a labelled 64-char-seeded container the Fake answers NotFound, down
swallows it as "already gone", and the container survives with exit 0
— where real nerdctl accepts abbreviated ids for every operation and
removes it. You freeze that case red.

## Do

In `internal/instance/instance_test.go`, add one test (idioms of the
existing down tests):

- Seed the Fake with a labelled, running container whose id is the
  64-char `testFullID` (the existing constant). No state file (the
  sweep-only path, so the pin is the sweep's and not the record's).
- Run `Down` with the Fake injected.
- Assert: exit 0; stderr carries `stopped container <full id>` and
  `removed container <full id>` (or whatever the Fake's calls
  actually record — measure first: the mutation Call records carry
  the id the flow passed, which is the listed 12-char id today);
  `ListByLabel` answers empty afterwards (or the Fake no longer
  lists the container); and the container is gone from the Fake.
- Measure the case through the real pipeline (the Fake + Down) before
  freezing; note in your log exactly what the current behavior is
  (expected red: NotFound swallowed, no lines, container still
  listed).

The expected post-fix behavior is the contract's wire fact: the
Fake, modeling nerdctl's CLI, resolves abbreviated ids for every
operation the way Inspect already does. Pin the observable outcome
(exit 0, both mutation lines, container gone), not Fake internals.

Representative-only: do not also pin the short-recorded-id down
variant or the up-path variants — this one pin carries the rule; the
runner recorded that decision.

## Read

- work/0169-m7-nerdctl-only.reviewer/log.md — the finding and its
  measured evidence
- internal/instance/instance_test.go — the down tests' idioms,
  `testFullID`
- internal/instance/down.go — the sweep and stopAndRemoveBestEffort
- internal/runtime/fake.go — Stop/Remove exact-key lookup, Inspect's
  resolvePrefix

## Done when

- the new test is red for the intended reason (the Fake's
  stop/remove do not resolve the listed short id) and every other pin
  in the package stays green; gofmt clean

## Stop if

- the measured behavior contradicts the expectation above — report
  the measurement and stop
