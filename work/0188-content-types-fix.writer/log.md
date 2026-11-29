---
status: done
---
## State
Base: a99be8d6ba7cbe249294471d3f61c5c438676d42
Done: all three pins green and the full gate green (`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`); only internal/read/extract.go, internal/read/slug.go and this log touched.
Blocked: -
## Work
- read: work/0188-content-types-fix.writer/job.md
- read: work/0188-content-types-fix.writer/log.md
- read: internal/read/extract.go (full)
- read: internal/read/slug.go (full)
- read: internal/read/extract_test.go (test index; the three pins 3865-4015; helpers markerRegion/markerMatch/checkCapBound/shortContent 2410-2480 and checkBodyVerbatim/plainHardBreakBody 3340-3400; the frozen cap cases 2480-2740 and 3027-3287, to know what the default branch already pins)
- read: work/0187-content-types-review.reviewer/log.md
- read: DESIGN.md (lines 240-310, the content-types block and the view-payload/absolute-cap block)
- read: internal/read/views.go (lines 150-260 - beyond `## Read`: to confirm every capCascade call site, i.e. that the items path is the headed section/passage path and `--section`/`--for` pass prefix "")
- read: internal/read/rank.go (lines 110-116, firstLine - beyond `## Read`: splitHeadingLine's helper, to know what the heading guard actually sees)
- changed: internal/read/extract.go - buildPassthrough's non-markdown default branch sets `ex.outline = []Section{}`, so a text/plain or application/json passthrough marshals `outline` as `[]` and never `null` (pin F3); comment states the contract.
- changed: internal/read/slug.go - `capCutOne` now takes a `headed bool`: only the section-item path (`capCascade`'s `items[0]` cut, i.e. a section chunk or `--for` passage) splits off the heading line and privileges it, while the default branch (the headingless preamble / headingless body, which for a passthrough body is the whole content) cuts paragraphs, then lines, then runes with no line privileged. The default branch discards `ok`, which is now always true because the rune level always fits; its doc comment records why.
- fix per pin F1 (`TestExtractContentTypePlainHashLineOverCap`): without the heading guard the `# PLAINHASHPREFIX …` line is paragraph content, so the 40-char cut descends to the rune level and keeps its first 39 runes (trailing space trimmed) instead of dropping the item whole: content non-empty, `truncated:true`, tail marker `… 279 chars omitted` plus the dropped second paragraph `… 1 paragraphs omitted (23 chars)`.
- fix per pin F2 (`TestExtractContentTypePlainHashSingleNewlineCap`): with no heading split the three single-newline lines are one `capBlocks` block, so the line cut keeps `# plain heading line\nsecond plain line` adjacent - no inserted blank line - and counts the omitted third line as `… 17 chars omitted` (16 runes plus the newline the cut removed).
- fix per pin F3 (`TestExtractContentTypeOutlineAlwaysArray`): the non-nil empty outline makes `json.Marshal` emit `"outline":[]` for the application/json default view, the text/plain default view and the text/plain `--outline` view.
- ran: `go test ./internal/read/ -run 'TestExtractContentTypePlainHashLineOverCap|TestExtractContentTypePlainHashSingleNewlineCap|TestExtractContentTypeOutlineAlwaysArray' -count=1` before the change -> FAIL: F1 "content is empty: a plain body's \"# \" line is data, so nothing may vanish"; F2 "content line 2 is \"\", want the body's own line \"second plain line\""; F3 three subtests "outline marshals as null" (`"outline":null`).
- ran: `go test ./internal/read/ -run '…the same three…' -count=1 -v` after the change -> PASS, all three (F3's json_default, plain_default, plain_outline_view subtests included).
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> green: gofmt printed nothing, vet silent, every package ok (cli, config, egress, instance, read, runtime, search, state), so every frozen cap case - the heading-line-alone drop, the headingless paragraph/line/rune cuts, the fence-atomic cases and the exactly-at-cap cases - still passes with the guard removed from the preamble path.
