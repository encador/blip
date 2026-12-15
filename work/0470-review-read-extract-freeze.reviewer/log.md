---
status: done
---
## State
Range: 03f73fa1627e06bb21362b32e38c1552c8d9d5ee..bec3b864e8171acc83ba938705c8a3898fa44ac7
Blocked: -
## Work
- read: work/0470-review-read-extract-freeze.reviewer/job.md
- read: /tmp/pi-reviewer-0470-ypvnwe_s/diff.patch (all 4449 lines, in narrow chunks: wire shape/array budgets, default/section caps and fixtures, rank removal, inherited mixed coverage and unaffected preservation)
- read: internal/read/extract_test.go
- read: internal/read/extract.go
- read: internal/read/model.go
- read: internal/read/views.go
- read: internal/cli/read_test.go
- read: work/0470-review-read-extract-freeze.reviewer/log.md
- checked: every changed cap equals the old cap minus the retired outline charge (default/section), or the measured whole-entry weight (outline/links); each retired marker-prose/key assertion is replaced by requireJSONAbsent/requireJSONArray; every deleted default-view doc.Outline assertion is reobserved through outlineView/outlineViewType at a cap that fits the whole outline; all deleted functions are --for-only, while independent content/section/table/fence assertions from mixed cases stay or gain default/section-view equivalents
## Findings
- none
## Uncovered
- material: section view with three selected sections and a cap that drops a trailing metadata entry while the content remainder also drops chunks (sectionPage, --section setup --section service --section service-2, cap 40, entry weights 17+13+19): expect "… 1 section entries omitted (19 chars)" then "… 2 sections omitted (169 chars)", sections [], truncated true, chars equal to the rune count of content and no outline/links keys; named tests pin each marker alone, so marker composition, order and pairing with no surviving chunk could regress.
- material: same three-section selection at a cap whose remainder cuts the leading chunk within (cap 45: 30 entry runes plus 15 content runes): expect the entry marker, the body "1 sections omitted" marker and a tail-cut marker, sections holding exactly the one entry paired with the cut chunk, heading kept, truncated true; the entry-draw plus within-chunk-cut composition is unpinned.
- optional: outline exact-weight boundary (asyncioPage, cap 976 = weight of the first 30 entries, then cap 975): expect 30 entries with truncated false at 976 and 29 entries with truncated true at 975, outline present as an array and no content/chars key; the one-rune-under drop is pinned for links but not for outline.
- optional: default-view replacement for the retired raw-line-fence CR-pair pin (text/markdown body "## A\r\n\r\n```go\r\nslot[key](fencedtoken)\r\n```\r\r\n", read.Extract with cap 0): expect content verbatim ending "```\r\r\n", outline with only "a" and truncated false; the surviving CRLF pins cover whitespace/tab closers, not the non-whitespace CR that keeps the fence open.
- optional: needs_js page under a cap that cuts selected data across all three views (needsJSArticlePage(true) with a small --max-chars): expect needs_js true beside only each view's data keys, truncated true only where that view's entries or content were cut/omitted, and no content/chars/marker prose on outline and links; the flag and budget contracts are pinned separately but not composed.
