---
status: done
---
## State
Base: 2edc1b1078b6843df04ae2a9db79f7cd5ceb4bca
Done: cases 1-11 written across the five internal/cli test files, the six licensed
  pin corrections applied in place, the freeze sweep run: only the intended cases
  red, every keep-green pin green, other packages untouched, gate prefix clean.
Blocked: -
## Work
- read: work/0289-help-surface-tests.drafter/job.md
- read: work/0287-agent-help.architect/job.md (task 1, the contract)
- read: internal/cli/cli.go, search.go, read.go, doctor.go, instance.go (current texts, flagsets, dispatch)
- read: internal/cli/cli_test.go (runCLI/decodeErr, top-level help/version pins)
- read: internal/cli/search_test.go (isolate, TestSearchHelp, TestGlobalsAfterCommandWord,
  TestHelpWinsOverURLValidation, TestUnknownWordStillHonoursGlobals, TestStubCommandURLPrecedence)
- read: internal/cli/read_test.go (TestReadHelpStaysText, TestReadHelpWinsOverExclusion)
- read: internal/cli/doctor_test.go (isolateConfigEnv, TestDoctorHelp)
- read: internal/cli/instance_test.go (testCLIIsolate/testCLIWithBackend, TestInstanceUpHelp,
  TestInstanceDownHelp, TestInstanceUnknownCommands, TestInstanceURLFlagHelpSaysValidatedNotUsed)
- read: DESIGN.md §3 (the phase-0 help-surface block and the CLI error registry)
- read: internal/cli/config_test.go (isolateConfigEnv, via grep -A)
- changed: internal/cli/cli_test.go - cases 1, 3, 4, 5, 6, 7, 8, 9, 10, 11 plus the shared
  runHelp/usageBlock/wantSectionUsage helpers
- changed: internal/cli/search_test.go - case 2 search routing (TestSearchHelpIsItsOwnSection)
  and three licensed corrections (read --help marker, doctor --version, post-word version)
  plus the doctor wins-over-bad-url help pin and the bare-instance marker
- changed: internal/cli/read_test.go - case 2 read routing (TestReadHelpIsItsOwnSection)
- changed: internal/cli/doctor_test.go - case 2 doctor routing (TestDoctorHelpIsItsOwnSection)
- changed: internal/cli/instance_test.go - case 2 merged-instance routing
  (TestInstanceHelpPrintsOneMergedSection) and the TestInstanceDownHelp correction
    (drop the --image prohibition, comment the merge; --runtime and --url stay)
- ran: go build -o /tmp/0289/blip . -> built; every spelling below measured through that
  binary with BLIP_SEARXNG_URL/SEARXNG_URL empty and XDG_STATE_HOME at an empty dir
- ran: fixture lint, the seven help spellings (measured facts, the numbers the cases assume):
  | spelling | exit | bytes | keeps |
  |---|---|---|---|
  | `blip --help` | 0 | 430 | global block only: `Usage:`/`blip [global flags]`, `Commands:` index, 3 global flags, `--version` line NOT marked top-level |
  | `blip search --help` | 0 | 1045 | own usage block `blip search`, `--limit`, `!gh`, `:fr`, `!!` |
  | `blip read --help` | 0 | 1132 | global block + `Read flags`; no `blip read` usage line, `Commands:` present |
  | `blip doctor --help` | 0 | 842 | own usage block `blip doctor`, `--probe`, its own `Commands:` block |
  | `blip instance --help` | 0 | 430 | byte-identical to `blip --help`: global block, no `--image`, no down sentence |
  | `blip instance up --help` | 0 | 328 | own usage block `blip instance up`, `--image` |
  | `blip instance down --help` | 0 | 281 | own usage block `blip instance down`, `--url`, no `--image` |
  no control bytes at all in any of the seven (no ESC 0x1b, no CR, no tab, no DEL).
- ran: fixture lint, the error/version spellings:
  | spelling | exit | stderr |
  |---|---|---|
  | `blip` alone | 2 | `{"error":{"code":"usage", ...}}`, stdout empty, message is
    `no command given\n` + the whole old usage block, never `blip --help` |
  | `blip help` | 2 | `unknown_command`, message `unknown command "help"`, no suggestion |
  | `blip frobnicate` | 2 | `unknown_command`, message `unknown command "frobnicate"`, no suggestion |
  | `blip search|read|doctor --version` | 0 | three version lines on stdout |
  | `blip instance up|down --version` | 0 | three version lines on stdout |
  | `blip --version`, `blip --url garbage --version` | 0 | three version lines on stdout |
  | `blip --url garbage --help`, `blip read --url garbage --help` | 0 | text, stderr empty |
  (the seven-spelling sweep with a pre-word `--url garbage` is also exit 0 for all seven:
  that is the case-11 guard, green at freeze.)
- ran: go test ./internal/cli/ -count=1 -> 13 top-level tests red, all intended; see
  `## Freeze`; no other pin moved
- ran: go build ./... && go vet ./... && gofmt -l . -> clean; go test ./... -count=1 ->
  internal/cli FAIL (intended), every other package ok
- ran: the same gate prefix and full suite again after the case-1 rewrite -> identical
  result: 13 cli tests red (list in `## Freeze`), all other packages ok

## Cases: measured -> asserted -> intended failure at freeze

Case 1 `TestTopLevelHelpPrintsTheCompleteDocument` (cli_test.go). Measured: 430 B global
block, no section usage block anywhere, `--version` line is `--version  print build
information`. Asserted: text/exit 0/stderr empty; document opens with `blip [global flags]`;
every section's opening usage block appears after the `Commands:` index and in
search<read<doctor<instance order; `--version` is named only before the first section and
one such line says `top`. Fails at freeze: "lacks the search section".

Case 2 routing, one case per file (the command each file owns):
- `TestSearchHelpIsItsOwnSection` (search_test.go). Measured: already search's own text.
  Asserted: own usage block naming `blip search`, `--limit`, `!gh`, no `blip read`.
  GREEN at freeze (measured fact: search has had its own text since M1); it guards.
- `TestReadHelpIsItsOwnSection` (read_test.go). Measured: global block + `Read flags`, no
  read usage line, `Commands:` present. Asserted: opening usage block names `blip read`,
  `Read flags` present, no `Commands:`. Fails: opening block is the global one.
- `TestDoctorHelpIsItsOwnSection` (doctor_test.go). Measured: own text but carrying its own
  `Commands:` block. Asserted: own usage block, `--probe`, no `Commands:`. Fails on the
  `Commands:` block.
- `TestInstanceHelpPrintsOneMergedSection` (instance_test.go). Measured: bare instance =
  the global block, up and down two separate texts, down without `--image`. Asserted: all
  three spellings print one identical section that opens with the `blip instance up` usage
  block, carries `--image` and the down sentence, and names none of
  `--limit`/`--max-chars`/`--probe`. Fails at the bare spelling: opening block is global.

Case 3 `TestCompleteHelpCarriesEachSectionVerbatim` (cli_test.go). Measured: no section
text occurs in `blip --help` except bare-instance's, which is the whole document today.
Asserted: the runtime bytes of each of the six spellings occur verbatim in the document
(no hardcoded wording). Fails for search/read/doctor/instance up/instance down; the
`instance` sub-case is GREEN at freeze because today `blip instance --help` is byte-identical
to `blip --help` — an artefact of the regression, not a weakened assertion: once routing
lands, that sub-case compares the merged section's bytes with its place in the document.

Case 4 `TestEveryHelpSectionBeginsWithItsOwnUsage` (cli_test.go). Measured: read, bare
instance and instance down fail; search, doctor and instance up already pass. Asserted: each
spelling's opening block (first line through the first blank line) starts `Usage:` and names
`blip <command>`, and is not the `blip [global flags]` stub. Fails: read, instance,
instance down (down's block names `blip instance down`, not the merged `blip instance up`).

Case 5 `TestHelpNeedsNothingConfigured` (cli_test.go). Measured: exit 0 with nothing
configured. Asserted: exit 0, non-empty document, empty stderr. Green at freeze; guards.

Case 6 `TestHelpWinsOverBadURLAtEveryLevel` (cli_test.go). Measured: both spellings exit 0;
the read one prints the global block. Asserted: exit 0, text, stderr empty, and the read
spelling prints read's own section (`Read flags` + own usage block). Fails: read branch only.

Case 7 `TestBareBlipUsageErrorNamesTopLevelHelp` (cli_test.go). Measured: exit 2, `usage`,
stdout empty, message `no command given\n<old usage block>` — no `blip --help`. Asserted:
exit 2, stdout empty, single-line JSON object, code `usage`, message contains `blip --help`.
Fails on the message marker.

Case 8 `TestUnknownWordNamesTheWordAndSuggestsHelp` (cli_test.go). Measured: exit 2,
`unknown_command`, message `unknown command "help"` / `"frobnicate"`, no suggestion.
Asserted: exit 2, stdout empty, single-line JSON, `unknown_command`, message contains the
word and `blip --help`. Fails on the suggestion for both words.

Case 9 `TestHelpSurfaceHasNoANSIOrControlBytes` (cli_test.go). Measured: zero control bytes
in all seven spellings, no tab either. Asserted: every byte is `\n` or >= 0x20 and != 0x7f,
with an explicit `\x1b` check (no tab exemption was needed, so none was written). Green at
freeze; guards.

Case 10 `TestSubcommandVersionIsInvalidFlag` + `TestTopLevelVersionWinsOverBadURL`
(cli_test.go). Measured: all five subcommand spellings exit 0 with the three version lines;
the two top-level spellings exit 0. Asserted: each subcommand spelling exit 2, stdout empty,
single-line JSON, `invalid_flag`; `--url garbage --version` exit 0 with exactly the three
lines and empty stderr (`--version` alone stays pinned by TestVersionPrintsBuildInfo).
Fails on all five exit codes; the top-level half is green.

Case 11 `TestHelpSurfaceWinsOverBadURLSweep` (cli_test.go). Measured: all seven spellings
with a pre-word `--url garbage` exit 0 with text. Asserted: same, through the shared help
runner (exit 0, text, empty stderr). Green at freeze; it is the cross-product guard for the
always-text / wins-over-bad-url pins, which keep their own cases.

## Corrected pins (in place, commented)

- search_test.go `TestGlobalsAfterCommandWord`/"read --help": was `Commands` in read's help
  -> now read's own opening usage block. Fails at freeze: opening block is the global one.
- search_test.go `TestGlobalsAfterCommandWord`/"doctor --version": was exit 0 + `blip dev`
  -> now exit 2 `invalid_flag`, stdout empty. Fails at freeze: exit 0.
- search_test.go `TestStubCommandURLPrecedence`/"post-word version is invalid_flag, bad url
  or not" (renamed from "…does not hide version"): was `read --url=garbage --version` exit 0
  -> now exit 2 `invalid_flag`, stdout empty. Fails at freeze: exit 0.
- search_test.go `TestStubCommandURLPrecedence`/"post-word bad url does not hide help": was
  `Commands` in `doctor --url=garbage --help` -> now doctor's own section (`--probe` + its
  usage block). GREEN at freeze (doctor's text is already its own section); the corrected
  marker is the contract's, not a relaxation.
- search_test.go `TestUnknownWordStillHonoursGlobals`/"instance --help": was `Commands` ->
  now the merged instance section (up usage block + `--image`). Fails at freeze: global block.
- instance_test.go `TestInstanceDownHelp`: dropped the `--image` prohibition (the merged
  section carries up's `--image`), kept `--runtime` absent and `--url` present, with the
  merge comment. GREEN at freeze (down's old text also has no `--image`).

## Freeze run

    go test ./internal/cli/ -count=1

red, each for the reason above: TestEveryHelpSectionBeginsWithItsOwnUsage (read, instance,
instance down), TestTopLevelHelpPrintsTheCompleteDocument,
TestCompleteHelpCarriesEachSectionVerbatim (search, read, doctor, instance up, instance
down), TestHelpWinsOverBadURLAtEveryLevel (read), TestBareBlipUsageErrorNamesTopLevelHelp,
TestUnknownWordNamesTheWordAndSuggestsHelp (both), TestSubcommandVersionIsInvalidFlag (all
five), TestDoctorHelpIsItsOwnSection, TestInstanceHelpPrintsOneMergedSection,
TestReadHelpIsItsOwnSection, TestGlobalsAfterCommandWord (read --help, doctor --version),
TestUnknownWordStillHonoursGlobals (instance --help), TestStubCommandURLPrecedence
(post-word version).

green, unchanged: TestHelpIsAlwaysTextWhenPiped, TestHelpWinsOverURLValidation (the header's
`Commands:` index), TestDoctorHelp, TestSearchHelp, TestInstanceUpHelp, TestReadHelpStaysText,
TestReadHelpWinsOverExclusion (`Read flags` still read's), TestInstanceUnknownCommands,
TestGlobalFlagBeforeCommandAndBareInstance, TestInstanceURLFlagHelpSaysValidatedNotUsed,
TestVersionPrintsBuildInfo, and the rest of the package. Other packages: all ok.

Note on the gate: `go build ./... && go vet ./... && gofmt -l .` is clean and every
non-cli package passes; the cli package is red by design at freeze (the surface does not
exist at this base), so the full gate cannot be green from the drafter side.
