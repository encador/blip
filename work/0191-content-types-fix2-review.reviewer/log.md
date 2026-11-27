---
status: done
---
## State
Range: 32912ec2c94d1ea8bcb5f52a45b8c96acfa8149c..a2e562e46f1949579b16f46e4e7797d60a5115a
Blocked: -
## Work
- read: /tmp/0191/diff.patch
- read: work/0189-content-types-fix-review.reviewer/log.md
- read: internal/read/rank.go (full)
- read: internal/read/slug.go (lines 60-145 splitSections/atxHeading; 440-860 assemble, capResult, capCascade, capCutOne, capBlocks, capCutOne tail; 598-690)
- read: internal/read/views.go (lines 28-148 ExtractView; 170-280 sectionPayload, forPayload; 244-256)
- read: internal/read/extract_test.go (lines 2400-2580 F-pin context; 3190-3230 TestExtractPreambleFenceDefaultView; 3850-4200 F1-F3 and case 1-3 pins; grep of Test names and forView call sites)
## Findings
- internal/read/slug.go:638 - a headless --for passage whose first block is an oversize fence returns kept "" with ok true; capCascade (slug.go case 3) keeps it as r.parts=[""], and forPayload (views.go:255) lists a zero Section with chars 0 for it while content carries only the marker "… 1 paragraphs omitted". The passage is counted as kept (droppedItems excludes it) yet emits no text, against "the marker counts what was omitted" and "whole items drop". The default view's analogous fence (TestExtractPreambleFenceDefaultView) drops the prefix with no entry, so the --for shape diverges.
## Uncovered
- text/plain body of one ~1000-rune fenced block ("```" line, text containing "sentinel", "```" line); `--for sentinel`, `--max-chars 40`. Expected: content is the marker only, sections [] (no entry for the dropped passage), truncated true. Per the finding above, sections holds one zero entry with chars 0. The fence --for pins (TestExtractForPreambleFenceAtomic, TestExtractForLongFenceAtomic) run at the default cap.
- text/markdown body "## Intro", blank, "body text"; `--for body`, `--max-chars 10` (heading width plus 2). Expected: "## Intro", one blank line, "… 9 chars omitted", truncated true. Traced actual: capCutOne's rune level gives keptPara "" and join emits "## Intro\n\n", so content gains two extra blank lines before the marker. No pin reaches the exact heading+2 cap.
- text/markdown body "# Guide", blank, "intro words here", blank, "## " plus a 50-rune title containing "zebra" (heading-only last section); `--for zebra`, `--max-chars 40`. Expected: sections [], content the marker only counting the 53-rune heading line, truncated true, no heading text emitted. TestExtractForHeadingOnlySectionRankable runs at the default cap only.
- text/plain body "# note", newline, "bravo" (12 runes total); `--for bravo`, `--max-chars 12`. Expected: content "# note\nbravo\n" whole, truncated false (the newline is the accepted overshoot); one sections entry with the empty headless parent and chars 12. Exercises the headless exact-fit boundary, which no pin reaches.
- text/markdown body with a headless preamble "bravo bravo intro words" before a section "## " plus a 50-rune title containing "bravo" (heading width 53); `--for bravo`, `--max-chars 40`, query term placed so the preamble passage ranks first. Expected: the preamble passage kept whole, the section passage dropped whole and never cut, content "… 1 passages omitted (53 chars)", truncated true, sections one entry (the preamble's empty parent). Pins firstHeaded applying only to items[0] when a headed tail item is over cap.
