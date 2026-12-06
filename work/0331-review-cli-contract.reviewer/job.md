---
agent: reviewer
files: []
---

## Why

`--version` is top-level only: after a command word, a parsed version flag (including assignments) must be an unknown flag, with errors before help/URL validation in that same parse and no reinterpretation after parse error. A literal after `--` is not a flag in that parse. Preserve valid help routing (including help before a known instance subcommand and composed help for unknown words), last-wins `--url`, and top-level help/version order. For read help change only the flag description and the cap claim by the views: 20000 default, 0 selects it, a per-URL character budget shared by content and arrays (outline, section metadata, links as applicable) in every view, omission notices outside it may cause overshoot. No payload, budget, or managed-instance changes.

The runner measured eight intended red and 13 green argument rows at freeze, plus two red legacy inversions and three red help checks. Candidate passed the full project gate and the built-CLI 21-row table (exact stdout/stderr shape, help canonical byte comparisons). Baseline-vs-candidate help byte diff showed only the two specified changes, and standalone read help is present verbatim. Loopback Markdown read at cap 5 kept the 12-char outline entry, empty sections/links, `truncated:true`, 32 content runes from the omission notice; repeating the URL produced two identical entries. Prioritize reachable regressions and uncovered behavior within these CLI changes; no service is needed.

## Do

Review `9ab69bc9fee735db69ecfbe0494224cf3a358241..7f9c409a79ef199a83e64279a0ee9d93051dc979` against the settled rules in this job.

Acceptance (context only): `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`


## Read

- `/tmp/0327/pi-reviewer-0331-7xwr7l4o/diff.patch` - patch
- `internal/cli/cli.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/cli_test.go` - frozen test at review head
- `internal/cli/read_test.go` - frozen test at review head
- `internal/cli/search_test.go` - frozen test at review head


## Done when

Findings, uncovered cases, and any review limitations are logged.
