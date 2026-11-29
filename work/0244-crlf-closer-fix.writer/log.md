---
status: done
---
## State
Base: b0ae326ceb1b2f510412e21791924f700e7b759f
Done: splitFenceEnds' closer tail now admits a trailing CR; TestExtractMarkdownCRLFCloser passes on both content types, no other pin moved, project gate fully green (build, vet, gofmt -l empty, all packages ok). Fixed CRLF outline measured live and noted below.
Blocked: -
## Work
- read: work/0244-crlf-closer-fix.writer/job.md
- read: work/0243-splitter-review-pins.drafter/log.md (the frozen measurements, the red case's deliberate restraint: chunk sizes unpinned)
- read: internal/read/slug.go (full: splitSections, splitFenceStart/Ends, headingCandidate, atxHeading, cap* fence helpers)
- read: internal/read/extract.go (buildPassthrough, markdownMediaType/plainMediaType, markdownSniff, decodeBody, decodePassthrough)
- read: internal/read/extract_test.go 7120-7260 (TestExtractDuplicateHeadingFarmIDs tail, the task-3 block, crlfFenceBody, TestExtractMarkdownCRLFCloser); grep of the whole test tree for `\r\n` -> only the new fixture plus fetch_test's HTTP framing and pngBody, so no existing pin is a CRLF body
- changed: internal/read/slug.go - splitFenceEnds' tail test `strings.Trim(rest[n:], " \t")` -> `strings.Trim(rest[n:], " \t\r")`, plus the doc comment's CR paragraph; the closer's CR is its line ending, not content, so the fence closes and the headings after it survive
- ran: go run . --help / read --help -> the CLI's read flags (--outline, --section, --max-chars, --allow-private), used for the live measurement
- ran: go test ./internal/read -run TestExtractMarkdownCRLFCloser -count=1 -> FAIL before the fix: both subtests, `outline [{top 2 Top 65}]`, as the frozen pin expects
- ran: go test ./internal/read -run TestExtractMarkdownCRLFCloser -v -count=1 -> PASS, both `text/markdown; charset=utf-8` and `text/plain; charset=utf-8`
- ran: python3 -m http.server 8123 over /tmp/0244-crlf-closer-fix.writer (the 66-rune CRLF fixture as crlf.md/crlf.txt, plus two seam probes) -> the fixture served as text/markdown and text/plain
- ran: blip read --allow-private --outline http://127.0.0.1:8123/crlf.md and .../crlf.txt -> identical outline, the fixed measurement below
- ran: blip read --allow-private http://127.0.0.1:8123/crlf.md -> content/outline below (chars 67, truncated false)
- ran: blip read --allow-private --section top http://127.0.0.1:8123/crlf.md, --section after .../crlf.txt -> one section each, ids top/after, both selectable
- ran: go build ./... && go vet ./... && echo gofmt -l . && go test ./... -count=1 -> build ok, vet silent, gofmt -l empty, ok cli/config/egress/instance/read/runtime/search/state, internal/read 0.270s
- ran: pkill -f "http.server 8123" -> server stopped; scratch left in /tmp/0244-crlf-closer-fix.writer
## The fix
- The seam was exactly one predicate: `strings.Trim(rest[n:], " \t")`. In a CRLF body the raw line is "```\r", so after the three-backtick run the tail is "\r", not empty, splitFenceEnds said false, and `fenceRun` stayed > 0 to the end of the body: no later line could be a heading. Admitting \r to the tail's whitespace set closes the fence. Trailing text still keeps the fence open (the trim is still a full-string test: "```x\r" and "```x" both stay open), a shorter run is still content, and the indent rule is untouched.
- One side effect, measured, not a defect: the closer's \r survives into the top chunk (trimBlankLines keeps content lines verbatim), so joining chunks puts "```\r" + "\n\n" at the boundary and the content carries one extra newline - 67 runes for a 66-rune body. The pin does not assert content or chunk sizes here (job: chunk sizes deliberately unpinned), and no other fixture in the tree is CRLF, so nothing else moves.
## Fixed CRLF outline (measured live through the real pipeline, crlfFenceBody)
- text/markdown AND text/plain (the sniff passes both): outline [{top,2,Top,46},{after,2,After,18}]; body 66 runes, content 67 runes, truncated false; content `## Top\r\n\r\nprose\r\n\r\n```\r\n## hidden inside\r\n```\r\n\n## After\r\n\r\nprose\r\n`.
- section chars are the chunk plus joinParts' terminating newline: top chunk "## Top…\r\n## hidden inside\r\n```\r" = 45 runes -> 46; after chunk "## After\r\n\r\nprose\r" = 17 -> 18. "## hidden inside" has no outline entry in either content type.
- --section top -> [top 2 Top 46], content `## Top…```\r\n`; --section after -> [after 2 After 18], content `## After\r\n\r\nprose\r\n`. Both selectable, which is what the pin's second half asserts.
## The other two seams (measured, not changed)
- splitFenceStart tolerates a trailing CR: probe body with a CRLF opener ```` ```\r ```` and an LF closer -> outline [{a,2,A,32},{b,2,B,10}], "## hidden" absent. If the opener were refused, that line would be a heading; it is not. The info string is "\r", which carries no backtick, so the same `!strings.ContainsRune(rest[n:], '`')` test decides it either way - as the job's runner measured.
- headingCandidate tolerates a trailing CR: the CRLF fixture's `## Top\r` was already a heading before the fix (the red outline `[{top 2 Top 65}]` proves it), and `## After\r` becomes one after it; a fence-free CRLF probe (heads.md, `## A\r` / `## B\r`) measures [{a,2,A,10},{b,2,B,10}]. Both go through `atxHeading(strings.TrimSpace(line))`, and TrimSpace eats the \r, so both seams are clean and left alone.
- No change was needed outside slug.go, and no pin moved: the CRLF test's two subtests are the only red/green transition, and the five task-3 guards plus the rest of the suite ran green in the same gate run.
