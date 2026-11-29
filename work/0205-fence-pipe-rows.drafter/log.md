---
status: done
---
## State
Base: 96c73302d1b2b996bd2edce761c2204af63452ab
Done: TestExtractForPipeRowsInsideFence added to internal/read/extract_test.go, measured through the real pipeline, green; full gate green; no file outside the test file touched.
Blocked: -
## Work
- read: work/0205-fence-pipe-rows.drafter/job.md
- read: work/0205-fence-pipe-rows.drafter/log.md
- read: internal/read/rank.go (splitParagraphs, fenceStart, fenceEnds, passageChunks, packParagraphs)
- read: internal/read/extract_test.go (1-40, 1330-1390, 4960-5380: pageResult/forView/shortContent and the 0201/0202 block; 5368-5408 the temporary probe)
- read: internal/read/model.go (Document/Section), internal/read/views.go (ExtractView, sectionPayload, forPayload)
- read: internal/read/slug.go (capCascade, capResult.content, joinParts)
- read: work/0204-gfm-tables.reviewer/log.md (uncovered item: fenced block with pipe rows)
- changed: internal/read/extract_test.go - appended the 0205 block comment and TestExtractForPipeRowsInsideFence only; no existing test edited
- ran: go test ./internal/read -run TestExtractForPipeRowsInsideFence -count=1 -v -> probe measured CHARS=1058 SECTIONS=2, passage chars 954/101, content two passages (fence passage = heading + ``` + 12 pipe lines with a blank line after row 06 + ```, then heading + trailing paragraph), BACKTICKS=2, PASS
- ran: /tmp/0205/sim.go -> row-rule-first simulation on the measured fence body: 15 units, 2 passages of 883 and 103 runes, first passage ends on row 11 (no closing delimiter), second opens heading-then-pipe; confirms the 932-rune fence is sized to split without the fence rule
- ran: go test ./internal/read -run TestExtractForPipeRowsInsideFence -count=1 -v -> PASS (final assertions)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> clean; gofmt printed nothing; every package ok (cli 0.084s, config 0.005s, egress 0.007s, instance 14.119s, read 0.092s, runtime 0.052s, search 1.559s, state 0.002s)
- ran: find . -newermt '-90 minutes' -type f (not a git command) -> internal/read/extract.go 14:14:11 and rank.go 14:14:18 predate the job (created 14:19:20) and are the landed fix; the only file this run wrote is internal/read/extract_test.go (14:21:10)
## Measured fixture
- page: <title>Fence Sample Policy</title>, <h2>Pipe Rows In Code</h2>, one <pre><code> body of 12 pipe lines ("| widget row NN | the sentinelword note records day NN and the checks made |") with a blank line after row 06, then a 79-rune trailing paragraph carrying "sentinelword" too (the fence must match the query or --for would not return it)
- fence block 932 runes (over the 900-rune passage cap); --for query "sentinelword"; 1058 runes joined in 2 passages: 954 (heading + whole fence, both delimiter lines) and 101 (heading + trailing paragraph)
## Assertions pinned
- opening delimiter line immediately above row 01 and closing delimiter line immediately below row 12, exactly two ``` delimiter lines
- the blank line between rows 06 and 07 sits inside the block
- each of the 12 pipe lines appears once, whole; a fence-state line scan puts all 12 pipe lines inside the fence and none outside
- result's first line is not a pipe line; no "## Pipe Rows In Code\n\n|" (a passage opening its body on a row)
- len(Sections)==2, joined chars 1058, shorter passage 101, fence passage 954 and >900 (atomic); content closes with heading + trailing paragraph
## Notes
- green today, a regression pin not a red case; no stop condition met
