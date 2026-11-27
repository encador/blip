---
status: done
---
## State
Range: 8cb74df..1b9dba8
Blocked: -
## Work
- read: work/0052-review-t0051.review/job.md
- read: /tmp/0051/diff.patch
- read: internal/read/extract_test.go
- read: internal/read/fetch_test.go
- read: internal/egress/egress_test.go
## Findings
- internal/read/slug.go:32-36 - id() dedupe collides: headings "Service", "Service 2", "Service" yield service, service-2, service-2; outline ids are not unique within the run (contradicts the -2 duplicate-suffix rule and TestExtractDuplicateHeadingIDs' intent).
- internal/read/extract.go:49-52 and 54-57 - ParseDocument and articleMarkdown errors return `empty` before the body and script checks, so a non-whitespace page, or a page with a script src, that fails extraction reports empty and never needs_js (contradicts "empty only for a whitespace-only body" and the needs_js rule; TestExtractNeedsJS passes only because readability succeeds on it).
- internal/read/slug.go:168-171 - assemble kept==0 branch: when preamble plus first section exceed the cap and more sections follow, it returns the first section with no marker, silently dropping sections 2..n while Truncated=true (contradicts "the marker kept outside the cap"; the test rationale "nothing was droppable, so no marker" covers only the one-section page).
- internal/read/slug.go:103-109 - DOM title replacement is all-or-nothing on count equality; one heading the markdown scan misses (an h2 inside a blockquote becomes "> ## x") makes every section fall back to its markdown line (contradicts "section titles from the DOM heading text"; no frozen test pins a count mismatch).
- internal/read/extract.go:47 and 49 - readability's base URL is rawURL (the named URL, pre-redirect, may carry userinfo), not fr.FinalURL; relative hrefs resolve to the wrong page and, with userinfo, carry user:pw into markdown links. Conditional on readability resolving hrefs against this base, which I could not verify.
- internal/read/slug.go:52 and 65-68 - isLetter/isDigit treat caseless non-ASCII letters (CJK, Arabic, Hebrew) and non-ASCII digits as separators, so "日本語" slugs to "section"; the stdlib unicode.IsLetter/IsDigit exist (dependency rule: stdlib first).
- internal/read/slug.go:145 - atxHeading TrimRight(text, "#") strips a trailing "#" with no preceding space: fallback title "## C#" becomes "C" (slug "c", colliding with a real "C"); CommonMark requires a space before a closing sequence.
## Uncovered
- Headingless page, markdown body 30,000 chars, maxChars 0: assemble (slug.go:159-174, kept == len(sections) == 0 branch) returns the whole body with no marker; Chars exceeds the cap, Truncated=true, and the reader is not told. No test.
- Page with UTF-8 body, Content-Type "text/html" with no charset, no meta charset, containing "Zürich": decodeBody hands it to charset.NewReader with no declared encoding; content must keep "Zürich". All charset tests declare a charset.
- `<meta property="article:published_time" content="">` present but empty: readPageMeta sets published to "" (not null) and blocks a later non-empty tag (the m.published == nil guard). Only absent metadata is tested.
- Article of about 300 chars prose with ten links whose hrefs are about 60 chars, plus a `<script src>`: markdown exceeds 500 with URLs and heading marks counted (extract.go:63, plainBody), so no needs_js; the plainBody comment says marks and blank lines are collapsed, the code does not.
- Redirected page: named URL http://a/x redirects to http://b/y (FinalURL differs), body has `<a href="/z">`: the link resolves against http://a (extract.go:47), not FinalURL. No test extracts with FinalURL differing from the named URL.
