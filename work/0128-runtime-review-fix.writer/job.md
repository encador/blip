---
agent: writer
files:
  - internal/runtime/runtime.go
  - internal/runtime/docker.go
  - internal/runtime/fake.go
---

# 0128 — fix the review findings in internal/runtime (job 0123, task 1)

## Why

The review of the task-1 implementation (job 0127) found six defects;
five are now frozen as failing pins in the committed test files, the
sixth pair (Fake-only, no frozen test) is fixed on trust here. The
failing pins are the contract for this job:

- `internal/runtime/docker_test.go`:
  `TestDockerListByLabel` — the list query must carry `all=1`
  (currently failing: no `all` parameter is sent).
  `TestDockerStopAlreadyStopped` and `TestDockerStartAlreadyStopped`
  (or the already-started sibling) — a 304 from the Engine is
  "already stopped/started", i.e. success, not `engine status 304`
  (currently failing).
  `TestDockerPull`'s in-stream error subtest — a 200 body carrying
  `{"errorDetail":{…}}` / `{"error":…}` must make `Pull` return an
  error, while the progress writer still receives every byte
  verbatim (currently failing: nil error).
- `internal/runtime/runtime_test.go`:
  `TestDetectContextCancelled` — `Detect` with an already-cancelled
  context returns an error wrapping `context.Canceled`, never
  `ErrNoRuntime` (currently failing).

## Do

Fix `internal/runtime/docker.go` and `internal/runtime/runtime.go`
so those five pins go green; fix `internal/runtime/fake.go` for the
two Fake-only findings. You may not touch the test files, any other
package, or `work/`.

1. **`ListByLabel` sends `all=1`** alongside `filters` — the sweep
   and the up decision table must see stopped labelled containers.
2. **304 is success for `Start` and `Stop`** (and only those — 304
   from create/list/inspect/remove is not a documented idempotence
   answer). Keep 404 → `NotFound`, other non-2xx/304 → error naming
   the status.
3. **`Pull` scans the 200 stream for the Engine's error objects**
   (a JSON line with a non-empty `error` field, and/or
   `errorDetail`) while still forwarding every byte it reads to
   `progress` verbatim — the frozen subtest asserts the writer got
   the full scripted body byte-identical AND a non-nil error. A
   small line-buffered reader that copies bytes as they pass is the
   shape; do not buffer the whole stream before forwarding.
4. **`Detect` honours a cancelled ctx**: when the caller's context
   is already done, `scan`/`dialable` must not report "candidate
   absent" — check `ctx.Err()` and propagate it (wrapping
   `context.Canceled`/`context.DeadlineExceeded`), so a cancelled
   detection never masquerades as `ErrNoRuntime`. A cancelled ctx
   mid-chain behaves the same way.
5. **`fake.go`: `Fake.Pull` writes a progress line to its writer**
   (e.g. `Pulling <image>\n`) so the instance tests can observe
   pull progress on stderr through the Fake — task 3 pins that
   output; keep recording the ref.
6. **`fake.go`: `Fake.Create` refuses a name a live container
   already holds**, returning a 409-shaped error (an error naming
   the conflict, NOT `NotFound`), so create-before-rm ordering bugs
   fail on the Fake the way they fail on a live daemon. A removed
   container's name is free again.

Run the gate as you go and the frozen acceptance:

    go test ./internal/runtime/ -count=1

all pins green, then

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

The writer's green claim is its own loop; the runner re-runs all of
it.

## Read

- `work/0127-runtime-impl-review.reviewer/log.md` — the findings
  with evidence.
- `internal/runtime/docker_test.go`,
  `internal/runtime/runtime_test.go` — the failing pins, the exact
  contract.
- `internal/runtime/docker.go`, `internal/runtime/runtime.go`,
  `internal/runtime/fake.go` — the code under fix.
- `work/0123-m6-instance.architect/job.md` — task 3, the Fake's
  future consumers (pull progress on stderr, recorded order).

## Done when

- Every pin listed above is green, and the previously green cases
  stay green (no regression, the whole package suite passes).
- The tree gate is green: `go build ./... && go vet ./... &&
  gofmt -l . && go test ./... -count=1`.
- Exactly the three files in `files:` changed, no commits, no test
  files touched.

## Stop if

- A pin cannot be satisfied without touching the test files or
  another package → stop, name the pin, do not force it.
- A fix would contradict the task-1 contract (e.g. verbatim
  forwarding vs error scanning — both are pinned, so they must
  coexist) → stop, name the contradiction.
