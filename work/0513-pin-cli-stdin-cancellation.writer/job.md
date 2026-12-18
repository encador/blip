---
agent: writer
mode: tests
files:
  - internal/cli/read_test.go
  - internal/cli/search_test.go
---

## Why

`read -` and `search -` must return exit 2, empty stdout, and one `invalid_flag` JSON line naming interrupted stdin when canceled while waiting for an open empty pipe, before producer EOF and with no request. Existing empty, finite, cap, and query validation behavior remains unchanged when input collection is not interrupted. On e4306ac `task check` passed; the exact `task build` candidate remained blocked for both commands/signals with inherited open empty pipes, while finite, empty, cap, and offline search validation controls passed.

## Do

Freeze behavioral tests through `cli.Run`, using a table for both commands. Use a fresh real empty `os.Pipe` in each nonparallel case, keep its writer open while the CLI waits, then cancel a command context that started live; require prompt return within 2 seconds before closing the writer, with empty stdout and exactly one `invalid_flag` JSON line that says stdin was interrupted. Do not couple the message to exact wording or use implementation-only synchronization. Ensure bounded failure cleanup unblocks and joins the command before restoring test stdin. Use `--no-proxy` for the held-empty-pipe cases; do not start a valid search. Existing stdin cap, finite and empty controls already cover parsing; no duplication needed (process fixture controls will use actual pipes).

Only as setup for the same freeze, update deliberate pre-cancellation in the existing finite-stdin search validation cases: they test local query/proxy validation, not cancellation. Invoke those stdin cases with a live context and keep the existing assertions, rows and offline barriers (missing winning pool or local fake SOCKS with no authorized forwarding; do not send a provider request). Keep pre-canceled contexts where they actually exercise post-input cancellation and avoid unrelated refactoring. No source changes, real signal tests or standard-logger assertions here.

## Read

- `internal/cli/search_test.go`, `internal/cli/read_test.go`: existing stdin, proxy and cancellation idioms
- `internal/cli/cli_test.go`: existing test CLI/decode helpers (read only)
- `internal/cli/{cli,read,search}.go`: CLI entrypoints and current blocking shared read (read only)

## Done when

Both held-pipe cases fail for the intended wait on current HEAD, the preserved controls remain green, and `task check` reaches tests with only those intended reds. Report commands/results in the writer log; do not commit.

## Stop if

The cases cannot be produced safely and offline through the public CLI entrypoint within the allowed paths, or a failure is not the expected blocked read.
