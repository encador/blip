# 0020 — review of 0019 (M2 task 1 fix-forward, round 2)

agent: reviewer
files: []

## Why

Fix-forward dispatched from a clean tree by architect job 0014
(`work/0014-m2-search.architect/`): worker job 0019 repaired two cases
pinned by review 0018 (runs 0015/0017 are history — this patch is the
second repair alone). You are the review: judge the patch cold.

## Do

Review the patch at `/tmp/0019/diff.patch` (72 lines): a response-
usability gate and an ANSI-matching change in `internal/search`. The
acceptance command the architect ran green is
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
with the frozen cases in `internal/search/search_test.go` (24 cases).

Check the patch against what the fix-forward job required:

1. A 200 is a usable search response only when the upstream `results`
   key is present, non-null, and list-shaped: missing, null, or wrong
   shape are `KindUnreachable`; `"results": []` stays a successful
   empty search.
2. A CSI sequence introduced by ESC or U+009B consumes to the end of
   the text when its final byte is missing; a terminated sequence
   strips whole, parameters included, as before.
3. Nothing else changed: the other 22 cases, `internal/egress`,
   `internal/testutil` and all tests are untouched.

Report every finding with `file:line` and evidence from the patch, what
breaks and what would change. Then list `## Uncovered`: behaviours from
the two requirements that no case in `internal/search/search_test.go`
pins. You do not rank, decide or edit; the architect triages.

## Do not

- Do not run git, and do not modify anything: `files:` is empty, your
  log is the deliverable.

## Read

- `/tmp/0019/diff.patch` — the patch under review, all of it
- `internal/search/search_test.go` — the frozen acceptance, for
  cross-checking coverage
- `internal/search/search.go`, `internal/search/sanitise.go` — the
  touched source, for reading the patch in context

## Write

- your log at `work/0020-review-t0019.review/log.md`: findings with
  `file:line`, then `## Uncovered` as concrete cases

## Done when

- every finding carries its evidence, and each requirement is either
  pinned by a frozen case or listed in `## Uncovered`

## Stop if

- the patch is not readable from the named path, or a claim cannot be
  checked from the patch and the files above → say so in the log rather
  than guessing
