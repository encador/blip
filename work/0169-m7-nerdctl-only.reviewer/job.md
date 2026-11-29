---
agent: reviewer
files: []
---

## Why


## Why

M7 task 1 (architect 0163): nerdctl-only reduction — docker/podman
deleted with the Engine API client and socket machinery, `Detect`
parameterless, `--runtime` gone from up/down, the Fake's listing
unconditionally the 12-char short-id wire. The cases were frozen red
before the writer round (work/0165, call sites work/0166); this is
the cold audit of the delivered patch against the contract's 10
cases.

## Do

Read the patch at `/tmp/0169/diff.patch` (range `026413b765b9cb7c7c94b1faa705f2092bf861b5..fdfc3cc3c49a4d2c8ca3d235b3ee40b534d47099`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0169/diff.patch` - the patch under review
- `internal/runtime/runtime.go` - changed by the patch
- `internal/runtime/docker.go` - changed by the patch
- `internal/runtime/docker_test.go` - changed by the patch
- `internal/runtime/fake.go` - changed by the patch
- `internal/runtime/nerdctl_test.go` - changed by the patch
- `internal/runtime/runtime_test.go` - changed by the patch
- `internal/instance/instance.go` - changed by the patch
- `internal/instance/down.go` - changed by the patch
- `internal/instance/instance_test.go` - changed by the patch
- `internal/cli/instance.go` - changed by the patch
- `internal/cli/instance_test.go` - changed by the patch
- `internal/cli/cli.go` - changed by the patch
- internal/runtime/runtime_test.go,internal/instance/instance_test.go,internal/cli/instance_test.go,internal/runtime/nerdctl_test.go - the contract


## Done when

- every finding carries measured evidence and names the case or pin
  it breaks; at most five composed uncovered cases
