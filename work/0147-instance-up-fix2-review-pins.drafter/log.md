---
status: working
---
## State
Base: 8a6ccd733e6bda77b3f8e80a58b01a9195a2646d
Done: pins 1, 2a, 2b, 2c and 3 written in `internal/instance/instance_test.go` and measured; 2c added on the follow-up runner decision (already-gone tolerance + stderr silence, no label assertion); gate otherwise green (build, vet, gofmt, every other case)
Blocked: -
## Work
- read: work/0147-instance-up-fix2-review-pins.drafter/job.md
- read: work/0146-instance-up-fix2-review.reviewer/log.md
- read: work/0147-instance-up-fix2-review-pins.drafter/log.md
- read: internal/instance/instance_test.go (whole file: helpers 100-440, cases 441-1587)
- read: internal/instance/instance.go (whole file)
- read: internal/runtime/fake.go (whole file)
- read: internal/testutil/testutil.go (whole file)
- read: /home/pi.guest/.pi/agent/skills/jobs/SKILL.md
- changed: internal/instance/instance_test.go - appended `testAfterObjectLines` and `testCreatedID` helpers plus `TestUpStartFailureNamesLeftover` (pin 1), `TestUpCleanupLeftoverIsTruthful` (pin 2a/2b table) and `TestUpHangingHealthzHonoursCallerDeadline` (pin 3); no existing case or helper touched
- ran: `go test ./internal/instance/ -count=1` (before any edit) -> ok, 10.75s: baseline green
- ran: `go test ./internal/instance/ -count=1 -run 'TestUpStartFailureNamesLeftover|TestUpCleanupLeftoverIsTruthful|TestUpHangingHealthzHonoursCallerDeadline' -v`
  -> pin 1 RED for the intended reason; 2a RED for the intended reason; 2b green; 3 green (1.00-1.01s)
  -> pin 2c (probe row, prescribed fixture) FAILED on `labelled containers [fake-1], want none` — row removed after measuring; the follow-up re-added it without the label clause (see below)
- ran: `go test ./internal/instance/ -count=3 -run TestUpHangingHealthzHonoursCallerDeadline` -> PASS 1.00s / 1.00s / 1.01s (bound is 1.5s, margin ~0.5s)
- ran: `go build ./...` -> ok
- ran: `go vet ./...` -> ok
- ran: `gofmt -l .` -> no output
- ran: `go test ./... -count=1` -> only internal/instance fails, and only the two intended pins; cli, config, egress, read, runtime, search, state all ok
- read (follow-up): internal/instance/instance_test.go (pin 2 table and after-object helpers), internal/instance/instance.go (`leftover`/`cleanup`/`removeQuietly`/`waitReady`/`coldStart`), internal/runtime/fake.go (`record`/Stop/Remove/`notFound`), internal/runtime/runtime.go (NotFound sentinel)
- changed (follow-up): internal/instance/instance_test.go - row 2c `stop and remove answer NotFound` added to `TestUpCleanupLeftoverIsTruthful` with `skipLabel` and `forbidAfter` fields, and the table doc comment updated to describe 2c instead of its old blocked note; `gofmt -w` applied
- ran (follow-up): `go test ./internal/instance/ -count=1 -run TestUpCleanupLeftoverIsTruthful -v` -> 2c PASS; 2a still RED for the intended reason; 2b PASS
- ran (follow-up): `go test ./internal/instance/ -count=3 -run 'TestUpCleanupLeftoverIsTruthful/stop_and_remove_answer_NotFound' -v` -> PASS 1.00s / 1.01s / 1.01s
- ran (follow-up): scratch probe in `/tmp/0147-instance-up-fix2-review-pins.drafter/probe` (a copy of the tree; the probe file is not in the repo) -> measured 2c stderr/calls below
- ran (follow-up): `go build ./...` -> BUILD_OK; `go vet ./...` -> VET_OK; `gofmt -l .` -> GOFMT_OK (no output)
- ran (follow-up): `go test ./... -count=1` -> only internal/instance fails, and only the intended pins 1 and 2a; cli, config, egress, read, runtime, search, state all ok

## Measured per pin

Pin 1 `TestUpStartFailureNamesLeftover` — RED (intended).
Fixture: cold start, healthz 200, `Fail("start", err)` + `Fail("remove", err)`.
Measured stderr:
`Pulling <ref>` / `blip: creating container blip-searxng-<uid>` / `blip: starting container fake-1` /
`{"error":{"code":"start_failed","message":"start container fake-1: engine said no"}}` and nothing after it.
Exit 4 `start_failed`, the single JSON object, `fake-1` still labelled — the first two assertions pass; the
"plain-text line after the object naming it" assertion fails, exactly the defect (Start-failure path removes
quietly, no stop, no naming).

Pin 2a `TestUpCleanupLeftoverIsTruthful/stop fails, remove succeeds` — RED (intended).
Fixture: healthz always 500, 1 s caller ctx, `Fail("stop", err)` only, so the remove succeeds.
Measured stderr has `blip: removed container fake-1` before the object and
`blip: container fake-1 may have been left behind: the cleanup failed; ...` after it.
Exit 4 `start_failed`, no labelled container — those pass; the "no line after the object naming the id"
assertion fails on the stale `leftover` (set on the stop error, never cleared when the remove succeeds).

Pin 2b `TestUpCleanupLeftoverIsTruthful/post-start inspect fails, stop and remove succeed` — GREEN.
Fixture: healthz 200, `Fail("inspect", err)`. Measured stderr:
`blip: stopped container fake-1` / `blip: removed container fake-1` before the object,
`{"error":{"code":"runtime_error",...}}`, nothing after it; no labelled container. Coverage only, as the job allowed.

Pin 3 `TestUpHangingHealthzHonoursCallerDeadline` — GREEN (coverage of the clamp + caller-deadline propagation).
Fixture: handler parks on a channel released at `t.Cleanup` (registered after testutil's `srv.Close`, so it runs
first and the server's Close does not wait on the parked handler), 1 s caller ctx. Measured: return in
1.00-1.01 s across three runs (asserted upper bound 1.5 s), exit 4 `start_failed`, `stop:fake-1` before
`remove:fake-1`, nothing labelled.

Pin 2c `TestUpCleanupLeftoverIsTruthful/stop and remove answer NotFound` — GREEN.
Fixture: healthz always 500, 1 s caller ctx, `Fail("stop", fmt.Errorf("... %w", runtime.NotFound))` and the
same for remove. Scratch probe measured: elapsed 1.008 s, exit 4, stdout empty, stderr
`Pulling <ref>` / `blip: creating container blip-searxng-<uid>` / `blip: starting container fake-1` /
`{"error":{"code":"start_failed","message":"container fake-1 never answered http://127.0.0.1:<port>/healthz"}}`
and nothing after it; calls `... stop:fake-1 remove:fake-1`; `labelled [fake-1]` (fixture artefact: the Fake
returns the injected errors before it mutates). Green because `cleanup` treats `errors.Is(err, runtime.NotFound)`
on either stop or remove as already gone: no notice, no `leftover`, and no after-object line. The row asserts
only exit 4 `start_failed`, exactly one JSON object, and no stopped/removed/left-behind line after it; it does
not assert the label, per the runner's decision.

Pin 2c was originally blocked on its label clause; the follow-up added the row with that clause dropped.

## Blocked

- None. The original pin 2c label clause is still unreachable through the prescribed fixture (the Fake returns
  an injected error before its mutation), but the runner's decision removed that clause from the pin; the row
  now asserts already-gone tolerance and stderr silence only.
