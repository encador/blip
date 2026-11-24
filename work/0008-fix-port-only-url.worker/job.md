# 0008 — fix port-only --url (fix-forward for 0006)

agent: worker
files:
  - internal/cli/

## Why

Fix-forward for review 0007 in architect job 0001: the `--url` validation
from 0006 checks `u.Host != ""`, so a port-only URL (`http://:8080`) passes
— its host is empty, only the port is present. The frozen case
`TestPortOnlyURLFlagIsInvalidFlag` in `internal/cli/config_test.go` pins the
correct behaviour and currently fails.

## Do

In `internal/cli/cli.go`, change the host check from `u.Host != ""` to
`u.Hostname() != ""`, so `http://:8080` (empty host, port only) is rejected
as `invalid_flag` exit 2 like every other unusable URL. Nothing else
changes.

Run `go build ./...` and `go test ./...`; the failing case must turn green
and no other case may regress.

## Do not

- Do not touch any other file or any test.

## Read

- `internal/cli/config_test.go` — the failing frozen case and its
  neighbours
- `internal/cli/cli.go` — the current validation

## Write

- `internal/cli/cli.go` (the host check only), and your own log

## Done when

- `go build ./...` clean and `go test ./...` green
- your log records the commands and results

## Stop if

- the case cannot pass without changing a test
- the same failure survives two fixes
