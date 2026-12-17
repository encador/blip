---
agent: writer
mode: source
files:
  - internal/cli/cli.go
  - internal/cli/search.go
  - internal/cli/help.go
---

## Why

M27 adds local quote rejection and usable bare invocation. Tests have been frozen and reviewed separately: bare usage, old help, 13 site diagnostics and seven literal-quote rows are red; existing controls are green. Do not edit those tests.

## Do

In `runSearch`, check literal U+0022 anywhere in the assembled argv/stdin query, after existing input/blank/size/`hasSiteOperator` checks and before `resolveProxy()`. No normalization, escape handling or parser. Keep `hasSiteOperator` unchanged. Return exit 2 plus fixed single JSON `invalid_flag` via `fail`, with no stdout or echo. Compose the exact triggers `search query contains a site: operator. ` and `search query contains a literal double quote. ` with one fixed shared sentence `Do not use site: or literal double quotes in search queries.` Use that same sentence on its own line in `helpSearch`, replacing the old line; follow it with the three exact text lines in Task 1's help example (shell and script guidance). Existing help dispatch must still win and compose verbatim. In `Run`, extend the existing `--help` output condition to include `len(args) == 0` (raw argv, not parsed positionals). Keep version, parsing, `--help=false`, `--version=false`, lone `--`, other errors, read, and all proxy/search transport unchanged. Run `task check`; do not make any live CLI calls or commits.

## Read

- `work/0491-reject-search-double-quotes.architect/job.md` Task 1 (exact messages/help)
- `AGENTS.md`, `internal/cli/{cli,search,help,cli_test,search_test}.go`

## Done when

Only the scoped source and worker log are modified; frozen tests and project gate green; no runtime traffic.

## Stop if

Any frozen behavior cannot be implemented in scope. Do not alter test expectations.
