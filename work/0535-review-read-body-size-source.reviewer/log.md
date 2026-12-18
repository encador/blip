---
status: done
---
## State
Range: b46ee2a33c1ac7366c9b0044c62d1cb6bbdc9e56..6ed78855475448d1ff9a77cfc58cf8e6991e102d
Blocked: -
## Work
- read: /tmp/pi-reviewer-0535-jevxqw40/diff.patch
- read: internal/read/views.go, internal/read/extract.go, internal/read/model.go, internal/read/slug.go (review head)
- read: internal/cli/read.go, internal/cli/help.go (lines 60-170), internal/cli/skill.go (grep-scoped via diff; skill guide text from patch)
- read: internal/cli/cli_test.go (lines 495-525, checkReadSizeAndStreamAdvice clauses)
- grep: internal/cli/cli.go (exitError = 2), internal/cli/read_test.go (full_chars and blocked_target hits, fullChars table ~2000-2045), internal/read/extract_test.go (full_chars and passthrough hits)
- checked by reading: single-URL failure path returns failAs with empty stdout; single success one-element array; multi-URL produced==0 -> exit 7; readExitCode maps to 2/3/4/5; passthrough fits path emits raw body; overflow path sets truncated when content != passthrough (final-LF exception holds: X+"\n" at cap is not flagged); HTML fullChars equals joinParts width incl. terminator; section fullChars counted on deduplicated matched chunks before drawEntries/capCascade.
- limitation: extract_test.go and read_test.go were not read in full; coverage judgements rest on grep hits and the clause list in cli_test.go. Not checked: whether every frozen assertion in extract_test.go still passes except the two runner-named obsolete expectations.
- limitation: skill guide wording was judged from the patch hunk only, not the full skill.go file.
## Findings
- internal/read/views.go:146-147 (defaultPayload HTML branch) - fullChars = joinedTotal(ex.preamble, chunks(ex.sections)) re-walks every chunk's runes and allocates chunks() a second time, after assemble already computed the same joinedTotal over the same parts; violates the settled "no unnecessary duplicate work" rule. Linear and the count is correct, so cost only.
## Uncovered
- optional: --section given once by id and once by exact title for the same section (e.g. `--section service --section Service`), with full_chars asserted equal to a single section's chunk count; confirms dedup feeds fullChars, not only content.
