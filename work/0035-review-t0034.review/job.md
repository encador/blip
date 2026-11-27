# 0035 — review of 0034 (job 0032 task 1: JSON always)

agent: reviewer
files: []

## Why

Architect job 0032 (`work/0032-json-only-output.architect/`) dispatched
worker job 0034 from a clean tree (a retry replacing the reverted
0033, whose only flaw was three stale test pins, since corrected);
the patch below is its delivered work. You are the review: judge it
cold, from the patch.

## Do

Review the patch at `/tmp/0034/diff.patch` (468 lines): mode-machinery
removal in `internal/cli/cli.go` and `internal/cli/search.go`. The
acceptance command the architect ran green is
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`.

Check the patch against the contract it claims to implement (DESIGN
§3 as edited 2026-11-24, binding):

- Output encoding is JSON always: the envelope single-line on stdout,
  whatever the stdout type; `detectMode`, `mode`, `modeHuman`,
  `modeJSON` and `writeHumanSearch` are gone, and nothing dangles
  where they were threaded (`m` parameters).
- Errors are the single-line `{"error":{"code","message"}}` object on
  stderr always — no `blip: <message>` text branch survives anywhere
  in the error path (check every `fail`/`failAs`/`notImplemented`
  call site; a missed one would print text).
- Warnings are plain text lines always: unknown bangs and unresponsive
  engines on stderr in every case, `blip: unresponsive engine <name>:
  <parts joined with ": ">`.
- The always-text surfaces are untouched: `--help`, `--version`,
  `--urls` one URL per line, and the exit codes, error codes and
  message texts of every path.
- Nothing else changed: `internal/search/`, `internal/config/`, all
  tests untouched.

Report every finding with `file:line` and the evidence from the patch,
what breaks and what would change. Then list `## Uncovered`: contract
behaviours from the list above that no frozen case pins. You do not
rank, decide or edit; the architect triages.

## Do not

- Do not run git, and do not modify anything: `files:` is empty, your
  log is the deliverable.

## Read

- `/tmp/0034/diff.patch` — the patch under review, all of it
- `DESIGN.md` §3 — the binding encoding paragraph
- `internal/cli/search_test.go`, `internal/cli/cli_test.go` — the
  frozen acceptance, for cross-checking coverage
- `internal/cli/cli.go`, `internal/cli/search.go` — the touched
  source, for reading the patch in context
- `internal/cli/config_test.go` — the M1 pins the patch must hold

## Write

- your log at `work/0035-review-t0034.review/log.md`: findings with
  `file:line`, then `## Uncovered` as concrete cases

## Done when

- every finding carries its evidence, and each contract behaviour
  above is either pinned by a frozen case or listed in `## Uncovered`

## Stop if

- the patch is not readable from the named path, or a claim cannot be
  checked from the patch and the files above → say so in the log rather
  than guessing
