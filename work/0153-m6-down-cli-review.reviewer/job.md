---
agent: reviewer
files: []
---

## Why

M6 task 4 (job 0123 task 4, runner 0150): `instance down` and
the real `up|down` CLI branch landed by writer 0152, frozen by
drafter 0151. The contract: architect job 0123's task-4 section
plus DESIGN §9 as folded at 9451d3b (error registry, `--`
resolution, blocking lock, best-effort cleanup) and DECISIONS
2026-11-26.

## Do

Read the patch at `/tmp/0153/diff.patch` (range `5043861ea52f0aeebeceabbd72ff71811f61a8db..a532e6bf23eabb1da1cf1d1dbae742b466771823`). Judge the change against the frozen cases;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0153/diff.patch` - the patch under review
- `internal/instance/down.go` - changed by the patch
- `internal/cli/instance.go` - changed by the patch
- `internal/cli/cli.go` - changed by the patch
- internal/cli/instance_test.go,internal/cli/search_test.go,internal/instance/instance_test.go - the contract


## Done when
