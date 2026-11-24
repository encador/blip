---
status: done
---
## State
Range: 18c47b6..86e0712
Blocked: -
## Work
- read: work/0058-review-t0057.review/job.md
- read: /tmp/0057/diff.patch
- read: internal/read/extract_test.go
- read: internal/read/slug.go
## Findings
- internal/read/slug.go:212-213 and :412 (`unescapeBackticks` re-entered from `linkLabel` via `plainHeadingText`) - a link label is unescaped twice. Source `[a\\\`](x)` (html2md text "a\`" in a link) yields title "a`" instead of "a\`": the second pass sees the escaped backslash's second `\` followed by the backtick and drops it. Breaks `\X unescapes`; no frozen test puts a backslash before a backtick.
- internal/read/slug.go:328-333 (`resolveEmphasis`) - a pair is matched on delimiter character only, not run length, so `**a*` drops both runs and yields "a" where the source renders "*a". Contradicts "drops only balanced same-character pairs" if balanced means equal count; assumes html2md leaves `*` unescaped. No frozen test has unequal runs.
## Uncovered
- `## un*frig*ging` -> title "un*frig*ging", id "un-frig-ging": the intraword literal rule (slug.go ~295-299) is applied to `*` and `~`; only `_` is pinned, and the spec does not say whether a balanced intraword `*` pair drops.
- `## `*a*` and *b*` -> title "*a* and b", id "a-and-b": a code span keeps inner emphasis markers while the outer pair drops; no test mixes code spans with emphasis.
- `## <https://example.org/a_b>` -> title "https://example.org/a_b", id "https-example-org-a-b": the autolink branch in `inlinePieces`/`autolink` is unpinned, including the `_` inside the URL.
- `## [](http://example.org/x)` -> empty label: title "", id "section", outline keeps an entry with an empty title; no test covers an empty label.
- `## *Notes* ##` -> title "Notes", id "notes": the closing-sequence strip in `atxHeading` runs before reduction, so the `*` pair is seen without the closer; unpinned.
