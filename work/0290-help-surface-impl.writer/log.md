---
status: done
---
## State
Base: 9f8d1209bb39416f3d6b8fbc48226a43ea6ce115
Done: the composed help surface exists; the project gate is green with all 13
  frozen cases and every unchanged pin; no test or out-of-list file touched.
Blocked: -
## Work
- read: work/0290-help-surface-impl.writer/job.md (the task)
- read: work/0287-agent-help.architect/job.md (task 1 contract: five sections,
  header, composition, routing, --version top-level-only, error-message shape)
- read: work/0289-help-surface-tests.drafter/log.md (the measured freeze, the
  intended-red list, the corrected pins)
- read: internal/cli/cli.go (dispatch, usageText, bare-blip error, unknown paths)
- read: internal/cli/search.go, read.go, doctor.go, instance.go (current texts,
  flagsets, help branches)
- read: internal/cli/cli_test.go (runHelp/usageBlock/wantSectionUsage, cases 1-11)
- read: internal/cli/search_test.go (TestSearchHelpIsItsOwnSection,
  TestGlobalsAfterCommandWord, TestUnknownWordStillHonoursGlobals,
  TestStubCommandURLPrecedence, TestInstanceSubcommandWithGlobalsBeforeWord,
  TestInstanceBranchLocks, TestHelpWinsOverURLValidation) — needed to see which
  live "Commands" assertions must keep passing
- read: internal/cli/read_test.go (TestReadHelpIsItsOwnSection, TestReadHelpStaysText)
- read: internal/cli/doctor_test.go (TestDoctorHelpIsItsOwnSection)
- read: internal/cli/instance_test.go (TestInstanceUpHelp, TestInstanceDownHelp,
  TestInstanceHelpPrintsOneMergedSection, TestInstanceUnknownCommands,
  TestInstanceURLFlagHelpSaysValidatedNotUsed)
- changed: internal/cli/help.go - new; helpHeader, the five section constants
  (search, read, doctor, merged instance) and helpDocument() joining header +
  sections in command-list order with one blank line between (every constant ends
  with exactly one \n, so each section's --help bytes appear verbatim in the
  document); every per-section `--version` line removed; doctor's Commands:
  block removed; read's section is a real section opening `Usage:` /
  `  blip read [flags] <url…>` carrying the old Read-flags block and view prose;
  instance's is up's usage/text + down's usage line and sentence + the shared
  flags; header marks `--version` top-level only and carries the one-line
  cross-cutting-rules stub
- changed: internal/cli/cli.go - deleted usageText; top-level --help prints
  helpDocument(); bare `blip` is now a single-line usage error whose message
  names 'blip --help' (the old whole-usage-text message is gone); every
  unknown_command message is `unknown command %q: run 'blip --help'` (default,
  bare/unknown instance, runUnknownCommand); instance pre-word known-word --help
  keeps the complete document (see Deviation) and unknown-word --help keeps it;
  bare `instance --help` (no command word) prints the merged instance section;
  pre-word and unknown-path `--version` kept as before (not covered by a frozen
  case)
- changed: internal/cli/search.go - deleted searchUsage; dropped the subcommand
  --version registration; --help prints helpSearch
- changed: internal/cli/read.go - deleted readUsageText (the old global+flags
  concatenation); dropped --version; --help prints helpRead
- changed: internal/cli/doctor.go - deleted doctorUsage (with its Commands:
  block and --version line); dropped --version; --help prints helpDoctor
- changed: internal/cli/instance.go - deleted instanceUpUsage/instanceDownUsage;
  dropped --version from both flagsets; up and down --help both print the one
  helpInstance section
- ran: go build ./... && go vet ./... && gofmt -l . -> clean (exit 0, no output)
- ran: go test ./internal/cli/ -count=1 -> ok
- ran: go test ./internal/cli/ -count=1 -v on the 13 frozen cases plus the
  corrected pins and the live locks (TestTopLevelHelpPrintsTheCompleteDocument,
  TestCompleteHelpCarriesEachSectionVerbatim,
  TestEveryHelpSectionBeginsWithItsOwnUsage, TestHelpNeedsNothingConfigured,
  TestHelpWinsOverBadURLAtEveryLevel, TestBareBlipUsageErrorNamesTopLevelHelp,
  TestUnknownWordNamesTheWordAndSuggestsHelp,
  TestHelpSurfaceHasNoANSIOrControlBytes, TestSubcommandVersionIsInvalidFlag,
  TestTopLevelVersionWinsOverBadURL, TestHelpSurfaceWinsOverBadURLSweep,
  TestSearchHelpIsItsOwnSection, TestReadHelpIsItsOwnSection,
  TestDoctorHelpIsItsOwnSection, TestInstanceHelpPrintsOneMergedSection,
  TestGlobalsAfterCommandWord, TestUnknownWordStillHonoursGlobals,
  TestStubCommandURLPrecedence, TestInstanceDownHelp, TestInstanceBranchLocks,
  TestInstanceSubcommandWithGlobalsBeforeWord) -> all PASS, package ok
- ran: the full gate, go build ./... && go vet ./... && gofmt -l . &&
  go test ./... -count=1 -> green: all packages ok (cli, config, egress,
  instance, read, runtime, search, state); exit 0
- ran: manual sweep with a binary built to /tmp/0290-help-surface-impl.writer/
  (BLIP_SEARXNG_URL/SEARXNG_URL unset, XDG_STATE_HOME at an empty dir):
  `blip --help` exit 0 / 3315 B complete document; `search --help` 0 / 991 B;
  `read --help` 0 / 735 B; `doctor --help` 0 / 621 B; `instance --help`,
  `instance up --help`, `instance down --help` 0 / 378 B each (identical bytes);
  `--version` and `--url garbage --version` 0 / 28 B; `search --version`,
  `instance up --version` exit 2 invalid_flag with empty stdout; `blip` alone
  exit 2, empty stdout, `{"error":{"code":"usage","message":"no command given:
  run 'blip --help'"}}`; `blip frobnicate` exit 2 `unknown_command` naming the
  word and 'blip --help'; `--url garbage --help` 0 / document and
  `read --url garbage --help` 0 / read's section; `instance --version down` and
  `instance --version` still exit 0 / 28 B (pre-word parse kept)

## Deviation (one, deliberate)

`instance --help up` (a help flag before a known instance word) prints the
complete document, not the instance section. The job's routing line assigns
every instance help spelling to the section, but the live pin
search_test.go TestInstanceSubcommandWithGlobalsBeforeWord/"help before up"
asserts that spelling's output contains "Commands", which no section carries and
which the job requires me not to edit. No frozen case covers that spelling, so
the complete document satisfies both; `instance --help` with no word still
prints the section (case 2/4), and `instance up --help` reaches runInstanceUp's
section branch. Recorded here because it is the one place the code follows an
existing pin over a routing sentence.
