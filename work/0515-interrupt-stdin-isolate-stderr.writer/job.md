---
agent: writer
mode: source
files:
  - main.go
  - internal/cli/cli.go
  - internal/cli/read.go
  - internal/cli/search.go
---

## Why

Both `read -` and `search -` wait indefinitely on an inherited open empty stdin pipe even after their context cancels. The process also exposes the Go default logger on stderr: a persistent loopback HTTP/1.1 304 with `Content-Length: 5` and body `redir` emitted `Unsolicited response received on idle HTTP channel starting with "redir"; err=<nil>` both alone and before a later success. The pre-fix gate only fails the reviewed test freeze: `TestCLIStdinCancellation/read` and `/search` time out at the 2 s wait.

## Do

Pass the command context through `readNamedURLs` and the `runSearch` stdin branch to `readCappedStdin`. Keep the existing bounded cap+1 read at that helper. Make the command stop waiting on cancellation without EOF/bytes: a bounded reader goroutine with a single buffered result handoff is enough for the one-shot process, no descriptor flags/deadline tricks, global stdin mutation/closure, polling, persistent worker or network changes. The OS read may outlive the wait until the producer unblocks or the process exits; do not strand its result send. Let already completed input continue down the existing validation/request path. Return cancellation/deadline at this boundary via the existing `invalid_flag` (exit 2) path with a short message naming interrupted stdin, empty stdout, and no request. Retain existing non-cancellation I/O and usage diagnostics, caps, parsing, routes, and post-collection cancellation. In `main.go` alone suppress the Go standard/default logger's output before CLI dispatch; don't modify CLI stderr/error writers, transport code, tests or installed programs.

## Read

- `main.go`, `internal/cli/{cli,read,search}.go` (change only these)
- `internal/cli/{read,search}_test.go` (read-only frozen tests and existing validation/cancellation coverage)

## Done when

`task check` is green, including both frozen subtests and existing controls. Report changes and measured checks in the worker log; runner will build and run offline process checks. Do not commit or change branches.

## Stop if

The approved source scope cannot satisfy the contract or required tests without changing them, or fixing this would require changing parsing, caps or transport behavior.
