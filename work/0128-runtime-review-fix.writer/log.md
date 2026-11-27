---
status: done
---
## State
Base: 8715958f08de7b6a2e803b2a277a6f41a98f8135
Done: all five frozen pins plus the two Fake-only findings fixed; internal/runtime suite and the whole-tree gate green; no test file or path outside `files:` touched.
Blocked: -
## Work
- read: work/0128-runtime-review-fix.writer/job.md (the task and its files: list)
- read: work/0127-runtime-impl-review.reviewer/log.md (the six findings with location and evidence)
- read: internal/runtime/docker_test.go, internal/runtime/runtime_test.go (the frozen pins: list `all=1`, 304 on start/stop, in-stream pull error with verbatim progress, cancelled ctx in Detect)
- read: internal/runtime/docker.go, internal/runtime/runtime.go, internal/runtime/fake.go (the code under fix)
- read: work/0123-m6-instance.architect/job.md (task 1 library/contract surface, task 3 for the Fake's future consumers: pull progress on stderr, recorded order, recreate path)
- changed: internal/runtime/docker.go - ListByLabel sends all=1 beside filters so stopped labelled containers are visible to adoption and the down sweep
- changed: internal/runtime/docker.go - new okOrNotModified helper; Start and Stop accept 304 as "already started/stopped" and return nil, every other non-2xx still goes through statusError (404 -> NotFound, others name the status); create/list/inspect/remove stay 2xx-only
- changed: internal/runtime/docker.go - Pull replaced io.Copy with a line-buffered ReadBytes loop: each chunk is written to progress byte-identically as it arrives, the same line is decoded (non-empty `error` or `errorDetail.message`) and the pull fails after the stream is drained; nil writer still means io.Discard, 500/404 paths unchanged
- changed: internal/runtime/runtime.go - scan now returns (Backend, error) and checks ctx.Err() at the top of every candidate and after the loop, so a cancelled ctx is an error wrapping context.Canceled, never ErrNoRuntime; dialable returns (bool, error) and distinguishes the caller's ctx being done (propagated) from its own 250 ms dial timeout (absent candidate); Detect propagates the error for both the auto and named paths
- changed: internal/runtime/fake.go - Fake.Pull writes `Pulling <image>\n` to a non-nil progress writer (nil still fine) while keeping the ref in Pulled() and the call log; write failure surfaces as an error
- changed: internal/runtime/fake.go - new nameConflict helper: Create refuses a non-empty name a container still holds with an error naming 409 and the name (not NotFound, not wrapping it); Remove frees the name again; empty (unnamed) specs never conflict
- ran: go test ./internal/runtime/ -count=1 -> FAIL before the changes, the five pinned failures exactly as the job lists them (list all="", Stop 304, Start 304, Pull in-stream error nil, Detect cancelled -> ErrNoRuntime)
- ran: gofmt -l internal/runtime/ && go vet ./internal/runtime/ && go test ./internal/runtime/ -count=1 -> no gofmt hits, vet clean, ok github.com/encador/blip/internal/runtime
- ran: go test ./internal/runtime/ -count=1 -overlay /tmp/0128-fake/overlay.json -run TestProbeFakeFixes -> PASS; the probe lived only in /tmp (added to the package through `go test -overlay`, no repo file) and checked the unfrozen Fake fixes: pull progress names the image, Pulled() records it, nil writer no panic, create-over-live-name is a 409 error and not NotFound, Remove frees the name, unnamed creates never conflict
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> gate green (gofmt output empty, all packages ok, cli/config/egress/read/runtime/search/state pass)
