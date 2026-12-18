---
status: done
---
## State
Range: 9cf0ddbade270f99914384ec745b97ffc9744c3b..137bd533d7af2ae6fe27e092471036aeb9e55bea
Blocked: -
## Work
- read: work/0537-review-existing-exact-text-pins.reviewer/job.md
- read: /tmp/pi-reviewer-0537-z8sltb5q/diff.patch
- read: internal/read/extract_test.go (lines 1-1286 of 7139; hunk at ~6446-6474 in range)
- read: internal/cli/read_test.go (lines 1-1424 of 4192; hunk at ~732-758 in range)
- read: internal/read/views.go (full)
- limitation: the 1,356,890-rune expectation (extract_test.go ~6463) and the claim that the old join collapsed the two final LFs cannot be checked from the given files; joinedTotal and the fixture live outside the read set. Accepted as the job's measured fact, not verified.
- limitation: the patch touches exactly two expectations plus their comments/messages in each file; I confirmed the 29-rune count of "Release notes are plain text." by hand. No other hunk exists in the diff.
- limitation: no tests were run (no shell); the gate result is the runner's, not mine.
## Findings
- none
## Uncovered
- optional: CLI passthrough with a text/plain body ending in "\n" (e.g. "Release notes.\n"), single URL; expect content keeps the trailing LF exactly and chars equals the rune count including it. Guards the exact-text contract against a trailing-whitespace trim regression at the CLI boundary.
- optional: CLI passthrough over the cap (text/plain body longer than --max-chars); expect the cut preview path with truncated true and full_chars equal to the whole body's runes. The changed exact-text branch in defaultPayload has no over-cap pin in the diff's files that I read.
