---
agent: writer
files:
  - internal/runtime/runtime.go
  - internal/runtime/docker.go
  - internal/runtime/fake.go
  - internal/instance/instance.go
  - internal/instance/down.go
  - internal/cli/instance.go
---

## Why

M7 (architect job 0163, task 1) narrows blip to one managed runtime.
The cases are already frozen red (commit 0384f6f; nerdctl_test.go call
sites adjusted in 8ad81f0): `runtime.Detect()` is parameterless, a
passed `--runtime` must be pflag's unknown flag, the Fake's listing is
unconditionally the 12-char short-id wire, and the docker/podman
backend is gone. You make the frozen suite green.

## Do

Implement the nerdctl-only reduction exactly as the contract (0163
task 1) decides; every decision it leaves open is yours:

- `internal/runtime/runtime.go`: `Detect` becomes parameterless —
  `func Detect() (Backend, error)` — no ctx, no name: `exec.LookPath`
  finds nerdctl, found is `&nerdctlBackend{}`, absent is
  `ErrNoRuntime`. `ErrNoRuntime`'s message names nerdctl and suggests
  `--url`, and no longer names docker or podman. Delete the candidate
  machinery with it: `candidate`, `allCandidates`,
  `dockerCandidates`, `podmanCandidates`, `namedCandidates`,
  `dockerHostSocket`, `dialable`, `detectDialTimeout`, `scan`, and the
  now-unused imports. Update the package doc comment: no Engine API
  client, no §9 order — nerdctl in PATH is the detection.
- `internal/runtime/docker.go`: deleted (git rm). `docker_test.go`
  is already gone.
- `internal/runtime/fake.go`: `ShortIDs` and the `shortIDs` field are
  deleted; `listedID` answers the 12-char prefix (ids longer than 12
  chars, shorter ids unchanged) unconditionally. `Inspect`'s
  either-direction prefix resolution stays. Both port modes stay.
  Update the doc comments to match (no mode choice to describe).
- `internal/instance/instance.go` and `down.go`: `UpOptions` /
  `DownOptions` lose `Runtime`; `validRuntime` and its message are
  deleted from both; detection is `runtime.Detect()`. `ErrNoRuntime`
  maps to exit 4 `no_runtime` as today.
- `internal/cli/instance.go`: both flagsets lose `--runtime`; both
  usage texts lose the line; the `instanceUp`/`instanceDown` calls
  drop the `Runtime` field. A passed `--runtime` is then pflag's own
  unknown-flag refusal (exit 2 `invalid_flag`) — no special message.
- Doc comments stop describing docker/podman as managed backends.
  "docker-CLI shape" may stay only where it is a fact about nerdctl's
  own CLI. `nerdctl.go` is behaviourally unchanged — do not touch it.

Out of scope: doctor, search, read, `state.Instance.Backend`, the
argv pins in nerdctl_test.go, §10 settings, Windows.

The frozen cases by name (all must go green):
- internal/runtime: TestDetectNoRuntime, TestDetectIgnoresDockerHost
  (the package compiles again once `Detect()` exists)
- internal/instance: TestUpIdempotentShortListedID (the Fake's new
  default wire) and every other pin in instance_test.go
- internal/cli: TestInstanceUpRejectsRuntimeFlag /
  TestInstanceDownRejectsRuntimeFlag, the `--help` pins
  (TestInstanceUpHelp / TestInstanceDownHelp), the moved positional
  carrier, and the backend-uninjected `no_runtime` case

## Read

- work/0163-m7-single-runtime.architect/job.md — task 1, the contract
- internal/runtime/runtime_test.go, internal/instance/instance_test.go,
  internal/cli/instance_test.go — the frozen cases you must satisfy
- internal/runtime/runtime.go, docker.go, fake.go, nerdctl.go,
  internal/instance/instance.go, down.go, internal/cli/instance.go
- DESIGN §9 as edited (usage without --runtime, one-row detection
  table), §3–§5

## Done when

- `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  all green
- the task's greps are clean: no `newEngineClient` / `PortBindings` /
  `dockerCandidates` / `podmanCandidates` / `DOCKER_HOST` /
  `podman.sock` / `--runtime` anywhere under `internal/` (test data
  included — the frozen cases deliberately contain none); the only
  remaining `docker` strings in test data are the legacy record
  fixtures in internal/state/state_test.go and
  internal/cli/doctor_test.go, which you do not touch
- your log records every decision you made where the contract was
  silent

## Stop if

- a frozen case cannot be satisfied without changing its meaning —
  report the measured contradiction in your log and stop; never
  weaken a case
