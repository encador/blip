---
status: done
---
## State
Base: a532e6bf23eabb1da1cf1d1dbae742b466771823
Done: all five review cases transcribed; 1-2 measured red for the intended reason, 3-4 green, suite otherwise green; not committed
Blocked: -
## Work
- read: work/0154-m6-down-cli-review-pins.drafter/job.md
- read: work/0153-m6-down-cli-review.reviewer/log.md
- read: internal/instance/down.go
- read: internal/instance/instance.go
- read: internal/instance/instance_test.go
- read: internal/cli/instance_test.go
- read: internal/cli/instance.go
- read: internal/cli/cli_test.go (runCLI helper)
- read: internal/cli/search_test.go (isolate helper)
- read: internal/runtime/fake.go
- read: internal/state/state.go
- changed: internal/instance/instance_test.go - added TestDownSweepBestEffortAcrossContainers (review case 1) and TestDownRecordedFailureStillCleans (review case 2), after the existing down cases
- changed: internal/cli/instance_test.go - added testCLIWantDownUntouched plus TestInstanceDownRejectsPositional (review case 3) and TestInstanceDownRejectsUnknownRuntime (review case 4), after TestInstanceDownFlagSurface; one shared untouched-assertion helper for cases 3 and 4 (job item 5)
- ran: gofmt -l internal/instance/instance_test.go internal/cli/instance_test.go -> no output
- ran: go test ./internal/cli/ -run 'TestInstanceDownRejects|TestInstanceDownCLISuccess|TestInstanceDownFlagSurface|TestInstanceDownHelp' -count=1 -v -> PASS (green cases 3-4 pin as-is; fixture facts measured: seeded-1 seeded + record on disk, rejection leaves fake.Calls() with no mutation op and state file present)
- ran: go test ./internal/instance/ -run 'TestDownSweepBestEffortAcrossContainers|TestDownRecordedFailureStillCleans' -count=1 -v -> FAIL both, intended:
  - case 1: `stop calls 1, want 2 for two labelled containers; calls [list stop:leftover-1]` (sweep aborts at the first stop failure; second container never attempted, no remove calls)
  - case 2: `state file .../instance.json still exists after a failed stop (stat err <nil>)` (recorded branch returns before the state delete and the label sweep)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build/vet clean, gofmt no hits; cli, config, egress, read, runtime, search, state ok; internal/instance FAILs only on the two intended cases above; no other package red
- measured fixture facts pinned from the lint runs: Fake call log for the aborted sweep is exactly [list stop:leftover-1] today; under the fix it must be 2 stops + 2 removes (4 mutation calls); case 2's record path exists after the run today and must be absent; the CLI rejections record zero mutation calls on the fake and leave the record in place
