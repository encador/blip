---
agent: reviewer
files: []
---

## Why

Tests-only freeze before implementation; review assertions, fixture fidelity and scope against settled public behavior. After input/blank, 500-rune and 64 KiB stdin checks, site detection (existing whitespace/case/leading-dash semantics) wins over literal ASCII double quote; both trigger checks run before proxy resolution. Rejections exit 2, no stdout, one JSON stderr line `invalid_flag`, exact fixed messages `search query contains a site: operator. Do not use site: or literal double quotes in search queries.` and `search query contains a literal double quote. Do not use site: or literal double quotes in search queries.` No query echo. Quote cases: fully quoted, prefix/suffix quoted, unmatched, backslash plus quote, padded multiline stdin; site alone and both triggers. Apostrophe, typographic quotes and plain argv/stdin reach the missing-pool error. Search help with quote-bearing input and invalid pool wins, output carries exactly one standalone `Do not use site: or literal double quotes in search queries.`, followed by `Shell quoting is fine: blip search "two words" passes one argument without quote characters. blip search '"two words"' passes literal quotes and is rejected. In scripts, pass the query text as an argument, not its JSON encoding.` Top help carries command help verbatim. Bare is byte-identical to `--help` (0, no stderr); explicit false help/version and `--` remain usage; version/unknown flag/unknown command stay unchanged. Shell parser runs with the actual built binary in later offline acceptance, not in Go tests.

Runner measured `task check`: build/vet/format clean; only intended reds (bare usage, old help, 13 old site messages, six missing-pools for quotes); other packages green. Focused CLI controls (proxy/help wins, blank and quote caps, pass-through, explicit top-level guards) green. Offline baseline literal shell example reached missing pool; nonliteral shell example also reached missing pool as intended; all existing validation/command behavior matched. Judge whether new cases are maintainable/representative in existing tables, including any material duplication. Unchanged files in Read are context; only the two test files are changed.

## Do

Review `7af92558dbde41c0fd7a6369cc226420d22c7348..8026e88c6972a877e834ffad7e7d0cbebc3537f4` against the settled rules in this job.

Acceptance (context only): `task check (intentional test red on this freeze)`


## Read

- `/tmp/pi-reviewer-0494-gnm96nhw/diff.patch` - patch
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/search_test.go` - source at review head
- `internal/cli/cli.go` - source at review head
- `internal/cli/search.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/read_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
