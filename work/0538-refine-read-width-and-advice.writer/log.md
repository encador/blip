---
status: done
---
## State
Base: 80c369e02facaece56344abdb8ac26bcdd8b35f7
Done: Reused assemble's uncapped joinedTotal for HTML full_chars, fixed stale defaultPayload/data-key comments, and rewrote read help/guide stream and full_chars advice; offline `task check` green.
Blocked: -
## Work
- read: work/0538-refine-read-width-and-advice.writer/job.md
- read: internal/read/slug.go
- read: internal/read/views.go
- read: internal/read/extract.go
- read: internal/cli/help.go
- read: internal/cli/skill.go
- read: work/0511-read-stress-followups.architect/job.md (Task 3 only)
- read: internal/cli/read_test.go (frozen text priorities)
- read: internal/cli/cli_test.go (frozen text priorities)
- read: work/0535-review-read-body-size-source.reviewer/log.md (beyond Read: confirmed the duplicate HTML chunks/joinedTotal traversal finding)
- read: work/0537-review-existing-exact-text-pins.reviewer/log.md (beyond Read: confirmed the exact-text review had no further findings)
- read: internal/cli/read.go (beyond Read: verified actual single-failure stderr and multi inline-error/exit semantics before rewording advice)
- changed: internal/read/slug.go - assemble now computes joinedTotal once and returns it alongside content and truncation for the HTML default path
- changed: internal/read/views.go - defaultPayload reuses assemble's total for HTML full_chars (raw preview ignores it), removing the second chunks allocation and rune walk; corrected default-view and cascade comments
- changed: internal/read/extract.go - corrected Extract's default-view comment to name content, chars and full_chars
- changed: internal/cli/help.go - removed the unconditional single-shape framing, scoped stderr/inline error advice, stated complete unchanged content at the full_chars cap and section metadata budget, kept the view-key matrix and frozen clauses
- changed: internal/cli/skill.go - removed the unconditional "Read prints one array..." sentence, scoped stderr advice, distinguished single success, single failure and multi inline-error exits once, and stated complete unchanged default content at the full_chars cap
- ran: GOPROXY=off GOSUMDB=off task check -> failed TestReadHelpContent/multi-URL_semantics because the rewording dropped the frozen single-URL own-exit-code alternative; restored the single-URL keeps-its-own-exit-code wording and rewrapped the help text
- ran: GOPROXY=off GOSUMDB=off task check -> passed (build and uncached tests for cli, egress, read, search)
