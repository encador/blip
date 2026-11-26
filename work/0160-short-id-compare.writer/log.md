---
status: done
---
## State
Base: 6eb9fd65b33dbcc5bfea41a416556f2b54b85320
Done: labelled-id comparison in `decide` is prefix-equal via a new `sameContainer` helper; the two red short-id cases pass, the `TestUpStateMismatch` short-id row and every other pin stay green, and the full gate is green with a clean `gofmt`/`go vet`.
Blocked: -
## Work
- read: `work/0160-short-id-compare.writer/job.md`, `work/0160-short-id-compare.writer/log.md` - the task and its stamped base
- read: `internal/instance/instance.go` - `decide`'s labelled loop, the `id != inst.ContainerID` test to fix
- read: `internal/runtime/fake.go` - the `ShortIDs` / prefix-resolving `Inspect` fixture mode, to confirm the frozen cases are constructible without touching it
- read: `internal/instance/instance_test.go` (the three frozen cases and their fixture constants, via `grep`) - `TestUpIdempotentShortListedID`, `TestUpIdempotentShortRecordedID`, `TestUpStateMismatch`'s short-id row, plus `testFullID`/`testOtherFullID` (both 64 hex chars) and `testWantNoMutations`; needed to check that the mismatch row's two 12-char prefixes share no prefix relation in either direction, which they do not (`3b8f0d2a4c6e` vs `9a1c5e7b3d0f`)
- changed: `internal/instance/instance.go` - the labelled loop now calls `!sameContainer(id, inst.ContainerID)` instead of the exact `id != inst.ContainerID`, so a 12-char listed id and the recorded full id name the same container
- changed: `internal/instance/instance.go` - added `sameContainer(a, b)`, equal or either a prefix of the other, with the comment naming the wire fact (nerdctl `ps -a --filter label=… -q` lists 12-char short ids while the state record carries the full 64-char id); an empty id is guarded to match only itself so a blank listed id cannot swallow a mismatch. Nothing else changed: no message wording, no label/port/digest comparison, no `down`.
- changed: `internal/runtime/fake.go` - not touched: the drafter's `ShortIDs`/`resolvePrefix` mode made both frozen cases constructible as written, so the scope's conditional correction was not needed
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> clean: no build or vet output, no `gofmt -l` hits, all packages `ok` (`internal/cli`, `config`, `egress`, `instance` 14.082s, `read`, `runtime`, `search`, `state`)
- ran: `go test ./internal/instance/ -count=1 -run 'TestUpIdempotentShortListedID|TestUpIdempotentShortRecordedID|TestUpStateMismatch' -v` -> PASS for both short-id pins, PASS for all six `TestUpStateMismatch` rows including `short_id_that_is_not_a_prefix_of_the_recorded`
- note: the dispatch message asked me to commit; the job file and the writer instructions both say the commit and the tree check are the runner's and that the writer runs no git at all, so no git command was run and nothing is committed
