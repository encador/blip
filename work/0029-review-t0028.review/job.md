# 0029 — review of 0028 (M2 task 2 fix-forward, round 2)

agent: reviewer
files: []

## Why

Fix-forward dispatched from a clean tree by architect job 0014
(`work/0014-m2-search.architect/`): worker job 0028 repaired the
cases pinned by review 0027 (runs 0024/0026 are history — this patch
is the last repair). You are the review: judge the patch cold.

## Do

Review the patch at `/tmp/0028/diff.patch` (62 lines): a new
`runUnknownCommand` in `internal/cli/cli.go` routing unknown words,
bare `instance`, and `instance <not up|down>` through post-word
globals parsing. The acceptance command the architect ran green is
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`.

Check the patch against what the fix-forward job required:

1. The unknown-command branches parse post-word arguments with the
   globals-only interspersed flagset, mirroring `runStubCommand`:
   `--help` → global usage exit 0 before any `--url` validation in
   either position; `--version` → version lines exit 0; unknown flag →
   exit 2 `invalid_flag` before `unknown_command`; changed `--url`
   validated with `usableHTTPURL`; otherwise `unknown_command`, naming
   only the command words, never flags.
2. Nothing else changed: every green case (including the
   `TestStubCommandURLPrecedence` locks and the M1 pins, especially
   `TestGlobalFlagBeforeCommandAndBareInstance`) must be unaffected,
   and no other file is touched.

Report every finding with `file:line` and the evidence from the
patch, what breaks and what would change. Then list `## Uncovered`:
behaviours from the requirements that no frozen case pins. You do not
rank, decide or edit; the architect triages.

## Do not

- Do not run git, and do not modify anything: `files:` is empty, your
  log is the deliverable.

## Read

- `/tmp/0028/diff.patch` — the patch under review, all of it
- `internal/cli/search_test.go` — `TestUnknownWordStillHonoursGlobals`
  and `TestStubCommandURLPrecedence`, for cross-checking coverage
- `internal/cli/cli.go` — the touched source and its neighbours
  (`runStubCommand`, the dispatch)
- `internal/cli/cli_test.go`, `internal/cli/config_test.go` — the M1
  pins the patch must hold

## Write

- your log at `work/0029-review-t0028.review/log.md`: findings with
  `file:line`, then `## Uncovered` as concrete cases

## Done when

- every finding carries its evidence, and each requirement is either
  pinned by a frozen case or listed in `## Uncovered`

## Stop if

- the patch is not readable from the named path, or a claim cannot be
  checked from the patch and the files above → say so in the log rather
  than guessing
