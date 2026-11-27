---
status: done
---
## State
Range: 373f3c4862ed65faa07bc2fcf2d1656257100f11..0bd3a9ae24cad8e02432e2e672cdd8d18eecb97c
Blocked: -
## Work
- read: work/0177-abs-cap-review.reviewer/job.md
- read: /tmp/0177/diff.patch
- read: internal/read/slug.go (full diff region, 120-160, 440-700)
- read: internal/read/views.go (full)
- read: internal/read/extract.go (20-90)
- read: internal/read/extract_test.go (full)
- read: internal/read/rank.go (30-170)
- read: work/0177-abs-cap-review.reviewer/log.md
## Findings
- internal/read/slug.go:462 - assemble reports truncated:true whenever the cascade runs, but the cut path (slug.go:541-550) fits items via joinedWidth (slug.go:658), which omits the trailing newline that whole() and the top check (slug.go:457) charge; an oversize item of exactly cap runes is kept whole, so a headingless body or single section of exactly cap runes returns cap+1 runes, no marker, truncated:true.
- internal/read/slug.go:615-630 - the line/rune cut takes blocks[0] even when it is a fenced block, so an oversize fence is cut inside and emitted without its closing fence; the contract says fences are atomic.
- internal/read/slug.go:620 - the line-trim loop re-joins and re-counts the whole first paragraph for every line removed (O(lines x size)); one oversize paragraph or <pre> of tens of thousands of lines makes Extract/views stall.
- internal/read/slug.go:591 - capCutOne takes paragraphs from splitParagraphs, whose fence toggle (rank.go:138) closes a four-backtick fence at an inner ``` line; a blank line after it splits the block, so the cascade can drop the tail of a code block and leave it unbalanced (same splitter rule TestExtractForLongFenceWithBlankLineAtomic exercises for --for).
## Uncovered
- --links, cap 21 on linksCapPage: link 1 (URL exactly 21 runes) cannot fit its text; expected one entry with empty Text and the full URL, content "… 4 links omitted (164 chars)" plus "… 20 chars omitted"; no test pins a URL exactly at the cap.
- Default view: preamble of one 100-rune paragraph, then one section whose heading line is 138 runes, cap 200; expected preamble kept whole, the section dropped whole and counted ("… 1 sections omitted (N chars)"), truncated:true; no test combines a preamble with an oversize heading.
- --section of one section: heading, then a first paragraph of three hard-broken lines, then a second paragraph; cap admits the first two lines only; expected heading plus two lines, "… 1 paragraphs omitted (N chars)" and "… T chars omitted" on separate lines; no test cuts a paragraph's lines and drops paragraphs in the same item.
- --for on forTiesPage with cap 40: the top passage (68 runes) is cut within; expected sections[0] is "first" with Chars equal to the cut length, content "## First" plus 30 runes of prose, "… 1 passages omitted (68 chars)" and "… 28 chars omitted"; no test exercises an oversize passage under --for.
- --links on longTextLinkPage with cap 10: the 23-rune URL alone exceeds the cap; expected one entry with empty Text and URL "http://ex", content "… 73 chars omitted"; the URL-over-cap branch is untested.
