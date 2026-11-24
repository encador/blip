# 0002 — cli skeleton & build info (task 1 of 0001)

agent: worker
files:
  - main.go
  - internal/cli/
  - internal/build/
  - go.mod
  - go.sum

## Why

Task 1 of architect job 0001 (M1): the blip CLI skeleton — dispatch, global
flags, build info, output-encoding selection and error rendering — on which
every later command sits. The behavioural tests are already frozen and are
your acceptance; nothing in them changes.

## Do

Implement `cli.Run(ctx, args, stdout, stderr) int` (the stub in
`internal/cli/cli.go` has the exact signature) and wire `main.go` to it
(signals → `os.Exit(cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr))`).

The frozen cases in `internal/cli/cli_test.go` are the contract. Decisions
already made for you:

- `--version` prints exactly three lines: `blip <Version>`, `commit <Commit>`,
  `date <Date>`, from the vars in `internal/build/build.go` (all default
  `"dev"`; do not rename them — release builds set them via `-ldflags -X`).
- `--help` is always text, even when piped, exit 0, and mentions the five
  commands `search`, `read`, `doctor`, `instance up`, `instance down`.
- Encoding mode is decided by stdout: if it implements `Stat()` and its
  `FileInfo` has `os.ModeCharDevice`, the mode is human; otherwise JSON.
  Everything written to stderr follows stdout's mode: single-line
  `{"error":{"code":"…","message":"…"}}` in JSON mode, plain text in human
  mode. `--help` and `--version` are always text regardless of mode.
- Unknown command → exit 2 with `error.code` `unknown_command`; unknown or
  malformed flag → exit 2.
- Parse flags with `github.com/spf13/pflag` (add it with `go get`; the proxy
  is reachable). Global flags `--url`, `--help`, `--version` are accepted on
  every command; `--url` is parsed and carried but unused in this task.
- Dispatch accepts the five commands. `search`, `read`, `doctor`,
  `instance up`, `instance down` are transitional stubs in this task: they
  render an error with `error.code` `not_implemented`, message naming the
  command, exit 2. Do nothing else in them — later milestones replace the
  stubs entirely.
- No arguments at all → usage on stderr, exit 2 (unpinned by tests; this
  choice is the decision).

Make every frozen case pass: run `go build ./...` and `go test ./...` and
record the commands and results in your log.

## Do not

- Do not implement any behaviour for search, read, doctor or instance
  beyond the `not_implemented` stub above — no config resolution, no
  network, no state reads; later tasks and milestones own those.

## Read

- `internal/cli/cli_test.go` — the frozen cases; your acceptance
- `internal/cli/cli.go` — the stub with the exact `Run` signature
- `internal/build/build.go` — the version vars
- `main.go`, `go.mod`

## Write

- `main.go`, `internal/cli/` (implementation under the stub's signature),
  `go.mod`/`go.sum` (the pflag requirement), and your own log

## Done when

- `go build ./...` clean and `go test ./...` green — all six frozen cases
- your log records each command you ran and its result

## Stop if

- a frozen case cannot pass without changing a test or a decision above
  conflicts with what the tests demand
- the same failure survives two fixes
