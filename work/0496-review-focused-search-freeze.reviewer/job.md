---
agent: reviewer
files: []
---

## Why

Second tests-only freeze, focused on pinning `ab"cd` in one argv value, restoring quote-free cap coverage, and eliminating duplicate assertions without weakening behavior. All literal ASCII double quotes reject after blank and caps and after unchanged `site:` detection, before proxy resolution, exit 2/empty stdout/single JSON stderr line, exact fixed `invalid_flag` diagnostics with a trigger and `Do not use site: or literal double quotes in search queries.` Apostrophes/typographic quotes and plain queries pass to missing-pool diagnostic. Help with invalid query and explicit missing pool equals ordinary command help and exits 0 with empty stderr. Search help carries the warning once on its own line immediately followed by `Shell quoting is fine: blip search "two words" passes one argument without quote characters. blip search '"two words"' passes literal quotes and is rejected. In scripts, pass the query text as an argument, not its JSON encoding.` Top help composes the command section verbatim once; bare equals top. False help/version and lone `--` remain usage. Shell examples and once-in-top-help warning asserted on the built artifact later.

Runner measured `task check` build/vet/format clean; only intended test reds: bare usage, old search help, 13 old site diagnostics, seven quote cases reaching missing pool (including mid-word), other packages green. Focused green CLI checks included quote-free/quote-bearing caps, `site:`/quote cap collisions, pass-through, proxy, invalid-input help precedence, exact composition, explicit flags and version. This patch changes only test files; source in Read is context. Review for leaks/regressions in assertions versus the settled rules, not implemented behavior yet.

## Do

Review `65e41c885e8410eda09ab922d127909e828cc432..c3cf42c79c4fcb6619c3ec3a3779283a443772fc` against the settled rules in this job.

Acceptance (context only): `task check (intentional test red on this freeze)`


## Read

- `/tmp/pi-reviewer-0496-mrcal3b3/diff.patch` - patch
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/search_test.go` - source at review head
- `internal/cli/cli.go` - source at review head
- `internal/cli/search.go` - source at review head
- `internal/cli/help.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
