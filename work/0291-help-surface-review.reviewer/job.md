---
agent: reviewer
files: []
---

## Why

Task 1 of work/0287-agent-help.architect/job.md (runner 0288): the
composed help surface — one new file internal/cli/help.go holding every
text (header + five section constants + the compose function), the old
usageText and per-command usage constants deleted, `<command> --help`
printing its own section, `--version` removed from every subcommand
flagset, the unknown_command and bare-blip messages suggesting
`blip --help`. The frozen cases are the 13 tests committed at 9f8d120
plus the corrected pins.

## Do

Read the patch at `/tmp/0291/diff.patch` (range `9f8d1209bb39416f3d6b8fbc48226a43ea6ce115..19b83006c6adf51f6da18fd3da5ac900ba525a70`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0291/diff.patch` - the patch under review
- `internal/cli/help.go` - changed by the patch
- `internal/cli/cli.go` - changed by the patch
- `internal/cli/search.go` - changed by the patch
- `internal/cli/read.go` - changed by the patch
- `internal/cli/doctor.go` - changed by the patch
- `internal/cli/instance.go` - changed by the patch
- internal/cli/cli_test.go,internal/cli/search_test.go,internal/cli/read_test.go,internal/cli/doctor_test.go,internal/cli/instance_test.go - the contract


## Done when

- every in-scope corner is judged with evidence; uncovered cases are
  composed, runnable and each a distinct rule
- your log is filled and status done

## Stop if

- the patch is not reviewable in slices
