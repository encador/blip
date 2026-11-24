# 0028 — M2 task 2 fix-forward: review 0027 cases

agent: worker
files:
  - internal/cli/cli.go

## Why

Fix-forward for worker job 0026 (named in
`work/0026-fix-review-0025.worker/`): its run is rejected on the cases
pinned by review 0027 (test commit 9432d79); every other case is green
and not yours to touch. One root cause remains from the
`SetInterspersed(false)` restructure: the branches that answer
`unknown_command` (unknown words, bare `instance`, `instance <not
up|down>`) never parse the arguments after the command word, so
`--help`, `--version` and flags after those words lost M1's handling.

## Do

Extend the post-word globals handling that `runStubCommand` already
gives the stub commands to the `unknown_command` branches as well: for
an unknown word, bare `instance`, or `instance <word>` that is not
`up|down`, parse the arguments after the command word with the
globals-only interspersed flagset (`--url`, `--help`, `--version`),
then:

- `--help` → the global usage, exit 0 (before any `--url` validation,
  in either position: `--url=garbage frobnicate --help` prints usage);
- `--version` → the version lines, exit 0;
- an unknown flag → exit 2 `invalid_flag` (before `unknown_command`:
  M1's top-level parse failed there first);
- a changed `--url` validated with `usableHTTPURL` — but only after
  help/version;
- otherwise the existing `unknown_command` error, naming only the
  command words, never the flags (`instance xyz --url http://ok`
  reports `unknown command "instance xyz"`, exit 2).

The green locks pinned alongside (`read --url=garbage`, help/version
over a bad post-word url, bad `--url` beating env, last `--url`
winning, `doctor --help` unconfigured, `doctor --bogus`) must stay
green — they already pass; do not reshape the paths they cover.

Then run the full suite: all of `internal/cli` must pass in
`go test ./... -count=1`, with build, vet and gofmt clean.

## Do not

- Do not touch any test, `internal/search/`, `internal/testutil/`,
  `internal/config/`, or any behaviour beyond the unknown-command
  branches; do not add dependencies; do not implement `read`,
  `doctor` or `instance`.

## Read

- `internal/cli/search_test.go` — `TestUnknownWordStillHonoursGlobals`
  (the failing group) and `TestStubCommandURLPrecedence` (green locks
  you must not regress)
- `internal/cli/cli.go` — `runStubCommand` (the parser to extend to
  the unknown-command branches), the dispatch
- `internal/cli/cli_test.go`, `internal/cli/config_test.go` — the M1
  pins, especially `TestGlobalFlagBeforeCommandAndBareInstance`

## Write

- `internal/cli/cli.go`
- your log at `work/0028-fix-review-0027.worker/log.md`

## Done when

- `go test ./internal/cli/ -count=1` and `go test ./... -count=1` are
  fully green
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean

## Stop if

- a pinned case seems wrong or unpassable for a reason this job does
  not cover → `Blocked:` with the case and the run output
- a fix would alter any green case's behaviour → stop and report which
- the same failure survives two fixes → stop, report the commands you ran
