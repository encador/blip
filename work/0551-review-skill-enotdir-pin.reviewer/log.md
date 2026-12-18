---
status: done
---
## State
Range: 0d06a5ae31db9ee1cdbe45f820f8bf1d2e6d4664..22f89e71cc1df666c8ff8222d81a94de738ad6df
Blocked: -
## Work
- read: work/0551-review-skill-enotdir-pin.reviewer/job.md
- read: /tmp/pi-reviewer-0551-pm7nqxy2/diff.patch
- read: internal/cli/cli_test.go (lines 329-350, 416-480, 491-520, 553-600, 900-1000 at review head)
- read: internal/cli/skill.go (full, review head)
- read: work/0551-review-skill-enotdir-pin.reviewer/log.md
- limitation: no tests or task check run (reviewer has no shell); the claim that the offline gate now passes is taken from the job, not observed.
- limitation: the Linux ENOTDIR result of os.Lstat on a descendant of a regular file is taken from the job; the Go os/syscall source was not opened to confirm it.
- limitation: skillOutcome/checkSkillLine (substring matching of the reason) was not read; the "not a directory" reason match is judged from wantSkillFailure's call site only.
## Findings
- internal/cli/cli_test.go:975-996 (patch hunks -975 and -987) - the install and remove steps drop `requireAbsent(..., shared)` and put nothing in its place, so the approved "no shared wrapper created" outcome is no longer asserted at all rather than expressed with an ENOTDIR-aware check. On this fixture it is only implied by checkAgents (a regular file at `.agents` cannot hold a descendant, and skill.go's handleSkillPath stops at the failed Lstat of the directory before any MkdirAll or create), so no current regression is shown to escape; the explicit pin is nonetheless gone.
## Uncovered
- optional: after install with a regular file at `.agents`, Lstat(shared) returns ENOTDIR; a check accepting ENOTDIR or NotExist would restore the shared-absence pin dropped by the patch. Expected: shared path not created, and the same after remove.
- optional: `.agents` replaced by a symlink to the regular file, then install/remove; expected failure from checkAgents, showing the non-symlink requirement is enforced (only if the checker itself is under test).
