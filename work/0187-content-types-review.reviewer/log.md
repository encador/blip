---
status: done
---
## State
Range: cdcaf38d81b33c281049ed6bd32ec12683600e26..9e1f8c2fbbce1f5d1155240af6d1345e27527e5e
Blocked: -
## Work
- read: /tmp/0187/diff.patch
- read: work/0187-content-types-review.reviewer/job.md
- read: work/0187-content-types-review.reviewer/log.md (opened working stub, filled at end)
- read: internal/read/extract.go (full)
- read: internal/read/slug.go (full)
- read: internal/read/model.go (full)
- read: internal/read/extract_test.go (lines 1-40 helpers; 3327-3850 content-type cases)
- read: internal/read/views.go (ExtractView dispatch, outlinePayload)
- read: internal/read/rank.go (firstLine, lines 105-117)
- read: internal/cli/read.go (readExitCode and exit consts, via grep context)
- read: DESIGN.md (lines 15-21, 127-133, 240-285, 378-381, 730-732)
- read: go.mod (x/net version pin: v0.63.0)
- read: ~/go/pkg/mod/golang.org/x/net@v0.63.0/html/charset/charset.go (lines 52-76, DetermineEncoding)
- grep (locating definitions only): internal/ for Outline / json.Marshal / firstLine / ExtractView
## Findings
- internal/read/extract.go buildPassthrough (non-markdown branch) - `ex := &extraction{meta: pageInfo{}, links: []Link{}}` never sets outline, and document() copies it as `Outline: ex.outline`; a nil slice marshals as `"outline": null` (model.go Outline has no omitempty), where the HTML path always yields `[]` (sectionModel makes a non-nil slice). Breaks document()'s contract that the outline is an always-present, empty-by-default list (DESIGN §7 document model). Test case 1/4 check only len(), so the null shape is unpinned.
- internal/read/slug.go capCascade default branch - `cut, ... , _ := capCutOne(prefix, ...)` discards ok; when the prefix's first line is an ATX-looking "# ..." line longer than --max-chars (reachable via text/plain), capCutOne returns ok=false with zero counts, so content is "", truncated is false, chars 0: the body is dropped with no marker. Breaks "the marker counts what was omitted" and "the truncation flag is the cascade's own outcome" (DESIGN §7 truncation markers; slug.go assemble doc).
- internal/read/slug.go capCutOne/join + capBlocks (cut path, reached by passthrough bodies and text/markdown sections alike) - not verbatim: join() rejoins heading and body with "\n\n", so "# TODO\nline a" is cut as "# TODO\n\nline a" (blank line inserted); blank-line runs collapse to one; each kept block loses its leading indentation (capBlocks TrimSpace). buildPassthrough's comment "as written but for its terminating newlines ... no line changes" holds only on the fit path. Also a text/plain line starting with "#" is treated as a heading (splitHeadingLine), against "heading-looking lines are not sections" (test case 1 comment; DESIGN §7 passthrough).
- internal/read/slug.go splitSections - fence toggle: any line prefixed "```" or "~~~" flips inFence. In a text/markdown body, "````md" / "```go" / "# not a heading" / "```" / "````" closes the outer fence at the inner "```go" line, so "# not a heading" becomes a section. Breaks the job's "headings outside fences only" and DESIGN §7 "fences atomic as ever". The HTML path shares this toggle (pre-existing), but raw markdown now reaches it directly; capBlocks' own comment names the weakness.
- internal/read/extract.go buildPassthrough via decodeBody - x/net v0.63.0 charset.DetermineEncoding (charset.go:52-76) prescans the first 1024 bytes for <meta charset> whenever the Content-Type has no charset parameter, for any type. A text/markdown or text/plain body without a charset parameter that quotes `<meta charset="iso-8859-1">` in its first KiB is transcoded from that charset, mangling UTF-8 (e.g. "Zürich"). Contract bearing: DESIGN §7 "charset-decoded" (job names decodeBody); decodeBody's doc says "the document's meta charset", an HTML-only concept. Judgement for the runner whether the contract meant HTML-style sniffing for non-HTML types.
- internal/read/extract.go buildPassthrough markdown branch - splitSections returns TrimSpace'd preamble (no-heading case: `strings.TrimSpace(markdown)`) and TrimSpace'd chunks, so a text/markdown body whose first line is indented (e.g. "    code") loses that indentation on the fit path, unlike the text/plain branch which only TrimRights "\n". Breaks "the body itself is emitted verbatim" (extract_test.go case 3) and DESIGN §7 "pass through verbatim". Low severity.
## Uncovered
- text/plain body whose first line is "# " followed by 300 runes, then one paragraph; Extract with maxChars 200. Expected: content is the cut prefix within the cap with truncated=true and a "… N chars omitted" marker. Actual per finding 2: content "", truncated false. No named test has a headed or over-long first line in a passthrough body.
- text/markdown body with an outer four-backtick fence holding a "```go" line, then a "# comment" line, then "```" and "````". Expected: outline lists only real headings, no "comment". Actual: "comment" becomes a section. Named tests use only three-backtick and tilde-free fences.
- text/plain body with no charset parameter, first line `<meta charset="iso-8859-1">`, then a UTF-8 line "Zürich ist eine Stadt." Extract. Expected: content byte-identical UTF-8. Actual per finding 5: transcoded mojibake. All passthrough fixtures are ASCII or declare charset=utf-8.
- application/json body (ASCII, no headings) through Extract, then json.Marshal of the Document. Expected: "outline":[] alongside "sections":[] and "links":[]. Actual per finding 1: "outline":null. Case 4 checks only content and lengths, not the marshalled shape; the same null appears under --outline on text/plain.
- Content-Type "  TEXT/Markdown ;charset=utf-8  " with "## Setup" and body text, read via --section setup. Expected: the setup section verbatim, outline populated with id "setup", content_type echoed as sent. Named tests use only lowercase "text/markdown; charset=utf-8" with no surrounding whitespace or uppercase, so the trim/lowercase/";"-split probes are unexercised.
