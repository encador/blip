---
status: done
---
## State
Range: 6b80b31beef4c3f5f1534c933eba648742ebb95c..271767b53542eacf7f38a5da1a048ee62e3737d0
Blocked: - (not run: the acceptance gate, since this reviewer has no shell. The job's Read list names the runner 0230, drafter 0234 and reviewer 0233 logs; the reviewer boundary excludes them, so the triage pins were not read and the comma rule is judged from the patch and test comments.)
## Work
- read: /tmp/0236/diff.patch
- read: internal/read/extract.go
- read: internal/read/extract_test.go (the seven review-round pins at ~4660-5000, plus the helpers and the sniff/fence tests they sit beside)
- read: work/0236-passthrough-truths-fix-review.reviewer/job.md, log.md
## Findings
- internal/read/extract.go:426 - the sniff now refuses a line-start code span as a fence, but the markdown branch it feeds (splitSections, in a file the patch does not touch) still toggles on that span line, per the HEAD measurement recorded in TestExtractContentTypeSpanNotFence's comment ("the span line's own ``` toggle"). Body "# Setup\n\n```npm install``` installs it.\n\n## Usage\n\nRun it.\n" passes the sniff on two headings, so "## Usage" is hidden as fenced and the outline drops it. Not confirmed: splitSections was not among the files I was given.
## Uncovered
- Sniff, tilde opener vs backtick closer: input "~~~\n# A\n```\n# B\n~~~\n" as text/plain; charset=utf-8. Action: read. Expected: verbatim passthrough, outline []. The "```" does not close a "~~~" fence, so both headings sit inside it. Contract: DESIGN §7 sniff, fence closes only on the same character.
- Sniff, closing run shorter than opener: input "````text\n# Inner\n```\n# Still inner\n````\n" as text/plain. Expected: verbatim, outline []. The three-backtick line does not close the four-backtick fence. Contract: DESIGN §7 sniff, closing run at least as long as the opener.
- Sniff, indented closer: input "```\n# A\n    ```\n# B\n" as text/plain. Expected: verbatim, outline []. A four-space-indented fence line is not a closer, so both headings sit inside the fence. Contract: DESIGN §7 sniff, closing fence at most three leading spaces.
- Comma reach into a quoted parameter: input text/plain body of plain prose, Content-Type `text/plain; format="flowed, x"`. Expected: HTML pipeline, not the verbatim body. The comma gate in buildExtraction routes it there, per the commaContentType rule. No test pins a quoted comma. Contract: DESIGN §7 content types, comma rule per the patch's commaContentType comment.
