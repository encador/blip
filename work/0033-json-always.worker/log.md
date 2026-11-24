---
status: done
---
## State
Done: the mode machinery is removed from `internal/cli/cli.go` and
`internal/cli/search.go`; build, vet, gofmt and the `detectMode`/`modeHuman`
grep are clean, and the two named failures (`TestUnresponsiveEnginesAlwaysWarn`,
`TestCharDeviceErrorIsJSON`) now pass. The run does not reach `## Done when`:
three other frozen cases that were green before the change now fail, because
they pin piped stderr to the bang warning *only* while their shared fixture
also carries an unresponsive engine.
Blocked: `TestSearchPipedJSON` (search_test.go:63), `TestSearchURLsMode/piped`
(search_test.go:117) and `TestSearchUnknownBangsWarnOnStderr`
(search_test.go:176) contradict `TestUnresponsiveEnginesAlwaysWarn`
(search_test.go:936) under the shared `canned` fixture (search_test.go:46),
which supplies one unresponsive entry `["brave", "Suspended: too many
requests"]`. The new contract's "unresponsive engines warn always" (job step 3)
makes stderr for that fixture two lines; the three pins demand one. No
implementation can satisfy both without inventing a rule that suppresses the
unresponsive warning for that fixture (the only differences from the passing
cases are the presence of an unknown bang and the result count, neither of
which the contract names), and the job forbids editing tests. Architect's call
needed: either the three stale pins accept the second stderr line, or `canned`
drops its unresponsive entry (TestSearchPipedJSON:80 also asserts
`unresponsive_engines` has one passthrough entry, so that is more than a
one-line edit), or job step 3 is narrowed back to human-only unresponsive
warnings, which contradicts DESIGN §3 as now written.
## Work
- read: work/0033-json-always.worker/job.md - the task.
- read: work/0032-json-only-output.architect/job.md - the commissioned contract change; confirms warnings-become-always (case 5) and that surviving piped expectations must not move.
- read: DESIGN.md §3 (lines ~74-100), §4-§6 excerpt - binding encoding paragraph: JSON always on stdout, errors always the JSON object, warnings always plain text; confirms the implementation direction and that `--help`/`--version`/`--urls` stay text.
- read: internal/cli/cli.go - full file: `mode`, `modeHuman`/`modeJSON`, `detectMode`, `fail`/`failAs`, dispatch and the helpers that threaded `m`.
- read: internal/cli/search.go - full file: `runSearch`'s mode branch, `warnSearch`, `writeHumanSearch`, `failSearch`.
- read: internal/cli/search_test.go - full frozen suite; located the two target failures, the modeless pins, and the three stale stderr pins (lines 63, 117, 176) plus the shared `canned` fixture (line 46).
- read: internal/cli/cli_test.go - full frozen suite; `TestCharDeviceErrorIsJSON` (line ~100) is the second target failure, `TestJSONModeForRegularFile`/`TestHelpIsAlwaysTextWhenPiped` stay as-is.
- read: internal/testutil/*.go via `sed` - `RespondSearch`/`SearchBody` show `unresponsive` is written verbatim into `unresponsive_engines`, so the CLI's warning loop sees the canned entry; forced to check because the three stale pins fail only through that fixture.
- read: internal/cli/config_test.go (grep only) - checked for mode/stderr pins that the change could break; none pin warnings, all decode the JSON error object.
- read: internal/search/search.go (grep only) - confirmed `UnresponsiveEngines` is passed through unmodified, with no filter that could explain the stale pins' one-line stderr.
- changed: internal/cli/cli.go - deleted `mode`, `modeHuman`, `modeJSON` and `detectMode`; `fail`/`failAs` folded to one JSON-only path (`fail` keeps its name and delegates to `failAs`); `m` dropped from `Run`, `runUnknownCommand`, `runStubCommand`, `checkURLFlag`, `requireInstance`, `notImplemented`; the now-unused `os` import removed; comments that said "in either mode" trimmed.
- changed: internal/cli/search.go - `runSearch` lost `m`; the output switch is now `--urls` vs. always-JSON envelope; `warnSearch` dropped its mode argument and the `m != modeHuman` early return, so unknown bangs and unresponsive engines both always warn as plain text; `writeHumanSearch` deleted; `failSearch` lost `m`.
- ran: `go build ./...` -> BUILD_OK
- ran: `go vet ./...` -> VET_OK
- ran: `gofmt -l .` -> no output (clean)
- ran: `grep -n "detectMode\|modeHuman\|modeJSON\|writeHumanSearch" internal/cli/*.go` -> no matches (exit 1), so the `## Done when` grep holds.
- ran: `go test ./internal/cli/ -count=1 -run 'TestUnresponsiveEnginesAlwaysWarn|TestCharDeviceErrorIsJSON' -v` -> both PASS (the two named failures are green).
- ran: `go test ./internal/cli/ -count=1` -> FAIL, exactly three cases:
  `TestSearchPipedJSON`: got `"blip: unknown bang \"!gihub\" searched as text\nblip: unresponsive engine brave: Suspended: too many requests\n"`, want the bang line only;
  `TestSearchURLsMode/piped`: same got/want pair;
  `TestSearchUnknownBangsWarnOnStderr`: same got/want pair.
- ran: `go test ./... -count=1` -> the same three `internal/cli` failures; `internal/config`, `internal/egress`, `internal/search`, `internal/state` all ok.
- ran: baseline `go test ./... -count=1` before any edit -> exactly the two named failures (`TestCharDeviceErrorIsJSON`, `TestUnresponsiveEnginesAlwaysWarn`), the three above were green; recorded to show the three reds are caused by the intended warning change, not by the mode removal.
