---
status: done
---
## State
Range: 04f0d8c6c9a05c201d9c25a7cdf194694a02ab9d..b4f50fe42cb10f5a692a0f2810780dfa99573fb5
Blocked: -
## Work
- read: /tmp/0309/pi-reviewer-0312-3df468wk/diff.patch (patch)
- read: internal/read/slug.go lines 480-1040 (assemble, capCascade, capCutOne, capBlocks, fence helpers, partWidth, addJoinWidth, joinedWidth, joinedTotal, joinParts); atxHeading and plainHeadingText by grep only
- read: internal/read/extract_test.go lines 1-1278, 2967-3106, 7660-7810; grep over the file for cap/marker/fence/omitted patterns
- checked by hand: the new kept-loop, first-item fit and default fit reproduce the old whole(n), whole(0) and joinedWidth(prefix,[text]) values, including the +2 separator, the outer-only final LF, and zero-width (whitespace-only) parts; the paragraph loop's running width equals joinedWidth(heading, blocks[:n]) at each step and paraChars equals runeChars(blocks[n:]) on the success path; the fall-through paraChars is reassigned before use; the hasFence and rune/line fallbacks are unchanged in result
- limitation: runeCount and firstLine are not defined in the read list (slug.go grep found neither); the arithmetic assumes runeCount is a rune count additive across the ASCII "\n\n" separators and TrimSpace-blank parts. Judgement of the equivalence depends on that assumption.
- limitation: performance is unjudged. I ran nothing, and the callers of assemble and capCascade outside slug.go (the shared budget path) are not in the read list, so end-to-end linearity of the 12,000-section and 32,000-paragraph paths is not established here. Inside capCascade and capCutOne's paragraph loop the scans are O(n); the line and rune fallbacks remain O(n log n) with joins, which the job excludes.
- limitation: capCutOne's signature changed to func(width int) bool. Any caller outside slug.go that passes a func(string) bool would fail to build; no such caller is in the read list. The gate result is taken from the job, not judged here.
## Findings
- none
## Uncovered
- Whitespace-only preamble (for example a leading text node of "  \n\n" before the first heading) on a page whose first section alone exceeds the cap. Action: extract at that cap. Expected: content begins with the cut section's heading line with no leading blank line, and the marker counts match the same page with no preamble. Exercises partWidth(prefix) == 0 in capCascade's prefixWhole and kept loop; no pinned test has a whitespace-only preamble ahead of sections.
- Preamble plus sections measured exactly at the cap. Action: a non-empty preamble P and sections S1..Sk whose joined content with the inter-part "\n\n" and the final LF measures exactly N, then extract at N and at N-1. Expected: at N, truncated false and no marker; at N-1, Sk drops whole with the marker "… 1 sections omitted (|Sk| chars)" and the content ends with that marker and LF. Exercises the prefix-inclusive outer whole fit (addJoinWidth with prefixWidth > 0) at the boundary.
- Preamble plus a headed first section whose heading and first paragraph fill the cap exactly without the final LF (prefix width + 2 + heading + 2 + paragraph = cap), followed by a second paragraph. Action: extract at that cap. Expected: paragraph 1 is kept whole, paragraph 2 drops with "… 1 paragraphs omitted (N chars)", and no tail-cut marker, since the inner fit omits the LF. At cap minus one, paragraph 1 is cut at a line or rune boundary with a tail-cut marker. Exercises the prefix-inclusive inner fit in capCutOne's paragraph loop.
- Headed first section with two or more trailing paragraphs dropped under the mixed marker, asserting the character count. Action: a section whose heading and first paragraph fit but two later paragraphs of known rune widths do not; extract with a cap that also drops a following section. Expected: "… 1 sections, 2 paragraphs omitted (N chars)" with N equal to the dropped section's runes plus both dropped paragraphs' runes, no heading runes. The existing mixed-marker pin at extract_test.go:540 checks counts only, and the chars pin at :3428 covers one paragraph; the new running paraChars accumulator is not checked for two dropped paragraphs in a headed item.
