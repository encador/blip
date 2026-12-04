---
agent: drafter
files:
  - internal/cli/cli_test.go
---

## Why

The committed candidate passed review and acceptance. Three reachable review edges need green regression pins using the existing argument table. All were measured on the real built CLI and pass on this base.

## Do

Extend `TestVersionAfterCommandWordIsAnUnknownFlag` with `typo --help --version` -> exit 2 `invalid_flag` naming `--version`; `instance -- --version` -> exit 2 `unknown_command` naming `instance --version` with `blip --help` hint; `instance --help up --version` -> exit 0, canonical instance help bytes, empty stderr (child arguments never parsed because parent help returns before dispatch). Reuse the strict JSON stderr and canonical help assertions. Keep comments clear that the original 21-row freeze's first eight failed at its original base; the three new guards are green on today's candidate. No other changes.

## Read

- `internal/cli/cli_test.go` — existing argument table and wiring.

## Done when

All 24 rows green, gofmt clean. Do not commit; keep scratch in /tmp/0327.

## Stop if

Any new or existing row fails.
