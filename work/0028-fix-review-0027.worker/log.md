---
status: done
---
## State
Done: unknown-word, bare-`instance` and `instance <not up|down>` now parse
post-word globals with the same globals-only interspersed flagset as
`runStubCommand`: help/version win over URL validation, unknown flags are
`invalid_flag`, a changed `--url` is validated with `usableHTTPURL`, and the
`unknown_command` message names only the command words. All acceptance
commands green.
Blocked: -
## Work
- read: work/0028-fix-review-0027.worker/job.md - the task.
- read: internal/cli/cli.go - dispatch and `runStubCommand` to mirror.
- read: internal/cli/search_test.go:763-898 - the failing group
  `TestUnknownWordStillHonoursGlobals` and the green
  `TestStubCommandURLPrecedence`.
- read: internal/cli/cli_test.go:60-209 - M1 unknown-command and
  `TestGlobalFlagBeforeCommandAndBareInstance` pins.
- read: work/0027-review-t0026.review/job.md and log.md - beyond `## Read`:
  needed the reviewer's exact expectations for post-word flags on the
  unknown/`instance` branches and the "message must not leak the flag" point.
- changed: internal/cli/cli.go - added `runUnknownCommand`, which parses
  `positional[1:]` with a globals-only interspersed pflag set (default
  interspersed, same as `runStubCommand`), then checks help, version, the
  post-word-overrides-pre-command `--url`, and finally reports
  `unknown_command`. Both the `instance` fallthrough and the `default` branch
  now call it instead of validating the pre-command URL and failing directly.
  The command words in the message are the fixed leading word plus the
  flagset's remaining positional args, so `instance xyz --url http://ok`
  reports `"instance xyz"` while `instance --url http://ok xyz` does not leak
  `--url` and `frobnicate foo bar` stops at two words via `joinCommand`.
  `instance up|down` still goes through `runStubCommand` unchanged.
- ran: `go test ./internal/cli/ -count=1` -> before the change, 4 subtests of
  `TestUnknownWordStillHonoursGlobals` failed (`frobnicate --help`,
  `instance --help`, `frobnicate --bogus`, `--url=garbage frobnicate --help`);
  after the change -> `ok github.com/encador/blip/internal/cli`.
- ran: `gofmt -l . && go build ./... && go vet ./... && go test ./internal/cli/ -count=1 && go test ./... -count=1` -> no gofmt output, build and vet clean, `ok internal/cli`, and the whole suite `ok` for cli, config, egress, search, state (others no test files).
- ran: `go run . <args>` spot checks -> `frobnicate --url=garbage --help` prints
  usage exit 0; `instance --url=garbage --version` prints version exit 0;
  `frobnicate --bogus` is `invalid_flag`; `instance xyz --url=http://ok.example`
  is `unknown_command "instance xyz"`; `instance xyz --url=garbage` is
  `invalid_flag`.
