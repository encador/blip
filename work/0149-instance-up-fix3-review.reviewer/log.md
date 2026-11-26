---
status: done
---
## State
Range: 937e6396581941cebb1cd88b7e91f26e4cdb51fd..7162eacb8cad224869aaa0be20ecfd089adf6db9
Blocked: -
## Work
- read: work/0149-instance-up-fix3-review.reviewer/job.md
- read: /tmp/0149/diff.patch
- read: work/0149-instance-up-fix3-review.reviewer/log.md
- read: internal/instance/instance.go
- read: internal/instance/instance_test.go
## Findings
- none
## Uncovered
- Start fails (`fake.Fail("start")`), stop and remove both succeed: exit 4 start_failed; stderr carries "blip: stopped container <id>" and "blip: removed container <id>" before the error object, no line after it names the id, no labelled container remains. The Start-failure path's successful cleanup is never exercised.
- Start fails, stop answers NotFound (`fmt.Errorf(...: %w", runtime.NotFound)`), remove succeeds: exit 4 start_failed; "removed" notice present, no "stopped" notice, no leftover line after the object.
- Start fails, stop fails with a non-NotFound error, remove answers NotFound: exit 4 start_failed; no line after the error object says "left behind" or names the id (the container is gone, so the leftover line must stay silent).
- Start fails, stop fails with a non-NotFound error, remove fails with a non-NotFound error: exit 4 start_failed; a plain-text line after the error object names the created id. Pins the leftover on the Start path when the stop error is also present.
- Post-start Inspect fails (`fake.Fail("inspect")`), stop succeeds, remove fails with a non-NotFound error: exit 4 runtime_error; a plain-text line after the error object names the created id. The leftover naming is pinned only for the readiness-poll site, not the Inspect site.
