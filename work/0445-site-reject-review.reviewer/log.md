---
status: done
---
## State
Range: 8b70d655dbdc5b1de4cccdf3ee7f9b5002875efc..efb360516ca1839101935ea9bb6cf7f1473d4dc1
Blocked: -
## Work
- read: work/0445-site-reject-review.reviewer/job.md
- read: /tmp/pi-reviewer-0445-imjs3d4b/diff.patch
- read: internal/cli/search.go
- read: internal/cli/help.go
- read: internal/cli/search_test.go
- read: internal/cli/cli_test.go
- limitation: - (no hunk left unjudgeable; fail/codeInvalidFlag behavior is pinned by the named TestCommandErrors and the new rejection test)
## Findings
- none
## Uncovered
- material: composed `--help` (and `search --help`) with a count check for `siteHelpLine` — expect the limitation line exactly once in each; a duplicate in helpHeader or an extra search-help sentence would pass the current `strings.Contains` assertions and break the "one composed search-help line" policy.
- material: `search --proxies <missing> -- --site:example.org` (two leading dashes) — expect exit 2 with `invalid --proxies: cannot open`, not the fixed site diagnostic; a check trimming all leading dashes would escape existing cases and over-reject queries outside the "after one leading `-`" boundary.
- material: `search --proxies <missing> site:example.org --help` — expect exit 0, empty stderr, search help containing the limitation line; moving the check ahead of the help exit would escape existing tests and break help-wins-over-invalid-input.
- optional: stdin `ducks -site:example.org` with `search --proxies <missing> -` — expect exit 2 `invalid_flag` with "specifying a site with site: is not supported" and no trap contact; composes stdin with the one-leading-`-` exclusion form.
- optional: `search --no-proxy site:example.org` (canceled context, no pool) — expect exit 2 with the fixed diagnostic rather than unreachable; composes rejection with the proxy branch that resolves successfully.
