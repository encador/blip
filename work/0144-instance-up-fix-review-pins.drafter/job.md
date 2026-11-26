---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Review 0143 of the fix round found one real defect (started-container
failure paths remove without stopping first — a real daemon's remove
of a running container is a 409, so the container leaks to the next
`up`'s adopt_refused) and two loose ends worth pinning: the
unparseable-state-url branches around the Running gate, and cleanup's
silence when both stop and remove fail. These are the triage pins.
The reviewer's other findings were triaged by the runner (recorded in
the runner log): the 2 s attempt budget and the WithoutCancel-hang are
accepted behaviour, the ~2 s ceiling overshoot is fixed by clamping
the final attempt (writer 0145, no pin — the ceiling has no cheap
wall-clock pin).

## Do

Add these cases to `internal/instance/instance_test.go`, existing
idioms. Expected red against the current tree for pins 1 and 3; pin 2
may be green already (a coverage pin for existing behaviour — measure
and record which).

1. **Post-start inspect failure cleans up** (the defect): cold start
   with `fake.Fail("inspect", err)` armed — Start succeeds, the
   read-back Inspect fails → exit 4 `runtime_error`, and **no
   labelled container left** (the started container was stopped and
   removed: assert the call log shows a stop then a remove of the
   created id, in that order). Currently `removeQuietly` removes a
   *running* container with no stop first.

2. **Unparseable state url** (coverage, two sub-cases):
   a) running labelled container, labels matching, state url
   `"not-a-url"` → exit 5 `state_mismatch`, no mutation calls;
   b) the same container stopped with `HostPort` 0 (the
   daemon-observed shape) → exit 0 via recreate, not 5.

3. **Cleanup failure is named on stderr** (the silence): cold start,
   healthz always 500, short ctx, both `fake.Fail("stop", err)` and
   `fake.Fail("remove", err)` armed → exit 4 `start_failed` is the
   **only** JSON object on stderr (decode every stderr line; the
   others must be plain text), and a plain-text stderr line names the
   leftover container id.

Measure each pin's red/green and the exact failure reason; keep the
tree otherwise green (`go build ./...`, `go vet ./...`, `gofmt -l .`,
all other packages/cases). Do not commit; report.

## Read

- `work/0143-instance-up-fix-review.reviewer/log.md` — the findings
- `internal/instance/instance_test.go` — the idioms, the ctx-guard
  wrapper, `Fail`
- `internal/instance/instance.go` — coldStart's failure paths

## Done when

- the three cases exist in the file's idioms, red/green measured and
  stated per pin in your log
- the gate is otherwise green

## Stop if

- a pin cannot be expressed through the Fake — report the measured
  conflict
