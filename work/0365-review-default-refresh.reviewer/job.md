---
agent: reviewer
files: []
---

## Why

Eligible implicit/exact explicit `docker.io/searxng/searxng:latest` refresh once after ownership/state/running-URL guards, forwarding progress to stderr. Pull and valid local repository-target resolution before probing/reuse; healthy equal digest + settings/ref labels reuse without writes. Recreate uses resolved `repo@digest` with `--pull never` even on port retry; pin/verification before destruction, not on reuse. Selected ref remains image label and state version. Other explicit refs, readiness/caller cancellation, cold provisioning/stale cleanup, down/settings/doctor and help outside flags block must remain unchanged. Existing exact gate is green (instance 20.543s); independent runtime acceptance follows fixes. Real rootless 2.4.2 showed immutable and mutable create `.Image` stayed correct across retag; create `--pull never repo@digest` fails after a tag pull alone even if `image inspect repo@digest` finds content; registering a local alias made create work. A real wrong-alias probe with A still present under a dated ref showed native `image inspect repo@A` wrongly returned matching A from the dated ref while `images --no-trunc --format '{{json .}}'` exact `.Name=repo@A` row held B, and create actually used B. Review also judge whether the test deadline's expiry is an incorrect stand-in for ordinary readiness failure (existing flow honors caller context), and whether compatibility shims are needed. Seek any other material defects not in these measured leads; focus on task-scoped changes.

## Do

Review `8a11b82077a5cb44ed5ba4bdfe85717f7271e458..20e11e7e470817e1600d491a25c73c44257ff462` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0365-_mfdj1p1/diff.patch` - patch
- `internal/instance/instance.go` - source at review head
- `internal/runtime/runtime.go` - source at review head
- `internal/runtime/nerdctl.go` - source at review head
- `internal/runtime/fake.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/instance/instance_test.go` - frozen test at review head
- `internal/runtime/nerdctl_test.go` - frozen test at review head
- `internal/cli/cli_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
