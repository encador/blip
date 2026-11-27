---
status: done
---
## State
Range: be5dedd64ca2e96a5a7a1f1e039fc7d4850c8750..1ac34ea5862397dec736a551f349c8dee3d43cc4
Blocked: -
## Work
- read: /tmp/0156/diff.patch
- read: internal/instance/down.go
- read: internal/instance/instance_test.go (lines 1-1481 and 1855-2255; grep for test names; 1482-1854 are Up cases, not read)
- read: work/0156-m6-down-cli-fix-review.reviewer/job.md, work/0156-m6-down-cli-fix-review.reviewer/log.md
## Findings
- none
## Uncovered
- State path is a non-empty directory (state.Load fails on it, so no record), one labelled container seeded, Down: the container is stopped and removed, os.Remove fails with ENOTEMPTY, exit 4 runtime_error with message "remove <path>: ...", stdout empty, one JSON error object. No test covers the state-remove failure path, which the patch changed from early return to best-effort.
- Labelled container seeded, no state record, ListByLabel injected to fail: exit 4 runtime_error naming "list containers labelled"; no stop or remove calls, state file absent. Only remove failure is tested (TestDownBackendFailureIsRuntimeError).
- Recorded container seeded and state names it; Fake stop fails for it, and ListByLabel also fails: exit 4 whose message names "stop container seeded-1", not the list failure; state file deleted. No test checks which failure is reported when the recorded branch and the sweep both fail.
- Recorded container seeded (state names it) and one labelled leftover seeded; Fake remove fails for all removes: both removes attempted (two remove calls), state file deleted, exit 4 whose message names "remove container seeded-1" (the first failure), stdout empty. Tests check remove failure only with a single container and no state assertions.
- Recorded container's stop returns NotFound but its remove fails with a generic error, and a labelled leftover is present with a working backend: leftover is still stopped and removed, state file deleted, exit 4 naming the recorded remove. Combines the NotFound-tolerant stop with a failing remove, which no test pairs.
