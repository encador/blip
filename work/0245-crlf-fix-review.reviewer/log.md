---
status: done
---
## State
Range: b0ae326ceb1b2f510412e21791924f700e7b759f..1c149b92562dbc99837c61debc4f9af30d347dfa
Blocked: no shell, so the acceptance gate was not run; judged by reading. The frozen pin traces green on both content types, and the one-line predicate has no vet, gofmt or build hit. The writer's log work/0244-crlf-closer-fix.writer/log.md was not opened: the addendum bars it, though the job's Read list names it. The patch and the files settled every hunk without it.
## Work
- read: work/0245-crlf-fix-review.reviewer/job.md
- read: /tmp/0245/diff.patch
- read: internal/read/slug.go (whole file)
- read: internal/read/extract.go (whole file)
- read: internal/read/extract_test.go (lines 7080-7380, plus grep hits for CRLF/\r and the pin's comments)
- read: work/0245-crlf-fix-review.reviewer/log.md
## Findings
- internal/read/slug.go:106-107 (and :212) - splitSections' fence doc still says a closer has "nothing but spaces or tabs after it" and cites extract.go's fenceClose shape; the splitter now also admits a trailing CR (slug.go:231), so the doc misstates the rule it implements. Doc-only.
- internal/read/extract_test.go:7187-7190 - the frozen pin's comment still says "Red for that reason" and "no green measurement exists yet"; with the fix the pin traces green on both content types (hand-traced: closer "```\r" closes, "## After" is a heading), so the comment is wrong. Doc-only; the assertions are unaffected.
## Uncovered
- CRLF opener with LF closer: text/markdown body "## Top\r\n\r\n```\r\n## hidden\n```\n## After\n\nprose\n" - outline [top, after], no "hidden" entry, each selectable by --section.
- Closer with spaces then CR: "## Top\r\n\r\n```\r\n## hidden\r\n```   \r\n## After\r\n" - the tail trims to empty, so the fence closes: outline [top, after], no "hidden" entry.
- CR in the middle of a closer's tail: "## Top\r\n\r\n```\r\n## hidden\r\n``` x\r\n## still hidden\r\n```\r\n## After\r\n" - "``` x\r" must keep the fence open (trailing text), so outline [top, after] with neither "hidden" nor "still-hidden". Guard rail the pin does not cover.
- Lone CR ending a body with no LF: "## Top\r\n\r\n```\r\n## hidden\r\n```\r" - outline [top], no "hidden" entry, the top chunk ends "```\r". Guard only: the fence is open at EOF either way, so pre-fix gives the same outline and this does not discriminate.
- capBlocks interplay (pre-existing, not from this patch; LF-identical): text/markdown body "## Top\r\n\r\n```\r\nx = 1\r\n    ```\r\n\r\nmore code\r\n```\r\n\r\nafter\r\n\r\n## Next\r\n\r\nprose\r\n" under a cap that fits "## Top" and the opening block but not the section. The splitter keeps the 4-space "    ```" inside the fence (indent > 3), but capBlocks trims it to "```" and closes early, so the blank line inside the real fence splits "more code" off as a paragraph. The cut can then land inside the fence: the kept output carries an unclosed fence with the omission marker inside it. Expected: the fence is one atomic block, dropped whole and counted as a paragraph. The CR tail itself introduces no new splitter/cap disagreement: both admit it after the fix, and before it capBlocks closed on "```\r" where the splitter did not.
