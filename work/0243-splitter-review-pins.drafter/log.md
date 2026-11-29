---
status: done
---
## State
Base: 7a35459ac78e3f82c7d973e0426d94ee021ffa5e
Done: six pins written into internal/read/extract_test.go's task-3 block; every fixture measured through read.Extract on this tree; the gate run - build/vet/gofmt clean, only TestExtractMarkdownCRLFCloser red (both content types, hidden `after`)
Blocked: -
## Work
- read: work/0243-splitter-review-pins.drafter/job.md
- read: work/0242-splitter-truths-review.reviewer/job.md, work/0242-splitter-truths-review.reviewer/log.md
- read: work/0238-splitter-truths.runner/log.md
- read: internal/read/slug.go (full: splitSections, splitFenceStart/splitFenceEnds, headingCandidate, trimBlankLines, idSink)
- read: internal/read/extract.go (full: buildPassthrough, markdownSniff, decodeBody, sectionModel)
- read: internal/read/extract_test.go (1-40, 1355-1400, 1380-1440, 2484-2495, 3395-3415, 3570-3600, 4984-5160, 6880-7168)
- read: internal/read/views.go (1-120, 264-334; sectionPayload/matchSection for the "selectable" pin)
- changed: internal/read/extract_test.go - appended one block after TestExtractDuplicateHeadingFarmIDs: six fixtures + six tests (CRLF closer over text/markdown and text/plain; longer closer; indent edges; cross-base ids; tab-indented fence; headingless indented body), each assertion transcribed from its case line
- changed: /tmp/0243/extract_test.go.orig - pristine copy taken before the measurement probe; the file was restored from it after the probe
- ran: probe test TestProbe0243 (temporarily appended to extract_test.go, then removed) -> the per-fixture measurements below
- ran: go test ./internal/read -run '<the six>' -v -count=1 -> TestExtractMarkdownCRLFCloser FAIL (both subtests, outline [{top 2 Top 65}]), five guards PASS
- ran: go build ./... -> ok
- ran: go vet ./... -> ok
- ran: gofmt -l . -> empty
- ran: go test ./... -count=1 -> ok cli/config/egress/instance/runtime/search/state; FAIL internal/read on TestExtractMarkdownCRLFCloser alone (both subtests, both on the outline assertion; no other --- FAIL line)
## Measurements (real pipeline, read.Extract, this tree)
- case 1 crlf (66-rune body, closer "```\r"), text/markdown AND sniff-passing text/plain: outline [top 2 Top 65] only, content the 66-rune body verbatim, truncated false. `after` hidden - the intended red. The green chunk sizes are NOT pinned: they depend on how the fix treats the closer's CR and no green measurement exists; the pin asserts the ids/levels/titles [top, after] and --section selectability only.
- case 2 longer closer (52 runes): outline [top 2 Top 34, shown 2 Shown 15], no `hidden` entry, content 52 verbatim.
- case 3 indent edges (80 runes): outline [top 2 Top 62, shown 2 shown 15] (title the raw lowercase "shown", id "shown"), no `hidden`/`still-hidden`, content 80 verbatim.
- case 4 cross-base (37 runes): ids a 2 A 7, a-2 2 A 7, a-2-2 2 A-2 9, a-3 2 A 7 in document order, content 37 verbatim.
- case 5 tab fence (50 runes): outline [top 2 Top 19, real 2 Real 12, after 2 After 15]; content is 51 runes, not the body verbatim - the chunks are rejoined blank-line separated - so only the outline is pinned (noted in the case comment).
- case 6 headingless indent (30 runes): outline [], content the 30-rune body verbatim with the four-space first line, chars 30.
## Notes
- Every green case pins the full measured read.Section structs (id, level, title, chars); the red case pins only what its case line states (ids/levels/titles plus selectability), so nothing is invented ahead of the fix.
- No implementation file touched; no git command run.
