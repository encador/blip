---
status: done
---
## State
Done: the output-mode machinery is gone from `internal/cli/cli.go` and
`internal/cli/search.go`. `go test ./internal/cli/ -count=1` and
`go test ./... -count=1` are green, the five frozen failures included; build,
vet and gofmt are clean; the `detectMode`/`modeHuman` grep returns nothing.
Blocked: -
## Work
- read: work/0034-json-always-retry.worker/job.md - the task.
- read: work/0032-json-only-output.architect/job.md - the contract change and its cases (JSON always on stdout, errors always the JSON object, warnings always plain text, `--help`/`--version`/`--urls` unchanged).
- read: DESIGN.md §3 excerpt - the binding "JSON always" paragraph, confirming the error/warning split the code now implements.
- read: internal/cli/cli.go - full file: `mode`, `modeHuman`/`modeJSON`, `detectMode`, `fail`/`failAs`, the dispatch and every helper that threaded `m`.
- read: internal/cli/search.go - full file: `runSearch`'s mode branch, `warnSearch`, `writeHumanSearch`, `failSearch`.
- read: internal/cli/search_test.go lines 1-200 - the corrected piped/`--urls`/unknown-bang stderr pins and the shared `canned` fixture (one unknown bang plus one unresponsive entry).
- read: internal/cli/cli_test.go lines 80-213 - `TestCharDeviceErrorIsJSON` and the other modeless error-shape pins.
- read: work/0033-json-always.worker/log.md - the reverted attempt's record: same edit, blocked on the three stale stderr pins this job says were corrected; used to confirm the change set and that the only difference now is the test pins.
- ran: `go test ./internal/cli/ -count=1` before any edit -> FAIL, exactly the five named cases (`TestCharDeviceErrorIsJSON`, `TestSearchPipedJSON`, `TestSearchURLsMode/piped`, `TestSearchUnknownBangsWarnOnStderr`, `TestUnresponsiveEnginesAlwaysWarn`), confirming the baseline.
- changed: internal/cli/cli.go - deleted `mode`, `modeHuman`, `modeJSON`, `detectMode` and the `os` import they needed; `fail`/`failAs` folded to one JSON-only path (`fail` keeps its name and delegates to `failAs`, `failAs` keeps the text line only as a last-resort fallback if `json.Marshal` ever fails); `m` dropped from `Run`, `runUnknownCommand`, `runStubCommand`, `checkURLFlag`, `requireInstance`, `notImplemented`; stale "in either mode" comments trimmed.
- changed: internal/cli/search.go - `runSearch` lost `m` and its `m == modeJSON` case, so the output switch is `--urls` vs. always single-line JSON; `warnSearch` dropped its mode argument and the `m != modeHuman` early return, so unknown bangs and unresponsive engines both always warn as plain text lines; `writeHumanSearch` deleted; `failSearch` lost `m`. No flag, validation order, exit code, message or `--help`/`--version`/`--urls` output touched.
- ran: `gofmt -l .` -> no output (clean)
- ran: `go build ./...` -> BUILD_OK
- ran: `go vet ./...` -> VET_OK
- ran: `grep -n "detectMode\|modeHuman\|modeJSON\|writeHumanSearch" internal/cli/*.go` -> no matches (exit 1), so the `## Done when` grep holds.
- ran: `go test ./internal/cli/ -count=1 -run 'TestUnresponsiveEnginesAlwaysWarn|TestCharDeviceErrorIsJSON|TestSearchPipedJSON|TestSearchURLsMode|TestSearchUnknownBangsWarnOnStderr' -v` -> all PASS (`TestSearchURLsMode` including its `piped` and `char_device` subtests); the five former failures are green.
- ran: `go test ./internal/cli/ -count=1` -> ok `github.com/encador/blip/internal/cli`
- ran: `go test ./... -count=1` -> ok for cli, config, egress, search, state; no test files for blip, build, testutil.
- ran: `grep -n "mode" internal/cli/cli.go internal/cli/search.go` -> only `M1's` comment references remain; no stale mode language.
