---
agent: writer
files:
  - internal/cli/cli.go
---

## Why

Review 0291's one failing case, pinned red at d9512ab
(`TestInstancePreWordBadURLDoesNotHideHelp`, instance_test.go):
`blip instance --url garbage up|down --help` exits 2 `invalid_flag`
because the instance pre-parse branch validates the pre-word `--url`
before up/down's own flagset ever sees the post-word `--help`. The
mirror `blip --url garbage instance up --help` already exits 0, and
search/read/doctor all defer validation behind the command's own
flagset parse — this one branch is the exception.

## Do

Make help win over a bad pre-word `--url` in the instance branch: in
cli.go's `instance` pre-word parse (the `pre` flagset branch that
dispatches `up`/`down`), do not run `checkURLFlag` before
`runInstance`; let the command's own flagset parse first, so its
`--help` wins exactly as search's does, and validate the (pre-word or
post-word) `--url` after that parse.

Keep every pin green — the constraint pins:

- `TestInstanceURLFlag`/"up validates a bad pre-word url":
  `--url=garbage instance up` (no `--help`) stays exit 2
  `invalid_flag` — validation still happens, only after the parse.
- `TestInstanceURLFlag`/"down validates a bad pre-word url", the
  good-url cases, `TestInstanceBranchLocks`,
  `TestInstancePreWordBadURLDoesNotHideHelp` (the fix's target),
  `TestInstanceUpPostWordBadURLDoesNotHideHelp`,
  `TestInstanceUnknownCommands`, `TestInstanceErrorRegistry` — all
  green.
- The `--version` refusal pins: a post-word `--version` on
  up/down stays exit 2 `invalid_flag`; `blip instance --version`
  (no word after) is unchanged from today.

Only internal/cli/cli.go may change. If the cleanest shape needs the
check moved into instance.go, stop and report instead — the scope is
cli.go, and moving it is a decision for the runner, not a silent
cross-file edit.

Acceptance gate:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

## Read

- work/0292-help-surface-pins.drafter/log.md — the measured freeze
- internal/cli/cli.go — the pre-parse branch (search the comment "A
  global flag may sit between \"instance\" and its subcommand")
- internal/cli/instance_test.go — the pins listed above

## Done when

- the project gate is green, `TestInstancePreWordBadURLDoesNotHideHelp`
  included
- only internal/cli/cli.go changed; no test edited

## Stop if

- the fix cannot keep a constraint pin green, or needs a file outside
  the scope (report which pin and which file)
