---
agent: writer
files:
  - internal/cli/cli.go
  - internal/cli/help.go
---

## Why

The top-level-only version contract fails in three flagsets. Read help wrongly promises a hard whole-output cap; the shared per-URL budget excludes omission notices and runtime behavior must not change.

## Do

In `Run` and `runUnknownCommand`, remove the version registrations/branches in instance pre-subcommand, instance fallback, and unknown-command parses; update stale comments. Keep top-level version/help, parse-first ordering within each parse, all help routing, positional `--` semantics, and last-wins URL behavior. No token scan or routing rewrite. In `helpRead` match the frozen `helpGoldenRead` flag line and cap clause only, with a matching private summary comment if needed. Do not touch any tests or budget code.

## Read

- `work/0326-cli-contract-cleanup.architect/job.md` — task 1 exact contract and acceptance.
- `internal/cli/cli_test.go` — frozen `TestVersionAfterCommandWordIsAnUnknownFlag`, `TestHelpUntouchedRegionsStayByteForByte` and golden, existing help identity and leaf checks.
- `internal/cli/read_test.go` — `TestReadHelpContent`.
- `internal/cli/search_test.go` — frozen legacy inversions in `TestInstanceSubcommandWithGlobalsBeforeWord` and `TestInstanceBranchLocks`.

## Done when

Project gate `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` passes with no formatter hits. Runner independently executes the gate and full built CLI acceptance including loopback. Keep scratch in `/tmp/0327`; no commit.

## Stop if

A frozen case needs a change outside your file scope or the contract contradicts the measured pipeline.
