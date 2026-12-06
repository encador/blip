---
status: done
---
## State
Base: 2c522f8435f0e5acda269b9fa49755476a5ffb24
Done: All four named red pins green, both named green controls still green, original frozen fence pins and CLI fence query pin green, full gate clean (build, vet, gofmt, test exit 0).
Blocked: -
## Work
- read: work/0320-fix-fence-edge-trimming.writer/job.md - the frozen task.
- read: internal/read/extract.go - markdownSniff, fenceIndent/fenceOpen/fenceClose, fence consumers.
- read: internal/read/slug.go - splitSections, trimBlankLines, capBlocks, hasFence, splitHeadingLine.
- read: internal/read/rank.go - firstLine, packParagraphs, splitParagraphs, rankingText, capCutOne.
- read: internal/read/extract_test.go (named regions 3180-3290, 3380-3500, 7540-7675, 7860-8212) - the four red pins, the two green controls, and the pre-existing cap/hard-break and CRLF pins that bound the trimming choice.
- changed: internal/read/extract.go - markdownSniff strips exactly one trailing CR from fenceIndent's text for the ATX test only (fenceOpen/fenceClose and the body still see the original line); added blockText, the one block-edge trim rule (prose: TrimSpace as before; raw block: only trailing newlines drop), and doc updates naming the CR-aside and the raw-block rule.
- changed: internal/read/slug.go - capBlocks joins lines raw and defers edge trimming to blockText; a block becomes raw on fenceOpen, or when fenceOpen(strings.TrimSpace(line)) succeeds on a line the raw text did not classify as a fence (an indented marker), so hasFence keeps reading the literal indentation. No new open/close logic: the same fenceOpen/fenceClose decide.
- changed: internal/read/rank.go - firstLine trims only the heading line and leaves the body as written (a would-be closer's two CRs survive); splitParagraphs uses the same raw/edge-trim rule via blockText and marks a block raw when trimming would create a fence the raw line never opened. Pipe rows still emit trimmed, prose blocks still edge-trim, so packing/cap/rank output for ordinary prose is unchanged.
- ran: go test ./internal/read/ -run 'TestExtractRawLineFence' -count=1 -> before: FAIL CRLFPlainSniff (outline [] want section,b), CRLFCloserFor (content lost the two trailing CRs), IndentedProseCap (indent kept, tail-cut marker added), IndentedProseFor (indent kept); after: PASS all 9 (MarkdownViews, PlainSniff, IndentedMarkerCap, CRLFPlainSniff, CRLFCloserFor, IndentedProseCap, IndentedProseFor, IndentedCloserInside, IndentedFenceCap).
- ran: go test ./internal/read/ -run 'TestExtractSectionViewLineAndParagraphCut|TestExtractLinesCutAndFenceDropped' -count=1 -> first attempt FAILed on both (per-line trimming ate hard-break trailing spaces and shrank the 137-rune cut to 133); fixed by trimming only block edges for prose; rerun PASS.
- ran: go test ./internal/cli/ -run 'TestReadForRawLineFenceQueries' -count=1 -> PASS.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> GATE_EXIT=0; no gofmt output; all packages ok (cli, config, egress, instance, read, runtime, search, state).
- ran: source audit grep -rn 'func fenceOpen|func fenceClose|func fenceIndent' internal/read/ -> one definition each, all in extract.go; no new parser or recognition path added, only blockText and two call sites of the existing fenceOpen.
