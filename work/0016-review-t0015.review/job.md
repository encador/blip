# 0016 — review of 0015 (M2 task 1: SearXNG client)

agent: reviewer
files: []

## Why

Architect job 0014 (`work/0014-m2-search.architect/`) dispatched worker
job 0015 from a clean tree; the patch below is its delivered work. You are
the review: read it cold, from the patch, and report findings and cases.

## Do

Review the patch at `/tmp/0015/diff.patch` (315 lines): task 1 of M2, the
SearXNG client `internal/search` plus an additive timeout constructor in
`internal/egress`. The acceptance command the architect ran green is
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
with the frozen cases in `internal/search/search_test.go` (11 cases).

Check the patch against the contract it claims to implement:

- DESIGN §6: one GET `/search?q=…&format=json[&time_range=…]` per call,
  query verbatim modulo percent-encoding, time_range only when set,
  redirects never followed, 3xx → `external_bang` naming the Location,
  403 → the html-only-instance case, sanitising (tags, entities, ANSI,
  control characters), 500-char snippet cap with `truncated`,
  client-side limit (default 10), exactly the seven result keys,
  `unresponsive_engines` passthrough, unknown `!`/`:` bangs from the
  echoed query.
- DESIGN §11: the client dials only the instance's host (egress rule
  from the base URL), `Proxy: nil`, `User-Agent: blip/<version>`.
- The worker job's own rules: `egress.New` and existing egress behaviour
  untouched (`NewWithTimeout` additive only); dial 1 s, whole request
  30 s; empty list fields marshal as `[]`, never `null`.

Report every finding with `file:line` and the evidence from the patch.
For each finding say what breaks and what would need to change. Then list
`## Uncovered`: behaviours the patch's frozen cases do not pin — cases
from the contract above that no test in `internal/search/search_test.go`
exercises. You do not rank, decide or edit; the architect triages.

## Do not

- Do not run git, and do not modify anything: `files:` is empty, your log
  is the deliverable. The architect runs the commands; you judge the patch.

## Read

- `/tmp/0015/diff.patch` — the patch under review, all of it
- `internal/search/search_test.go` — the frozen acceptance cases (on
  disk, for cross-checking coverage claims)
- `internal/testutil/testutil.go` — the fake the cases run against
- `DESIGN.md` §6, §11 — the contract sections named above
- `work/0015-search-client.worker/job.md` — what the worker was told

## Write

- your log at `work/0016-review-t0015.review/log.md`: findings with
  `file:line`, then `## Uncovered` as a list of concrete cases (input,
  expected behaviour, where the contract says so)

## Done when

- every finding is stated with its evidence, and every contract behaviour
  in `## Do` is either pinned by a frozen case or listed in
  `## Uncovered`

## Stop if

- the patch is not readable from the named path, or a contract claim
  cannot be checked from the patch and the files above → say so in the
  log rather than guessing
