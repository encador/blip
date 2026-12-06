---
agent: drafter
files:
  - internal/cli/cli_test.go
  - internal/cli/read_test.go
  - internal/cli/search_test.go
---

## Why

Version is top-level only; three non-leaf parsers still recognize it. Read help misstates the per-URL shared budget and omission exception. Routing and payload stay unchanged.

## Do

Freeze all argument cases and help requirements in architect task 1. Extend existing tables/helpers; use disposable config/state and unset SearXNG env, no service. The first eight spellings (through `typo --version=false`) are red: first seven currently succeed with version/help and the assignment yields unknown_command. The five leaf controls and all subsequent table rows are green. Assert one JSON stderr line, exact exit, empty stdout and identifying diagnostic for errors. Reuse existing top-level/leaf controls as appropriate, comparing help spellings byte-for-byte to canonical forms. In search_test.go correct the two contrary legacy expectations in place (both red), leaving surrounding controls intact. In the read help golden change only the flag line and cap clause; proposed wording: `character budget per URL (default 20000; 0 means the default)` and `with each of them. The budget is shared by content and the view's arrays\n(outline entries, section metadata and links, as applicable). Omission notices\ndo not count against the budget and can put output over it.` Pin each of those facts in TestReadHelpContent without disturbing other facts, and keep the existing byte-identity tests. Golden and new budget/exception facts red, other help checks green.

## Read

- `work/0326-cli-contract-cleanup.architect/job.md` — full Task 1 contract and table.
- `internal/cli/{cli,read,search}_test.go` — existing idiom, read golden and legacy pins.

## Done when

Report all frozen test names and baseline results in log; run package tests with verbose output (scratch under /tmp/0327) and list actual failures; gofmt the scoped tests. Do not commit.

## Stop if

A case cannot be produced, the baseline contradicts the contract, or the allowlist cannot contain the test change.
