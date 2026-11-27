---
status: done
---
## State
Range: 24b74ab5a3e2dd0e49830725a49ea0192a53948..b41bbd282f685479ef0c01a3b14bd3f7c501a6a
Blocked: -
## Work
- read: /tmp/0189/diff.patch
- read: internal/read/extract.go (full)
- read: internal/read/slug.go (lines 60-140, 450-830)
- read: internal/read/views.go (lines 30-235)
- read: internal/read/rank.go (lines 30-150)
- read: internal/read/model.go (grep: Outline/Sections/Links tags)
- read: internal/read/extract_test.go (lines 2422-2465, 3356-3590, 3865-4015)
- read: work/0187-content-types-review.reviewer/log.md
- grep: call sites of capCutOne, capCascade, splitSections, joinParts, maxChars across internal/
- not opened: DESIGN.md §7 (named in the job's Read list, but the addendum bars DESIGN.md); the contract is judged from the sentences the job quotes
## Findings
- internal/read/slug.go:548 - case 2 passes headed=true for every item, but forPayload's items include headless preamble passages (rank.go:43, packParagraphs("", preamble)); a text/plain top-ranked passage whose first line is "# " and longer than --max-chars makes capCutOne return ok=false, so capCascade drops every passage and the content is the omission marker alone, truncated true - the headless no-privilege rule and forPayload's "cut within it" contract break. HTML is unaffected: its preamble never starts with a heading line.
## Uncovered
- text/plain body whose line 1 is "# " plus 50 runes, line 2 "alpha beta gamma"; `--for` with a query matching line 1; --max-chars 40. Expected: the top passage cut within the cap, starting "# ", marker counting the omitted runes, truncated true. Actual per finding 1: marker only, no passage text. The F1/F2 pins exercise only the default view.
- text/plain body "# note\n" followed by one 60-rune line; `--for` matching that line; --max-chars 40. Expected: "# note" directly followed by the cut line, no blank line inserted (F2 rule). Actual: capCutOne's join inserts "\n\n" after the privileged "# note" line, so a blank line appears.
- text/markdown body "# Guide", blank, "intro", blank, "## " plus a 50-rune title, blank, "body"; `--section` naming the second section by id; --max-chars 40. Expected: sections [], content the omission marker only, truncated true (the heading line is never cut and drops whole). The named markdown-section tests all use max-chars 0, so the passthrough headed path under a cap is unexercised.
