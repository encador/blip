---
status: done
---
## State
Base: 7a78f0722c323dc894023d3ab284dfe4d507bd2e
Done: done — both source files updated, `task check` green, root Streams block removed, all shown guide examples valid `/bin/sh -n` syntax without angle placeholders.
Blocked: -
## Work
- read: work/0508-clarify-skill-workflow-examples.writer/job.md (job instructions)
- read: work/0508-clarify-skill-workflow-examples.writer/log.md (log state)
- read: internal/cli/help.go (helpDocument)
- read: internal/cli/skill.go (skillGuide)
- read: internal/cli/cli_test.go (guide and root freeze contracts)
- read: AGENTS.md (acceptance gate)
- read: .gitignore (verify `bin/` build artifact is ignored)
- changed: internal/cli/help.go - removed the extraneous Streams block from helpDocument only; kept usage, menu labels/descriptions, global flags, and pointers unchanged
- changed: internal/cli/skill.go - rewrote skillGuide shell examples to use illustrative HTTPS URL(s) with `--max-chars` for default/outline/section/links views, no angle placeholders; clarified `final_url` applies to content entries and failed entries have `error`; condensed redundant query/exit wording while preserving all pinned facts
- ran: task check -> green (build, test across all packages)
- ran: task build -> built bin/blip
- ran: ./bin/blip --help grep '^Streams:' -> no match
- ran: ./bin/blip skill show indented `blip` examples through `/bin/sh -n -c` -> 5 examples pass; grep for angle metavariables in guide commands -> none
