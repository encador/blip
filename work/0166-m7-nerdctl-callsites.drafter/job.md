---
agent: drafter
files:
  - internal/runtime/nerdctl_test.go
---

## Why

M7 (architect job 0163, task 1) makes `runtime.Detect` parameterless
(no ctx, no name). `nerdctl_test.go` is out of the case-freezing scope
but its Detect call sites must adjust mechanically, and the writer's
job may not name a test file — so this job makes exactly those
contract-mandated adjustments and nothing else. Also:
`docker_test.go` was just deleted (it owned the shared `imageRef`
const), so the const moves here.

## Do

In `internal/runtime/nerdctl_test.go` only:

- Change every `runtime.Detect(...)` call site to the parameterless
  `runtime.Detect()` — the two in `TestNerdctlDetect`'s subtests and
  any others. No assertion changes: the shim-on-PATH subtest still
  expects a backend whose Name() is "nerdctl" and never executed; the
  absent subtest still expects `errors.Is(err, runtime.ErrNoRuntime)`.
  The unused `context` import goes if nothing else needs it.
- Move the `imageRef` const (deleted with docker_test.go) into this
  file verbatim, with its comment, at a sensible spot near the top.
- Touch nothing behavioural: no argv pin, no fake shim shape, no
  fixture value changes.

The package will not compile after this — `runtime.Detect()` does not
exist yet; the writer's patch makes it exist. That is the expected
state, not a failure.

## Read

- work/0163-m7-single-runtime.architect/job.md — task 1 ("its Detect
  call sites adjust mechanically — no behavioural pin there changes")
- internal/runtime/nerdctl_test.go — the file you edit
- internal/runtime/runtime.go — the current Detect signature

## Done when

- only the call sites and the imageRef const changed; `gofmt` clean;
  your log records every call site touched

## Stop if

- a call site's adjustment would change an assertion's meaning
