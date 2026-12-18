---
status: done
---
## State
Base: cf8a96ff1352b75ef250c8ee46a9eb406ccb4ed3
Done: Implemented compact root and skill menus with cyan labels on Linux terminals, skill dispatch and leaf parsing, Markdown guide, portable wrapper install/remove with per-path reporting, and updated search/read help references; `task check` is green.
Blocked: -
## Work
- read: work/0506-implement-skill-and-help.writer/job.md, internal/cli/cli.go, internal/cli/help.go, main.go, internal/cli/search.go, internal/cli/read.go, internal/cli/cli_test.go, internal/cli/search_test.go, internal/cli/read_test.go, AGENTS.md, go.mod
- read: DESIGN.md (grep excerpt only, beyond `## Read`, to cross-check the menu/color wording already specified by the job)
- changed: internal/cli/cli.go - compact root help call sites, added skill dispatch, preserved root global/version/error behavior
- changed: internal/cli/help.go - replaced verbose root help with compact index, added color/NO_COLOR/terminal menu helpers, moved stream references into root/search/read help and removed general pipe-status advice from read help
- changed: internal/cli/skill.go - added skill menu/leaf parsing and help, plain Markdown guide, Agent Skills wrapper, HOME/PATH resolution, conflict/IO-safe per-path install/remove handler and JSON reporting
- changed: internal/cli/terminal_linux.go - Linux termios TCGETS stdout terminal check
- changed: internal/cli/terminal_other.go - non-Linux plain-help fallback
- ran: gofmt on the five allowed source files -> formatted
- ran: go test ./internal/cli -> passed
- ran: task check -> passed (build, test across all packages, vet, formatter check)
- ran: go build -o /tmp/0506-implement-skill-and-help.writer/blip . plus scratch PTY probe -> root/skill menus emitted 3 cyan SGR 36/reset pairs around labels only, stripped output matched non-terminal output, NO_COLOR/leaves/guide/version/errors stayed plain
- limitation: no real skill installation, HOME files, network, or services used; full offline smoke and artifact PTY checks remain runner/tester duties
