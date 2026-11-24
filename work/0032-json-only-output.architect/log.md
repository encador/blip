---
status: working
---
## State
Base: b5656e39aa09ee696fb0f4fb22b2a05be20215ef
Dispatch: -
Milestones: M1 done, M2 done; contract change active; M3–M6 remaining
Done: -
Remaining: DESIGN §3 edit + DECISIONS entry; test rewrite; task 1 dispatch + review; close
Tree: clean
Blocked: -
## Work
- read: DESIGN.md §3/§6, internal/cli (cli.go, search.go, all three test files), PLAN.md rows, DECISIONS.md - measured the dual-mode cost (~110 impl lines, ~300 test lines incl. the pty harness) and confirmed the user's premise (agents always pipe)
- commit: 0032 job + log opened
## Decisions
- D1: per user decision 2026-11-24, payloads are JSON always (single line), errors are the JSON object always, warnings stay text lines; --help/--version/--urls/instance up's URL line stay always-text. The piped contract is byte-identical to today; only the TTY branch is deleted. Alternatives considered and rejected by the user: pretty JSON on TTY, keeping dual mode.
