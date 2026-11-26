---
agent: drafter
files:
  - internal/instance/instance_test.go
  - internal/cli/instance_test.go
---

## Why

Review 0153 of writer 0152's `instance down` + CLI branch (runner
0150, task 4). Triaged: two findings discarded (no_runtime leaves
the record — DESIGN §9 maps down's own exit 4 to "no runtime /
backend failure", and deleting the record with no backend would
strand a labelled container; cancelled-ctx down exits 4 — the
9451d3b cancellation-detachment pin covers up's post-failure cleanup
only), one finding accepted with its two uncovered cases, plus two
in-scope CLI coverage cases that are already green and pin as-is.

## Do

Transcribe these five cases into the named files, in the existing
idioms (testDownSeeded, testSeedBlip, testWantDownFailure,
testCLIWantError, testCLIWithBackend). Measure the two green ones
through the real pipeline before pinning; the three red ones fail
today for the intended reason — the sweep aborts at the first
failure — and the fix lands after the freeze.

1. **Down sweeps best-effort** (red, `internal/instance/instance_test.go`):
   two seeded labelled containers, no state, `fake.Fail("stop",
   err)` — `Down` attempts stop **and** remove of both containers
   (four mutation calls recorded, NotFound tolerance unchanged),
   then exits 4 `runtime_error` (the first failure, one JSON
   object). The universal cleaner never skips a labelled container
   because an earlier one failed.
2. **Recorded failure still cleans** (red, same file): seeded
   container + state, plus a labelled leftover, `fake.Fail("stop",
   err)` — after the recorded container's stop fails, down still
   deletes the state file and still sweeps the leftover (its stop
   fails too under the injection, but it is *attempted*), exit 4
   `runtime_error`, one JSON object. A failed stop of the recorded
   container must not strand the record and the leftovers.
3. **Down rejects a positional** (green, `internal/cli/instance_test.go`):
   seeded + state, injected fake, `instance down extra` → exit 2
   `invalid_flag`, empty stdout, the container and record
   untouched (call log empty of mutations, state file still there).
4. **Down rejects an unknown runtime** (green, same file): seeded +
   state, injected fake, `instance down --runtime bogus` → exit 2
   `invalid_flag`, no mutation calls, record untouched — Down
   validates the runtime before the lock.
5. Combine 3 and 4's untouched-assertions economically; keep each
   behavior its own case. Freeze, run the suite: cases 1–2 red for
   the intended reason, 3–4 green, everything else green. Do not
   commit.

## Read

- `work/0153-m6-down-cli-review.reviewer/log.md` — the findings
  and uncovered cases
- `internal/instance/down.go` — the sweep under review
- `internal/instance/instance_test.go` — the down helpers
- `internal/cli/instance_test.go` — the CLI helpers

## Done when

- the five cases are written and measured as described (1–2 red
  intended, 3–4 green), everything else green, your log records it

## Stop if

- a case cannot be produced through the Fake pipeline — report it
