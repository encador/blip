---
status: done
---
## State
Base: 98bab49d5e4a05c564df64012fb0a0a71843fa87
Done: both `before` Chars pins corrected 109 -> 162 with the new chunk boundary stated in the two fixture measured-table comments; re-measured through read.Extract (162 on case 1 and both case-2 subtests), whole project gate green (exit 0).
Blocked: -
## Work
- read: work/0241-fence-chars-pin.drafter/job.md, work/0241-fence-chars-pin.drafter/log.md, work/0240-splitter-truths-impl.writer/log.md, work/0238-splitter-truths.runner/log.md, internal/read/extract_test.go (the two four-backtick tests and their fixtures), internal/read/slug.go (confirmed the 0240 fix is in the tree: splitFenceStart, headingCandidate, trimBlankLines, per-base idSink)
- changed: internal/read/extract_test.go - `want` table of TestExtractFenceFourBacktickHTMLNoFakeEntry, `{ID: "before", ..., Chars: 109}` -> `Chars: 162` (old pin -> new pin; no other field touched)
- changed: internal/read/extract_test.go - `want` table of TestExtractFenceFourBacktickMarkdownNoFakeEntry, same `Chars: 109` -> `Chars: 162`; that one table serves both subtests (text/markdown, text/plain), so the job's "both subtests" is this single literal - no third literal exists, `grep -n 'Chars: 109'` now finds none
- changed: internal/read/extract_test.go - fencePage comment: the pre-fix table [before 109, fake 51, after 92] kept as the red record, plus the boundary now stated (block joins `before`: 109 + 2 separator + 51 = 162, after still 92, content still 257 runes)
- changed: internal/read/extract_test.go - fenceFourMarkdownBody comment: same boundary statement (before 162 = 109 + 2 + 51, after 92, body 257 runes)
- ran: go test ./internal/read/ -run 'TestExtractFenceFourBacktick' -count=1 -v before the edit -> measured `outline[0] is {ID:before Level:2 Title:Before Chars:162}` in all three case lines, want 109; the single stale pin, matches the job
- ran: go test ./internal/read/ -run 'TestExtractFenceFourBacktick' -count=1 -v after the edit -> PASS case 1, PASS both case-2 subtests, 0.003s; the later assertions (no fake entry, intact 4-backtick block, 2 delimiter lines, after 92, checkBodyVerbatim, empty title/lang, echoed content_type) all execute and hold, so no other assertion moved
- ran: python3 arithmetic /tmp/0241 -> len(fenceFourMarkdownBody) = 257, 109+2+51 = 162, 162+2+92+1 = 257: the comment's numbers check out, and checkBodyVerbatim passing ties 257 to the pipeline's own output
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> gate-exit=0, gofmt no hits, vet clean, 8 packages ok, no FAIL (read 0.276s, instance 14.114s is the slow one)
- note: contract values unchanged - fake-entry absence, intact block, `after` 92, verbatim body and content_type pins stand exactly as frozen; only the stale `before` boundary literal moved, which was a pre-fix measurement (109 = the split at the fake entry), not a contract number
