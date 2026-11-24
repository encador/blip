---
status: done
---

## State

Done: `config.Resolve` implements flag > `BLIP_SEARXNG_URL` > `SEARXNG_URL` >
`instance.json` > not-configured, with `source` `flag`/`env`/`state` and no
error path. `state.Load` reads the record and rejects missing/unreadable,
malformed and url-less files. `state.DefaultPath` owns the
`$XDG_STATE_HOME/blip/instance.json` / `~/.local/state/blip/instance.json`
location. CLI: `search` and `doctor` resolve first, exit 4 with `no_url` and a
hint naming `BLIP_SEARXNG_URL` and `blip instance up` (single-line JSON in JSON
mode, plain text via `failAs` in human mode); a resolvable URL leaves the
`not_implemented` stub in place; `read` and `instance` never resolve. A
present-but-scheme-less `--url` exits 2 with `invalid_flag`. `go build ./...`,
`go vet ./...` and `go test ./...` are clean/green, including task 1's cases.
Blocked: -

## Work

- read: internal/config/config_test.go, internal/state/state_test.go,
  internal/cli/config_test.go - the frozen acceptance cases.
- read: internal/config/config.go, internal/state/state.go - stubs and exact
  signatures.
- read: internal/cli/cli.go - the Run implementation to wire into.
- read: internal/cli/cli_test.go - beyond `## Read`: task 1's cases must stay
  green, so I needed what they pin (`--help` text, `invalid_flag` shape,
  `--url=http://x instance` -> `unknown_command`).
- read: main.go - beyond `## Read`: confirms `cli.Run` is the only caller and
  that its returned int becomes the process exit code (so exit 4 must come
  from `Run`, not `main`).
- read: go.mod - beyond `## Read`: module path for the new `config` -> `state`
  import and the Go version.
- changed: internal/state/state.go - implemented `Load` (read + JSON unmarshal
  + non-empty `url` check, all failures returned as errors) and added
  `DefaultPath() (string, error)` so the state-path decision lives with the
  record rather than in `config`.
- changed: internal/config/config.go - implemented `Resolve` as a pure lookup:
  non-empty flag, then `BLIP_SEARXNG_URL`, then `SEARXNG_URL`, then
  `state.DefaultPath` + `state.Load`; every state failure falls through to
  `("", "", false)`.
- changed: internal/cli/cli.go - added `exitNoConfig = 4`, `codeNoURL`,
  `msgNoURL`; split `fail` into `fail`/`failAs` so the exit-4 path can return a
  different code; added `requireInstance` and `hasHTTPScheme`; `search` and
  `doctor` now resolve before the stub, `read` and `instance` do not; `--url`
  without `http`/`https` fails as `invalid_flag`; updated the stale `--url`
  help line.
- interpretation: the invalid-`--url` rule is written in `Do` as a property of
  the flag value, not of the resolving commands, so I validate it once after
  `--help`/`--version` and before command dispatch. Consequence: `blip
  --url=bogus read` also exits 2 `invalid_flag`, while `read` still never
  reads env or state. If the architect intended lazy validation (only
  `search`/`doctor`), that is a one-line move into `requireInstance`.
- interpretation: an empty `--url=` counts as absent (not "present but bad"),
  matching the tests' use of empty env values as "unset".
- ran: `go build ./...` -> clean, no output.
- ran: `go vet ./...` -> clean, no output.
- ran: `go test ./...` -> `ok internal/cli`, `ok internal/config`,
  `ok internal/state`, two `[no test files]`.
- ran: manual matrix on the built binary with `XDG_STATE_HOME` isolated:
  `doctor` nothing configured -> exit 4 `no_url`; `search x` likewise; `read x`
  -> exit 2 `not_implemented`; `--url=bogus search x` -> exit 2 `invalid_flag`;
  `--url=bogus read x` -> exit 2 `invalid_flag` (see interpretation);
  `BLIP_SEARXNG_URL=http://env.example search x` -> exit 2 `not_implemented`;
  `SEARXNG_URL=http://alias.example search x` -> exit 2 `not_implemented`;
  state `{"url":"http://state.example"}` -> exit 2 `not_implemented`;
  state `garbage` -> exit 4 `no_url`.
- ran: human mode via `blip doctor >/dev/null 2>…` (stdout on a char device) ->
  exit 4, `blip: no SearXNG instance configured: set BLIP_SEARXNG_URL or run
  'blip instance up'`.
- ran: `HOME=/tmp/... env -u XDG_STATE_HOME blip search x` with a record under
  `~/.local/state/blip/instance.json` -> exit 2 `not_implemented`, confirming
  the fallback path resolves.
- not verified: human-mode exit 4 is not a frozen case; the frozen human-mode
  case covers `unknown_command` only. Checked by the manual run above, not by a
  test of my own (adding tests is out of bounds).
