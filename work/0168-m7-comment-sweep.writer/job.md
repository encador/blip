---
agent: writer
files:
  - internal/cli/cli.go
  - internal/instance/instance.go
---

## Why

The M7 writer round (0167) is green but left two acceptance greps
unmet because both hits sit in files outside its scope: a stale
comment in `cli.go` still naming `--runtime` among up/down's own
flags, and — same theme — dead constants in `instance.go`. This job
is the narrow follow-up.

## Do

- `internal/cli/cli.go`: the comment at the `case "instance"`
  dispatch (currently "their own flagsets, so their own flags
  (--runtime, --image) are not mistaken for globals here") still
  names `--runtime`, a flag up/down no longer take. Reword to name
  only the flags that exist (`--image`, `--url`). Comment-only; change
  no behaviour.
- `internal/instance/instance.go`: `exitUsage` and `codeInvalidFlag`
  became dead when `validRuntime` went — nothing in the package (or
  its tests) references them now; the CLI layer raises pflag's own
  unknown-flag refusal before the library is reached. Delete both
  constants, keeping the surrounding exit/code map consistent (check
  neighbouring constants' comments still read truthfully; adjust a
  comment only if it names the deleted pair).

Measure: `grep -rn -- '--runtime' internal/ --include='*.go' |
grep -v _test.go` must be empty afterwards, and the full gate must
stay green.

## Read

- internal/cli/cli.go (the instance dispatch comment), internal/instance/instance.go (the exit/code constants)
- work/0167-m7-nerdctl-only-impl.writer/log.md — the scope hole you are closing

## Done when

- the non-test `--runtime` grep under `internal/` is empty and
  `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
  is green

## Stop if

- removing the dead constants breaks a pin — report and stop rather
  than weaken it
