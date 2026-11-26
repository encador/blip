---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Review 0139 of the task-3 implementation surfaced real-input-reachable
defects the frozen suite cannot see (the Fake ignores ctx and keeps
HostPort on stopped containers). These are the triage pins: failing
cases that name the fixes. The reviewer's other findings were triaged
by the runner (discarded or already-decided) — only these five become
tests.

## Do

Add these cases to `internal/instance/instance_test.go` in the file's
existing idioms and helpers. They join the suite; they are expected
red against the current implementation (except the last, which may
already be green — a coverage pin for a registered code with no pin
at all; verify which it is and note it in your log).

1. **Cleanup is best-effort** (finding: a failed readiness-cleanup
   stop skips the remove entirely, leaving a labelled container the
   next `up` then refuses as adopt_refused): cold start, healthz
   always 500, ctx ~2 s, `fake.Fail("stop", err)` armed → exit 4
   `start_failed` **and** the created container is removed anyway (no
   labelled container left in the Fake). The stop failure must not
   prevent the remove.

2. **Cleanup survives a cancelled ctx** (finding: cleanup runs on the
   caller's ctx, which is dead at that point; a real backend honours
   ctx and both stop and remove fail): build a ctx-cancelling wrapper
   around the Fake — a small `runtime.Backend` implementation in the
   test file that forwards every op to the Fake but returns
   `ctx.Err()` first whenever `ctx.Err() != nil`. Cold start, healthz
   always 500, ctx cancelled (or deadline ~2 s) → exit 4
   `start_failed`, and **no labelled container left**: the wrapper's
   stop/remove must see a live context, so the flow must clean up on
   a context the cancellation does not reach
   (`context.WithoutCancel`-shaped). The wrapper's cancel-guard must
   apply to stop and remove (the cleanup ops), and to nothing it
   cannot express — keep the wrapper minimal.

3. **Settings mode enforced on rewrite** (finding: `os.WriteFile`'s
   mode applies only at create, so a pre-existing 0600 file rewritten
   on a byte difference stays 0600): put a settings file on disk
   with **differing** bytes at mode 0600, cold start → exit 0 and the
   file's mode is 0644 afterwards.

4. **A stopped container's vanished port is a recreate, not a
   mismatch** (finding: a real daemon reports no HostPort for a
   stopped container, and the flow compares the state url port before
   the Running check, giving exit 5 where §9 pins stop/rm/cold
   start): seed a **stopped** labelled container whose `HostPort` is 0
   and whose labels match, with an agreeing state record (url port
   non-zero, e.g. the healthz port) — the docker-observed shape →
   exit 0 via recreate (stop, remove, create recorded), not 5.

5. **settings_write pin** (the registered code had no case): cold
   start where the settings path cannot be written — create
   `$XDG_STATE_HOME/blip/settings.yml` **as a directory** (seed a
   stale settings label mismatch instead if that is the more natural
   composition; the simplest cold-start block is fine) → exit 5,
   code `settings_write`, and **no pull, no create** recorded (the
   settings write precedes them).

Verify each pin's failure reason is the defect (run them against the
current tree: 1, 2, 3, 4 red for exactly the finding; 5 may be green —
record which). Keep the whole-tree gate otherwise green
(`go build ./...`, `go vet ./...`, `gofmt -l .`, M1–M5 packages). Do
not commit; report the measured red/green per pin.

## Read

- `work/0139-instance-up-review.reviewer/log.md` — the findings
- `internal/instance/instance_test.go` — existing idioms/helpers
- `internal/instance/instance.go` — the implementation under pin
- `internal/runtime/fake.go`, `internal/runtime/runtime.go` (Backend)

## Done when

- the five cases exist in the file's idioms, each failing (or, for
  pin 5, passing) for the measured reason stated in your log
- `go build ./...` clean, `gofmt -l .` empty, all other packages and
  cases green

## Stop if

- a pin cannot be expressed through the Fake + a minimal wrapper
  Backend — report the measured conflict, do not widen the harness
