---
agent: reviewer
files: []
---

## Why

Task 1 of M24 (job 0443): reject the `site:` search operator locally.
Frozen rules (DESIGN §6, DECISIONS 2026-12-14): in CLI query validation,
after the existing stdin, blank-query and 500-rune checks and before
resolving proxy settings, any whitespace-delimited query field beginning
with `site:` case-insensitively is rejected, including after one leading
`-` and including a bare `site:`, for argv and stdin alike; no substring
test inside other words or URLs. Exit 2 `invalid_flag`, empty stdout, one
stderr JSON error with the fixed message `specifying a site with site: is
not supported`, never echoing the query or site value. The policy must be
one removable validation check plus one composed search-help line, which
also appears verbatim in top-level help (helpDocument joins the sections).
All other queries keep their existing behavior; a missing winning pool
file still reports the query diagnostic, not a proxy error. No changes to
read, the search transport, or the exit taxonomy.

Measured facts: the new tests were frozen red first (rejection cases
surfaced the missing-pool proxy diagnostic or a canceled search attempt;
pass-through and ordering cases already passed) and turned green only with
the implementation. `task check` (build, vet, format check, uncached
tests) passes at head efb3605. Controlled cases were also run on the
freshly built `./bin/blip` (flags before `--`): rejection forms exit 2
with the fixed diagnostic and empty stdout; `website:` and a URL with
`site:` in its path reach the missing-pool proxy diagnostic; both help
spellings exit 0 with empty stderr and contain the limitation line
exactly once.

## Do

Review `8b70d655dbdc5b1de4cccdf3ee7f9b5002875efc..efb360516ca1839101935ea9bb6cf7f1473d4dc1` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0445-imjs3d4b/diff.patch` - patch
- `internal/cli/search.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/search_test.go` - source at review head
- `internal/cli/cli_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
