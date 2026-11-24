# 0030 — M2 task 2 fix-forward: review 0029 cases

agent: worker
files:
  - internal/cli/cli.go

## Why

Fix-forward for worker job 0028 (named in
`work/0028-fix-review-0027.worker/`): its run is rejected on one case
pinned by review 0029 (test commit 753dba0); every other case is green
and not yours to touch. Last remaining corner of the
`SetInterspersed(false)` restructure: the `instance` dispatch decides
`up|down` from `positional[1]` before parsing the arguments after the
word, so a global flag between `instance` and `up` sends a known
command to the unknown-command branch.

## Do

One failure to fix, and nothing else:

1. `TestInstanceSubcommandWithGlobalsBeforeWord/valid_url_before_up` —
   `instance --url http://ok up` must reach the `up` stub, not report
   `unknown command "instance up"`. Shape the `instance` branch like
   the others: parse the arguments after `instance` with the
   globals-only interspersed flagset first (`--help` → usage exit 0,
   `--version` → version exit 0, unknown flag → exit 2
   `invalid_flag`, changed `--url` validated with `usableHTTPURL`
   after help/version), then dispatch on the first remaining word:
   `up`/`down` → the existing stub (which must see the validated
   `--url`), none → `unknown_command` naming `instance`, any other
   word → `unknown_command` naming `instance <word>` (words only,
   never flags).

The six green locks pinned beside it (bad url before `up`, help before
`up`, last-wins over an unknown word, version over a bad url after an
unknown word, dangling `--url`, bare `instance` unconfigured) already
pass and must stay green.

Then run the full suite: all of `internal/cli` must pass in
`go test ./... -count=1`, with build, vet and gofmt clean.

## Do not

- Do not touch any test, `internal/search/`, `internal/testutil/`,
  `internal/config/`, or any behaviour beyond the `instance` branch;
  do not add dependencies; do not implement `read`, `doctor` or
  `instance`.

## Read

- `internal/cli/search_test.go` —
  `TestInstanceSubcommandWithGlobalsBeforeWord` (one failing subtest,
  six green locks)
- `internal/cli/cli.go` — the `instance` branch, `runStubCommand`,
  `runUnknownCommand` (the parser shape to reuse)

## Write

- `internal/cli/cli.go`
- your log at `work/0030-fix-review-0029.worker/log.md`

## Done when

- `go test ./internal/cli/ -count=1` and `go test ./... -count=1` are
  fully green
- `go build ./...`, `go vet ./...`, `gofmt -l .` clean

## Stop if

- a pinned case seems wrong or unpassable for a reason this job does
  not cover → `Blocked:` with the case and the run output
- a fix would alter any green case's behaviour → stop and report which
- the same failure survives two fixes → stop, report the commands you ran
