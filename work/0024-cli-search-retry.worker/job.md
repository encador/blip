# 0024 — M2 task 2 retry: `blip search` CLI wiring (replaces 0023)

agent: worker
files:
  - internal/cli/search.go (new)
  - internal/cli/cli.go (the dispatch edit only)

## Why

Replaces worker job 0023 (named in `work/0023-cli-search.worker/`):
that run ended blocked on three wrong frozen cases — the architect's
test-authoring errors, not the implementation's — and was reverted to
the dispatch base. The cases are corrected in test commit 74b8d22
(piped-stderr warning assertion, `--urls` stderr warning, echoed-query
header). This job is 0023's instructions unchanged; implement them
against the corrected cases. A reference implementation existed and
passed 12/15 with the three wrong cases as the only failures — the work
is well understood, not open.

## Do

Implement the search command. Parse the arguments after the `search`
word with their own `pflag.FlagSet` (`pflag.ContinueOnError`,
`SetOutput(io.Discard)`, `SortFlags = false`): `-n, --limit` (int,
default 10), `--time-range` (string), `--urls` (bool), `--query`
(string), and the globals repeated so they work after the command word
too: `--url`, `--help`, `--version`. An unknown or malformed flag
anywhere is exit 2 `invalid_flag`. `blip search --help` prints
search-specific usage (always text, exit 0, nothing on stderr): the four
flags plus the query-syntax section with the examples `!gh nerdctl`,
`!images red panda`, `:fr !wp Wau Holland` and the note that `!!`
external bangs are refused (the frozen test checks for the substrings
`--limit`, `--time-range`, `--urls`, `--query`, `!gh`, `:fr`, `!!`).

The query: positional words joined with single spaces, or `--query -`
for stdin (read `os.Stdin` to EOF, `strings.TrimSpace` the whole read).
Validation, in this order, all failures exit 2 `invalid_flag`:

1. flag parse errors; `--url` passed (Changed) anywhere must be a
   usable http(s) URL with a non-empty `Hostname()` — reuse the
   existing `usableHTTPURL`; `--limit` must be ≥ 1;
   `--time-range` must be exactly `day|week|month|year`.
2. `--query` must be `-`; `--query <text>` and `--query -` combined
   with positional words are both errors. Stdin that is empty or
   whitespace after trimming is the same as no query.
3. no query at all → error even when nothing is configured (argument
   errors win over resolution).
4. the joined/stdin query must be ≤ 500 **runes**
   (`utf8.RuneCountInString`); 500 passes, 501 is an error.

Then resolve the instance (`--url` > env > state, the existing
`config.Resolve`); nothing configured → exit 4 with the existing hint.
Then one `search.Do` call (`Params{Query, TimeRange, Limit}`), and:

- **Errors** map to the JSON error object on stderr (existing
  `failAs`) and exit codes: `external_bang` → 2, `unreachable` → 4,
  `http_error` → 4, `format_refused` → 5. Messages:
  `external bang redirect to <target> not followed` (empty target:
  `external bang redirect (status <code>) not followed`),
  `instance <base> unreachable`, `instance <base> returned HTTP
  <status>`, and for format_refused — `instance <base> refused
  format=json: enable search.formats: [html, json] in settings.yml`
  (the frozen test checks the code and the `search.formats` substring).
  In human mode these render as the existing `blip: <message>` text.
- **Success**: exit 0, or 3 when the envelope has zero results. JSON
  mode (the existing `detectMode`) writes the envelope as one line
  (marshal + `\n`) to stdout; zero results still emit it. `--urls`
  overrides both encodings: one result URL per line (and nothing at
  all for zero results, still exit 3). In human mode render exactly:

  ```
  <echoed query> — N result[s]
  <i>. <title>
      <url>
      <content>[…]
  ```

  with `—` U+2014, four-space indent, `1 result` singular / `N results`
  plural in the header, no blank lines, `…` (U+2026) appended directly
  to the content when `truncated`, and no third line when the content
  is empty. The echoed query goes in the header verbatim, bangs
  included — the corrected case pins `!gihub nerdctl — 3 results`.
  The frozen tests compare exact bytes (a pty harness feeds them a real
  character device).
- **Warnings on stderr**: unknown bangs warn in **both** modes, one
  line per bang, `blip: unknown bang "!gihub" searched as text`
  (unresponsive engines are **human-mode only**, per the architect
  job's binding decision: one line per entry,
  `blip: unresponsive engine brave: Suspended: too many requests`,
  parts 2.. joined with `: `; JSON mode carries them in the envelope).
  stderr's JSON object shape stays reserved for errors.

M1 behaviour you must not change: `--help`/`--version` before the
command word, unknown-command and bare-`instance` handling, the exit-4
hint path (`config_test.go` pins `blip search x` unconfigured → 4 —
that call has a query, so validation order preserves it).

Run `go test ./internal/cli/ -count=1` (all of `cli_test.go`,
`config_test.go` and `search_test.go`) and `go test ./... -count=1`;
build, vet and gofmt must stay clean.

## Do not

- Do not touch any test (`search_test.go`, `cli_test.go`,
  `config_test.go`), `internal/testutil/`, `internal/search/`,
  `internal/config/`, or any other package; do not add dependencies;
  do not implement `read`, `doctor` or `instance`.

## Read

- `work/0014-m2-search.architect/job.md` — the milestone's binding
  decisions (§Do, "Decisions this job makes")
- `internal/cli/search_test.go` — the frozen acceptance, all 15 cases
  (as corrected by test commit 74b8d22)
- `internal/cli/cli.go` — dispatch, `detectMode`, `failAs`,
  `usableHTTPURL`, `requireInstance`, the error codes
- `internal/search/search.go` — the client surface: `Do`, `Params`,
  `Envelope`, `Error` and its `Kind`s
- `internal/config/config.go` — `Resolve`
- `internal/testutil/testutil.go` — the fake
- `DESIGN.md` §3, §5, §6 — not §7+ (later milestones)

## Write

- `internal/cli/search.go` (new) and the dispatch edit in
  `internal/cli/cli.go`
- your log at `work/0024-cli-search-retry.worker/log.md`

## Done when

- all 15 frozen cases in `internal/cli/search_test.go` pass, and every
  M1 test stays green, in `go test ./... -count=1`
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean

## Stop if

- a frozen test seems wrong or unpassable for a reason this job does
  not cover → `Blocked:` with the case and the run output
- the wiring would require changing M1-frozen behaviour → stop and
  report which, rather than editing it
- the same failure survives two fixes → stop, report the commands you ran
