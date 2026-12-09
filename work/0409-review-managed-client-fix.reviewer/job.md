---
agent: reviewer
files: []
---

## Why

Without a flag/env override and no locatable record (including account-home lookup failure), preserve the existing exit-4 `no_url` JSON hint and no payload. Do not guess an alternate path or contact runtime/HTTP if account lookup fails. This is separate from a locatable present record whose container cannot be verified (exit 4, command-specific runtime diagnostic) and from positives proving state mismatch (exit 5). This fix must not change `up`/`down` or explicit URL semantics.

The added table rows were measured through `cli.Run`: before the fix only the three missing-account expectations failed; locked healthy clients still sent exactly their existing loopback sequence and the malformed-record override tests used only the explicit endpoint, with no runtime operations. Doctor refusals omit probe-only keys and runtime findings preserve the failure reason. The literal gate and a new bounded direct live scenario passed on the final candidate. Judge the fix and coverage; do not use the live runtime.

## Do

Review `c3e5ec259e136f40d8c11018740e4f58ab046d28..96ae4c3154aeb0fb88900cd9ad1b3a182ee94cfd` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0409-1u9qmj94/diff.patch` - patch
- `internal/instance/instance.go` - source at review head
- `internal/cli/doctor_test.go` - source at review head
- `internal/cli/instance_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
