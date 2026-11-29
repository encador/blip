---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

The review of task 8 (`work/0285-instance-robust.reviewer/log.md`) found no defects but four uncovered edges of the landed change; the runner pins three of them (the fourth — down under a dead context — is discarded as a composition of already-pinned down semantics: `TestDownRecordedFailureStillCleans` pins the record-always-deleted order, and a dead context is one more way a stop fails). The implementation is on the branch (commit 75ea5d3); these cases are expected **green** — they pin already-correct behaviour so the edges are frozen, not red. If a case measures red, stop and write the measurement in `Blocked:` — the runner decides the fix, you do not edit the implementation.

## Do

Pin these cases in `internal/instance/instance_test.go`, in the task-8 section's idioms. Measure each through the real pipeline before pinning (run it, record the measured outcome in your log — these are green pins, so the measurement is the confirmation).

1. **Recreate whose stop fails after a successful pull** (two subrows, one test): a healthy running recorded container whose settings-sha256 label differs (the recreate reason), and:
   - `fake.Fail("stop", …)` → exit 4 `runtime_error` naming the stop, **no remove and no create** in the call log, the recorded container still running, and `instance.json` byte-identical to what it was (the recorded container still exists, so the state-deletion rule must not fire — measure the bytes before and after);
   - `fake.Fail("remove", …)` with the stop allowed to succeed → exit 4 `runtime_error` naming the remove, the stderr plain-text "stopped container" line present, the recorded container stopped but still present under the label, no create, and the record still in place (the flow never removed it). Assert the call order pull before stop (the recreate's pull-first order, pinned on a stop-failure path).
2. **Backend mismatch checked before the stale-record cold start**: a state record with `Backend: "podman"` whose recorded id the backend does not know and nothing carries the owner label → exit 5 `state_mismatch` with the `blip instance down` hint, zero mutation calls, and the record left exactly as it was. The existing backend-mismatch case covers only a live container; this pins the ordering — the refusal wins even though a cold start would otherwise be safe.
3. **A malformed record is refused and kept**: write `{` to `instance.json`, with a healthy labelled container also seeded (so the run cannot fall into the no-state branch), and a second subrow with an incomplete record (`{"url":"…"}` naming no container_id) → exit 5 `state_mismatch`, zero mutations, and the record's bytes unchanged in both rows.

Run the whole package afterwards: every existing case stays green, nothing outside your additions changes.

## Read

- `work/0285-instance-robust.reviewer/log.md` — the uncovered cases
- `internal/instance/instance_test.go` — the task-8 section's idioms (`testSeedBlip`, `testWriteState`, `testWantFailure`, `testWantNoMutations`, `testCallLog`, `testOnlyLabelled`)
- `internal/instance/instance.go` — `recreate`, `decide` (the order the cases pin)

## Done when

- The three cases are pinned, each measured green through the real pipeline, the whole package green, the tree carrying only this file and your log.

## Stop if

- Any case measures red — write the case, the measured outcome and the failing assertion in `Blocked:` and stop.
