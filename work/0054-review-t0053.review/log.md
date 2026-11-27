---
status: done
---
## State
Range: 55ea942..4701043
Blocked: -
## Work
- read: work/0054-review-t0053.review/job.md
- read: /tmp/0053/diff.patch
- read: internal/read/extract.go
- read: internal/read/slug.go
- read: internal/read/extract_test.go
## Findings
- slug.go:146 (atxHeading return, hunk @@ -141,20 +128,55 @@) - title is now the raw markdown heading line, so inline link/emphasis syntax reaches Outline.Title and the slug: "## [Docs](https://example.org/docs)" gives Title "[Docs](https://example.org/docs)" and id "docs-https-example-org-docs"; the pre-patch headingTexts gave DOM text "Docs". No frozen test pins inline markup.
- slug.go:51 (slugify, hunk @@ -29,49 +32,40 @@) - unicode.IsLetter/IsDigit classes combining marks (Mn/Mc, e.g. Devanagari virama, Arabic harakat) as separators, so "नमस्ते" becomes "नमस-त"; contradicts the slugify comment at slug.go:43-46 ("letters, not separators").
- extract.go:254-257 (readPageMeta, hunk @@ -181,14 +249,17 @@) - meta content is TrimSpace'd before storing, so content " 2024-05-06 " is now "2024-05-06"; pre-patch stored it verbatim. Trimming goes beyond "empty values are absent" and breaks "No other behaviour may change".
## Uncovered
- Oversize preamble with one section: input = preamble text of ~25000 runes, then `<h2>Only</h2><p>short</p>`, maxChars 0. Action: Extract. Patch outcome (slug.go assemble, kept forced to 1 with kept >= len): Content is preamble plus the section whole, Truncated=true, no marker, Chars > 20000. Nothing is dropped yet the content is over the cap and flagged truncated; no test pins this shape (TestExtractSingleOversizeSection has no preamble).
- Link-heavy prose over the threshold with a script: input = a page with a script src and about 600 runes of prose spread over paragraphs, each containing an inline link. Action: Extract. Expected: success, not needs_js. The patch's plainBody (extract.go, hunk @@ -146,10 +171,53 @@) must not undercount this; no test covers the flip side of TestExtractNeedsJSPlainTextThreshold, and that test may pass via the readability-failure branch rather than the threshold.
- Image-only body, no script: input = `<article><img src="/a.png"></article>`. Action: Extract. Patch outcome: plainBody is 1 (the "!" survives), so the threshold is not hit; the empty check at extract.go (hunk @@ -68,7 +72,7 @@) reads raw markdown "![](http://example.org/a.png)", which is non-blank, so the page returns success with that markup as Content and no error. The prose measure and the empty check disagree; no test pins this.
- Escaped hash before a closing sequence: input heading `## C\# #`. Action: splitSections/atxHeading. Patch outcome (atxHeading, hunk @@ -141,20 +128,55 @@): the closing " #" is stripped, the escaped "\#" is kept and unescaped, so Title "C#" and id "c". No pinned test covers an escape adjacent to a closing sequence.
- Userinfo FinalURL with a relative href: input FinalURL "http://user:pw@example.org/dir/page", body containing `<a href="next">x</a>` in a paragraph long enough to pass. Action: Extract. Patch outcome (baseURL, hunk @@ -39,26 +39,30 @@): the content link resolves to "http://example.org/dir/next" with no credentials. No test pins the base, so a regression to rawURL would pass the suite.
