---
agent: reviewer
files: []
---

## Why

Source review on reviewed/frozen CLI tests, now green. In `runSearch`, help must win over invalid query and proxy values. After existing blank/input caps (500 runes, 64 KiB stdin) and unchanged `hasSiteOperator`, reject literal U+0022 anywhere in assembled argv/stdin query, before proxy resolution; no escape interpretation or text mutation. Site/quote return exit 2, empty stdout, a single JSON `invalid_flag`, no query echo, exact `search query contains a site: operator. Do not use site: or literal double quotes in search queries.` and `search query contains a literal double quote. Do not use site: or literal double quotes in search queries.` Shell quoting without literal characters, apostrophes, typographic quotes and other passing text continue unchanged. Search help warning on its own line appears once, followed by the exact lines: `Shell quoting is fine: blip search "two words" passes one argument without` / `quote characters. blip search '"two words"' passes literal quotes and is` / `rejected. In scripts, pass the query text as an argument, not its JSON encoding.` Top-level help composes the command section verbatim. Zero arguments (not empty parsed positionals) equal `--help` byte for byte, exit 0, no stderr or proxy/network work. Explicit false flags and lone `--` retain usage, version/bad flag/unknown-command/read unchanged. No proxy/search transport changes.

Runner measured `task check`: build/vet/format all clean, uncached CLI, egress, read and search tests pass (CLI 5.23s); `git diff --check` clean. Source patch contains only the three named CLI files; tests are unchanged. Offline runtime evidence including shell examples and existing argument guards is pending after review; runner will also exercise help over oversized stdin and blank argv, and warning count in top help. Review the exact range and assess behavior/scope and any new defect beyond these planned runtime questions.

## Do

Review `8fb10d6f2b4bcb8d96f0cfd350a07df9b5fdecb5..3947099a69f173c02644edae2d80cee99e506edd` against the settled rules in this job.

Acceptance (context only): `task check; independent bounded offline artifact checks after review`


## Read

- `/tmp/pi-reviewer-0498-fqciv0t0/diff.patch` - patch
- `internal/cli/cli.go` - source at review head
- `internal/cli/search.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/cli_test.go` - frozen test at review head
- `internal/cli/search_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
