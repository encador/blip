---
status: done
---
## State
Done: the single failing case
`TestInstanceSubcommandWithGlobalsBeforeWord/valid_url_before_up` is
green, the six green locks beside it and the rest of the suite stayed
green: `go test ./internal/cli/ -count=1` and `go test ./... -count=1`
pass, `go build ./...`, `go vet ./...`, `gofmt -l .` clean.
Blocked: -

## Work
- read: work/0030-fix-review-0029.worker/job.md - the task.
- read: internal/cli/search_test.go (the `instance` tests, 700-992) -
  `TestInstanceSubcommandWithGlobalsBeforeWord` (failing subtest plus the
  six locks), `TestUnknownWordStillHonoursGlobals/instance --help` and
  `instance xyz --url`, which pin the branch's other behaviour.
- read: internal/cli/cli.go - the `instance` branch,
  `runStubCommand`, `runUnknownCommand`, `joinCommand`,
  `checkURLFlag`.
- read: internal/cli/cli_test.go (30-80) - checked that the usage text
  mention of `instance up`/`instance down` is untouched by the branch.
- ran: `go test ./internal/cli/ -run TestInstanceSubcommandWithGlobalsBeforeWord -count=1 -v` -> only `valid_url_before_up` FAILs, `unknown command "instance up"`, other six PASS (the confirmed baseline).
- changed: internal/cli/cli.go - the `instance` branch now parses
  `positional[1:]` with its own globals-only interspersed flagset before
  dispatching: `--help`/`--version` first (usage/version, exit 0), then a
  changed `--url` validated through `checkURLFlag`/`usableHTTPURL`, then
  the first remaining word decides: `up`/`down` call the existing
  `runStubCommand("instance <word>", words[1:], flagURL, flagURLSet,
  false, ...)` (the stub therefore sees the validated URL; the leftover
  words carry no flags, so its re-parse is a no-op), no word gives
  `unknown_command` naming `instance`, any other word gives
  `unknown_command` naming `joinCommand("instance", words...)` - i.e.
  `instance <word>`, built from words only. Previously the branch read
  `positional[1]` before parsing, so `instance --url http://ok up` sent
  the known word down `runUnknownCommand`.
- ran: `go test ./internal/cli/ -run 'TestInstanceSubcommandWithGlobalsBeforeWord|TestUnknownWordStillHonoursGlobals|TestStubCommandURLPrecedence|TestHelpWinsOverURLValidation' -count=1 -v` -> PASS, all subtests including the seven pinned ones.
- ran: `gofmt -l . && go build ./... && go vet ./... && go test ./internal/cli/ -count=1 && go test ./... -count=1` -> no gofmt output, build/vet silent, all packages ok (cli, config, egress, search, state).
- note: no test, fixture or other package touched; only the `instance`
  branch changed, and only its `up`/`down`/unknown dispatch path.
