---
agent: reviewer
files: []
---

## Why

Review the test layer of M21 Task 1, including whether the freeze accidentally lost still-required legacy coverage. Source and source fixes already reviewed separately. Patch is large mainly because one instance test file consolidated superseded recreate/stale/locking cases; read by file or slices. Settled outcomes: cold exact default/digest pull and create (embedded 0644, fresh secret, readiness then save), then read-only healthy reuse unaffected by tag drift, normal text stdout only and quiet stderr; structural invalid state/refusal without HTTP or mutation, reuse unreadiness exit 5 but cancellation exit 4, failed cold pull/start/save plain starting line and JSON plus only attributable warning; fixed account home/no env fallback, shared read-only fail-fast directory lock with no runtime/managed writes when contended; Down verifies recorded owner independently and sweeps labels, stop/removes only attributable containers with rm --volumes, generated files only, keep directory inode, first failure once and later attributable warnings, no stdout on failure. Preserve client behavior beyond fixed path, existing routing surfaces, and still-relevant prior behavior. Static production account lookup measured under passwd-file-only scratch overlay: absolute home, missing UID, relative home behaved as required with decoy env. Gate has executed both state-save failure rows at non-root UID 501; built CLI verified 18 supported help positions and top-level embedding. No real managed runtime or account state is authorized. Look for material defects or coverage, not literal matching of formatting choices.

## Do

Review `f439691ca8e37a26fd934b0860413fb38c8baaab..654b3e244efdd9b142ca524ddc9dbefa5605a647` against the settled rules in this job.

Acceptance (context only): `go test ./... -count=1`


## Read

- `/tmp/pi-reviewer-0405-yn93i0pg/diff.patch` - patch
- `internal/instance/instance_test.go` - source at review head
- `internal/runtime/nerdctl_test.go` - source at review head
- `internal/cli/instance_test.go` - source at review head
- `internal/state/state_test.go` - source at review head
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/config_test.go` - source at review head
- `internal/cli/search_test.go` - source at review head
- `internal/cli/doctor_test.go` - source at review head
- `internal/config/config_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
