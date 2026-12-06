---
agent: reviewer
files: []
---

## Why

Narrow fix review: equal embedded settings must be exactly 0644 (including absence of setuid/setgid/sticky) at create without replacement, rewrite or moving mtime; mode already correct skips chmod. Existing settings_write error mapping and pull/stop/remove-before-provision order stay unchanged. The before-fix public sticky pin observed 01644 at create (want 0644); the one-hunk fix passes it and the full project gate with no formatter hits. Other raw special-bit combinations share the same mask and chmod path; sticky is the representative. No proof of CLI smoke yet.

## Do

Review `ee14a431bddcf1f08da93174b39d18a7dd78380e..d8ab2f606e35d38018e465594ac8e59def7a9a66` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0342-iyce_nlt/diff.patch` - patch
- `internal/instance/instance.go` - source at review head
- `internal/instance/instance_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
