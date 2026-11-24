# 0037 — review of 0036 (job 0032 fix-forward)

agent: reviewer
files: []

## Why

Fix-forward dispatched from a clean tree by architect job 0032
(`work/0032-json-only-output.architect/`): worker job 0036 removed the
text fallback from `failAs`'s unreachable marshal-error branch. The
task is a no-behaviour cleanup: its acceptance is the command
(`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
green, `grep -n '"blip:' internal/cli/cli.go` empty), which the
architect ran green. You are the review: judge the patch cold.

## Do

Review the patch at `/tmp/0036/diff.patch` (16 lines): one branch of
`internal/cli/cli.go`'s `failAs`. Check:

1. The fallback now writes a single-line JSON object (nothing on the
   error path emits text under any circumstance), and the `%q` of the
   code constant yields valid JSON for each of the five error codes.
2. No reachable behaviour changed: the success path and every message
   byte are untouched, no other file is touched, no test is touched.

Report every finding with `file:line` and the evidence from the patch.
Then list `## Uncovered` if anything from the two points is not
verifiable from the patch. You do not rank, decide or edit; the
architect triages.

## Do not

- Do not run git, and do not modify anything: `files:` is empty, your
  log is the deliverable.

## Read

- `/tmp/0036/diff.patch` — the patch under review, all of it
- `internal/cli/cli.go` — `failAs` and the error-code constants, for
  context

## Write

- your log at `work/0037-review-t0036.review/log.md`

## Done when

- every finding carries its evidence, and both points are either
  verified from the patch or listed in `## Uncovered`

## Stop if

- the patch is not readable from the named path, or a claim cannot be
  checked from it → say so in the log rather than guessing
