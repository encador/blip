---
agent: writer
files:
  - internal/cli/help.go
  - internal/cli/cli.go
  - internal/cli/search.go
  - internal/cli/read.go
  - internal/cli/doctor.go
  - internal/cli/instance.go
---

## Why

Task 1 of work/0287-agent-help.architect/job.md, executed by runner 0288.
The frozen cases are already committed (commit 9f8d120, job
0289-help-surface-tests.drafter): 13 tests in the five internal/cli
test files, red for their intended reasons. You implement the composed
help surface that turns them green. The tests are the contract; do not
edit any test file.

## Do

One new file `internal/cli/help.go` — the one place every help text
lives (owner-pinned placement):

- `helpHeader`: the top-level `Usage:` line, a `Commands:` index naming
  search / read / doctor / instance up / instance down, a
  global-flags block (`--url` and `--help` on every command,
  `--version` marked top-level-only), and a one-line pointer stub for
  the cross-cutting rules (task 2 pins the content; one line is enough
  now). The header is the only top-level text.
- Five section constants — search, read, doctor, instance (one merged
  section covering up and down) — each beginning with its own
  `Usage: blip <command>` line. Move the existing texts as they stand
  (search's, read's flags + view-exclusion prose, doctor's minus its
  `Commands:` block, instance's = the up text plus the down sentence
  and flags), minus every per-section `--version` flag line.
  Read's section opens `Usage:` / `  blip read [flags] <url…>` — a
  real section, not the global block. The instance section covers
  `blip instance up [flags]` and `blip instance down [flags]`.
- A compose function (e.g. `helpDocument() string`) returning header +
  the five sections in command-list order, assembled from the
  constants at print time. Section texts must end so that each
  section's exact `--help` output bytes appear verbatim inside the
  document (case 3 asserts byte-for-byte containment; joining
  sections that each end with exactly one `\n`, header included, is
  the safe shape).

Routing and flagset changes in the four command files and cli.go —
delete the old `usageText`, `searchUsage`, `readUsageText`,
`doctorUsage`, `instanceUpUsage`, `instanceDownUsage` constants
entirely; no text is maintained twice:

- `blip --help` → the complete document, exit 0 (cli.go).
- `search/read/doctor --help` → that command's section (the command
  files' own `--help` branches print their section constant).
- `instance --help`, `instance up --help`, `instance down --help` →
  the instance section: the pre-word parse branch in cli.go and both
  runInstanceUp/runInstanceDown print it. A bare `instance --help`
  prints the section, not the global document.
- Unknown-word `--help` (frobnicate, instance foo) keeps printing the
  complete document — the existing pins demand it.
- `--version` removed from every subcommand flagset (search, read,
  doctor, instance up, instance down — and the pre-word instance parse
  keeps it, that one is top-level-equivalent and the pin
  `--url=garbage instance up --version`-style behaviours: check
  TestInstanceBranchLocks and keep only what still holds; the frozen
  cases say `instance up --version` → exit 2, and the pre-word parse
  `blip instance --version` is NOT covered by any frozen case — keep
  it working like today unless a frozen case says otherwise).
  `blip <command> --version` becomes exit 2 `invalid_flag` via pflag's
  unknown-flag error.
- `blip` alone: the stderr message becomes a single-line JSON error
  object (code `usage`) whose message names `blip --help`, stdout
  empty — the old message embedded the whole usage text; drop that.
- `unknown_command` messages, at every fail site (default, instance
  bare/unknown, runUnknownCommand): the message names the word(s) and
  suggests `blip --help`, uniform shape, e.g.
  `unknown command %q: run 'blip --help'`.

Constraint: `--help` at every level wins over a bad `--url` (existing
pins plus the new sweep), help is always text and exit 0, no command
gains a new flag, `--version` at top level unchanged.

Acceptance gate (run it, on green claim it in your log):

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

The 13 frozen tests are:

- cli_test.go: TestTopLevelHelpPrintsTheCompleteDocument,
  TestCompleteHelpCarriesEachSectionVerbatim,
  TestEveryHelpSectionBeginsWithItsOwnUsage,
  TestHelpNeedsNothingConfigured, TestHelpWinsOverBadURLAtEveryLevel,
  TestBareBlipUsageErrorNamesTopLevelHelp,
  TestUnknownWordNamesTheWordAndSuggestsHelp,
  TestHelpSurfaceHasNoANSIOrControlBytes,
  TestSubcommandVersionIsInvalidFlag,
  TestTopLevelVersionWinsOverBadURL, TestHelpSurfaceWinsOverBadURLSweep
- search_test.go: TestSearchHelpIsItsOwnSection (plus the corrected
  subtests of TestGlobalsAfterCommandWord,
  TestUnknownWordStillHonoursGlobals, TestStubCommandURLPrecedence)
- read_test.go: TestReadHelpIsItsOwnSection
- doctor_test.go: TestDoctorHelpIsItsOwnSection
- instance_test.go: TestInstanceHelpPrintsOneMergedSection (plus the
  corrected TestInstanceDownHelp)

## Read

- work/0287-agent-help.architect/job.md — task 1, the contract
- work/0289-help-surface-tests.drafter/log.md — the measured freeze
- internal/cli/cli_test.go (the helpers runHelp / wantSectionUsage and
  the frozen cases — read them before writing a line)
- internal/cli/{cli,search,read,doctor,instance}.go — the current
  dispatch, texts and flagsets

## Done when

- the project gate is green, all 13 frozen cases included
- no file outside your `files:` list is touched; no test edited

## Stop if

- a frozen case cannot be satisfied without editing a test, or the
  scope forbids a change a case demands (report the case)
