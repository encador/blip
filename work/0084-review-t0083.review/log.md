---
status: done
---
## State
Range: fd3ed3b..c3f1307
Blocked: -
Verdict: the frozen pins hold with the fenceStart change (traced, not run); fenceStart is the only grammar change in the patch, and splitParagraphs is untouched.
## Work
- read: work/0084-review-t0083.review/job.md
- read: /tmp/0083/diff.patch
- read: internal/read/rank.go
- read: internal/read/extract_test.go
## Findings
- internal/read/rank.go:138-139 - splitParagraphs toggles fence state on any ``` or ~~~ prefix, ignoring run length, so an inner ``` inside a ```` block closes it and the blank line after it splits the block (pre-existing, outside the named boundary). TestExtractForLongFenceWithBlankLineAtomic (extract_test.go:2003) passes only because its two small halves re-pack under passageRunes; at the cap the block splits and the sentinel passage carries an unbalanced closer.
- internal/read/rank.go:138 - the same toggle ignores the new fenceStart rule: a line-start span (the patch's target) still sets inFence, so the blank line after it stops being a paragraph boundary until the next ``` line, and packing merges paragraphs the ranking treats as prose (stripping itself is unaffected; pre-existing shape).
- internal/read/rank.go:269 - ~ runs are also rejected when a backtick follows; CommonMark's no-backtick rule covers backtick fences only, so a tilde-led line with a later backtick that CommonMark opens as a fence is now prose. The comment's CommonMark citation does not cover tildes; html2md reachability not established.
## Uncovered
- Span line, then a separate paragraph `<p>Read <a href="https://a.io/zebra">the docs</a> ...</p>` in the same section: query "zebra" -> no_match, query "docs" -> the section. Expected to pass; it pins stripping after the span line, which the frozen pin (extract_test.go:2140) exercises only on the same line.
- Language-tagged fence `<pre><code class="language-go">` with body `handlers[i](request)`, an inner blank line, then a sentinel line; query "request" -> the passage carries the call syntax verbatim, and a query for the sentinel returns the same passage with a balanced fence. Expected to pass; no frozen pin opens a fence with an info string, so the new ContainsRune check on a language-only info string is unguarded.
- Oversize four-tick block with an inner ``` and a blank line (the LongFenceWithBlankLine shape at the cap, as TestExtractForFenceNeverSplit does for ```); query the second-half sentinel -> one passage holding the whole block with balanced fences. Expected to fail under the current splitParagraphs (see finding 1); the case is in scope only as the fence-atomicity contract.
- Escaped literal ticks at line start: `<p>``` opens a fence, then read <a href="https://a.io/zebra">the docs</a></p>` (html2md writes \`\`\`) -> query "zebra" no_match, query "docs" matches. Expected to pass; fenceStart sees a leading backslash and does not open a fence, and no frozen pin starts a line that way.
- Percent-encoded parens: href "https://a.io/Foo_%28bar%29/zebra" -> query "zebra" no_match, query "label" matches. Expected to pass; this is the form html2md emits, while the frozen paren pin (TestExtractForParenDestinationStripped) uses raw parens it does not emit.
