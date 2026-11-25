---
status: done
---
## State
Range: ea983e3..26c27ea
Blocked: -
Verdict: frozen cases in internal/read/extract_test.go are satisfied by static trace (not run). Boundary untouched: the diff touches only rank.go and extract_test.go; extract.go (stripLinkTargets, plainBody) has no hunk. Finding 1 is in scope ("keeping ... code") and not pinned by the frozen cases. Note: the frozen TestExtractForParenDestinationStripped passes under first-')' too, because html-to-markdown percent-encodes ( ) [ ] in every rendered href (converter/url.go:8-13, applied via defaultAssembleAbsoluteURL, called from render_link.go renderLink), so it does not pin the balanced-paren rule.
## Work
- read: /tmp/0078/diff.patch
- read: work/0079-review-t0078.review/job.md
- read: internal/read/rank.go
- read: internal/read/extract.go
- read: internal/read/slug.go
- read: internal/read/extract_test.go (lines 1290-1981 in full; test-name grep of the whole file)
- read: /home/pi.guest/go/pkg/mod/github.com/!johannes!kaufmann/html-to-markdown/v2@v2.5.2/plugin/commonmark/render_link.go
- read: .../html-to-markdown/v2@v2.5.2/plugin/commonmark/render_code.go
- read: .../html-to-markdown/v2@v2.5.2/converter/url.go
- read: .../html-to-markdown/v2@v2.5.2/internal/textutils/codefence.go
- read: .../html-to-markdown/v2@v2.5.2/internal/escape/util.go
- grep: .../html-to-markdown/v2@v2.5.2/internal/escape (bracket escaping; no text-bracket escape found)
## Findings
- internal/read/rank.go:247 - rankingText strips "](...)" in inline code spans outside fences: `handlers[i](request)` loses "(request)" from the ranking tokens, because only fences are exempt. html2md emits inline code raw (render_code.go renderInlineCode), so a query for "request" misses a passage whose only occurrence is inline code, against the job's "keeping ... code".
- internal/read/rank.go:139 - splitParagraphs toggles fences on any ``` or ~~~ line, not by run length, while rankingText (rank.go:238) is length-aware. html2md wraps a ``` line in a ```` block (codefence.go CalculateCodeFence), so a ```` block with an inner ``` line and a blank line splits mid-fence: passage 2 = "y := handlers[i](request)\n```\n````", rankingText strips line 1 to "y := handlers[i" and reads the ``` as an opener, so "request" never scores (frozen TestExtractForCodeTextScores pins fenced code as scoring).
## Uncovered
- Linked image "[![alt text](img.png)](https://a.io/zebra)" in a section: query "alt" matches that section; "zebra" and "img" return no_match (two-level brackets; frozen link cases are single-level).
- Heading carrying a link, "## [Docs](https://a.io/zebra)" over a body paragraph: query "zebra" returns no_match; query "docs" returns section id "docs" (heading line is part of passage text).
- Paragraph "[x](https://a.io/a(b(c)d)e) zebra": query "zebra" matches; query "https" returns no_match (nested balanced destination with prose after it on the same line; frozen has one nesting level).
- Link label broken across a line inside a paragraph, "[multi" newline "line](https://a.io/zebra)": query "multi" matches; query "zebra" returns no_match (rankingText is per-line, so the destination on the second line must still be stripped).
