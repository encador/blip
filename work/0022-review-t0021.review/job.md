# 0022 — review of 0021 (M2 task 1 fix-forward, round 3)

agent: reviewer
files: []

## Why

Fix-forward dispatched from a clean tree by architect job 0014
(`work/0014-m2-search.architect/`): worker job 0021 repaired two cases
pinned by review 0020 (runs 0015/0017/0019 are history — this patch is
the third repair alone). You are the review: judge the patch cold.

## Do

Review the patch at `/tmp/0021/diff.patch` (115 lines): the ANSI
matching and the response-usability gate in `internal/search`. The
acceptance command the architect ran green is
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
with the frozen cases in `internal/search/search_test.go` (27 cases).

Check the patch against what the fix-forward job required:

1. An unterminated CSI (ESC or U+009B introducer) consumes the rest of
   the text; a terminated sequence strips exactly itself. Entities
   decode before the ANSI pass, so an entity-encoded tail is consumed
   too.
2. Usability requires the literal lowercase `"results"` key with a
   non-null value: `{"Results":[]}` is `KindUnreachable`;
   `"results": []` stays a successful empty search; a missing, null or
   wrongly shaped value is `KindUnreachable`.
3. Nothing else changed: the other 25 cases, `internal/egress`,
   `internal/testutil` and all tests are untouched. The response body is
   now read once (the patch restructured the decode) — check that
   nothing about error kinds, ordering or the envelope regressed in
   that restructuring.

Report every finding with `file:line` and evidence from the patch, what
breaks and what would change. Then list `## Uncovered`: behaviours from
the requirements above that no case in `internal/search/search_test.go`
pins. You do not rank, decide or edit; the architect triages.

## Do not

- Do not run git, and do not modify anything: `files:` is empty, your
  log is the deliverable.

## Read

- `/tmp/0021/diff.patch` — the patch under review, all of it
- `internal/search/search_test.go` — the frozen acceptance, for
  cross-checking coverage
- `internal/search/search.go`, `internal/search/sanitise.go` — the
  touched source, for reading the patch in context

## Write

- your log at `work/0022-review-t0021.review/log.md`: findings with
  `file:line`, then `## Uncovered` as concrete cases

## Done when

- every finding carries its evidence, and each requirement is either
  pinned by a frozen case or listed in `## Uncovered`

## Stop if

- the patch is not readable from the named path, or a claim cannot be
  checked from the patch and the files above → say so in the log rather
  than guessing
