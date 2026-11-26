---
status: done
---
## State
Base: be5dedd64ca2e96a5a7a1f1e039fc7d4850c8750
Done: both review pins green, whole-tree gate green, only internal/instance/down.go changed
Blocked: -
## Work
- read: work/0155-m6-down-cli-fix1.writer/job.md
- read: internal/instance/down.go
- read: internal/instance/instance_test.go (the two red pins plus every green down case and the up best-effort/cleanup pins they must not disturb)
- read: work/0153-m6-down-cli-review.reviewer/log.md
- read: work/0154-m6-down-cli-review-pins.drafter/log.md
- read: internal/instance/instance.go (beyond Read: to see the shared `failure` type, `render`, `failAs`, `stopAndRemove` and Up's separate `cleanup` helper before choosing how down reports)
- changed: internal/instance/down.go - run now attempts the recorded container, the state delete and the whole label sweep even after a non-NotFound failure, keeps the first `*failure` and renders it once after every step; state-delete and list failures join the same first-failure slot
- changed: internal/instance/down.go - added down-local `stopAndRemoveBestEffort`: stop then remove are both attempted per id, NotFound is tolerated exactly as before, the same `stopTimeout` 5 s and plain-text action lines are used, and the first of the two failures is returned
- changed: internal/instance/down.go - the recorded branch and every sweep id use that helper; the §9 order (recorded, state delete, sweep) is unchanged
- note: the shared `stopAndRemove` returns at a failed stop, which skips the remove that `TestDownSweepBestEffortAcrossContainers` pins (4 mutation calls, 2 stops + 2 removes), so down cannot call it unchanged; Up's helper and its call sites are untouched and `instance.go` is unmodified, and the helper's contract (5 s, NotFound, wording) is reproduced in down.go
- ran: go test ./internal/instance/ -run 'TestDown' -count=1 -v -> first attempt after the loop fix: TestDownSweepBestEffortAcrossContainers FAIL, `remove calls 0, want 2 ... calls [list stop:leftover-1 stop:leftover-2]` (shared helper skipped the remove); after adding stopAndRemoveBestEffort -> PASS all TestDown cases, including both review pins
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> fully green: build and vet no output, gofmt no hits, all packages ok (cli, config, egress, instance 14.09s, read, runtime, search, state)
