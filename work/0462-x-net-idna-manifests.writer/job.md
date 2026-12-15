---
agent: writer
mode: source
files:
  - go.mod
  - go.sum
---

## Why

M25 Task 2 adopts the upstream first fixed version for the tracked IDNA advisory. Keep the Go 1.27.3 floor/toolchain and every unrelated module selection. No hostname workaround, test change, or CLI behavior change.

## Do

Use Go's module tooling to update only golang.org/x/net from v0.63.0 to v0.64.0 and clean up obsolete x/net checksums. Work only in go.mod, go.sum and this job's log; no commit or branch operation. Compare the selected modules (`go list -mod=readonly -m all`) and `go mod graph` against the base and run `task check`. Network access only for normal module tooling; do not test the vulnerability or run any live CLI request. Runner owns the advisory scan and artifact acceptance.

## Read

- `go.mod`, `go.sum`, `AGENTS.md`, `Taskfile.yml`.
- The runner captured before-state files in `/tmp/0461/{modules.before,graph.before,go.before}`. Keep worker scratch separate from these files.

## Done when

Only manifests changed, the sole selection change is the exact x/net version above, and the gate results and graph delta are in the log.

## Stop if

The update needs a Go version bump or unrelated dependency changes, the pin cannot be fetched/verified, or any requirement needs a wider file scope. Record evidence without widening scope.
