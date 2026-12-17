---
status: done
---
## State
Range: 8fb10d6f2b4bcb8d96f0cfd350a07df9b5fdecb5..3947099a69f173c02644edae2d80cee99e506edd
Blocked: -
## Work
- read: /tmp/pi-reviewer-0498-fqciv0t0/diff.patch
- read: work/0498-review-search-quotes-bare-source.reviewer/job.md
- read: work/0498-review-search-quotes-bare-source.reviewer/log.md
- read: internal/cli/cli.go
- read: internal/cli/search.go
- read: internal/cli/help.go
- read: internal/cli/search_test.go
- read: internal/cli/cli_test.go
- limitation: runtime behaviour (shell examples, oversized stdin with --help, blank argv, warning count in top-level help) not executed; judged from source and frozen tests only, as the job scopes those to the runner's offline checks.
- limitation: internal/search and internal/proxyconfig not opened; the diff does not touch them and the job excludes transport changes, so proxy resolution order was judged from the call site in search.go only.
## Findings
- none
## Uncovered
- material: `blip search - --help` with stdin over 64 KiB (or any stdin) must print search help, exit 0, and not read stdin. Existing TestSearchHelpWinsOverInvalidInput never combines `-` with `--help`; a regression that reads stdin before the help check would escape.
- material: composed top-level help (`blip --help`) must carry the query warning exactly once. TestSearchHelpContent counts it only in `blip search --help`; a duplicated warning in the header or read section would escape.
- optional: stdin containing a whole quoted query (e.g. `"test"` with newline) rejected with the double-quote diagnostic; current stdin quote case only covers a quote mid-text.
