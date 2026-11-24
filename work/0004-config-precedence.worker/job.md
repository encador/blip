# 0004 — config precedence (task 2 of 0001)

agent: worker
files:
  - internal/config/
  - internal/state/
  - internal/cli/

## Why

Task 2 of architect job 0001 (M1): resolving which SearXNG instance blip
talks to — flag > env > state — and wiring it into the CLI so a command that
needs an instance and has none configured fails with the exit-4 hint. The
behavioural tests are already frozen and are your acceptance.

## Do

Implement `config.Resolve(flagURL string) (baseURL, source string, ok bool)`
(the stub in `internal/config/config.go` has the exact signature) and
`state.Load(path string) (Instance, error)` (stub in
`internal/state/state.go`, type already defined). Decisions already made for
you:

- Precedence: `--url` flag, then `BLIP_SEARXNG_URL` env, then the alias
  `SEARXNG_URL` (when both env vars are set, `BLIP_SEARXNG_URL` wins), then
  `instance.json`, then not-configured (`ok=false`). `source` is `"flag"`,
  `"env"` or `"state"`.
- State path: `$XDG_STATE_HOME/blip/instance.json`, falling back to
  `~/.local/state/blip/instance.json` when `XDG_STATE_HOME` is unset.
- Resolution never errors on state: `state.Load` fails (missing, unreadable,
  malformed JSON, empty `url`) → resolution treats it as absent and falls
  through to not-configured. Only a well-formed record with a non-empty
  `url` counts as a state source.
- CLI wiring: `search` and `doctor` resolve the URL before anything else.
  Not-configured → exit 4, single-line JSON `{"error":{"code":"no_url",
  "message":"…"}}` in JSON mode, plain text in human mode, with a message
  naming both fixes: set `BLIP_SEARXNG_URL`, or run `blip instance up`
  (the frozen test pins exactly those two substrings).
- `--url` present but lacking an `http`/`https` scheme → exit 2, error code
  `invalid_flag` (a bad flag value; unpinned by tests, this is the
  decision). A configured-but-still-stubbed command (`search` with a URL
  resolvable, `doctor` likewise) keeps the `not_implemented` stub from task
  1 — resolution happens first, the stub message second.
- `read` and `instance` do not resolve config at all: `read` is direct
  egress and needs no instance; `instance` is a later milestone.

Make every frozen case pass: run `go build ./...` and `go test ./...` and
record the commands and results in your log.

## Do not

- Do not write, cache or otherwise persist the resolved URL anywhere, and
  do not add any retry, fallback or second destination — resolution is a
  pure lookup.

## Read

- `internal/config/config_test.go`, `internal/state/state_test.go`,
  `internal/cli/config_test.go` — the frozen cases; your acceptance
- `internal/config/config.go`, `internal/state/state.go` — the stubs with
  the exact signatures
- `internal/cli/cli.go` — the existing Run implementation you wire into

## Write

- `internal/config/`, `internal/state/`, `internal/cli/` (the wiring), and
  your own log

## Done when

- `go build ./...` clean and `go test ./...` green — all frozen cases,
  task 1's included
- your log records each command you ran and its result

## Stop if

- a frozen case cannot pass without changing a test or a decision above
  conflicts with what the tests demand
- the same failure survives two fixes
