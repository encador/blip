---
status: done
---
## State
Range: 98bab49d5e4a05c564df64012fb0a0a71843fa87..7a35459ac78e3f82c7d973e0426d94ee021ffa5e
Blocked: - (no shell, so the acceptance gate was not run; judged from the patch and the tree. Not opened by reviewer boundary: work/0238 runner log, DESIGN §7, work/0221 job; the decisions they hold were judged from the job text and the patch only)
## Work
- read: /tmp/0242/diff.patch
- read: work/0242-splitter-truths-review.reviewer/job.md
- read: work/0242-splitter-truths-review.reviewer/log.md
- read: internal/read/slug.go (full; splitFenceEnds at 214-227)
- read: internal/read/rank.go (full)
- read: internal/read/extract.go (110-170, 340-510, 396-436, 690-715)
- read: internal/read/extract_test.go (5030-5100, 6880-7170)
- grep: internal/read for splitter symbols and CR/CRLF (locating call sites and fence consumers only)
## Findings
- internal/read/slug.go:227 - splitFenceEnds keeps a CRLF line's trailing "\r", which is neither space nor tab, so a "```\r" closer never closes a fence; in a CRLF body every later heading is swallowed into the fence (outline and --section lose them). The pre-patch TrimSpace closed it, and markdownSniff strips the \r (extract.go:406), so CRLF text/plain bodies reach this splitter. No test in extract_test.go carries \r.
## Uncovered
- text/markdown "## Top\n\nprose\n\n```\n## hidden\n`````\n\n## Shown\n\nprose\n" through Extract: the five-backtick run closes the three-backtick fence, so outline is [top, shown] and "## hidden" is not an entry (frozen cases only pin a shorter closer).
- text/markdown "## Top\n\nprose\n\n   ```\n## hidden\n    ```\n## still hidden\n   ```\n\n## shown\n\nprose\n": the 3-space opener opens, the 4-space line is no closer, the 3-space line closes; outline is [top, shown].
- text/markdown "## A\n\nx\n\n## A\n\nx\n\n## A-2\n\nx\n\n## A\n\nx\n": outline ids are a, a-2, a-2-2, a-3 in that order (cross-base collision on the suffixed form).
- text/markdown "## Top\n\nprose\n\n\t```\n## Real\n\t```\n\n## After\n\nprose\n": the tab-indented fence line is no opener, so "## Real" is an entry; outline is [top, real, after].
- text/markdown "    x := 1\n\nplain prose line.\n" (no heading): outline [] and content is the body verbatim with its four-space first-line indent kept.
