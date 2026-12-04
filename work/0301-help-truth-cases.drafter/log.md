---
status: done
---
## State
Base: 6fe0aa88529f8a897d1f697cae7fbabac18fe46b
Done: cases 1-6 filed in the four named test files, joining the existing idioms (`runHelp`, `runCLI`, `helpExitCodeBlock`, `helpFactCase`); six cases red for their intended reason, everything else green; the three contradicted pins corrected in place; committed on `task/0300-help-truths`.
Blocked: -
## Work
- read: work/0301-help-truth-cases.drafter/job.md - the case list transcribed below
- read: work/0299-help-truths.architect/job.md - task 1, the contract
- read: internal/cli/help.go - the six offending lines
- read: internal/instance/settings.yml - the 12-entry keep_only set
- read: internal/cli/cli_test.go (all 966 lines) - idioms, header pins
- read: internal/cli/search_test.go (help sections) - idioms, the two pins corrected
- read: internal/cli/read_test.go (help section) - idioms
- read: internal/cli/instance_test.go (help sections) - idioms, --url pin
- read: DESIGN.md §5/§6/§7/§9 (exit-code registries, read's unsupported_type), DECISIONS.md 2026-11-27 (keep_only prune, "!wp" warns)
- read: internal/search/search.go:236 - redirectError, where external_bang is classified from the 302
- changed: internal/cli/search_test.go - cases 1, 2, 5; corrected in place the `:fr !wp` marker (TestSearchHelpContent and TestSearchHelp's `:fr`) and the exit-5 regexp's `paywall` alternative
- changed: internal/cli/read_test.go - case 3's read half (exit-5 entry causes, PDFs led)
- changed: internal/cli/instance_test.go - case 4 (per-subcommand up 0/4/5 + three causes, down 0/4 never 5, --image scoped to up)
- changed: internal/cli/cli_test.go - case 3's header half, case 6's freeze (anchor-based mutable stretches + five measured goldens), shared helpers helpExitEntry/helpBangProse/containsAnyFold
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean (no output)
- ran: `go test ./... -count=1` -> internal/cli FAIL (the six new cases only); config, egress, instance, read, runtime, search, state ok
- ran: `go test ./internal/cli/ -v` -> 6 FAIL, all new: TestHelpHeaderFiveRowNamesUnsupportedMediaType (5-row lacks "unsupported media type"), TestInstanceHelpStatesExitCodesPerSubcommand (block "0 success · 4 no runtime or backend failure · 5 state mismatch", no per-command split), TestReadHelpExitFiveNamesItsDesignCauses ("5 policy error", no causes), TestSearchHelpExitFiveNamesTheDesignCauses ("(403 html-only instance, paywall, blocked cross-site redirect)", invalid_response/too_large absent), TestSearchHelpExternalBangStatesTheUnfollowedRedirect (carries "before the request", no 302/target/request-made), TestSearchHelpExampleBangsAreKeptEngines (!wp -> wikipedia, not in keep_only)
- ran: `/tmp/.../blip --help` and the six section spellings -> measured fixtures (6500/1521/1777/691/692 bytes; instance up == down == instance)
- ran: fixture lint, real pipeline: read keep_only at test time -> 12 entries [google cse, google cse images, github, stackoverflow, superuser, askubuntu, mdn, mankier, brave, brave.images, pexels, wikicommons.images]; example bangs [gh, images, wp]; gh -> github kept true, images kept true, wp -> wikipedia kept false
- ran: fixture lint, simulated fix in /tmp (help.go only: three search/read/header exit texts, the `!!` sentence reflowed, `:de !so` example, per-subcommand instance codes with a wrapped --image note) -> all six cases green, every existing pin green incl. case 6's goldens; changing one unrelated word (doctor's prose) reddens case 6 (guard bites)
- ran: case 6 goldens measured from the real CLI before the fix (header 1479 B, search 1142 B, read 1650 B, doctor 626 B, instance 560 B) with only the named stretches dropped
- case 5 fixture: bang->engine map is the contract's own (`!gh`=github, `!so`=stackoverflow, `!wp`=wikipedia); a bang that is an engine's own name needs no mapping, so `!mdn`/`!github`/`!stackoverflow` pass unchanged
- note: the user instruction for this run asked for the commits; done on `task/0300-help-truths`, subject `0301 help-truth-cases: ...`, body `Log: work/0301-help-truth-cases.drafter/log.md`
