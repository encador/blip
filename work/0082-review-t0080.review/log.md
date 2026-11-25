---
status: done
---
## State
Range: b69082d..a9a3de3
Blocked: -
Verdict: frozen pins traced by reading, not run (no shell). Pins in the listed set trace as satisfied. Boundary untouched: the diff changes only rankingText, stripDestinations and the new codeSpanEnd; destinationEnd and fence tracking are behaviour-equivalent.
## Work
- read: /tmp/0080/diff.patch
- read: internal/read/rank.go
- read: internal/read/slug.go
- read: internal/read/extract_test.go (1476-1505, 1636-1705, 1790-2190)
- grep: go.mod (html2md version); internal/read/*.go (line numbers); internal/read/extract_test.go (test list)
- read (third-party, html-to-markdown v2.5.2): plugin/base/base.go (95-145), converter/escape.go, converter/register.go (150-180), plugin/commonmark/commonmark.go (140-230), internal/escape/elem_backslash.go, plugin/commonmark/render_code.go (1-66); grep: internal/textutils/codefence.go
## Findings
- internal/read/rank.go:336 - codeSpanEnd skips `\`` as an escape inside a span body. html2md writes inline code raw (render_code.go: no escaping), and CommonMark code spans take no escapes, so a body ending in an odd backslash never closes. "Press `\` then call `handlers[i](request)`." runs the first span to the next opening tick, "(request)" is stripped as a destination, and query "request" gets no_match. The cited mirror, slug.go:243 (inlinePieces close scan), has no escape skip, so the doc's "mirror" claim is false.
- internal/read/rank.go:258 - fenceStart reads any trimmed line starting with three or more backticks as a fence, so a code span at line start is misread. html2md renders `<code>```</code>` as "```` ``` ````" (render_code.go: fence = max run + 1). The line opens a fence that never closes in that passage, so stripDestinations skips it and every later line: "<code>```</code> opens a block; read <a href=".../zebra">docs</a>." leaves "zebra" scoring. splitSections (slug.go) and splitParagraphs use the same prefix toggle (pre-existing), so a section split can also miss headings after such a line.
## Uncovered
- Link whose label is a code span containing `](`: `<a href="https://a.io/zebra"><code>handlers[i](request)</code></a>` becomes "[`handlers[i](request)`](https://a.io/zebra)". Query "request" matches the section; query "zebra" gets no_match.
- Code span with a single backtick inside a double-run delimiter, then a link: `<code>a`b</code>` followed by `<a href=".../zebra">label</a>` gives "``a`b``" plus the link. The span stays verbatim, "label" scores, "zebra" gets no_match. No ranking pin covers a backtick-containing span.
- Four-backtick span holding a three-backtick run, mid-line, then a link: `Use <code>```</code> to open, then <a href=".../zebra">docs</a>` renders the span as "```` ``` ````". The span closes only on the four-run; "docs" scores, "zebra" gets no_match. Pins cover three-run fences only.
- Escaped backslash directly before a code span: "Path C:\ then <code>handlers[i](request)</code>" arrives as "C:\\ then `handlers[i](request)`" (html2md doubles text backslashes). The pair must not escape the opening tick; "request" matches.
- Heading carrying a code span with `](`: `<h2>Call <code>handlers[i](request)</code></h2>`. The heading line is part of the passage text; query "request" matches that section.
