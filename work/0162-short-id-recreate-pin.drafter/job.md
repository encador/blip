---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

The reviewer of the short-id comparison fix (work/0161) raised one
uncovered case worth pinning: no existing case combines the Fake's
short-id listing mode with the recreate path. A stopped labelled
container whose list answer is the 12-char short id is a real wire
situation (host reboot under nerdctl), and the recreate path's
stop/remove ids come from `Inspect` — the full id — never the listed
short one.

## Do

Freeze one case in `internal/instance/instance_test.go`, in the
file's existing idioms (`testSeedBlip`, `testWriteState`,
`testRunUp`, `testWantRecreate`, `fake.ShortIDs`):

- **Stopped recorded container, short listed id → recreate, ids from
  inspect** — Fake in `ShortIDs(true)` mode, seeded stopped container
  with a full 64-hex-char id, state records that full id, labels and
  port agree, healthz live → exit 0, URL line on stdout, recreate
  order stop/remove/create pinned by `testWantRecreate`, and the
  stop and remove calls carry the **full** recorded id (the Inspect
  id), not the 12-char listed one; no `start` call on the recorded
  container.

Verify the fixture through the real pipeline before freezing: the
case must pass against the current tree (HEAD 3db947a) — this is a
coverage pin of already-correct behaviour, not a red case. If it
fails, report the measured failure in your log and stop: do not fix
source, that is the runner's to dispatch.

Only this one case; no other case, fixture or file changes. Do not
touch the live blip-searxng-501 container or its state file.

## Read

- `internal/instance/instance_test.go` —
  `TestUpIdempotentShortListedID` (the short-id seeding idiom),
  `TestUpStateMismatch`, the recreate cases that use
  `testWantRecreate`
- `internal/instance/instance.go` — `decide`'s recreate path and
  `sameContainer`
- `internal/runtime/fake.go` — `ShortIDs`
- `work/0161-short-id-review.reviewer/log.md` — the reviewer's case 3

## Done when

- the case is frozen and green through the real pipeline
- the whole gate is green, tree clean
- your log records the measured run

## Stop if

- the case fails against HEAD — report the measured failure, do not
  fix source
