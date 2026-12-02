---
agent: reviewer
files: []
---

## Why


# Review the help content patch (0287 task 2)

## Why

Task 2 of `work/0287-agent-help.architect/job.md` poured the content
into blip's composed help surface: the texts rewritten in
`internal/cli/help.go`, the `instance --help up` routing corrected in
`cli.go`, and one CLI-boundary fact pin per task-2 fact frozen across
the five `internal/cli` test files. The frozen suite is green. Your
job is the adversarial read: does the delivered text actually carry
every fact the task's lists name, is every frozen case a faithful pin
rather than a tautology, and is nothing broken that was green before
(this diff sits on a branch with extensive existing pins).

The contract is the task 2 section of
`work/0287-agent-help.architect/job.md` (fact lists: header, search,
read, doctor, instance; the one-place-per-fact composition rule at
text level) plus DESIGN §3's help-surface block and §5 exit-code
semantics. Facts not covered by a frozen case are findings — composed
uncovered cases, up to five, with the input that reaches them.

## Do

Read the patch at `/tmp/0297/diff.patch` (range `ce221d9da26eca6db190e669cde5239910308bd5..7e6ad50f0b3996df5b1a70d4a9639a7233e53d08`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0297/diff.patch` - the patch under review
- `internal/cli/help.go` - changed by the patch
- `internal/cli/cli.go` - changed by the patch
- `internal/cli/cli_test.go` - changed by the patch
- `internal/cli/search_test.go` - changed by the patch
- `internal/cli/read_test.go` - changed by the patch
- `internal/cli/doctor_test.go` - changed by the patch
- `internal/cli/instance_test.go` - changed by the patch
- ## Read

- `work/0287-agent-help.architect/job.md` - task 2, the contract
- DESIGN.md §3 help-surface block and §5 exit-code table - the facts
- `/tmp/0297/diff.patch` - the patch under review


## Done when
