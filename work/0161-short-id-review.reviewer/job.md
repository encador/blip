---
agent: reviewer
files: []
---

## Why

The closing smoke measured that `nerdctl ps -a --filter label=… -q`
lists 12-char short ids while the state record carries the full
64-char id, and `decide`'s labelled loop compared exactly — a healthy
recorded container exited 5 `state_mismatch`. The patch under review
fixes the comparison to prefix-equal (docker CLI short-id semantics);
the frozen cases pin both directions and the standing mismatch.

Measured wire facts the change rests on (2026-11-26 closing smoke,
live nerdctl): the second `up` on a healthy recorded container exited
5 with `container <12-char> carries com.blip.searxng=<uid> but is not
the recorded <64-char>`; docker's Engine API lists full ids (so the
Fake's default mode models docker, its `ShortIDs` mode models
nerdctl's `ps -q`). The docker and nerdctl CLIs accept either form of
an id for the same container.

## Do

Read the patch at `/tmp/0161/diff.patch` (range `6eb9fd65b33dbcc5bfea41a416556f2b54b85320..3db947a54a22cc3ae28e05562ca0e21073c5852e`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

The frozen cases in `internal/instance/instance_test.go` are the
contract: `TestUpIdempotentShortListedID` (short listed, full
recorded → 0, zero mutations), `TestUpIdempotentShortRecordedID`
(full listed, short recorded → 0), `TestUpStateMismatch`'s short-id
row (no prefix relation → 5 stands), and every pre-existing pin
unchanged in the Fake's default full-id mode. The Fake's
`ShortIDs`/prefix-resolving `Inspect` fixture mode (commit 6eb9fd6)
is drafter plumbing outside this patch's range — flag it only if the
patch's correctness depends on a defect in it.

Judge in particular: the prefix comparison's edge behaviour (empty
ids, one-char prefixes, a listed id that prefixes *two* recorded
candidates — constructible or not through the real `up` flow), whether
any other comparison in `decide` or in `down` still compares ids
exactly where the wire form can differ, and whether the fix can let a
genuinely different container pass as the recorded one.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

## Read

- `/tmp/0161/diff.patch` - the patch under review
- `internal/instance/instance.go` - changed by the patch
- `internal/instance/instance_test.go` - the contract
- `internal/runtime/fake.go` - the fixture mode the frozen cases use
- `work/0123-m6-instance.architect/job.md` - task 5 (the contract's case list)

## Done when

- every finding carries evidence from the patch or a measured probe
- your log records the verdict and any uncovered cases

## Stop if

- the patch cannot be judged without facts outside your reach
