---
status: done
---
## State
Base: 9ab69bc9fee735db69ecfbe0494224cf3a358241
Done: All 21 argument cases from architect 0326 task 1 frozen as `TestVersionAfterCommandWordIsAnUnknownFlag` (8 red, 13 green), the two contrary legacy expectations corrected in place (both red), the read help golden changed only in the `--max-chars` flag line and the cap clause, the per-URL/shared/omission facts pinned in `TestReadHelpContent` (golden row and two fact rows red, all other help checks green). Package tests run verbose under /tmp/0327; gofmt clean on the three scoped files; nothing else touched, no git.
Blocked: -
## Work
- read: work/0328-pin-cli-contract.drafter/job.md
- read: work/0328-pin-cli-contract.drafter/log.md
- read: work/0326-cli-contract-cleanup.architect/job.md (task 1's full argument table and help requirements)
- read: internal/cli/cli.go (Run, runUnknownCommand, instance pre/fallback parsers, checkURLFlag)
- read: internal/cli/help.go (helpHeader/helpRead and the current cap wording)
- read: internal/cli/cli_test.go (helpers runCLI/decodeErr/runHelp/helpFactCase, existing version and help pins, helpGoldenRead)
- read: internal/cli/read_test.go (help facts, budget/view pins, fixture idiom)
- read: internal/cli/search_test.go (the two legacy version subtests and their surrounding controls)
- read: internal/cli/instance_test.go (head: testCLIIsolate idiom), internal/cli/config_test.go (head: isolateConfigEnv idiom)
- changed: internal/cli/cli_test.go - added `TestVersionAfterCommandWordIsAnUnknownFlag`, one row per task-1 argument case; golden comment plus only helpGoldenRead's `--max-chars` flag line and cap clause replaced with the proposed wording
- changed: internal/cli/read_test.go - `TestReadHelpContent`'s flags row re-pins "character budget per URL", new "budget scope and omission exception" row pins sharing with content/arrays and the omission-notice exception; doc comment updated, other rows untouched
- changed: internal/cli/search_test.go - corrected in place `frobnicate --url=garbage --version` (exit 2 invalid_flag, empty stdout, diagnostic names --version) and `instance --version down` (same); surrounding controls untouched
- changed: work/0328-pin-cli-contract.drafter/log.md - this log
- ran: `go build -o /tmp/0327/blip .` -> built at base for the fixture lint
- ran: `/tmp/0327/measure.sh` (built CLI, unset BLIP_SEARXNG_URL/SEARXNG_URL, XDG_STATE_HOME=/tmp/0327/state, no service) -> measured facts per fixture, below
- ran: `gofmt -l internal/cli/cli_test.go internal/cli/read_test.go internal/cli/search_test.go` -> no output (clean)
- ran: `go vet ./internal/cli/` -> no output
- ran: `go test ./internal/cli/... -count=1 -run '<the five touched tests>' -v` -> /tmp/0327/run1.log; 13 failing subtests, all intended
- ran: `go test ./internal/cli/... -count=1 -v` -> /tmp/0327/run-full.log; FAIL, 215 top-level PASS, 13 failing subtests across 5 top-level tests, no other failure
## Frozen test names
New: `TestVersionAfterCommandWordIsAnUnknownFlag` (21 subtests, one per task-1 row).
In place, search_test.go: `TestInstanceSubcommandWithGlobalsBeforeWord/version_after_unknown_word_with_bad_url`, `TestInstanceBranchLocks/version_before_down`.
In place, read_test.go: `TestReadHelpContent/flags`, `TestReadHelpContent/budget_scope_and_omission_exception`.
Golden, cli_test.go: `TestHelpUntouchedRegionsStayByteForByte/read`.
## Fixture lint — measured through the real pipeline
Built CLI, each spelling run as a process; contract rows in order. Every measured
fact below was checked before the assertions were finalised.

Red rows (measured: exit 0 + `blip dev\ncommit dev\ndate dev\n`, empty stderr, 29 bytes):
- `instance --version` -> exit 0, build info
- `instance --version up` -> exit 0, build info
- `instance --version down` -> exit 0, build info
- `instance typo --version` -> exit 0, build info
- `typo --version` -> exit 0, build info
- `typo --url=garbage --version` -> exit 0, build info (no URL validation)
- `instance --help --version up` -> exit 0, the instance section (835 bytes)
- `typo --version=false` -> exit 2, `{"error":{"code":"unknown_command","message":"unknown command \"typo\": run 'blip --help'"}}` (not invalid_flag)

Green rows (measured):
- `search --version`, `read --version`, `doctor --version`, `instance up --version`, `instance down --version` -> exit 2, `invalid_flag`, `unknown flag: --version`, empty stdout
- `typo -- --version` -> exit 2, `unknown_command`, message names `typo --version`, contains `blip --help`
- `--version` -> exit 0, build info, empty stderr
- `--url=garbage --version` -> exit 0, build info, identical bytes
- `--help --version` -> exit 0, 7100 bytes, byte-identical to `--help`; empty stderr
- `instance --url=garbage --help up` -> exit 0, 835 bytes, byte-identical to `instance --help`; empty stderr
- `instance typo --url=garbage --help` -> exit 0, 7100 bytes, byte-identical to `--help`; empty stderr
- `--url=garbage typo --url=http://ok.example` -> exit 2, `unknown_command` naming `typo`
- `--url=http://ok.example instance --url=garbage up` -> exit 2, `invalid_flag`, `invalid --url "garbage": want an http or https URL`
All error rows: exactly one JSON line on stderr, empty stdout.

## Baseline per case (package test run)
- `TestVersionAfterCommandWordIsAnUnknownFlag`: 8 FAIL, exactly the first eight rows, each on the measured exit/code above; 13 PASS (five leaf controls, `typo -- --version`, both top-level build-info rows, the three canonical-help rows, both last-wins rows).
- `TestInstanceSubcommandWithGlobalsBeforeWord/version_after_unknown_word_with_bad_url`: FAIL, measured exit 0 + build info, want exit 2 invalid_flag.
- `TestInstanceBranchLocks/version_before_down`: FAIL, measured exit 0 + build info, want exit 2 invalid_flag.
- `TestHelpUntouchedRegionsStayByteForByte/read`: FAIL, measured frozen remainder still carries `whole-payload budget in characters` and `capping the whole output of every view`; the other six rows (header, search, doctor, instance, instance up, instance down) PASS.
- `TestReadHelpContent/flags`: FAIL, measured text carries no per-URL character-budget marker (row's old wantAny satisfied by `whole-payload`); `TestReadHelpContent/budget_scope_and_omission_exception`: FAIL, measured text carries no "outline entries" marker (no sharing/omission clause yet); the other seven rows PASS.
- Byte-identity controls stay green: `TestReadHelpIsItsOwnSection`, `TestReadHelpStaysText`, `TestCompleteHelpCarriesEachSectionVerbatim`, `TestEveryHelpSectionBeginsWithItsOwnUsage`, `TestHelpSurfaceWinsOverBadURLSweep`, `TestSubcommandVersionIsInvalidFlag`, `TestVersionPrintsBuildInfo`, `TestTopLevelVersionWinsOverBadURL`, `TestHelpWinsOverVersion`, `TestSearchHelpLosesToParseError`, `TestReadHelpExitFiveNamesItsDesignCauses` all PASS.
- No other failure in the package: full run has 215 top-level PASS and only the five top-level tests above fail, each through the subtests named.
