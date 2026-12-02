---
status: done
---
## State
Base: 19b83006c6adf51f6da18fd3da5ac900ba525a70
Done: all four pins written into the two test files and measured; freeze run shows only the two intended red instance subtests, pins 2–4 green, no other regression. Build, vet and gofmt clean.
Blocked: -
## Work
- read: work/0292-help-surface-pins.drafter/job.md
- read: work/0292-help-surface-pins.drafter/log.md
- read: work/0291-help-surface-review.reviewer/log.md
- read: internal/cli/instance_test.go (all)
- read: internal/cli/search_test.go (lines 1-60, 550-720 via grep of the file's function list)
- read: internal/cli/cli_test.go (lines 1-120, 215-335, 420-647: runCLI, decodeErr, runHelp, usageBlock, wantSectionUsage, the 0289 help pins and the sweep)
- changed: internal/cli/search_test.go - pin 2 (TestSearchHelpLosesToParseError) and pin 4 (TestUnknownWordBadURLHelpPrintsCompleteDocument) added after TestSearchHelpIsItsOwnSection
- changed: internal/cli/instance_test.go - pin 1 (TestInstancePreWordBadURLDoesNotHideHelp, table over up/down, RED) and pin 3 (TestInstanceUpPostWordBadURLDoesNotHideHelp, GREEN) added before TestInstanceDownFlagSurface
- ran: `go build -o /tmp/0292/blip .` (isolated XDG dirs, BLIP_SEARXNG_URL unset) -> built, used for every measurement below
- ran: `blip instance --url garbage up --help` -> exit 2, stdout 0 bytes, stderr `{"error":{"code":"invalid_flag","message":"invalid --url \"garbage\": want an http or https URL"}}` (pin 1 intent: exit 0 + instance section)
- ran: `blip instance --url garbage down --help` -> exit 2, stdout 0 bytes, same invalid_flag URL message (pin 1 intent as above)
- ran: `blip --url garbage instance up --help` -> exit 0, 378 bytes, instance section, stderr empty (the mirror the pin 1 comment cites)
- ran: `blip search --help --version` -> exit 2, stdout 0 bytes, stderr `invalid_flag` "unknown flag: --version" (pin 2, matches intent)
- ran: `blip instance up --url garbage --help` -> exit 0, 378 bytes opening `Usage:\n  blip instance up [flags]`, carries --image/--url/--help and the down sentence, stderr empty (pin 3, matches intent)
- ran: `blip frobnicate --url=garbage --help` -> exit 0, 3315 bytes, 5 "Usage:" blocks, `Commands:` index at line 4, stderr 0 bytes; `cmp` against `blip --help` output -> IDENTICAL (pin 4, matches intent)
- ran: `gofmt -l internal/cli/` -> no output; `go vet ./internal/cli/` -> clean
- ran: `go test ./internal/cli/ -count=1 -run '<the four pin names>' -v` -> TestInstancePreWordBadURLDoesNotHideHelp/up FAIL, /down FAIL (exit code 2, want 0, invalid_flag URL message), the other three PASS
- ran: `go test ./internal/cli/ -count=1` (freeze run) -> FAIL, and the only failures are the two intended subtests:
    --- FAIL: TestInstancePreWordBadURLDoesNotHideHelp/up — instance_test.go:414: [instance --url garbage up --help]: exit code 2, want 0; stderr invalid_flag "invalid --url \"garbage\""
    --- FAIL: TestInstancePreWordBadURLDoesNotHideHelp/down — same spelling/message with down
  every other test in the package passes, so nothing regressed
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean (tree-wide gate for the two edited test files)
