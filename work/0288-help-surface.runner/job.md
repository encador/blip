---
agent: runner
architect: 0287
task: 1
files:
  - work/
---

## Why

M10, task 1 of `work/0287-agent-help.architect/job.md`: blip's only
consumers are agents, and the usage rules they need live in
per-machine AGENTS.md prose because blip's own help doesn't carry
them; `read --help` even prints the global usage block instead of
read's own. This task builds the composed surface so the next task
can pour the content in: five section constants plus a header in one
new file `internal/cli/help.go`, `blip --help` assembling the document
at print time, `<command> --help` printing its section — and the
two surface reductions of the owner's phase 0: the old `usageText`
deleted (one top-level text only) and `--version` removed from every
subcommand flagset (top-level-only). The phase-0 contract edits
(DESIGN §3, DECISIONS 2026-12-02) are already on this branch — the
task section is the contract, including its placement pin and every
numbered case.


## Do

Run task 1 of `work/0287-agent-help.architect/job.md` to delivered or blocked.
The task section is the contract; every decision it leaves open
is yours. Loop with the drafter, writer and reviewer until the
task is done; stop only if the plan itself is wrong.


## Read

- `work/0287-agent-help.architect/job.md` - task 1: the contract


## Done when

- task 1's acceptance is green
- the tree is clean and your log is `status: done`


## Stop if

- a case cannot be produced, the scope forbids the required
  change, the acceptance contradicts the contract, or the same
  failure survives two fixes at one point
