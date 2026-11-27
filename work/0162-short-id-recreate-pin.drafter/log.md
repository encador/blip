---
status: done
---
## State
Base: 3db947a54a22cc3ae28e05562ca0e21073c5852e
Done: the one case is frozen in internal/instance/instance_test.go
(`TestUpStoppedShortListedIDRecreateUsesFullID`), green through the real
pipeline; the whole gate is green with an empty `gofmt -l`.
Blocked: -
## Work
- read: work/0162-short-id-recreate-pin.drafter/job.md
- read: work/0162-short-id-recreate-pin.drafter/log.md
- read: work/0161-short-id-review.reviewer/log.md (the reviewer's uncovered case 3, this job's source)
- read: internal/instance/instance_test.go (both halves: helpers `testSeedBlip`,
  `testWriteState`, `testWriteFile`, `testRunUp`, `testWantRecreate`,
  `testCallLog`, `testCountOp`, `testOnlyLabelled`; `TestUpIdempotentShortListedID`
  and `TestUpIdempotentShortRecordedID` for the short-id seeding idiom;
  `TestUpStateMismatch`; `TestUpStoppedContainerRecreates`,
  `TestUpStoppedVanishedPortRecreates` and the other `testWantRecreate` cases)
- read: internal/instance/instance.go (`decide`, `sameContainer`, `recreate`,
  `stopAndRemove`, `coldStart`)
- read: internal/runtime/fake.go (whole file: `ShortIDs`, `listedID`,
  `resolvePrefix`, `Stop`/`Remove` exact-key lookup, `Create`/`Start`)
- changed: internal/instance/instance_test.go — added one case,
  `TestUpStoppedShortListedIDRecreateUsesFullID`, placed after case 9
  (`TestUpStoppedContainerRecreates`); no other case, fixture or helper changed.
- ran: `go test ./internal/instance/ -run TestUpStoppedShortListedIDRecreateUsesFullID -count=1 -v`
  -> PASS (0.00s). Fixture lint, measured in the run (temporary `t.Logf`
  lines, printed then removed; the file has no MEASURED residue):
  - list (ShortIDs(true), seeded stopped `testFullID`) -> `"3b8f0d2a4c6e"`, len 12, == `testFullID[:12]`
  - inspect(`testFullID`) -> ID == full 64-char `testFullID`, Running=false, HostPort=46273 == the healthz port
  - call log: list, inspect(full), list, inspect(full), stop(full), remove(full), pull, create, start(fake-1), inspect(fake-1)
  - so: exit 0, URL line on stdout, recreate order stop(full)/remove(full)/create
    via `testWantRecreate`, both stop and remove carry the full Inspect id, and
    the only start is the fresh `fake-1` — no start on the recorded container.
  The case fails if either mutation call is issued with the listed 12-char id:
  `testWantRecreate` requires `stop:<full>`/`remove:<full>` in the log, and the
  explicit loop rejects any stop/remove whose id is not the full recorded one.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  -> green: build and vet silent, `gofmt -l` empty, every package ok
  (instance 14.093s, cli, config, egress, read, runtime, search, state).
- scratch: /tmp/0162/instance_test.go.bak (pre-logging copy, restored verbatim).
- no git command run; the live blip-searxng-501 container and its state file untouched.
