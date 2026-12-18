---
status: done
---
## State
Base: e4306ac2f2da1d026d9d9f4678997555be60275c
Done: held-empty-pipe read/search cancellation cases frozen and failing only on the intended 2 s wait; existing finite-stdin validation controls green with a live context; `task check` reaches tests with only those two intended reds
Blocked: -
## Work
- read: work/0513-pin-cli-stdin-cancellation.writer/job.md; work/0513-pin-cli-stdin-cancellation.writer/log.md; internal/cli/search_test.go; internal/cli/read_test.go; internal/cli/cli_test.go; internal/cli/cli.go; internal/cli/read.go; internal/cli/search.go
- read: work/0512-cli-stdin-and-streams.runner/{job,log}.md and repository grep for os.Pipe/cancellation idioms - beyond `## Read` to confirm the runner's held-pipe baseline setup and existing cancellation-test patterns
- changed: internal/cli/read_test.go - added table-driven `TestCLIStdinCancellation` for `read --no-proxy -` and `search --no-proxy -` using a fresh empty `os.Pipe`, live cancelable context, 2 s pre-writer-close return bound, one `invalid_flag` JSON line naming interrupted stdin, and bounded cleanup that closes/unblocks and joins the command before restoring `os.Stdin`
- changed: internal/cli/search_test.go - added `runSearchLiveRaw` and used it only for finite-stdin rows in `TestSearchSiteOperatorRejected`, `TestSearchDoubleQuoteRejected`, `TestSearchSiteOperatorOrdering`, and `TestSearchSiteOperatorPassedThrough`; kept pre-canceled contexts on non-stdin rows and kept existing rows, assertions and offline barriers
- ran: `gofmt -l internal/cli/read_test.go internal/cli/search_test.go` -> no output (clean)
- ran: `go test ./internal/cli -run '^TestCLIStdinCancellation$' -count=1 -v` -> FAIL only read and search subtests, both `command did not return within 2s of cancellation while the pipe writer stayed open` (2.20 s each); evidence `/tmp/0512/0513-held-baseline.txt`
- ran: `go test ./internal/cli -count=1 -run '^(TestSearch|TestReadStdin|TestReadEmptyStdin|TestReadProxyCancellationClosesHandshake|TestReadPoolCancellationClosesHandshake)' -v` -> PASS (all search tests including updated stdin rows and the preserved stdin/cancellation controls); evidence `/tmp/0512/0513-controls-green.txt`
- ran: `task check` -> build clean; tests pass all packages except `TestCLIStdinCancellation/read` and `/search`, both failing only at the intended 2.20 s blocked-read wait; wrapper exit 201; evidence `/tmp/0512/0513-task-check.txt`
