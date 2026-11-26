---
agent: reviewer
files:
  - internal/runtime/runtime.go
  - internal/runtime/docker.go
  - internal/runtime/fake.go
---

# 0127 — review the internal/runtime implementation (job 0123, task 1)

## Why

The frozen acceptance for task 1 lives in
`internal/runtime/runtime_test.go` (detection chain) and
`internal/runtime/docker_test.go` (Engine API client), committed at
27d0249. The implementation landed in one commit (3905069): the
`Backend` surface, `Detect`, the unversioned Engine API client and
the exported `Fake`. Review that implementation against the frozen
cases and the contract in `work/0123-m6-instance.architect/job.md`'s
task-1 section.

## Do

Read the patch at `/tmp/0127/diff.patch` (range
`27d0249..3905069`). Judge the change against the frozen cases and
the task-1 contract; every finding with evidence, up to five
composed uncovered cases.

Points the contract cares about, to sharpen (not replace) your own
reading:

- **Detection semantics** (DESIGN §9): a candidate counts only when
  its socket dials; an undialable `DOCKER_HOST` must fall through,
  not error; a named-but-missing backend errors wrapping
  `ErrNoRuntime` and naming it; `Detect` honours its `ctx`.
- **Engine API fidelity**: unversioned paths, ctx on every request,
  `PortBindings`/`Binds`/`ExposedPorts` shapes per the frozen
  assertions, 404 → `NotFound`, other statuses named, pull body
  streamed verbatim (success bodies never buffered or transformed),
  no Docker client library (§12), no proxy leakage on the unix
  transport.
- **The `Container.Image` pin**: both backends derive Image from
  the `com.blip.image` label (nerdctl's `.Image` is a sha — the
  shared pin); the docker client must not read `Config.Image`.
- **The Fake** (no frozen test yet — judge by the task-3 contract
  in the architect job's task-3 section): the call log must record
  order and arguments truthfully, both port modes must work, failure
  injection must not silently succeed, and the zero Fake must be
  usable. Uncovered defects here are findings with a composed case
  only if they break something task 3/4 can observe.
- **The `nerdctlBackend` stub in `runtime.go`**: intentional, task 2
  implements it; a finding only if it lets detection lie (e.g. a
  nerdctl backend whose ops pretend success).

Compose uncovered cases only from real inputs through the public
surface (`Detect`, the `Backend` methods, the exported `Fake`) — a
case a real caller cannot reach is not a finding.

## Read

- `/tmp/0127/diff.patch` - the patch under review
- `work/0123-m6-instance.architect/job.md` - task 1 (the contract),
  task 3 (the Fake's future consumers)
- `internal/runtime/runtime_test.go`,
  `internal/runtime/docker_test.go` - the frozen cases
- `DESIGN.md` §9 (detection, shapes, pins), §12 (no client library)
- `internal/runtime/runtime.go`, `internal/runtime/docker.go`,
  `internal/runtime/fake.go` - as committed

## Done when

- Every finding carries its evidence (the patch line and the case
  or contract clause it breaks), and each uncovered case is
  composed from real inputs through the public surface.
- Your log records what you checked, what you found, and what you
  found clean; status done.

## Stop if

- The patch cannot be read or does not match the range → stop, name
  the problem.
