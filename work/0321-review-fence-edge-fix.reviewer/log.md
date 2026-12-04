---
status: done
---
## State
Range: 50e5b2009f21a2d5cb3f476bd0ba4d5e17c9b2c8..c5cc14f5fae0f87d5049886c9495d01b5d42db78
Blocked: -
## Work
- read: /tmp/pi-reviewer-0321-rxq3l4q3/diff.patch
- read: internal/read/extract.go (whole file; blockText and fenceOpen/fenceClose/markdownSniff at ~l.411-513, buildExtraction, buildPassthrough)
- read: internal/read/rank.go (whole file; firstLine, splitParagraphs ~l.113-196, rankingText)
- read: internal/read/slug.go (l.96-246 splitSections, trimBlankLines, atxHeading; l.690-956 capCutOne, capBlocks ~l.800-840, hasFence, splitHeadingLine, joinParts)
- read: internal/read/extract_test.go (l.7895-8215 raw-line fence pins; grep for \r/CRLF across the file)
- limitation: no run of base or head; base-output comparisons (trailing CR, first-line indent) rest on the base trimming rule in the patch's removed lines and on the test comments' base measurements, not on a reproduced run.
- limitation: slug.go l.246-690 and the cap cascade in views.go (defaultPayload) were not opened; the cap composition is judged only through capCutOne/capBlocks as given.
- limitation: extract_test.go outside l.7895-8215 read only by grep; CRLF pins at l.7342-7510 were not read in full.
## Findings
- internal/read/extract.go blockText (~l.507-513), used by rank.go splitParagraphs flush and slug.go capBlocks flush: a raw block keeps its last line's line-ending CR and trailing spaces. A valid CRLF closer "```\r" followed by a blank line now ends its block "```\r", so packed output reads "```\r\n\nprose" and default cap output the same; the removed code (TrimRight " \t\r\n") emitted "```\n\nprose", and prose blocks in the same CRLF body still strip their CR. A valid closer "```   " keeps its spaces the same way. Only a would-be closer's CRs need keeping for classification (pinned by case 2 with "```\r\r"); a valid closer's line ending does not.
- internal/read/rank.go splitParagraphs (raw flag at ~l.173 and ~l.187) and slug.go capBlocks (~l.812-830): a block that holds a refused fence-shaped line gets raw edges, so its first prose line keeps leading indentation - "    Keep this opening paragraph.\n    ```" ranks and caps with the four-space indent, while the same paragraph without the marker emits it trimmed (TestExtractRawLineFenceIndentedProseFor's rule). That is the indent gain the job names, reached through blockText's raw path.
## Uncovered
- CRLF body "## A\r\n\r\n```go\r\nslot[key](fencedtoken)\r\n```\r\n\r\nProse here.\r\n", default view, cap 0: the fenced passage's emitted bytes before the blank-line join should carry no "\r" (as the base trim produced); no pin covers a single-CR valid closer, only the two-CR case.
- "    Keep this opening paragraph.\n    ```\n\nTail text\n", ExtractView --for query "opening": expected first passage line unindented, "    ```" kept literal; TestExtractRawLineFenceIndentedProseFor has no marker line in its paragraph.
- Same paragraph followed by strings.Repeat("Tail text ", 30) at cap 30, default view: expected the first line's indent is dropped and the line is cut at the cap as in TestExtractRawLineFenceIndentedProseCap, marker line still literal; no pin covers a marker-bearing opening paragraph under the cap.
- "## A\n\n```go\nslot[key](fencedtoken)\n```   \n\nTail\n", ExtractView --for query "fencedtoken": expected the passage ends "```" with no trailing spaces as base trimmed it; the fence is still atomic and the token still ranks.
