---
status: done
---
## State
Range: 3240a54..5eef62f
Blocked: -
Not read: DECISIONS.md 2026-11-25 (the reviewer protocol excludes it, though the job lists it). Rune-length and BM25 conformance to that entry is unverified; the code uses standard k1=1.2, b=0.75 and runeCount lengths.
Verdict: the frozen cases are consistent with the code on reading (chunking, the tie, the cap, section matching traced by hand); nothing was executed. The task 1 views, the capItems body, Extract and assemble are untouched; truncationMarker's output is byte-identical. Boundary untouched.
## Work
- read: /tmp/0073/diff.patch
- read: internal/read/views.go
- read: internal/read/rank.go
- read: internal/read/extract.go
- read: internal/read/slug.go
- read: internal/read/extract_test.go
## Findings
- internal/read/rank.go:112 - splitParagraphs breaks at every blank line without tracking fences (splitSections in slug.go does); a fenced code block containing a blank line is cut into passages with an unbalanced fence, so a passage carries half a code block.
- internal/read/rank.go:40 - the preamble is appended whole and never chunked; a preamble over 900 runes becomes one passage above the cap that sections obey (sectionPassages).
- internal/read/views.go:146 - capItems weighs per-part runes, but content is joinParts (a 2-rune "\n\n" between parts plus a trailing "\n"); when the weights total maxChars the no-drop path returns truncated=false with content of maxChars+2(k-1)+1 runes (one 96-rune section at cap 96 gives 97 runes, truncated false). forPayload (views.go:198) has the same gap; assemble in slug.go measures the joined output, so the default view does not.
- internal/read/rank.go:81 - a section whose chunk is only its heading (e.g. "## Notes" directly followed by "### Sub") yields no passage, since the `cur != heading` check drops it; its title is never rankable and a query naming only it returns no_match.
- internal/read/rank.go:141 - tokenize runs over the passage's markdown source, so link destinations score: "[Docs](http://example.org/docs)" yields http, example, org. A query "example" can rank a passage whose only hit is in a URL. Whether DESIGN intends markup-free scoring is unverified (DESIGN not read).
## Uncovered
- `--section setup --section service --max-chars 50` (service chunk about 91 runes, setup about 86): service is kept whole as the first matched section, setup is dropped, content is the service chunk plus "1 sections omitted (...)", truncated true. No frozen case covers the first-item-exceeds rule for --section.
- `--section service --section service`: one section entry, its chunk emitted once, no duplicate. Frozen cases never repeat a value in a call that succeeds.
- `--for CONTAINERS` on forRankPage: the same single containers passage as the lowercase query. Frozen queries are lowercase only.
- `--section Docs` on a page whose heading is `## [Docs](https://example.org/docs)`: matches on the plain-text title "Docs", never the markdown source. Frozen title cases use plain headings.
- `--for "!!!"` (no term): no_match naming the query, not an empty success or a whole-document fallback. Frozen no_match uses a real word.
