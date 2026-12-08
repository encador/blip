---
status: done
---
## State
Range: 44e32b6b30afd71d1a09261d8fdf0515eb40fa04..0e58033149597cb87d757c728dcb1596aca23e5a
Blocked: -
## Work
- read: work/0397-task-install-review.reviewer/job.md
- read: /tmp/pi-reviewer-0397-akgx71r1/diff.patch
- read: Taskfile.yml
- read: AGENTS.md
- read: work/0397-task-install-review.reviewer/log.md
- limitation: the 10 approved disposable Task/Go test scripts are not in the read list; the uncovered cases below are inferred from the job's measurement summary, so their exact assertions are unverified.
## Findings
- none
## Uncovered
- material: scratch GOBIN with an old installed CLI and a teardown recorder, plus a failing `go build` (or failing/empty `go env GOBIN`); run `task install`; expect zero `instance down` calls, no copy, no success line and the old binary intact - a teardown moved ahead of the build/query would otherwise stop a live managed instance on a failed install.
- material: GOBIN set to a nested path whose parent directories do not exist; run `task install`; expect parents created, a byte-identical 0755 binary at that exact dest and the full-path success line - dropping `-D` breaks fresh destinations while the scratch cases with existing dirs still pass.
- optional: run `task install` twice in one scratch tree with a `blip` decoy on PATH; expect the second run to use the newly installed executable for exactly one `instance down` before replacement, leave the decoy untouched and emit one success line.
- optional: dest exists as a 0644 non-executable file; run `task install`; expect teardown via `./bin/blip`, no "may still be running" warning, dest replaced with a 0755 executable and one success line.
- optional: GOBIN containing spaces with an old installed CLI at that dest; run `task install`; expect teardown through that spaced path, a byte-identical copy and a success line carrying the full spaced path.
