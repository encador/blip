---
agent: writer
files:
  - internal/runtime/nerdctl.go
---

## Why

The review of the nerdctl backend (job 0132) found that Start, Stop
and Remove pass nerdctl's missing-container error through unmapped:
only Inspect wraps the NotFound sentinel. Docker parity requires the
mapping (docker.go's Start/Stop/Remove all wrap 404 → NotFound via
statusError), and task 4's `down` tolerates NotFound at every step.
Measured against real nerdctl 2.4.2: `start`/`stop`/`rm` of a
missing id exit 1 with stderr
`level=fatal msg="1 errors:\nno such container: <id>"` — "no such
container", while inspect says "no such object".

## Do

Make `internal/runtime/nerdctl.go` map the missing-container case to
the NotFound sentinel for every operation, not just Inspect:

- A shared classifier recognizing both measured phrases — "no such
  object" (inspect) and "no such container" (start/stop/rm; also the
  docker-CLI phrase "no such container" generally) — applied to a
  failed invocation's stderr (exit 1).
- Start, Stop, Remove wrap NotFound on that shape, in the same
  `runtime: nerdctl <op>: %w: <stderr>` error idiom Inspect already
  uses.
- Inspect keeps its current behaviour (the "no such object" pin is
  frozen); Create is unchanged (its missing-image failure is not a
  not-found container).
- Optionally tighten `allocationShaped` by dropping the bare
  `"bind:"` marker: the measured allocation failure already matches
  "address already in use", and no measured real failure carries
  `bind:` without an allocation phrase (job 0133's green pin guards
  the name-clash single-invocation behaviour). Do not reorder or
  weaken the remaining markers.

Only `internal/runtime/nerdctl.go` changes. The frozen suite
`internal/runtime/nerdctl_test.go` — including the new pins from
commit 0133 — must go fully green unmodified; the full gate must
pass: `go build ./... && go vet ./... && gofmt -l . && go test ./...
-count=1`.

## Read

- `internal/runtime/nerdctl_test.go` — the frozen pins, including
  `TestNerdctlStartStopRemoveNotFound` (the failing pin this job
  fixes) and `TestNerdctlCreateNonAllocationFailure` (green, must
  stay green).
- `internal/runtime/nerdctl.go` — `invokeNerdctl`'s result shape and
  Inspect's existing NotFound idiom.
- `internal/runtime/docker.go` — the parity reference (statusError).
- `work/0133-m6-nerdctl-review-pins.drafter/log.md` — the measured
  stderr shapes.

## Done when

- the whole frozen suite is green unmodified, the full gate passes,
  the tree contains only your file and your log.

## Stop if

- the fix cannot satisfy the failing pin without touching files
  outside your scope or editing the tests — report it.
