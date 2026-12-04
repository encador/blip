---
status: done
---
## State
Base: f9de63ad4717e0d8da076e94731cbcdfc4d925bb
Done: all six 0301 red cases green, the frozen byte-for-byte goldens green, the whole internal/cli suite and the project gate green; only internal/cli/help.go changed
Blocked: -
## Work
- read: work/0302-help-text-fix.writer/job.md - the task
- read: work/0299-help-truths.architect/job.md - task 1, the contract for the six corrections
- read: work/0301-help-truth-cases.drafter/job.md - the cases filed red
- read: internal/cli/help.go - the six lines' current text
- read: internal/cli/cli_test.go (lines 960-1490) - the shared scoping helpers (helpExitEntry, helpBangProse, helpWithout*), the freeze goldens, the header 5-row case; beyond `## Read`, needed to learn exactly which stretches are frozen and how each entry is delimited (a section's exit-5 entry may not wrap: helpExitEntry treats a code that opens its line as header-table style and cuts the entry at the next newline)
- read: internal/cli/search_test.go (lines 540-670, 1380-1600) - cases 1, 2, 5 and the in-place-corrected query-syntax and exit-5 pins
- read: internal/cli/read_test.go (lines 2000-2050) - case 3's read half
- read: internal/cli/instance_test.go (lines 960-1040) - case 4, the per-subcommand exit-code and --image scope assertions
- read: DESIGN.md §5 (exit-code registry), §6 (search taxonomy, the `!!` 302 rule), §7 (content types / unsupported_type), §9 (instance up/down registry) - the contract the texts must match
- read: internal/instance/settings.yml (keep_only, via embeddedKeepOnly's measured output) - stackoverflow kept, wikipedia pruned
- changed: internal/cli/help.go:65 - header 5-row gains "unsupported media type" between refused format and too large
- changed: internal/cli/help.go:93 - query-syntax example `:fr !wp Wau Holland` → `:de !so string formatting` (stackoverflow is kept; !gh/!images lines untouched)
- changed: internal/cli/help.go:97-99 - `!!` sentence states the truth: request made, SearXNG answers 302 to a third-party engine, blip refuses to follow it, exit 2 external_bang naming the target; "before the request" removed; rewrapped inside the same paragraph so the freeze's anchor-to-blank-line cut still applies
- changed: internal/cli/help.go:108 - search exit-5 names format_refused (403), invalid_response (unusable 2xx), too_large (8 MiB cap); paywall and the redirect causes gone; kept on one physical line so helpExitEntry delimits the whole entry
- changed: internal/cli/help.go:152 - read exit-5 names redirect_blocked, unsupported_type led by PDFs, too_large; one physical line; 7's clause untouched
- changed: internal/cli/help.go:195 - --image scoped to up, saying down rejects it
- changed: internal/cli/help.go:201-202 - instance exit codes split per subcommand: up 0/4/5 naming adopt_refused, state_mismatch, settings_write; down 0/4 best-effort, never 5
- ran: go build ./... && go vet ./... && gofmt -l . -> clean (no output from vet or gofmt)
- ran: go test ./internal/cli/ -count=1 -> ok, 0.177s (before the fix the same command failed exactly the six 0301 cases: TestSearchHelpExitFiveNamesTheDesignCauses, TestSearchHelpExternalBangStatesTheUnfollowedRedirect, TestSearchHelpExampleBangsAreKeptEngines, TestReadHelpExitFiveNamesItsDesignCauses, TestHelpHeaderFiveRowNamesUnsupportedMediaType, TestInstanceHelpStatesExitCodesPerSubcommand)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> all packages ok (cli 0.218s, instance 16.103s, others ok); gate green
