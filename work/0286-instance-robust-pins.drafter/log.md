---
status: done
---
## State
Base: 75ea5d39ec24087aad07f6aefb1d8499189448a2
Done: all three cases pinned in `internal/instance/instance_test.go` (task-8 section, new job-0286 section after `TestUpCleanupWedgedStopEndsAtDeadline`): `TestUpRecreateStopOrRemoveFailure` (two subrows), `TestUpBackendMismatchBeforeStaleColdStart`, `TestUpMalformedOrIncompleteRecordKept` (two subrows). Every subrow measured green through the real pipeline, whole package green, full gate green. No case measured red.
Blocked: -
## Work
- read: work/0286-instance-robust-pins.drafter/job.md (the contract), work/0286-instance-robust-pins.drafter/log.md
- read: work/0285-instance-robust.reviewer/log.md (the four uncovered edges; the discarded dead-context-down one is out of scope)
- read: internal/instance/instance.go (full: `Up`, `flow.run`, `decide`, `recreate`, `stopAndRemove`, state-deletion order)
- read: internal/instance/instance_test.go (1-483 helpers/idioms; 824-1034 `TestUpStateMismatch`/`TestUpStaleStateColdStarts`/`TestUpSettingsLabelMismatchRecreates`; 1698-1843 cleanup cases; 2132-2270 table+check idiom; 2905-3259 task-8 section)
- read: internal/runtime/fake.go (full: `Fail` logs then fails, `Stop` mutates only on success, `Remove`, `ListByLabel` short-id wire)
- read: internal/state/*.go (`Load`: `{"url":…}` loads with empty ContainerID/Backend; `{` is a parse error; `Save` writes the exact bytes `testWriteState` marshals)
- read: internal/instance/instance_test.go tail, go.mod (for the scratch probe's go version)
- changed: internal/instance/instance_test.go - appended a job-0286 section with the three cases (5 subrows); no existing case touched, no helper added (all existing helpers reused)
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean, no output
- ran: `go test ./internal/instance/ -run 'TestUpRecreateStopOrRemoveFailure|TestUpBackendMismatchBeforeStaleColdStart|TestUpMalformedOrIncompleteRecordKept' -count=1 -v` -> PASS, all 5 subrows
- ran: fixture lint via scratch overlay `/tmp/0286/overlay.json` mapping a never-committed `zz_measure_test.go` into the package (`go test -overlay … -run TestMeasureFixtures -v`), 5 rows, all PASS; measured per fixture:
  - 1a stop fails: fixture inspect(seeded-1) running=true, image label = default, settings label `0…0` != embedded `bbe56c08…6aa1`; measured exit=4, stderr `{"error":{"code":"runtime_error","message":"stop container seeded-1: engine said no"}}`, calls `[inspect, list, inspect, pull:<default>, stop:seeded-1]` (no remove, no create), container running=true, state 170 bytes before/after identical.
  - 1b remove fails: measured exit=4, message `remove container seeded-1: engine said no`, stderr carries the verbatim line `blip: stopped container seeded-1`, calls `[… pull:<default>, stop:seeded-1, remove:seeded-1]` (pull before stop, no create), container running=false, labelled=[seeded-1], state 170 bytes identical (record still names seeded-1).
  - 2 podman gone-1: fixture inspect(gone-1) NotFound=true, labelled=[], fake.Name()="fake"; measured exit=5, message `state records backend "podman" but the runtime in effect is "fake"; run 'blip instance down' to clear it`, zero mutation calls (two `list`, no create/start/stop/remove), state 170 bytes identical.
  - 3a malformed: fixture labelled=[seeded-1], record `{` loadErr=parse error; measured exit=5 state_mismatch, zero mutation calls, state 1 byte identical.
  - 3b incomplete: fixture labelled=[seeded-1], record `{"url":"http://127.0.0.1:<port>"}` loadErr=nil container_id="" backend=""; measured exit=5 state_mismatch, zero mutation calls, state 32 bytes identical.
- ran: `go test ./internal/instance/ -count=1` -> ok, every existing case still green (16.1 s)
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> clean, all packages ok
- note: no git command run; the scratch overlay and probe live only in /tmp/0286/. The job-0285 review's fourth edge (down under a dead context) was deliberately not pinned, per the job's Why.
