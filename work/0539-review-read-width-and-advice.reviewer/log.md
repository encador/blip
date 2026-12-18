---
status: done
---
## State
Range: 80c369e02facaece56344abdb8ac26bcdd8b35f7..ebb267263f6e5c1529970e62bd8220949dfb649f
Blocked: -
## Work
- read: work/0539-review-read-width-and-advice.reviewer/job.md
- read: /tmp/pi-reviewer-0539-8ytvpu9h/diff.patch
- read: work/0539-review-read-width-and-advice.reviewer/log.md
- read: internal/read/views.go
- read: internal/read/slug.go (lines 480-630 and 875-950)
- read: internal/read/extract.go (lines 30-120 and 370-420)
- read: internal/read/model.go
- read: internal/cli/read.go
- read: internal/cli/cli.go (lines 14-54)
- grep: full_chars occurrences in internal/cli/read_test.go, internal/cli/cli_test.go, internal/read/extract_test.go (test bodies read only at the grep hit lines)
- limitation: internal/cli/help.go and internal/cli/skill.go were judged from the patch hunks only; the unchanged text around them was not opened at review head.
- limitation: the frozen test files were not read in full; coverage judgement rests on grep hits and test names.
- limitation: the passthrough LF exception ("whole-body final LF") is not in the patch; its logic in defaultPayload/capCascade was not traced, so it is unjudged here beyond confirming the patch leaves it unchanged.
- check: assemble has exactly two callers, both updated to three returns. Its returned total equals the former joinedTotal(preamble, chunks(sections)) call, so HTML full_chars and cap behaviour are unchanged. The passthrough branch discards the total and keeps the previous truncation expression.
- check: help/skill claims on single-URL stdout/stderr, exit codes (2 for argument and blocked_target, 3/4/5 by readExitCode), multi-URL inline error objects, exit 0/7 match cli/read.go and cli.go fail/failAs.
## Findings
- none
## Uncovered
- optional: text/markdown passthrough body with several sections, cap set between the joined section width and runeCount of the raw body: expect content to be the joined markdown, truncated true, full_chars equal to the raw decoded rune count, and a rerun at full_chars to return the raw body byte for byte.
