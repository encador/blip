---
status: working
---
## State
Base: 32f4b3da63846e845bfdd75ffbf36e0990656cfa
Dispatch: -
Milestones: M1 done; M2 active; M3–M6 remaining
Done: -
Remaining: task 1 (search client + fake), task 2 (CLI wiring), closing suite + podman smoke
Tree: clean
Blocked: -
## Work
- read: DESIGN.md §3/§5/§6/§11/§12, PLAN.md M2, internal/cli (cli.go, cli_test.go, config_test.go), internal/config, internal/egress, internal/build, worker/reviewer role files
- commit: 0014 job + log opened
## Decisions
- D1: M2 split into two tasks — client (wire contract, typed errors) then CLI (validation order, exit codes, rendering). Why: one decision boundary each; exit-code mapping is the CLI's, the client's is the wire. Alternative: one task, rejected — the review patch would cross both the client and the dispatch and a failure would have two unrelated causes.
- D2: smoke per user decision 2026-11-24 — ad-hoc podman container at close, fallback defer to M6.
