---
status: done
---
## State
Range: dd17345..2c1759d
Blocked: -
Verdict: the frozen cases in extract_test.go are satisfied by reading the patch against the named files; not executed (the reviewer runs nothing). The boundary holds: only rank.go and views.go change, outline/links caps and the default view (Extract/assemble) are untouched. Fence tracking matches splitSections; packParagraphs, heading-only passages and capJoined match the stated rules.
## Work
- read: work/0077-review-t0076.review/job.md
- read: /tmp/0076/diff.patch
- read: internal/read/rank.go
- read: internal/read/views.go
- read: internal/read/extract.go
- read: internal/read/slug.go
- read: internal/read/extract_test.go
- grep: internal/read (line anchors for rank.go, views.go, extract.go)
## Findings
- internal/read/rank.go:178 - lens[i] = runeCount(p.text) measures the markdown including link destinations, so the BM25 length term lets a target change the score while tf (rank.go:175) counts labels only; two passages with the same label rank differently by URL length, against "targets never score".
- internal/read/rank.go:175 - tokenize(stripLinkTargets(...)) inherits extract.go:384's first-')' rule: "[the label](https://en.wikipedia.org/wiki/Foo_(bar)/zebra)" skips only through "(bar)", leaving "/zebra)" to tokenize, so --for zebra matches a destination token (expected no_match).
- internal/read/rank.go:175 - stripLinkTargets runs over all passage text, fenced code included: "handlers[i](request)" in a fence drops "request" from the ranking tokens, so --for request returns no_match where the term is in the emitted content.
## Uncovered
- --for join charge at the boundary: forTiesPage, query "alpha", cap 139 keeps both passages unmarked (68+2+68+1); cap 138 keeps only "## First" with "… 1 passages omitted (68 chars)". Only the --section join is pinned.
- Oversize paragraph then short paragraph in one section ("## Wall", a 950-rune paragraph, then "tail-word" paragraph): query "tail-word" returns "## Wall\n\n<short>" with the heading carried, and the oversize paragraph is never joined to it.
- Preamble holding a fenced block over 900 runes with a blank line inside: query naming a word from the block's second half returns one whole preamble passage with a balanced fence and an empty parent. Fence tracking is pinned only inside a section.
- Same as the previous case with a "~~~" fence: splitParagraphs must keep the blank line inside it as content; no test uses a tilde fence.
- --section on a heading-only section ("## Notes" directly followed by "## Other"): "--section notes" returns sections [notes] and content "## Notes\n" with chars 9; the heading-only path is pinned only through --for.
