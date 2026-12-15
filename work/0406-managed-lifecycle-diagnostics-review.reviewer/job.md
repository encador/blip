---
agent: reviewer
files: []
---

## Why

Review a bounded final source fix and test follow-ups. A zero-exit nerdctl rm --volumes can leave anonymous volumes; the installed binary (read as bytes, not invoked) contains the diagnostic `failed to remove anonymous volumes %v`. Return that diagnostic as a typed VolumeWarningError, not clean success, and never present unrelated stderr chatter as the warning. Down reports the first failure once and still attributes a later volume warning exactly once; teardown behavior is unchanged in this slice. Pins verify runtime argv and typed diagnostic, later-warning behavior at Down's boundary, JSON-only failure stderr with no cleanup warning when no container remains, retry through temporary 500 and redirect to direct 204 and save, and refuse stopped record with no published port. Gate passed after source fix and relevant focused checks passed after final fixture adjustment. No real runtime invocation or managed-state access. Review scoped patch; no changes except log.

## Do

Review `654b3e244efdd9b142ca524ddc9dbefa5605a647..fdd798aae4bdbf33d2b7a6618778d08bd0984c57` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0406-ows9wl2o/diff.patch` - patch
- `internal/runtime/nerdctl.go` - source at review head
- `internal/runtime/nerdctl_test.go` - source at review head
- `internal/instance/instance_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
