---
agent: writer
mode: tests
files:
  - internal/cli/search_test.go
  - internal/cli/cli_test.go
---

## Why

Freeze M27's approved offline CLI behavior before implementation. Runner measured the old built CLI in a networkless namespace: every quoted non-site case reached `invalid --proxies: cannot open pool file`; site cases kept the old site-only message; search/top-level help succeeded with old text; bare invocation returned `usage`. Pass-through, bounds, shell-unquoted example, and explicit top-level controls already pass.

## Do

Tests only; extend existing boundary tables/helpers. With an explicit missing pool, pin literal ASCII double-quote rejection for positional `"test"`, `"test" in here`, `another "test"`, single `"`, `test\"`, and padded multiline quote-bearing stdin; `site:example.org` and a query with both triggers get the revised site diagnostic. Assert exit 2, no stdout, one JSON stderr line with `invalid_flag` and fixed full message (does not echo input). Exact messages: `search query contains a site: operator. Do not use site: or literal double quotes in search queries.` and `search query contains a literal double quote. Do not use site: or literal double quotes in search queries.` Preserve existing site coverage. Pin pass-through of `test`, `don't`, `“test”`, and plain stdin by missing-pool diagnostic; pin existing blank, >500 rune and >64 KiB stdin checks, with a literal quote present for the two caps. Exercise search help with a quoted query and explicit bad pool and verify top-level help includes verbatim command help with the new warning once on its own line and the approved shell/script examples. Pin bare help byte identity with `--help` (exit 0/empty stderr); replace old bare error expectation with explicit false help/version and `--` usage cases. Retain version/unknown flag/unknown command guards. Actual shell parsing/examples run in artifact smoke, not in a new Go harness. Consult Task 1 for exact wording. Measure with `task check` and record intended red cases and green controls.

## Read

- `work/0491-reject-search-double-quotes.architect/job.md` Task 1
- `AGENTS.md`, `internal/cli/cli.go`, `internal/cli/search.go`, `internal/cli/help.go`, and the two scoped test files

## Done when

Only scoped tests and this job's log changed; intended behavior is red for measured reasons, existing controls green. No source changes or commits.

## Stop if

A fixture cannot produce the approved outcome at the CLI boundary in scope; identify the measured reason.
