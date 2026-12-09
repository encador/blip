---
agent: reviewer
files: []
---

## Why

Review source layer only; test changes reviewed separately. M21 Task 1: fixed OS-account home keyed to owner UID, read-only open/no-create flock on the managed directory itself, nonblocking exclusive; hold through all managed operations, never delete directory. Both contenders must exit 4 JSON / empty stdout / no runtime/file activity. Managed clients still only read the fixed path. Up only creates from neither record nor owner label, otherwise checks recorded backend/ID and owner, exact loopback URL, running, image label vs record and selected ref, settings digest and bytes. Preserve short-ID support. Structurally invalid refuses with down/up hint and no HTTP/mutation; orphan adopt_refused; readiness failures state_mismatch unless caller cancellation or actual runtime error (4). Clean create provisions 0644 settings and fresh secret, pulls exact ref, no image aliases/fallback; only then create/start/readiness/save and success text; healthy reuse no pull/writes. Down independently verifies recorded ID owner and always sweeps owner labels, best effort with no force/prune; scoped rm --volumes including failed cold start, first error once plus later attributable warnings, remove generated paths only, retain inode. stdout normal one-line statuses only, no success on failure; stderr JSON and warnings only. Composed help byte-identical across existing spellings and embedded at top level. Gate green on UID 501, both save failure cases executed; built CLI 18 supported spellings / top-level embedding with empty PATH and empty stderr. No real runtime/lifecycle commands. Focus on source correctness and concrete deterministic evidence, no edits (except log) or branch ops.

## Do

Review `ba92fa6db287a726472cfdfdb7c2ac29fd70c427..7d87af0cb078a054a962974ba57eb8045f2c2c09` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0403-5w31lvai/diff.patch` - patch
- `internal/instance/instance.go` - source at review head
- `internal/instance/down.go` - source at review head
- `internal/runtime/nerdctl.go` - source at review head
- `internal/state/state.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/instance/instance_test.go` - frozen test at review head
- `internal/runtime/nerdctl_test.go` - frozen test at review head
- `internal/cli/instance_test.go` - frozen test at review head
- `internal/state/state_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
