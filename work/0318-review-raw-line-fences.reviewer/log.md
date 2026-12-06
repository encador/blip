---
status: done
---
## State
Range: 7ad936922b9f79b8cea72871082aebc0a967e7ca..0d949376949bf85c9a67f329e738a64cdf8eb642
Blocked: -
## Work
- read: /tmp/pi-reviewer-0318-79bdyjtw/diff.patch
- read: internal/read/extract.go (review head, full)
- read: internal/read/slug.go (review head, full)
- read: internal/read/rank.go (review head, full)
- read: internal/read/extract_test.go (lines 7880-8080, job 0316 block; other tests not opened)
- read: internal/cli/read_test.go (lines 2096-2216, job 0316 block; other tests not opened)
- limitation: nothing was executed; all judgements are from code reading and the patch. Gate and measured base/head observables are taken from the job, not re-run.
- limitation: html2md output for code nested in list items was not measured; Uncovered case 5 depends on whether that output emits 4-space fences.
- limitation: slug.go atxHeading read in full to judge finding 1 (no closing-hash or CR handling beyond the line as passed).
## Findings
- internal/read/extract.go:441 - markdownSniff passes the CR-bearing line to atxHeading, so a CRLF bare heading "#\r" or "##\r" is not a heading (slug.go:219 rejects the CR as a non-space after the hashes). The splitter (TrimSpace, slug.go splitSections) counts it, and base sniffed it by stripping the CR first. A text/plain body "#\r\n## B\r\nbody\r\n" now stays verbatim where base took the markdown branch: a regression against base and against the settled "ignore one line-ending CR for classification" rule.
- internal/read/rank.go:174 - splitParagraphs emits a table-row unit trimmed, so a line of four spaces then "|" (indented code under the 0-3 rule) loses its indentation and becomes a table row in --for passages; the settled "indented non-fence keeps indentation when retained" rule is not met here. Pre-existing branch left in place; the job's "GFM row packing preserved" points the other way, so the runner should triage the conflict.
## Uncovered
- text/markdown "## A\n\n```go\n    ```\n## B\n\nbody\n```\n": the four-space "    ```" must not close the fence; outline is [a] only and "## B" stays inside a's content. No named test has a four-space closer inside a real fence.
- text/plain "#\r\n## B\r\nbody\r\n" (CRLF, bare "#" heading), default view: expected the markdown branch with two outline entries as base 7ad9369 yields; head returns the verbatim body with an empty outline (see finding 1).
- text/markdown "## A\n\n```go\nx\n\n## B\n\ny\n" (unclosed fence): outline is [a] only, "## B" and "y" are a's content, and the default view's content keeps the fence open to end of input. No named test pins an unclosed fence.
- Cap 50 default view, body "Keep this.\n\n  ```go\nalpha\n\nbeta\n  ```\n\nTail text..." with a two-space-indented fence too large for the remaining budget: expected the fence drops whole (no blank-line split inside it), content keeps "Keep this." then the one-paragraph marker counting the fence's characters, and no line of the fence is emitted. Named tests cover only the unindented and tab-indented openers at this cap.
- text/markdown "1. item\n\n    ```go\n    a\n\n    b\n    ```\n" queried with --for on "b": a four-space fence is not a fence under the 0-3 rule, so the blank line splits the block and the passage can omit "a" while keeping "b". Expected outcome is the settled rule's consequence, not pinned by any named test; the runner should decide whether list-nested fences must stay atomic.
