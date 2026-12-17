---
agent: writer
mode: tests
files:
  - internal/cli/search_test.go
  - internal/cli/cli_test.go
---

## Why

First freeze red for the intended quote, site, help and bare behavior, with pass-through, caps and top-level controls green. Review found no wrong assertions but identified a material argv coverage hole: a literal quote inside one word, not at either boundary. Help presence/line count/shell guidance checks are also repeated across three tests; one owns the content check, another can check precedence alone.

## Do

Tests only. Add `ab"cd` as a single positional query to the missing-pool rejection table. Retain all approved cases. Simplify duplicated help checks: one place should pin the warning once on its own line, directly followed by the exact shell/script guidance (allow wrapping of guidance if useful), obsolete warning absent, and verbatim presence once in top-level help; use existing composition check for the latter if practical, no new harness. A separate help-with-invalid-input check can compare its output with ordinary search help, so it pins precedence and not the wording twice. Preserve existing help routing coverage. Restore the quote-free cap rows of `TestSearchInvalidQueryBeforeHTTP` as in `7af9255`; the separate explicit missing-pool `TestSearchSiteOperatorOrdering` already pins both over-cap quote-bearing collision cases; keep those. Use readable table/test names, do not change behavior or relax acceptance. Run `task check` to confirm intended red; record green controls too.

## Read

- `AGENTS.md`, `internal/cli/search_test.go`, `internal/cli/cli_test.go`
- `work/0491-reject-search-double-quotes.architect/job.md` Task 1

## Done when

Existing approved pins remain; mid-word argv added; redundant help assertions removed; red and green baseline measured again. No commits or changes outside the scoped tests and your log.

## Stop if

Any approved outcome cannot be pinned within the two test files; report evidence.
