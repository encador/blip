---
agent: writer
files:
  - internal/runtime/fake.go
---

## Why

The M7 review's one real finding, now frozen red
(`TestDownSweepsLabelledShortListedID`, commit 4069b8a): the Fake's
Stop/Start/Remove look up the exact stored key, but ListByLabel now
lists 12-char prefixes unconditionally, and `down`'s sweep passes the
listed short id straight to them — NotFound, swallowed, container
survives. Real nerdctl accepts abbreviated ids for every operation;
the Fake must model that wire.

## Do

In `internal/runtime/fake.go` only: make Start, Stop and Remove
resolve their id the way Inspect already does — exact key first, then
the either-direction unique prefix match (`resolvePrefix`).
Ambiguous or non-matching ids stay NotFound. The mutation is
performed on the resolved stored id (the container is really stopped
and removed). The Call log keeps recording the id the caller passed
(the listed short id) — the pinned call log asserts exactly that; do
not rewrite the recorded id.

Update the doc comments of the three methods (and Fake's header if
it describes the exact-key lookup) to state the abbreviated-id rule
as a nerdctl CLI fact.

Measure: the new pin goes green and the whole gate stays green —
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`.

## Read

- internal/instance/instance_test.go —
  `TestDownSweepsLabelledShortListedID` (the pinned call log and
  lines) and the down/up pins that must stay green
- internal/runtime/fake.go — Inspect/resolvePrefix, the three methods
- internal/runtime/nerdctl.go — the CLI the Fake models (stop/rm
  take the id the caller passes, abbreviated or not)

## Done when

- the pin is green, the gate is green, only fake.go changed

## Stop if

- the pinned call log or stderr lines would have to change meaning —
  report and stop
