# 0006 — fix --url validation (fix-forward for 0004)

agent: worker
files:
  - internal/cli/

## Why

Fix-forward for the rejected part of task 2 (0004, reviewed as 0005) in
architect job 0001: the `--url` flag validation accepts values that are not
usable instance URLs, and an explicitly passed empty `--url` silently falls
through to env/state. The frozen tests `TestURLFlagWithoutHostIsInvalidFlag`
and `TestEmptyURLFlagIsInvalidFlag` in `internal/cli/config_test.go` pin the
correct behaviour and currently fail.

## Do

Tighten `--url` validation in `internal/cli/cli.go` so that a value the
caller explicitly passed must be a usable http(s) URL:

- A passed `--url` is valid only when `url.Parse` succeeds, the scheme is
  `http` or `https`, and the host is non-empty. Anything else — `http://`
  (no host), `http:`, `https:x`, `garbage`, the empty string — is exit 2
  with error code `invalid_flag`.
- Empty must mean *passed but empty*, not *absent*: distinguish flag
  presence from value using pflag's `Visit` (or `VisitAll` + `Changed`),
  not a non-empty string check. An absent `--url` behaves exactly as today
  (no validation, resolution from env/state).
- Keep validation global (before command dispatch), exactly as now.
- Everything else stays as it is: env and state sources are not validated,
  and the hint text and exit codes are unchanged.

Run `go build ./...` and `go test ./...`; both failing cases must turn
green and no other case may regress.

## Do not

- Do not touch `internal/config/`, `internal/state/`, or any test.

## Read

- `internal/cli/config_test.go` — the two failing frozen cases and their
  neighbours
- `internal/cli/cli.go` — the current validation and flag handling

## Write

- `internal/cli/cli.go` (the validation only), and your own log

## Done when

- `go build ./...` clean and `go test ./...` green — the whole suite,
  task 1's and task 2's cases included
- your log records each command you ran and its result

## Stop if

- the two cases cannot pass without changing a test
- the same failure survives two fixes
