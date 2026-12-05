---
agent: reviewer
files: []
---

## Why

Real rootless nerdctl 2.4.2 native inspect of `repo:latest` can return two identical SHA-256 digest lines after registering `repo@digest`. Observed both after first create and after a same-target registry pull, where the previous artifact returned exit 4 pull_failed. Retag to A while B alias existed returned only A repeated, not B. This patch should honor agreeing lines but reject conflicting lines (and empty/malformed identities still fail caller validation); local stderr errors preserved. Exact Name alias validation is a different operation, duplicate exact Name rows there remain invalid. Runner independently ran exact gate green, including duplicate healthy reuse, mixed-digest failure and alias table; rerunning live isolated artifact now. Review only this narrow change.

## Do

Review `d9513baee62bbde78ecabd4f7982e1ac5cc3c3d3..0ac8c1890f40d786ad8fa98c186cd88ef1769815` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0375-op5vs7d5/diff.patch` - patch
- `internal/runtime/nerdctl.go` - source at review head
- `internal/instance/instance_test.go` - frozen test at review head
- `internal/runtime/nerdctl_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
