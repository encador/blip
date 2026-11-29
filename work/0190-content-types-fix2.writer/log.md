---
status: done
---
## State
Base: 32912ec1a4024074991632628b1c7e3d5a2492f0
Done: all three pins green and the full gate green (build, vet, gofmt, test); only slug.go, views.go, rank.go changed, no commit. Amendment: the earlier `fill` branch was removed from `capCutOne`; the corrected pin now pins the uniform cascade. Gate re-run green.
Blocked: -
## Work
- read: work/0190-content-types-fix2.writer/job.md
- read: internal/read/slug.go (capCascade, capCutOne, capBlocks, joinParts, assemble)
- read: internal/read/views.go (assemble callers: sectionPayload, forPayload, capItems)
- read: internal/read/rank.go (passage, passageChunks, sectionPassages, packParagraphs)
- read: internal/read/extract_test.go (pins at 4033-4150; also 2560-2800, 3010-3300, 3865-3940 to check the frozen cap cases around them: headingless line cut, broken-line section cut, F1/F2, composition pin)
- read: internal/read/extract_test.go again after the amendment - the corrected `TestExtractContentTypePlainForHeadlessHashSingleNewlineCap` (now pins `# note\n\n… 91 chars omitted\n`, no rune cut into the second line) and its header comment naming the fill a per-view variant the cascade refuses
- read: work/0189-content-types-fix-review.reviewer/log.md (the finding, job's Read)
- not opened: DESIGN.md §7 (named in the job's Read, but the writer addendum bars DESIGN.md; the contract is judged from the sentences the job quotes and the pins' comments). The finding report was enough: it quoted the same rule.
- changed: internal/read/rank.go - `passage` gains `headed bool`; passageChunks leaves preamble passages headless (zero value) and marks every section passage headed.
- changed: internal/read/views.go - sectionPayload calls capCascade with firstHeaded=true; forPayload passes ranked[0].headed, the nature of the one item capCascade cuts within.
- changed: internal/read/slug.go - capCascade gains `firstHeaded bool` (assemble and sectionPayload pass true) and routes it to capCutOne's `headed`; capCutOne no longer takes a `fill` flag and has no next-line rune-fill branch - every item rides the one cascade, stopping at the last whole line boundary, rune-cutting only when not even one line fits; doc comments updated to state the uniform rule.
- ran: go test ./internal/read/ -run 'TestExtractContentTypePlainForHeadlessHashLineOverCap|TestExtractContentTypePlainForHeadlessHashSingleNewlineCap|TestExtractContentTypeMarkdownSectionHeadingOverCap' -count=1 -> before the fix: pins 1 and 2 FAIL (pin 1 content marker-only "… 1 passages omitted (99 chars)"; pin 2 content line 2 empty), pin 3 PASS. After the first fix (with fill): all three PASS. After the amendment (fill removed, corrected pin): pins 1 and 2 PASS, pin 3 PASS.
- ran: go test ./internal/read/ -run 'TestExtractContentTypePlainForHeadlessHashLineOverCap|TestExtractContentTypePlainForHeadlessHashSingleNewlineCap|TestExtractContentTypeMarkdownSectionHeadingOverCap|TestExtractContentTypePlainHashSingleNewlineCap' -count=1 -v -> all four PASS (the two corrected/contract pins, the composition pin, and F2, the default-view line-boundary pin the old fill could have broken).
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> exit 0; gofmt printed nothing; all packages ok (cli, config, egress, instance, read, runtime, search, state).

## Fix per pin
- Pin 1 `TestExtractContentTypePlainForHeadlessHashLineOverCap`: the `--for` top passage comes from `packParagraphs("", ex.preamble)` and is now reported `headed=false`, so `capCascade` case 2 cuts it with no heading privilege. Its 82-rune "# " first line no longer counts as a heading, so `capCutOne` rune-cuts it to the 40-char cap: content starts with the "# " line's leading bytes, `truncated:true`, the tail marker counts the omitted 60 runes (99-rune passage minus the kept 39), and the cut passage's empty parent entry is still reported (`r.parts` has one element, `ranked[0].parent` is the zero Section).
- Pin 2 `TestExtractContentTypePlainForHeadlessHashSingleNewlineCap`: same `headed=false` routing; with the fill removed the headless item stops at the last whole line boundary. After the line search keeps "# note" it emits the marker with capResult's blank-line separator: content "# note\n\n… 91 chars omitted\n" - the body's first line kept whole at its own newline, the whole 90-rune second line omitted, its 91-rune with-newline tail counted (97-rune body minus the 6-rune kept line), no partial second line, no blank line inserted into the body.
- Pin 3 `TestExtractContentTypeMarkdownSectionHeadingOverCap`: unchanged and still green - `--section` items are section chunks, `sectionPayload` passes firstHeaded=true, so the 61-rune heading line is still privileged and a section whose heading alone exceeds the cap still drops whole with the marker counting its 92-rune chunk.

## Amendment, recorded
My first round added a `fill` flag to `capCutOne` and passed it from `capCascade` case 2 so a headless ranked passage continued inside the next line at runes when the whole lines left room. That was measured against an earlier version of pin 2 which froze exactly that fill. The corrected pin now pins the uniform cascade - cut at the last whole line boundary, rune level only when not even one whole line fits - and its header comment names the fill a per-view cap variant the contract refuses. The fill and its branch are therefore gone: `capCutOne` takes only `headed`, and case 2 (the within-item cut) and case 3 (the prefix cut) run the identical line-then-rune search. F2, the default-view line-boundary pin, stays green unchanged, which the earlier fill only matched by keeping a separate no-fill path for the prefix cut; the amendment removes that split, so all views now share one rule.
