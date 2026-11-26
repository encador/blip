---
status: done
---
## State
Base: b851ff5e5654565dd0fc1de661108eeb0a2e3d86
Done: internal/runtime/nerdctl.go now maps nerdctl's missing-container stderr to the NotFound sentinel for Start, Stop, Remove (and Inspect through the same shared classifier, whose "no such object" pin is unchanged); allocationShaped's bare "bind:" marker dropped. Frozen suite green unmodified; full gate green.
Blocked: -
## Work
- read: work/0134-m6-nerdctl-notfound-fix.writer/job.md
- read: internal/runtime/nerdctl_test.go - the frozen pins: Case 8 TestNerdctlStartStopRemoveNotFound (start/stop/rm exit 1 with `level=fatal msg="1 errors:\nno such container: cid"` must be errors.Is(NotFound)), Case 9 TestNerdctlCreateNonAllocationFailure (name clash, exactly one invocation), Case 3/10 (allocation retry fixtures all carry "address already in use" besides "bind:"), Case 5 (inspect "no such object" pin).
- read: internal/runtime/nerdctl.go - invokeNerdctl's result shape (stdout/stderr/exitCode, error already rendered by nerdctlError) and Inspect's existing exit-1 + "no such object" NotFound branch.
- read: internal/runtime/docker.go (grep) - parity reference: statusError wraps NotFound for 404 in start/stop/remove/inspect, i.e. the operation-agnostic mapping nerdctl lacked.
- read: work/0133-m6-nerdctl-review-pins.drafter/log.md - measured stderr shapes: start/stop/rm of a missing id -> exit 1, `level=fatal msg="1 errors:\nno such container: nosuchid123"`; inspect -> "no such object"; measured create failures without an allocation phrase ("name-store error", mkdir/stat errors) carry no "bind:".
- changed: internal/runtime/nerdctl.go - added `notFoundShaped(nerdctlResult) bool` (true only on exit 1 with stderr containing, case-insensitively, "no such object" or "no such container" - both measured phrases; a non-1 exit, e.g. a command that never started or was killed, is never a missing object) and `notFoundError(op, result, err) error` (wraps NotFound in the existing `runtime: nerdctl <op>: %w: <stderr>` idiom, else returns err unchanged).
- changed: internal/runtime/nerdctl.go - Start/Stop/Remove now keep the nerdctlResult and pass it through notFoundError, so a missing id wraps NotFound the way docker's 404 does; the pre-existing stderr-carrying error for every other failure is untouched.
- changed: internal/runtime/nerdctl.go - Inspect's inline exit-1 "no such object" branch replaced by notFoundError, so one classifier serves every operation; strictly a superset of the old predicate (also matches "no such container"), and the frozen "no such object" pin stays green. Deviation from "Inspect keeps its current behaviour" read narrowly: the mapping is identical for the pinned phrase, only broader for a phrase inspect was not measured to emit.
- changed: internal/runtime/nerdctl.go - allocationShaped lost the bare `"bind:"` marker; the three remaining markers ("address already in use", "port is already allocated", "port allocation") are unchanged in wording and order. Every measured/frozen allocation fixture still matches on "address already in use", and the name-clash fixture never matched at all, so the retry behaviour the pins freeze is unchanged; a non-allocation failure that merely says "bind:" no longer buys a pointless second create.
- changed: internal/runtime/nerdctl.go - file header's measured-facts comment now records that start/stop/rm say "no such container" where inspect says "no such object", so the header does not contradict the classifier.
- ran: `go test ./internal/runtime/ -count=1 -run 'Nerdctl' -v` -> all nerdctl cases PASS, including TestNerdctlStartStopRemoveNotFound (start, stop, rm), TestNerdctlCreateNonAllocationFailure, TestNerdctlCreatePortRetry, TestNerdctlCreatePinnedPort, TestNerdctlInspect (both), TestNerdctlInspectStopped, TestNerdctlPull*, TestNerdctlList, TestNerdctlDetect.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build ok, vet ok (no output), `gofmt -l` empty, every package ok (cli, config, egress, read, runtime, search, state), exit 0. Re-ran the same gate after the header comment edit: still clean.
- not run: no git command, per the job; no test file edited.
