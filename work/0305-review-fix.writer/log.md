---
status: done
---
## State
Base: 214a6aa83e1e818c190eb73a61437a5edced47d7
Done: both 0304 pins green, whole gate clean, only internal/cli/help.go changed
Blocked: -
## Work
- read: work/0305-review-fix.writer/job.md
- read: work/0303-help-truth-review.reviewer/log.md - the two defects being fixed
- read: work/0304-review-triage.drafter/job.md - the red pins and the measured shortcut map
- read: internal/cli/help.go (60-180) - the search example line and read's exit-5 line
- read: internal/cli/search_test.go (1411-1607) - the pin TestSearchHelpExampleBangsAreKeptEngines and its measured bangEngines map, so the example bang had to resolve through the map
- read: internal/cli/read_test.go (2012-2050) - the pin TestReadHelpExitFiveNamesItsDesignCauses and its required markers
- read: internal/cli/cli_test.go (1060-1240) - the byte-for-byte freeze helpers, to confirm the exit-code block and the non-standing example lines are excluded (they are)
- changed: internal/cli/help.go:93 - search's query-syntax example `:de !so …` -> `:de !st …`, the measured stock stackoverflow shortcut; `!gh`/`!images` untouched
- changed: internal/cli/help.go:152 - read's exit-5 line: added `a non-2xx final status (http_error)`, widened `redirect_blocked` to "a refused or unreadable redirect" (hop cap and bad Location, not only cross-site) and `too_large` to "a response over the internal size or start-tag caps" (both triggers); all four codes still spelled
- ran: go build ./... && go vet ./... && gofmt -l . -> exit 0, no output
- ran: go test ./internal/cli/ -count=1 -> ok github.com/encador/blip/internal/cli 0.178s
- ran: go test ./internal/cli/ -count=1 -run 'TestSearchHelpExampleBangsAreKeptEngines|TestReadHelpExitFiveNamesItsDesignCauses' -v -> both PASS; measured read entry names redirect_blocked/unsupported_type/pdf/http_error/too_large, measured example bangs [gh images st] all kept by keep_only
- ran: go test ./... -count=1 -> all packages ok (cli, config, egress, instance, read, runtime, search, state)
- read: .git/logs/HEAD and .git/HEAD - mistake, disclosed: this log was written with `write`, which clobbered the stamped Base line before I read it. The stamp is reconstructed from the reflog: job 0305's files were committed as 97794ff ("0300 help-truths: fix writer job 0305") after the stamp, so the stamped base is that commit's parent, 214a6aa ("0304 review-triage: pin measured bang shortcuts and read's http_error cause"). No git command was run.
