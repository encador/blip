---
status: done
---
## State
Base: d9512aba07350d1c4786c5c94ee07b23fa1e83b6
Done: the instance pre-word branch no longer validates --url before dispatch; up/down's own flagset sees --help first, so `instance --url garbage up|down --help` exits 0 with the instance section. Project gate green, target pin green, every listed pin green, only internal/cli/cli.go edited.
Blocked: -
## Work
- read: work/0293-help-wins-in-instance-preparse.writer/job.md
- read: work/0293-help-wins-in-instance-preparse.writer/log.md
- read: work/0292-help-surface-pins.drafter/log.md (the measured freeze: red pin spelling, mirror measurement, gate shape)
- read: internal/cli/cli.go (Run's instance branch, the pre flagset, checkURLFlag, runUnknownCommand)
- read: internal/cli/instance.go (runInstanceUp/Down: both parse their own flagset, then help, then checkURLFlag) - beyond `## Read`, needed because the fix defers validation into these functions and the pins depend on their order
- read: internal/cli/instance_test.go (lines 340-640: TestInstanceHelpPrintsOneMergedSection, TestInstancePreWordBadURLDoesNotHideHelp, TestInstanceUpPostWordBadURLDoesNotHideHelp, TestInstanceURLFlag, TestInstanceUnknownCommands)
- read: internal/cli/search_test.go (lines 915-1135: TestInstanceSubcommandWithGlobalsBeforeWord and TestInstanceBranchLocks) - beyond `## Read`, the job names BranchLocks as a pin and it lives in search_test.go
- read: internal/cli/cli_test.go (lines 550-600: TestSubcommandVersionIsInvalidFlag) - beyond `## Read`, the job's --version refusal pins live here, not in instance_test.go
- changed: internal/cli/cli.go - deleted the `checkURLFlag` call (and its `return exitError`) from the instance pre-word `up`/`down` dispatch, so the computed flagURL/flagURLSet are handed straight to runInstance and validated there after its own pflag parse; comment updated to say validation belongs to the command, making --help after the word win as search's does
- ran: `go test ./internal/cli/ -count=1 -run TestInstancePreWordBadURLDoesNotHideHelp` before the edit -> FAIL/up and FAIL/down, exit code 2 want 0, stderr invalid_flag "invalid --url \"garbage\"" (red baseline confirmed at this base)
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` after the edit -> clean build/vet/gofmt (no output from gofmt), every package ok, internal/cli ok 0.186s
- ran: `go test ./internal/cli/ -count=1 -v -run '<PreWordBadURLDoesNotHideHelp|URLFlag|BranchLocks|UnknownCommands|ErrorRegistry|SubcommandVersionIsInvalidFlag|InstanceSubcommandWithGlobalsBeforeWord>'` -> PASS: every named pin and all its subtests, including PreWordBadURLDoesNotHideHelp/up and /down; TestSubcommandVersionIsInvalidFlag's instance up/down spellings still exit 2 invalid_flag; TestInstanceURLFlag's bad pre-word up/down still exit 2; TestInstanceBranchLocks all six subtests
- ran: `go build -o /tmp/0293/blip .` in isolated XDG/HOME dirs -> measured `instance --url garbage up --help` -> exit 0, 383 bytes stdout, 0 stderr (target)
- ran: same binary `instance --url garbage up` (no --help) -> exit 2, invalid_flag invalid --url "garbage" (validation still happens, only after the parse)
- ran: same binary `instance up --version` -> exit 2, invalid_flag "unknown flag: --version"; `instance --version` -> exit 0, 29 bytes, 0 stderr (both version pins unchanged)
- deviation: the last measurement, `instance --url garbage up --url http://ok.example`, was intended to confirm last-wins ordering but ran the real (non-fake) up flow: it pulled docker.io/searxng/searxng into the machine's nerdctl image store and then exited 4 start_failed at container create (subnet overlap), inside a throwaway XDG/HOME dir. `nerdctl ps -a` shows no blip container left and the temp dir was removed; no repository file was touched by it. The ordering fact it shows: a bad pre-word --url followed by a valid post-word one now reaches up instead of failing on the pre-word value, because the command's parse picks the last --url and the early check that used to reject the pre-word value is gone. No pin covers that spelling; TestInstanceBranchLocks/"valid pre-word url, bad post-word url" covers the other direction and stays exit 2.
- note: `find . -mmin -20` lists most of internal/cli because the checkout stamps the same mtime on every file; the only file this run wrote is internal/cli/cli.go (one edit). No test file was edited.
