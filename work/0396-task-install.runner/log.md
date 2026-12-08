---
status: done
---
## State
Base: 147465c3619f95ce8e10c5e459afc28d21b0736c
Task: 0395 task 1
Done: Delivered task 1. Literal Go gate and all ten approved disposable checks green; fresh review and exploratory testing complete. Closing commands and evidence: `/tmp/0395/README.md`. No architect close performed.
Blocked: -
## Work
- read: runner `job.md`, architect `work/0395-task-install.architect/job.md` (including task 1), this log, jobs `SKILL.md`, `Taskfile.yml`, `AGENTS.md`, `main.go`, `go.mod`, `internal/instance/down.go`, `internal/instance/instance.go`, `internal/runtime/nerdctl.go`; inspected state-path and runtime-detection symbols and relevant test matches.
- baseline: branch `task/0396-task-install`, HEAD `44e32b6`, clean before work. Disposable checks in `/tmp/0395/install-acceptance.sh`; `/tmp/0395/baseline` shows the four scratch Go destinations resolve correctly with real Go 1.27.3 and every install action fails because Task has no such task; existing list entries are present before the missing `install` assertion.
- commit: `0e58033` 0396 task-install: add opt-in dev CLI install task
- gate: `/tmp/0395/gate-candidate`, all four literal Go commands green and both vet/format streams empty.
- acceptance: `/tmp/0395/verified-install`; all ten cases green from committed snapshot `0e58033`. Real Go/Task/install; scratch HOME, GOENV, state/locks, allowlisted PATH and inert runtime; reused normal Go build/module caches via explicit settings.
- read: reviewer 0397 scaffold job/log before dispatch.
- dispatch: 0397 reviewer, branch `task/0396-task-install` HEAD `0e58033`; only runner log and this dispatch's records dirty.
- dispatch: 0397 reviewer → done, no defects; verified post-run branch/HEAD unchanged and only allowed record paths dirty, then read its log.
- commit: `c3ba68f` 0396 task-install: record candidate review
- read: tester 0398 scaffold job/log before dispatch.
- dispatch: 0398 tester, branch `task/0396-task-install` HEAD `c3ba68f`; only runner log and this dispatch's records dirty. Setup built `/tmp/0396/candidate-blip` from the verified snapshot (`ea5d29e982c37ccd18c61253f7e10c43b418503e1a8071e4bea0d5f00ce1b4cf`).
- dispatch: 0398 tester → done, no discrepancy; verified post-run branch/HEAD unchanged and only allowed record paths dirty, then read its log. Copied durable streams, statuses and hashes to `/tmp/0395/exploration`.
- build-only: separate committed snapshot executed `task build` with the inert runtime available; executable built, no runtime events or install. Evidence: `/tmp/0395/build-only`.
- read: `DESIGN.md` §9 for unchanged managed-instance semantics.
- commit: `842eac1` 0396 task-install: record disposable exploratory test
- handoff: checked the implementation range from `44e32b6` changes only `Taskfile.yml`, the workflow list in `AGENTS.md`, and work records. Runner handoff commit records this log; no plan or decision-doc edits.
## Decisions
- Direct route: one bounded Task recipe and a workflow-list edit. Preserve existing `build`, `test`, and `check`, with install ordered as build → Go resolution → best-effort down → exact copy → success output.
- No tracked test edit or freeze commit: task scope allows only Taskfile and workflow docs. Existing Go tests exercise `instance down`/nerdctl, not the Task workflow. Freeze the task-boundary matrix in scratch before implementation; check the snapshot with real Task/Go, a scratch Go environment and fake runtime, then rerun against committed source. Keep only reproducible commands and evidence under `/tmp/0395` for closing.
- **closed with evidence**: the first run falsely flagged three failure paths because Task echoes the recipe (including the unexecuted printf) to stderr. Logs showed no emitted success line. Anchored the scratch assertion to the success line rather than recipe text; unchanged candidate passed all ten cases. First-run logs: `/tmp/0395/candidate`.
- Use GNU `install -D -T -m 0755`: `-T` enforces the explicit file destination, including if a directory is already named `blip`.
- **closed with evidence**: reviewer could not see scratch assertions. The build/failed resolution/empty resolution fixtures all put a recorder at the destination and enforce empty teardown logs, unchanged old bytes, and no success line; `/tmp/0395/verified-install/{build-fail,query-fail,query-empty}` recorded empty event logs and stdout. Default and custom GOPATH starts assert the parent trees do not exist and then require an exact 0755 copy and full path output, closing the missing-parent risk. Saved and exported GOBIN also exercise spaces with an old recorder.
- Exploratory tester warranted because the copy changes which executable the next install selects and unusual existing path types exercise the exact-file rule. Approved scripted checks already passed; no live runtime is authorized.
- **closed with evidence**: exploratory logs show that repeated install selects the newly installed executable, a non-executable file falls back to the fresh candidate, a destination directory fails without a success line, and a failed copy can be retried successfully. No changes required. Live runtime, symlink/collision variants beyond those exercised, and concurrent installs were not tested; these are not task acceptance requirements. No confirmed out-of-task follow-up.
