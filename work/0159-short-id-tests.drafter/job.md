---
agent: drafter
files:
  - internal/instance/instance_test.go
  - internal/runtime/fake.go
---

## Why

The 2026-11-26 closing smoke measured it live: the second `up` on a
healthy recorded nerdctl container exited 5 `state_mismatch`, because
`nerdctl ps -a --filter label=… -q` lists **short ids** (12 hex chars)
while the state record carries the full 64-char id, and `decide`'s
labelled loop in `internal/instance/instance.go` compares exactly.
Docker's Engine API lists full ids and the Fake modelled docker, so no
existing unit pin can see the wire difference. These cases pin the
comparison as prefix-equal (docker CLI short-id semantics) before the
writer fixes it.

## Do

Freeze the following cases in `internal/instance/instance_test.go`,
in the file's existing idioms (`testSeedBlip`, `testWriteState`,
`testRunUp`, `testWantNoMutations`, the `TestUpStateMismatch` table
style for the mismatch case, a named `TestUp…` for the healthy cases).
The Fake needs a new fixture mode to model the wire, which you add to
`internal/runtime/fake.go` (default-neutral: every existing pin must
stay green untouched, no existing case's fixture changes):

- The Fake gains a short-id listing mode (suggest
  `ShortIDs(enable bool)` or similar): when on, `ListByLabel` answers
  the **12-char prefix** of each stored id (ids of 12 chars or fewer
  unchanged), the way `ps -q` lists abbreviated ids. The zero Fake and
  the mode-off behavior are exactly today's.
- For the case where the **state records the short form** while the
  container is stored under the full id, `Inspect` must resolve an
  id that is not an exact key by **unique prefix match** against the
  stored ids (either direction: the argument is a prefix of a stored
  id, or a stored id is a prefix of the argument) — modelling how the
  docker/nerdctl CLIs accept abbreviated ids. Exact match wins first;
  an ambiguous or non-matching id stays `NotFound`. Decide whether
  this resolution is always on or gated by the short-id mode by
  running the whole suite: every existing pin must stay green, and
  each new case must fail **for its intended reason** — a case that
  fails for another reason (e.g. `NotFound` where the fixture meant a
  healthy container) means your fixture is wrong, fix it in place.
  Record the gating decision in your log.

Cases to freeze (names are yours to fit the file's idiom):

1. **Healthy recorded container, short listed id** — Fake in short-id
   mode, seeded container with a full 64-hex-char id, state records
   that full id, labels and port agree, healthz live → today the run
   exits 5 `state_mismatch` (the live defect); the case asserts 0,
   the URL line on stdout, zero mutation calls, settings file
   untouched. Frozen red on the `state_mismatch` the exact comparison
   produces.
2. **Short id that is not a prefix of the recorded one → mismatch
   stands** — Fake in short-id mode, a seeded labelled container whose
   id shares no prefix relation with the recorded id → 5
   `state_mismatch`, no mutations. Join the existing `TestUpStateMismatch`
   table if it fits, or a sibling case.
3. **Recorded id is the short form, list answers the full one → same
   container** — container stored under the full id, the state record
   carries the 12-char prefix, list answers the full id (default
   listing, or however you construct it — the essential property is
   the strings differ in the short/long direction), labels, port and
   healthz agree → 0, URL, zero mutations. Frozen red on the exact
   comparison's `state_mismatch`.
4. **Every existing pin stays green with the Fake's default full-id
   mode** — no fixture changes; `go test ./... -count=1` must be green
   except the new red cases.

Verify each fixture through the real pipeline: the three new cases
fail today exactly as described above (cases 1 and 3 on the
`state_mismatch` of the exact comparison, case 2 already red — make
sure it fails for the prefix reason, not an accidental one), and
nothing else in the tree changes behavior. Do not fix the comparison —
that is the writer's.

Do not touch the live blip-searxng-501 container or its state file on
this machine; everything stays fake-tested.

## Read

- `internal/instance/instance.go` — `decide`'s labelled loop (the exact
  `id != inst.ContainerID` comparison the cases re-pin)
- `internal/runtime/fake.go` — the Fake you extend
- `internal/instance/instance_test.go` — `TestUpIdempotent`,
  `TestUpStateMismatch`, the helpers named above
- `work/0123-m6-instance.architect/job.md` — task 5 section (the case
  list these cases transcribe)

## Done when

- the three new cases are frozen red for their intended reasons
- every other case in the tree is green
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean
- your log records the Fake's gating decision and the measured
  failure of each new case

## Stop if

- a case cannot be produced with the Fake's fixture modes — report
  the measured obstruction and what the pin would need
- an existing pin breaks under the short-id fixture mode and cannot
  be kept green without changing its fixture
