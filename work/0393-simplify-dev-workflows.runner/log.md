---
status: done
---
## State
Base: d5fd214690cc26b94103910b36700024cf039dda
Task: 0392 task 1
Done: Delivered. Committed-candidate literal gate, Taskfile cases, and direct live acceptance green; review triaged with no defects.
Blocked: -
## Work
- read: runner job and log; architect 0392 job (including task 1); `AGENTS.md`, `.gitignore`, `scripts/check`, both `cmd/managed-smoke/` files; `internal/cli/{cli,instance}.go`, `internal/instance/{instance,down}.go`, `internal/runtime/nerdctl.go`, `internal/state/state.go`; `DESIGN.md` §§9–10, `PLAN.md` M15–M19, `work/0385-managed-smoke-cleanup.architect/log.md`; jobs skill.
- Base reconciled: `task/0393-simplify-dev-workflows` at `e9130fb` (dispatch commit over stamped base), clean, no sub-jobs or pre-existing scratch. Task v3.55.0 and normal current-user rootless nerdctl confirmed; no root `bin/`.
- Freeze: `/tmp/0392/check-cases.py` pins exact argv/order, stopping, visible diagnostics, silent nonzero and exit-zero output (including newline-only) using real Task v3 and PATH fixtures. Baseline red: no Taskfile. All 15 rows passed through a disposable Task adapter calling the old wrapper, measuring the diagnostics and trace before implementation. Evidence: `/tmp/0392/runner-0393/baseline-*.log`.
- `8f65959` passed the literal gate (silent vet and formatter) and all 15 controlled rows before commit. Scope checked: exactly the six approved tooling/docs paths, no product source or test changes.
- commit: `8f65959` 0393 simplify-dev-workflows: replace helper and gate wrapper with three tasks
- commit: `b6c1c92` 0393 simplify-dev-workflows: record verification freeze and green candidate gate
- Verified clean committed `b6c1c92`: literal gate with no vet/formatter output; all 15 controlled cases; fresh-tree `task --list`, build and `--version`, root-only ignores, uncached tests and non-mutating check. Evidence: `/tmp/0392/runner-0393/{literal-gate,check-cases,workflows}.log`.
- Direct live acceptance once on `b6c1c92`: default up at `http://127.0.0.1:33633`, one running full ID `712843b306e610f8c030c13d5a75b85fa0b2c1f6c02ac4052587a86257909043`; direct health/config HTTP 200, exact seven enabled engines; repeat up same URL and ID; final down succeeded, no labelled containers and no active `instance.json`. No public search, no reset or prune. Artifact build metadata/hash and raw step evidence: `/tmp/0392/runner-0393/live/`; summary: `/tmp/0392/runner-0393/live.log`.
- Dispatch preflight: `task/0393-simplify-dev-workflows` at `b6c1c920bfa5f7d0782a53aa92a0dfe97e399cfd`; only the runner log and scaffolded reviewer job/log may be dirty.
- read: `work/0394-review-dev-workflows.reviewer/job.md`, `work/0394-review-dev-workflows.reviewer/log.md`.
- dispatch: 0394 reviewer -> done, zero defects, four suggested material coverage checks and one optional. Verified branch/HEAD, unchanged scaffold/runner log, and exact dirty paths before reading the result; no violations.
- Handoff: `/tmp/0392/README.md` gives the closing commands; `/tmp/0392/{literal-gate.sh,check-cases.py,workflows.sh,live.sh}` reproduces the required checks. Removed the runner's root `bin/blip` and scratch trees after recording evidence. Did not run architect close.
## Decisions
- **Fixed in scope:** the initial inline Task-shell version dropped the terminating newline on a fake vet failure. Using the previous POSIX capture semantics in an inline `sh` block preserves the diagnostic bytes, including newline-only output, through real Task v3. No shipped script or helper.
- **Closed with evidence** (review 0394): vet failure stopped after vet with visible stderr in the frozen matrix and the specific exit-1 probe; exit-zero newline-only vet stdout already runs in `check-cases.log`. The grouped-output formatter probe exited nonzero, emitted exactly one newline on the grouped stdout, and did not run tests. Optional direct `task test` fault propagated the diagnostic and nonzero as expected. Extra probe evidence: `/tmp/0392/runner-0393/review-probes.log`.
- **Closed with evidence** (review 0394): `workflows.log` shows the fresh archive, root-only ignore and stable non-bin snapshot; tracked scope and active reference checks confirmed both obsolete tools absent and no product Go code/tests changed. No follow-up.
- Skipped exploratory tester: Taskfile behavior is covered through public commands and injected failure cases; the live check is already direct, and no product lifecycle, persistence, or integration behavior changed. No additional live run or public queries were attempted.
- Direct edit: bounded reuse of the existing quiet-stage semantics in Taskfile, plus docs/ignore/obsolete tooling removal; no source writer needed. Fixtures remain out of Git as approved, so no test freeze commit. Existing product behavior is unchanged; `TestUpHealthyDefaultReuseDeniesImageOperations` and `TestUpRecreatePullFailureKeepsContainer` remain authoritative for those lifecycle rules.
