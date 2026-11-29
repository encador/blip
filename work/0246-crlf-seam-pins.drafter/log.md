---
status: done
---
## State
Base: 1c149b92562dbc99837c61debc4f9af30d347dfa
Done: the three CRLF seam guards written into internal/read/extract_test.go beside TestExtractMarkdownCRLFCloser; every fixture measured through read.Extract on this tree (both content types); all three green as measured; project gate fully green (build, vet, gofmt empty, all packages ok)
Blocked: -
## Work
- read: work/0246-crlf-seam-pins.drafter/job.md
- read: work/0245-crlf-fix-review.reviewer/log.md
- read: work/0243-splitter-review-pins.drafter/log.md
- read: internal/read/extract_test.go (7100-7366: TestExtractMarkdownCRLFCloser and the task-3 block; pageResult, checkBodyVerbatim, contentTypedSectionView helpers; 7366-7420 after edit)
- read: internal/read/slug.go (90-350: splitSections, splitFenceStart, splitFenceEnds, headingCandidate, trimBlankLines, atxHeading)
- read: internal/read/extract.go (Extract/ExtractView signatures, markdownSniff)
- read: internal/read/model.go (Document fields)
- read: /tmp/0246/extract_test.go.orig (pristine copy of the test file, taken before the probe and diffed after)
- changed: internal/read/extract_test.go - added one block after TestExtractMarkdownCRLFCloser (+133 lines, nothing else touched, verified by diff against the pristine copy): three fixtures as consts + three tests, each assertion transcribed from its case line
- changed: /tmp/0246/extract_test.go.orig - pristine copy taken before the probe; the probe was removed from the file afterwards
- ran: probe test TestProbe0246 (appended temporarily to extract_test.go, removed) -> the measurements below
- ran: go test ./internal/read -run 'TestExtractMarkdownCRLFOpenLFClose|TestExtractMarkdownCRLFSpacedCloser|TestExtractMarkdownCRLFCloserTextTail|TestExtractMarkdownCRLFCloser' -v -count=1 -> all PASS (each new test and its two content-type subtests; the existing CRLF pin PASSes too, both content types)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> gofmt empty, vet clean, all packages ok (cli, config, egress, instance, read, runtime, search, state)
## Measurements (real pipeline, read.Extract + ExtractView, this tree)
- guard 1 (45-rune body, CRLF opener + LF closer), text/markdown AND text/plain (sniff passes: 2 headings + a fence): outline [top 2 Top 28, after 2 After 15], truncated false, chars 46. `--section top` -> the one {top 2 Top 28} entry, chunk 28 runes verbatim; `--section after` -> {after 2 After 15}, chunk 15 runes verbatim; `--section hidden` and `--section still-hidden` -> no_section. Content not verbatim (46 runes vs 45): the chunks are rejoined blank-line separated, so content is not pinned.
- guard 2 (44-rune body, three spaces then CR on the closer), both content types: outline [top 2 Top 33, after 2 After 9], chars 45, truncated false, no `hidden` entry; `hidden` -> no_section. Content not verbatim (45 vs 44), not pinned.
- guard 3 (65-rune body, "``` x\r" mid-tail), both content types: outline [top 2 Top 54, after 2 After 9], chars 66, truncated false, neither `hidden` nor `still-hidden` an entry; both -> no_section. Content not verbatim (66 vs 65), not pinned.
- Selectability was measured for all three guards (top and after resolve on both content types; hidden/still-hidden give no_section) but is pinned only in guard 1, because only its case line states it.
- Chunk sizes are pinned in all three guards: measured identically on the markdown and text/plain paths, and unchanged across repeated runs.
## Notes
- The two cases the job excludes stay excluded: the lone-CR-at-EOF fixture (no discrimination pre/post fix) and the capBlocks interplay (pre-existing M4 cascade, outside this task), both recorded in work/0245-crlf-fix-review.reviewer/log.md.
- No implementation file touched; no git command run.
