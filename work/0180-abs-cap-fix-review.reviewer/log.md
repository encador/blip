---
status: done
---
## State
Range: 0bd3a9ae24cad8e02432e2e672cdd8d18eecb97c..095f5598728aab272d160c3b1b7936c27605b817
Blocked: -
## Work
- read: /tmp/0180/diff.patch
- read: internal/read/slug.go (full)
- read: internal/read/extract_test.go (lines 1-1306; 2410-end; grep of fence and marker pins over the rest)
- grep: internal/read/slug.go for the hasFence and capBlocks call lines (596, 618, 677)
## Findings
- internal/read/slug.go:618 - the early return tests the whole first block with hasFence, so prose lines directly above a fence line (no blank line between) drop with it. The contract's line cut before the fence is never tried, so a lead line that fits under the cap is lost and only the heading plus a paragraph marker remain. The comment at 615-617 says "is a fenced code block", which the code does not check.
## Uncovered
- Section "## Mixed" whose body is "Lead line that fits." directly followed by a 30-line fence, cap set so heading plus lead fit but the fence does not: expect the lead kept, the fence dropped and counted, and a tail-cut marker; the patch keeps only the heading.
- Headingless preamble that is one oversize fence (about 1800 runes), then one short "## Tiny" section, cap 400: expect no fence line, content "… 1 sections, 1 paragraphs omitted (C chars)" with C the section plus fence runes, truncated true. Exercises hasFence through the default (prefix) branch; no pin covers a fence in the preamble under the absolute cap.
- Two sections whose joined content (no preamble) is exactly the cap in runes, trailing newline excluded, with the cascade run because the full text is one over: expect the full content, no marker, truncated false. The at-cap pin covers only one headingless block.
- Section "## Tail" with body of three long hard-broken lines (no blank line), then a trailing fenced paragraph after a blank line; cap admits the first two lines: expect the fence paragraph dropped whole and counted, the lines cut at the line boundary, and the composed marker "… 1 paragraphs omitted (F chars)" followed by "… X chars omitted".
