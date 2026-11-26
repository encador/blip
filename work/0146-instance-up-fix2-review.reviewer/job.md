---
agent: reviewer
files: []
---

## Why

The second fix round of task 3 (runner 0136): the post-start
failure paths now stop before removing, the failed cleanup names the
leftover container on stderr after the error object, and each poll
attempt is clamped to the remaining ceiling. Reviews 0139 and 0143
covered the base implementation and round 1; this judges round 2
only — a small diff, so hunt hard for what it may have broken.

## Do

Read the patch at `/tmp/0146/diff.patch` (range `c5c6562bde9209c6ce9b57de99ea73a7525e3699..8a6ccd733e6bda77b3f8e80a58b01a9195a2646d`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Hunt in particular: the new `leftover` plumbing (is it set on every
cleanup path and printed exactly once, never on a clean run; does a
NotFound remove clear it); the per-attempt context clamp (does the
caller's cancellation still win immediately; can a clamped attempt
starve a fast 200 under a nearly-spent ceiling; does the poll still
honour the 2 s attempt budget); the Start-failure path keeping
remove-without-stop (correct only while the container never ran).

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0146/diff.patch` - the patch under review
- `internal/instance/instance.go` - changed by the patch
- `internal/instance/instance_test.go` - changed by the patch
- internal/instance/instance_test.go - the contract


## Done when
