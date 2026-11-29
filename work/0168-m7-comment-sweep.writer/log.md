---
status: done
---
## State
Base: bb2519f10a5bbfd7255c209edbdd9a685563a693
Done: both edits made; non-test `--runtime` grep under `internal/` is empty and the full gate (`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`) is green (GATE_EXIT=0).
Blocked: -
## Work
- read: work/0168-m7-comment-sweep.writer/job.md
- read: work/0168-m7-comment-sweep.writer/log.md - the stamped Base/status
- read: internal/cli/cli.go:125-165 - the `case "instance"` dispatch comment being reworded
- read: internal/instance/instance.go:1-120 - the exit-code and error-code const blocks being reduced
- read: work/0167-m7-nerdctl-only-impl.writer/log.md - the scope hole this job closes (its `--runtime` hit at cli.go:139 and its note that `exitUsage`/`codeInvalidFlag` were left declared)
- read: DESIGN.md (grep, §5/§9 exit-map lines only) - beyond `## Read`: to check whether the neighbouring exit-code comment ("0, 2 (usage), 4 (failure), 5 (state)") still reads truthfully after deleting `exitUsage`. It does: §5 still gives `up` 0/2/4/5, and 2 is raised by the CLI layer before the library is reached.
- changed: internal/cli/cli.go - reworded the instance-dispatch comment's flag list from `(--runtime, --image)` to `(--image, --url)`, so it names only flags up/down actually take; comment only, no code change
- changed: internal/instance/instance.go - deleted the dead `exitUsage = 2` and `codeInvalidFlag = "invalid_flag"` constants. Neighbouring comments left untouched: the exit-map comment names §5's exit values, not the deleted identifiers (2 remains the CLI's usage exit), and the registry comment names the DECISIONS pin, not the pair; the `invalid_flag` registry entry still exists at the CLI layer (`internal/cli/cli.go` has its own `codeInvalidFlag`)
- ran: `grep -rn -- '--runtime' internal/ --include='*.go' | grep -v _test.go` (as written) -> grep rejected `--include` as a path ("No such file or directory"), so re-ran corrected below
- ran: `grep -rn --include='*.go' -- '--runtime' internal/ | grep -v _test.go` -> no output, rc=1 (empty); the 13 remaining hits are all in the frozen `internal/cli/instance_test.go`
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> GATE_EXIT=0, all packages ok (`internal/cli 0.057s`, `internal/instance 14.086s`, `internal/runtime 0.064s`, rest ok), no gofmt output
