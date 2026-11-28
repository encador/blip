---
status: done
---
## State
Range: eb33d8379237940380e6f67caf25e354a2aa615b..752a0c0fbe1d1fdba7cda8403d1f1d58239c5f9e
Blocked: -
## Work
- read: work/0228-shared-budget-fix-review.reviewer/job.md
- read: /tmp/0228/diff.patch
- read: internal/read/views.go (full)
- read: internal/read/extract_test.go (lines 1-2000 and 1302-3061 by offset; 3026-3061, 4680-4750, 5740-5890 by range; grep for linksView/links omitted; lines 3062-4679, 4751-5739, 5890-end not read)
## Findings
- none
## Uncovered
- zeroRemainderPage at cap 34 (both headings fit the outline exactly, remainder 0): ExtractView ViewLinks gives Outline len 2 with no outline marker, Links empty non-nil, Content "… 1 links omitted (33 chars)\n", Truncated true. Not pinned: the pin at cap 15 leaves outline truncated.
- zeroRemainderPage at maxChars -1 (negative cap through ExtractView, which defaults only 0): no panic, Outline empty, Links empty non-nil, Content holds "… 1 links omitted (33 chars)" and "… 2 outline entries omitted (34 chars)" (containment only), Truncated true. Old code sliced urlRunes[:-1] and panicked here. Constructibility: the API accepts it; whether the CLI can pass a negative cap was not in my view.
- linksCapPage with the cap set to exactly its one outline entry's measured weight (zero remainder, five links): Content "… 5 links omitted (205 chars)\n" with the 205 summing all five weights, Links empty, Truncated true. Pins cover only one dropped link at zero remainder. Outline weight must be measured first.
- A page with headings and no anchors, cap set to exactly its outline weight: Truncated false, Content "", Links empty non-nil. The len(links) < len(ex.links) guard must keep the zero path silent when there is nothing to drop.
