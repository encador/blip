---
status: done
---
## State
Done: `cli.Run` implemented under the stub's signature (flag parsing, mode
detection from stdout, `--help`/`--version` as always-text, JSON-vs-text error
rendering, dispatch to the five commands as `not_implemented` stubs, no-args
usage), and `main.go` wired to it via `signal.NotifyContext` +
`os.Exit(cli.Run(...))`. `go build ./...` clean, `go test ./...` green with all
six frozen cases passing (run verbosely: 6/6 PASS).
Blocked: -

## Work
- read: work/0002-cli-skeleton.worker/job.md - the task
- read: internal/cli/cli_test.go - the six frozen cases
- read: internal/cli/cli.go - stub signature
- read: internal/build/build.go - Version/Commit/Date vars (all "dev")
- read: main.go - hello-world to replace
- read: go.mod, go.sum, .gitignore - module path and dependency state
- changed: internal/cli/cli.go - full implementation. Mode detection:
  `stdout` type-asserted to `interface{ Stat() (os.FileInfo, error) }`, char
  device -> human, everything else (pipes, regular files, `bytes.Buffer`) ->
  JSON. One pflag FlagSet (`ContinueOnError`, output discarded) parses the
  whole argv with global `--url`, `--help`, `--version`; interspersed parsing
  leaves the command path in `fs.Args()`, so global flags are accepted before,
  between and after the command words. `--help`/`--version` are checked before
  the command dispatch and always write to stdout as text, so piped runs still
  get text. Errors go through one `fail()` helper: JSON mode emits a single
  line `{"error":{"code","message"}}` on stderr, human mode emits
  `blip: <message>`; `--url` is parsed and dropped (`_ = url`). Dispatch:
  `search`/`read`/`doctor`, and `instance up|/down` -> `not_implemented`
  ("<command> is not implemented yet"), exit 2. Unknown command (including a
  bare `instance`) -> `unknown_command` naming the input, exit 2. Parse failure
  -> `invalid_flag` with pflag's message, exit 2. No args -> `usage` error
  whose message embeds the usage text, exit 2 (per the job: usage on stderr in
  human mode; the mode rule keeps JSON mode a single JSON line).
  Codes `invalid_flag` and `usage` are not pinned by the job or the tests -
  chosen here as the only open detail; the exit code (2) and the human-mode
  text are what the job fixes.
- changed: main.go - replaced hello-world with signal-aware wrapper:
  `signal.NotifyContext(SIGINT, SIGTERM)` then
  `os.Exit(cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr))`.
- changed: go.mod, go.sum - added `github.com/spf13/pflag v1.1.0` via
  `go get`, then `go mod tidy` to drop the stray `// indirect` marker.

Commands run (all from /home/pi.guest/dev/blip):
- `go get github.com/spf13/pflag@latest` -> `go: added github.com/spf13/pflag v1.1.0`
- `gofmt -l .` -> no output (nothing unformatted)
- `go build ./...` -> clean, no output
- `go test ./...` -> `ok github.com/encador/blip/internal/cli 0.002s`
  (root and internal/build: no test files)
- `go test ./internal/cli/ -v` -> 6/6 PASS: TestVersionPrintsBuildInfo,
  TestHelpIsAlwaysTextWhenPiped, TestUnknownCommandExits2JSONError,
  TestUnknownFlagExits2, TestHumanModeForCharDevice,
  TestJSONModeForRegularFile; `ok ... 0.002s`
- `go vet ./...` -> clean
- `go mod tidy` -> go.mod now `require github.com/spf13/pflag v1.1.0` (no
  indirect marker)
- `go build -o /tmp/0002-cli-skeleton.worker/blip .` then manual smoke (binary
  kept in /tmp, outside the repo):
  - `--version` -> three lines `blip dev` / `commit dev` / `date dev`, exit 0
  - `--help | head -3` -> text usage naming the five commands, exit 0
  - `frobnicate` -> single-line JSON `unknown_command` naming "frobnicate", exit 2
  - no args -> JSON `{"error":{"code":"usage",...}}`, exit 2
  - `search foo` -> `not_implemented` "search is not implemented yet", exit 2
  - `instance up` / `instance down --url http://x` -> `not_implemented`, exit 2
    (so `--url` is accepted after the command words)
  - `instance` alone -> `unknown_command` "instance", exit 2
  - `--bogus` -> `invalid_flag` "unknown flag: --bogus", exit 2
  - real pty (python3 `pty.fork`, since `script(1)` is absent): `frobnicate`,
    `--bogus`, `search` -> `blip: <message>` plain text, exit 2; `--version`
    -> the three text lines, exit 0.
