---
agent: reviewer
files: []
---

## Why

The third fix round of task 3 (runner 0136): the Start-failure path
joined the best-effort cleanup and the leftover line became
truthful. Reviews 0139/0143/0146 covered everything before; this
judges round 3's small diff — hunt hard for what it broke.

## Do

Read the patch at `/tmp/0149/diff.patch` (range `937e6396581941cebb1cd88b7e91f26e4cdb51fd..7162eacb8cad224869aaa0be20ecfd089adf6db9`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Hunt in particular: every former `removeQuietly` caller now stopping
first (does any path now stop a container it must not, or emit a
`stopped` notice where the frozen cases pin silence); the leftover
being set only on a remove error (a stop-NotFound with a successful
remove, a stop error with a remove-NotFound — does the flow stay
truthful in both); whether `leftover` can leak across the
once-per-run flow (one Up, two cleanup sites).

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0149/diff.patch` - the patch under review
- `internal/instance/instance.go` - changed by the patch
- internal/instance/instance_test.go - the contract


## Done when
