---
status: done
---
## State
Base: 937e6396581941cebb1cd88b7e91f26e4cdb51fd
Done: both pins green, whole-tree gate fully green (build, vet, gofmt, all packages), no other behaviour changed; only `internal/instance/instance.go` touched
Blocked: -
## Work
- read: work/0148-instance-up-fix3.writer/job.md
- read: work/0148-instance-up-fix3.writer/log.md (the stamped base)
- read: internal/instance/instance.go (whole file: `Up`'s leftover render, `flow`, `stopAndRemove`, `coldStart`, `cleanup`, `removeQuietly`)
- read: internal/instance/instance_test.go (pins 1589-1822, plus the neighbouring green rows 1230-1350 `TestUpCleanupBestEffort`, `TestUpCleanupSurvivesCancelledContext` and 1530-1587 `TestUpCleanupFailureNamesLeftover`)
- read: work/0146-instance-up-fix2-review.reviewer/log.md (the two findings this job fixes)
- read: work/0147-instance-up-fix2-review-pins.drafter/log.md (measured red shapes, fixture and after-object assertions, 2c decision)
- read: internal/runtime/fake.go (whole file: `record` checks injection after logging the call, so an injected `start` error leaves the created container stopped and labelled; `Stop` succeeds for an unstarted container that exists; `Remove` deletes on success)
- changed: internal/instance/instance.go - Start-failure path routed through `f.cleanup(id)` instead of `removeQuietly(id)`, so the created container is stopped then removed on the cancellation-proof ctx and a refused remove is named after the error object like every other post-create path (fix 1)
- changed: internal/instance/instance.go - `cleanup` now lets the remove decide `f.leftover`: set only on a non-NotFound remove error, cleared on a successful remove; the stop's own error neither sets nor keeps it, and NotFound on either op stays silent; doc comment rewritten to say so (fix 2)
- changed: internal/instance/instance.go - deleted `removeQuietly`, dead once the Start-failure path moved to `cleanup` (no other caller; grep over `*.go` showed only its definition and that call site)
- ran: `go test ./internal/instance/ -count=1 -v -run 'TestUpStartFailureNamesLeftover|TestUpCleanupLeftoverIsTruthful'` after the edit -> pin 1 PASS, 2a PASS, 2b PASS, 2c PASS
- ran: `go test ./internal/instance/ -count=1 -v -run 'TestUpStartFailureNamesLeftover|TestUpCleanupLeftoverIsTruthful|TestUpCleanupFailureNamesLeftover|TestUpCleanupBestEffort|TestUpCleanupSurvivesCancelledContext'` -> all PASS (the both-fail naming pin, best-effort pin and cancelled-ctx pin unchanged and still green)
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> BUILD_OK, VET_OK, GOFMT_OK (no output), cli/config/egress/instance/read/runtime/search/state all ok; instance 13.78s
- ran: `go test ./... -count=1` re-run after the doc-comment rewording -> same, fully green
- ran: `go test ./internal/instance/ -count=1 -v -run 'TestUpStartFailureNamesLeftover|TestUpCleanupLeftoverIsTruthful'` final -> 1 PASS, table (2a/2b/2c) PASS

## Fixes, per the job's points

1. **Start-failure path names its leftover.** `coldStart`'s `Start` branch called `removeQuietly`,
   which removed without a stop and recorded nothing. Measured before the change (per 0147): stderr ended
   with the `start_failed` object and nothing after it while `fake-1` stayed labelled. It now calls
   `f.cleanup(id)`: stop (harmless on a never-started container) then remove on `context.WithoutCancel`,
   and `Up` renders the leftover line after the error object when the remove was refused. Pin 1 passes with
   the container still labelled under the created id and named after the object.

2. **The leftover line is truthful.** `cleanup` had `f.leftover = id` on each non-NotFound error and no
   clearing, so "stop fails, remove succeeds" still claimed "may have been left behind" (0147's measured
   2a shape). Now only a non-NotFound **remove** error sets `f.leftover`; a successful remove sets it to
   `""`; NotFound from either op prints no notice and names nothing. This keeps the truthful cases truthful:
   both ops failing still names the container (`TestUpCleanupFailureNamesLeftover`, green), stop-fail/
   remove-succeed no longer names it (2a, now green), and nothing changed for 2b/2c.

No green row had to change: the three older cleanup pins and every other case in the suite ran unchanged
and green.
