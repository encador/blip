# 0025 — review of 0024 (M2 task 2: CLI wiring)

agent: reviewer
files: []

## Why

Architect job 0014 (`work/0014-m2-search.architect/`) dispatched worker
job 0024 from a clean tree (a retry replacing the reverted 0023); the
patch below is its delivered work. You are the review: judge it cold,
from the patch.

## Do

Review the patch at `/tmp/0024/diff.patch` (283 lines): a new
`internal/cli/search.go` plus the dispatch edit in
`internal/cli/cli.go`. The acceptance command the architect ran green is
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
with the frozen cases in `internal/cli/search_test.go` (15 cases),
`internal/cli/cli_test.go` and `internal/cli/config_test.go` (M1, 24
cases), and `internal/search/search_test.go` (31 cases).

Check the patch against the contract it claims to implement:

- Argument parsing: own FlagSet after the `search` word
  (`-n/--limit` default 10, `--time-range`, `--urls`, `--query`,
  repeated `--url/--help/--version`); unknown flag anywhere → exit 2
  `invalid_flag`; `blip search --help` always text with the query-syntax
  examples and the `!!` refusal.
- Validation order: flag values (`--url` usable when Changed, `--limit`
  ≥ 1, `--time-range` exactly day|week|month|year) → query shape
  (`--query` only as `-`, no positional/`--query -` mix, trimmed stdin,
  empty is an error) → no query → 500-rune cap → only then instance
  resolution (exit 4 hint when unconfigured). Argument errors must win
  over the exit-4 hint.
- Exit-code and error-object mapping: `external_bang` 2,
  `unreachable` 4, `http_error` 4, `format_refused` 5 with the
  `search.formats` hint; single-line JSON on stderr in JSON mode,
  `blip: <message>` text in human mode.
- Output: JSON envelope as one line (exit 0, or 3 with the envelope
  still emitted for zero results); `--urls` overrides both encodings;
  human rendering exactly `<echoed query> — N result[s]`, numbered
  titles, four-space-indented URL and content lines, `…` when
  truncated, no content line when empty.
- Warnings: unknown bangs in both modes on stderr as text;
  unresponsive engines in human mode only; stderr's JSON shape reserved
  for errors.
- M1 behaviour untouched: global `--help`/`--version`, unknown
  command, bare `instance`, the exit-4 hint path, `doctor`'s
  resolution-before-stub.
- Egress: the search path resolves the URL and hands the base to
  `search.Do`, which builds its own dial-scoped client — the patch must
  not build an unscoped HTTP client anywhere.

Report every finding with `file:line` and the evidence from the patch,
what breaks and what would change. Then list `## Uncovered`: behaviours
from the list above that no frozen case in `internal/cli/search_test.go`
(or the other frozen suites) pins. You do not rank, decide or edit; the
architect triages.

## Do not

- Do not run git, and do not modify anything: `files:` is empty, your
  log is the deliverable.

## Read

- `/tmp/0024/diff.patch` — the patch under review, all of it
- `internal/cli/search_test.go` — the frozen acceptance cases (on
  disk, for cross-checking coverage claims)
- `internal/cli/cli_test.go`, `internal/cli/config_test.go` — the M1
  pins the patch must not disturb
- `internal/search/search.go` — the client surface the wiring calls
- `internal/testutil/testutil.go` — the fake
- `work/0024-cli-search-retry.worker/job.md` — what the worker was told

## Write

- your log at `work/0025-review-t0024.review/log.md`: findings with
  `file:line`, then `## Uncovered` as a list of concrete cases

## Done when

- every finding is stated with its evidence, and each contract behaviour
  in `## Do` is either pinned by a frozen case or listed in
  `## Uncovered`

## Stop if

- the patch is not readable from the named path, or a contract claim
  cannot be checked from the patch and the files above → say so in the
  log rather than guessing
