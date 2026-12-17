---
status: done
---
## State
Base: 8fb10d6f2b4bcb8d96f0cfd350a07df9b5fdecb5
Done: implemented literal double-quote rejection, shared site:/quote diagnostic and help wording with shell/script guidance, and bare-invocation help; `task check` passed with no live CLI calls.
Blocked: -
## Work
- read: work/0497-implement-search-quotes-bare-help.writer/job.md - job instructions
- read: work/0497-implement-search-quotes-bare-help.writer/log.md - worker log
- read: work/0491-reject-search-double-quotes.architect/job.md - Task 1 exact messages and help wording
- read: AGENTS.md - project gate and smoke rules
- read: internal/cli/cli.go - existing dispatch and help condition
- read: internal/cli/search.go - existing query validation and diagnostics
- read: internal/cli/help.go - existing composed help sections
- read: internal/cli/cli_test.go - frozen help and bare-invocation expectations
- read: internal/cli/search_test.go - frozen quote/site ordering and help expectations
- changed: internal/cli/cli.go - extended the --help output condition with len(args) == 0 for bare invocation
- changed: internal/cli/search.go - revised the site: diagnostic and added literal U+0022 rejection after the site check and before resolveProxy()
- changed: internal/cli/help.go - added the shared searchQueryRule sentence, replaced the site-only help line, and appended the exact three-line shell/script guidance
- ran: task check -> passed (go build ./... and uncached tests across all packages)
