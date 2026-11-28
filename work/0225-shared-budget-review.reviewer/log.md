---
status: done
---
## State
Range: 114ce259121973368531e1897c0e27edd8e49e58..e9a72eac6b91066fa3b625d1bc8adb74c6185c88
Blocked: -
## Work
- read: /tmp/0225/diff.patch (whole)
- read: work/0225-shared-budget-review.reviewer/job.md
- read: internal/read/views.go (whole, post-patch)
- read: internal/read/extract.go (whole, post-patch)
- read: internal/cli/read.go (whole, post-patch)
- read: internal/read/slug.go (whole; no hunk in the patch)
- read: internal/read/extract_test.go (lines 1-1301, 1359-2009, 5640-5797; grep of all test names and marker strings)
- read: internal/cli/read_test.go (whole)
- note: the job says the patch carries a one-line test edit in extract_test.go and that slug.go changed; the patch has no hunk for either. Not a finding; the tree's test file was read as it stands.
- note: truncationMarker is removed; its callers outside views.go (if any, e.g. rank.go, not named) are not visible to me. Build status unverified by me.
## Findings
- internal/read/views.go:207 - linksPayload with the outline leaving remainder 0 (outline weight equals the cap): cutLink(ex.links[0], 0) returns text "" and URL "" (the URL branch rune-cuts to zero runes), so the payload carries a phantom {"text":"","url":""} link entry, plus the "… N chars omitted" marker. Constructibility: `read --links --max-chars W` with W equal to the page's total outline entry weight (id + title + level digits + chars digits), on a page with at least one link that has text; narrow, needs an exact fill. Before this patch maxChars 0 meant the default, so the zero remainder was unreachable.
## Uncovered
- --links, page with two headings and three links, cap sized so the outline keeps its first entry and the remainder holds exactly the first link: expect outline of 1, links of 1, content = the "… 2 links omitted" marker then the "… 1 outline entries omitted" marker, truncated true. No named test puts both field markers in one links payload.
- --section on a page whose first section is long (its entry needs more digits) and a later section is short: cap sized to fit only the short section's entry and chunk. Expect outline [] with the outline-entry marker, sections holding the short section, its chunk as content, truncated true. The outline draw drops an entry that precedes a matched one, and no test covers the outline emptied while a matched section is emitted.
- --section service on the sectionPage fixture with --max-chars 148 (outline 132 kept, remainder 16, service entry 17): expect sections [], content exactly "… 1 section entries omitted (17 chars)\n", truncated true. The "section entries omitted" marker is named by no test.
- --links with a cap equal to the link's weight (text+url) but below the outline's weight on a page with a two-entry outline and one link: expect outline [] with the outline-entry marker, the link whole, content = that marker only, truncated true. Covered only for kept outlines (TestExtractLinksViewRemainderAfterOutline).
- --for on a page where the top passage's parent entry weight exceeds the cap left after the outline (cap = outline weight + entry weight - 1): expect sections [], no passages, content = the "section entries omitted" marker only, truncated true. The for-view's entry-draw empty path is not exercised by a named test.
