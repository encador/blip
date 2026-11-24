# 0031 — review of 0030 (M2 task 2 fix-forward, round 3)

agent: reviewer
files: []

## Why

Fix-forward dispatched from a clean tree by architect job 0014
(`work/0014-m2-search.architect/`): worker job 0030 repaired the one
case pinned by review 0029 (runs 0024/0026/0028 are history — this
patch is the last repair). You are the review: judge the patch cold.

## Do

Review the patch at `/tmp/0030/diff.patch` (54 lines): the `instance`
branch of `internal/cli/cli.go` now parses post-word globals before
dispatching on the subcommand word. The acceptance command the
architect ran green is `go build ./... && go vet ./... && gofmt -l . &&
go test ./... -count=1`.

Check the patch against what the fix-forward job required:

1. `instance` parses its post-word arguments with the globals-only
   interspersed flagset (help/version win, unknown flag → exit 2
   `invalid_flag`, changed `--url` validated with `usableHTTPURL`),
   then dispatches: `up`/`down` → the existing stub with the validated
   URL; no word → `unknown_command` naming `instance`; other word →
   `unknown_command` naming `instance <word>`, words only.
2. Nothing else changed: every other branch and every green case is
   untouched; no other file is touched.

Report every finding with `file:line` and the evidence from the
patch, what breaks and what would change. Then list `## Uncovered`:
behaviours from the requirements that no frozen case pins. You do not
rank, decide or edit; the architect triages.

## Do not

- Do not run git, and do not modify anything: `files:` is empty, your
  log is the deliverable.

## Read

- `/tmp/0030/diff.patch` — the patch under review, all of it
- `internal/cli/search_test.go` —
  `TestInstanceSubcommandWithGlobalsBeforeWord` and the earlier case
  groups, for cross-checking coverage
- `internal/cli/cli.go` — the touched source and its neighbouring
  branches (`runStubCommand`, `runUnknownCommand`, the search
  dispatch)
- `internal/cli/cli_test.go`, `internal/cli/config_test.go` — the M1
  pins

## Write

- your log at `work/0031-review-t0030.review/log.md`: findings with
  `file:line`, then `## Uncovered` as concrete cases

## Done when

- every finding carries its evidence, and each requirement is either
  pinned by a frozen case or listed in `## Uncovered`

## Stop if

- the patch is not readable from the named path, or a claim cannot be
  checked from the patch and the files above → say so in the log rather
  than guessing
