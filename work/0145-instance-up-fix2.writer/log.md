---
status: done
---
## State
Base: 656cf465cc7a59a0b6ad9aa04df2020a4aa7e97e
Done: the two red pins are green (`TestUpPostStartInspectFailureCleansUp`,
  `TestUpCleanupFailureNamesLeftover`), the ceiling clamp is in, and the
  whole-tree gate is fully green with no other case changed: `go build ./...`
  and `go vet ./...` clean, `gofmt -l .` empty, `go test ./... -count=1` ok in
  every package (instance 10.776s). Only `internal/instance/instance.go`
  changed.
Blocked: -
## Work
- read: work/0145-instance-up-fix2.writer/job.md
- read: internal/instance/instance.go (coldStart, cleanup, removeQuietly,
  decide, Up, waitReady)
- read: internal/instance/instance_test.go (the three 0144 pins at 1444/1488/
  1541, the test helpers at 236-360, and TestUpCleanupBestEffort plus
  TestUpErrorsAreJSONObjects at 1200-1270 — to check the leftover line could
  not break a green case that pins stderr shape)
- read: work/0143-instance-up-fix-review.reviewer/log.md,
  work/0144-instance-up-fix-review-pins.drafter/log.md
- read: internal/egress/egress.go (NewWithTimeout, NewRequest) — beyond the
  job list: the clamp needed to know whether the 2 s attempt budget is the
  client's `Timeout` and whether a ctx deadline propagates into the request
- read: go.mod — beyond the job list: confirmed the Go version for the
  context helpers already in use
## Changed
- internal/instance/instance.go — point 1: `coldStart`'s post-start `Inspect`
  failure and its `HostPort <= 0` path now call `cleanup(id)` (best-effort
  stop-then-remove on the cancellation-proof context) instead of
  `removeQuietly`, because `Start` already succeeded and a real daemon answers
  the remove of a running container with a 409. The `Start`-failure path keeps
  `removeQuietly` — that container never started.
- internal/instance/instance.go — point 2: `flow` gains a `leftover` field;
  `cleanup` sets it when its stop or remove fails (a `runtime.NotFound`
  remove is the container being gone, not a leftover), and `Up` renders it
  after `fail.render(stderr)` as one plain-text line —
  `blip: container <id> may have been left behind: the cleanup failed; run
  'blip instance down' to remove it`. Rendering it after the render is what
  the sharpened pin requires: the cleanup runs before the failure is decided,
  so its own line cannot precede the JSON object. Clean cleanups still print
  only the existing `stopped`/`removed` notices. Wording chosen because the
  job's trigger is "stop or remove fails": a failed stop followed by a
  successful remove leaves nothing behind, so the line says "may have been
  left behind" rather than asserting a leftover — in practice a real daemon
  refuses the remove of a still-running container, so the two failures travel
  together.
- internal/instance/instance.go — point 3: `waitReady` computes the remaining
  ceiling before each attempt and derives a per-attempt context with
  `context.WithTimeout(ctx, min(healthzAttemptTimeout, remaining))`; the
  request is built on that context and the cancel runs right after the
  attempt. The caller's ctx stays the parent (cancellation still ends the
  attempt), the 1 s dial and the client's 2 s total are unchanged, and the
  loop still stops between attempts at the 30 s deadline. An attempt begun at
  29.9 s now ends at the ceiling instead of 2 s past it. No wall-clock pin:
  the job states the 30 s ceiling has no cheap test, and the suite's healthz
  servers answer instantly or with 500, so this point is verified by the
  existing readiness cases staying green, not by a timing measurement.
## Ran
- `go build ./... && go vet ./... && gofmt -l .` -> clean, no output
- `go test ./internal/instance/ -count=1 -run
  'TestUpPostStartInspectFailureCleansUp|TestUpCleanupFailureNamesLeftover|TestUpCleanupBestEffort|TestUpUnparseableStateURL' -v`
  -> PASS: all four (and both TestUpUnparseableStateURL subtests); pin 1 and
  pin 3 green, `TestUpCleanupBestEffort` still green with the new
  leftover-scope code in place
- `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  -> clean gate; cli/config/egress/instance/read/runtime/search/state all ok
  (instance 10.776s), no test files in the four helper packages. Nothing
  regressed and no test was edited.
