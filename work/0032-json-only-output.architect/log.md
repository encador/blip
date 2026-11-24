---
status: working
---
## State
Base: b5656e39aa09ee696fb0f4fb22b2a05be20215ef
Dispatch: -
Milestones: M1 done, M2 done; contract change active; M3–M6 remaining
Done: -
Remaining: task 1 dispatched; review; close (live pty probe)
Tree: clean
Blocked: -
## Work
- read: DESIGN.md §3/§6, internal/cli (cli.go, search.go, all three test files), PLAN.md rows, DECISIONS.md - measured the dual-mode cost (~110 impl lines, ~300 test lines incl. the pty harness) and confirmed the user's premise (agents always pipe)
- commit: 3c2215b DESIGN §3 edit + DECISIONS entry - JSON always, no TTY branch; the entry supersedes TTY language anywhere else in DESIGN (§7's human-mode line included; M3's job will carry the resolution)
- changed: internal/cli/cli_test.go (M1 char-device case flipped to the JSON error object - fails), internal/cli/search_test.go (pty harness and human-layout cases deleted; unresponsive-warnings pinned on piped stderr - fails; modeless char-device pins - green) - test commit frozen
- ran: go vet ./... && gofmt -l . && go test ./... -count=1 -> exactly the two intended failures, everything else green
- commit: abb6341 tests frozen to the new contract
- dispatch: 0033 json-always
## Decisions
- D1: per user decision 2026-11-24, payloads are JSON always (single line), errors are the JSON object always, warnings stay text lines; --help/--version/--urls/instance up's URL line stay always-text. The piped contract is byte-identical to today; only the TTY branch is deleted. Alternatives considered and rejected by the user: pretty JSON on TTY, keeping dual mode.
