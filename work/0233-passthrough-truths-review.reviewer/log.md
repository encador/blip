---
status: done
---
## State
Range: 739ffc2d9d5886603ef41e37e238bb71cd95760c..e84e93b487000bfd483b4e1c4dfa99e0fa632165
Blocked: DESIGN §7, the runner log and the drafter log were not opened: the reviewer boundary excludes them, though the job's Read list names them. Judged from the job's Why paragraph, the frozen tests and the patch's own comments. atxHeading and splitSections (defined outside extract.go) were not read, so sniff-to-outline effects are not measured.
## Work
- read: /tmp/0233/diff.patch
- read: internal/read/extract.go
- read: internal/read/extract_test.go (passthrough and content-type pins, lines ~3426-3900, ~4020-4080, ~4270-4750; grep for charset, x-plain, TEXT/PLAIN, comma-list literals)
- read: work/0233-passthrough-truths-review.reviewer/job.md
## Findings
- internal/read/extract.go:270 and :320 - declaredMediaType cuts at the first ';' before the token check, so "text/plain; charset=utf-8, text/html" classifies as text/plain: it goes verbatim, raw HTML is emitted as content with outline []. The same list without the parameter ("text/plain, text/html") takes the HTML pipeline (frozen case 8). Breaks "a Content-Type that is not exactly one type/subtype token (comma lists) is unrecognized and keeps the HTML pipeline" (job Why). "image/png; x, text/html" is refused as unsupported instead of HTML.
- internal/read/extract.go:401 and fenceLine (~line 411) - the fence test accepts any line-start run of three backticks, including "```npm install``` installs it.", which CommonMark does not open as a fence (info string of a backtick fence may hold no backtick). A text/plain body "# Setup" plus that line passes the sniff and is split into sections. Contract reading: "fence" as a CommonMark fenced block; DESIGN §7 not read, so this rests on that reading.
## Uncovered
- text/plain; charset="windows-1252" with body "Caf\xe9 notes\n" -> content "Café notes\n": the quoted label is stripped in declaredCharset (extract.go ~671). Rule: declared label honoured. No test pins a quoted passthrough label.
- "TEXT/PLAIN; charset=utf-8" and "text/x-plain; charset=utf-8" with body "# A\n\nprose\n\n# B\n\nprose\n" -> outline holds A and B at level 1, content verbatim. Rule: the sniff covers text/plain and text/x-plain, media type case-folded. Tests use text/plain for the sniff; text/x-plain never appears.
- text/plain; charset=utf-8 with body "\xEF\xBB\xBF \n" -> CodeEmpty. Rule: the BOM is stripped before the empty check (decodePassthrough runs before TrimSpace in buildPassthrough). Tests cover only the "" body.
- text/plain; charset=utf-8, text/html with the simplePage fixture -> HTML pipeline: title "Sample Page", lang "en", outline service and usage. Rule: a comma-list Content-Type is unrecognized (job Why). Pins the finding above.
- text/plain body "```\n# not a heading\n```\n\ntail prose\n" -> expected outline [] and content verbatim. Rule: the sniff needs at least one ATX heading, and a '#' line inside a fence is not one (frozen case 1 treats fenced headings as atomic). markdownSniff (extract.go ~396-398) counts the fenced line, so the body rides the markdown branch; any content difference depends on splitSections, not read.
