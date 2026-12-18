---
status: done
---
## State
Range: 064115a6e7c6a56cee673d603fc402789781c151..6185af12b25cf4146dddf4015dae9f15751c2584
Blocked: -
## Work
- read: work/0549-review-skill-text-source.reviewer/job.md
- read: /tmp/pi-reviewer-0549-8ml_iroo/diff.patch
- read: internal/cli/skill.go (review head, full)
- read: internal/cli/cli.go (review head, full)
- read: internal/cli/cli_test.go (review head: lines 360-422, 420-660, 737-902, 900-1140; grep for failure/escape/invalid-UTF-8 terms)
- read: work/0549-review-skill-text-source.reviewer/log.md
- limitation: cli_test.go lines 660-737 and 1140-end not opened; the conflict-matrix assertions after line 1140 are unjudged. No runtime hunk depends on them.
- limitation: permission-based failure fixtures (unreadable/unremovable wrapper, uncreatable wrapper) cannot be judged for feasibility without running; the runner's gate was not run by me.
- note: the failing assertion at cli_test.go:978 (requireAbsent on the ENOTDIR descendant) is a test-side postcondition, not a runtime defect; the remove-side requireAbsent of the shared path in the same test has the same ENOTDIR shape. Not counted as a finding.
- checked: every dynamic reason passes through skillEscape (resolveSkillPaths home error, skillErrorReason at all six os-error sites); paths are strconv.Quote'd in formatSkillResults; all static details are fixed strings; a raw newline cannot reach stdout/stderr from any dynamic value because strconv.Quote and the escape both render \n and U+2028; success stream is two status-first lines; failure heading then the same ordered lines; shared and Claude are both attempted with no early return; syntax/dispatch paths still use fail() JSON.
## Findings
- none
## Uncovered
- material: invalid UTF-8 bytes in HOME (e.g. "\xff") are never exercised. Input: HOME containing a raw 0xff byte, run `skill install` with the success path and a failure path (for example, a regular file at `.agents`). Expected: the path is Go-quoted as `\xff` and the reason escapes it, with no raw bytes on either stream. Grep of cli_test.go finds no invalid-UTF-8 fixture, so a sanitizer that only escapes controls would pass the suite and emit invalid bytes.
- material: escaping is pinned on one of the six skillErrorReason sites only (cannot inspect skill directory). Input: a hostile HOME (with `"`, `\n`, `\x1b`, U+2028) plus a fixture making cannot read skill wrapper, cannot remove skill wrapper, or cannot create skill wrapper fail. Expected: one escaped reason line per destination with no forged line. A call site that bypassed skillErrorReason would escape the suite. Feasibility depends on permission fixtures (limitation above).
- optional: a remove where Claude is absent and shared fails with a hostile HOME, checking that the skipped line stays Go-quoted and the failure stream keeps its line count.
