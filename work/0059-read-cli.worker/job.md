---
agent: worker
files:
  - internal/cli/read.go
  - internal/cli/cli.go
---

# 0059 — read CLI, multi-URL, exit codes (M3 task 3)

## Why

Architect job 0038, task 3 (final): wire `read` into the CLI. The
frozen tests are committed (81c2de3): 13 cases in
`internal/cli/read_test.go` fail against the stub body of
`internal/cli/read.go` you are replacing (the stub's flag parsing and
the M1 pins are already real and stay). Tasks 1 and 2 are done and
frozen: `internal/read` (Fetcher, Extract, Document, Error) is your
library — you do not touch it.

## Do

Replace `runRead`'s body in `internal/cli/read.go` (keep the flag
parsing, the `--help`/`--version`/`--url` handling and the dispatch
signature exactly as the stub has them):

- Positional URLs, or `-` reading one URL per line from `os.Stdin`
  (use the `stdinOf`-visible pattern `read` owns its stdin read; the
  tests replace `os.Stdin` via the existing `stdinOf` helper).
  `-` combined with positional URLs → 2 `invalid_flag`; empty stdin →
  2 `invalid_flag`.
- `--max-chars` (int, default 20000): a non-numeric or negative value
  → 2 `invalid_flag`; 0 stays the package default (never a negative
  reach-through). `--allow-private` (bool) passes through to the
  Fetcher.
- Build one `read.NewFetcher(allowPrivate, namedURLs...)` per
  invocation from **every** named URL; a constructor error → 2
  `invalid_flag` with the constructor's message.
- Per URL: `Fetch` then `Extract`. Map `*read.Error` codes to exits:
  `blocked_target` → 2, `needs_js`/`empty` → 3, `unreachable` → 4,
  `http_error`/`too_large`/`redirect_blocked` → 5.
- **Single URL**: success → the one-element JSON array on stdout
  (single line, like search's envelope), exit 0; failure → the stderr
  error object (code + message via the existing `failAs` helpers with
  the read error's code and message), stdout empty, exit per the
  mapping.
- **Multiple URLs**: every URL is processed even if some fail. stdout
  is one JSON array in input order; a success is its `Document`, a
  failure is `{url, error:{code, message}}` — the failed entry carries
  exactly those keys, no content. Exit 0 if at least one URL produced
  content, 7 if none did.
- `read` never resolves an instance URL: no config lookups, no
  `no_url` exit; the `--url` flag is validated and ignored (the stub's
  comment and the dispatch comment in cli.go stand).
- `cli.go` needs no change unless a constant must move; the dispatch
  case is already wired to `runRead`.

The frozen cases you must turn green (all 13 currently failing):

`internal/cli/read_test.go`: `TestReadSingleSuccessArrayAlways`,
`TestReadSingleFailureIsStderrObject`, `TestReadBlockedTargetRefused`,
`TestReadNeedsJSExit`, `TestReadEmptyExit`, `TestReadMultiMixedExit0`,
`TestReadMultiAllFailedExit7`, `TestReadStdinDash`,
`TestReadDashWithPositionalRefused`, `TestReadEmptyStdinRefused`,
`TestReadBadNamedURLRefused`, `TestReadMaxCharsFlag`,
`TestReadBadMaxCharsRefused`.

`TestReadHelpStaysText` passes already and must stay green, as must
every existing pin in `internal/cli/search_test.go` and
`internal/cli/cli_test.go` (including `read --help`, `read --bogus`,
`read --url=garbage`, `instance up -- --help` deferred behaviour, and
every search/config pin).

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- `internal/read` is frozen (tasks 1–2, reviewed green); no search or
  config changes; no new flags; nothing beyond your role file.

## Read

- `internal/cli/read.go` — the stub you replace; its flag parsing and
  M1-pin handling are the contract to keep.
- `internal/cli/read_test.go` — the 13 cases, with the exact payload
  shapes and exit codes.
- `internal/read/fetch.go`, `internal/read/extract.go` — the library
  you call: `NewFetcher`, `Fetch`, `Extract`, `Document`, `Error` with
  `Code`/`Target`/`Status`/`Message`.
- `internal/cli/search.go` — `runSearch`'s shape: flag handling, the
  global-URL merge, `failAs` usage, single-line JSON writing.
- `internal/cli/cli_test.go` — `runCLI`, `decodeErr`;
  `internal/cli/search_test.go` — `stdinOf`.

## Write

- `internal/cli/read.go` (the command body),
  `internal/cli/cli.go` (only if a constant must move). Scratch in
  `/tmp/0059/`. Your own log beside this job.

## Done when

- The 13 cases above are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green (every
  earlier pin included).
- No `not_implemented` value remains in the read path.

## Stop if

- A frozen test cannot pass without changing `internal/read` or
  another frozen test — report it, do not fix around it.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
