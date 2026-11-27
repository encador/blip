---
status: done
---
## State
Base: 1ac34ea5862397dec736a551f349c8dee3d43cc4
Done: both review-0156 composed cases transcribed, measured green; full gate green
Blocked: -
## Work
- read: work/0157-m6-down-cli-fix-pins.drafter/job.md
- read: work/0157-m6-down-cli-fix-pins.drafter/log.md
- read: work/0156-m6-down-cli-fix-review.reviewer/log.md (Findings + Uncovered)
- read: internal/instance/down.go
- read: internal/instance/instance_test.go (imports/helpers 20-420, down helpers and cases 1855-2309)
- read: internal/state/state.go (Load/DefaultPath)
- read: internal/runtime/fake.go (Fail/FailNext, ListByLabel/Stop/Remove/record)
- changed: internal/instance/instance_test.go - added TestDownStateRemoveFailureStillSweeps and TestDownFirstFailureWinsAndSweepContinues after TestDownRecordedFailureStillCleans; no other content touched
- ran: go test ./internal/instance -run 'TestDownStateRemoveFailureStillSweeps|TestDownFirstFailureWinsAndSweepContinues' -count=1 -v -> both PASS
- ran: same pair with a temporary t.Logf measurement (reverted from a /tmp copy) -> see "Measured" below
- ran: go test ./internal/instance -run 'TestDown' -count=1 -> ok (all 11 down cases)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> clean; every package ok
## Measured
Fixtures run through the real Down flow with runtime.Fake; output is the
temporary measurement printing, the assertions are the frozen ones.

1. TestDownStateRemoveFailureStillSweeps
   fixture: instance.json is a non-empty directory (keep.json inside), one
   seeded labelled container leftover-1, no record readable.
   call log: [list stop:leftover-1 remove:leftover-1]
   stderr plain lines: "blip: stopped container leftover-1", "blip: removed
   container leftover-1"
   JSON message: "remove .../blip/instance.json: remove
   .../blip/instance.json: directory not empty" -- code runtime_error,
   exactly one object, exit 4, stdout empty.
   Case facts line up: sweep ran and mutated, exit 4 with the state-path
   remove failure named.

2. TestDownFirstFailureWinsAndSweepContinues
   fixture: recorded seeded-1 + its state file + labelled leftover-2,
   fake.Fail("stop") (both stops fail; no remove injection).
   call log: [stop:seeded-1 remove:seeded-1 list stop:leftover-2
   remove:leftover-2]
   JSON message: "stop container seeded-1: engine said no" -- code
   runtime_error, exactly one object, exit 4, stdout empty.
   state file deleted; both removes succeeded (testNoLabelled: none left).
   Case facts line up: first failure reported, state deleted, every
   container attempted, leftover removable despite its failed stop.

## Notes
- No assertion drifted: each check maps to a case line in the job's ## Do.
  The job's "adjust the injection as needed" was not needed: Fail("stop")
  leaves removes working, which is exactly the pinned shape.
- Both cases were green on the current tree before freezing; no ## Stop if
  condition arose.
