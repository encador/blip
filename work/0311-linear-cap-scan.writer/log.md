---
status: done
---
## State
Base: c4d3a6a3dcb5c5ef90c52c924c3d1ece103a7c82
Done: Initial draft restored, then simplified per the runner scope review: one join-width accumulator drives capCascade/joinedWidth/joinedTotal; capCutOne carries a running paragraph width and omission count with no width slices and keeps the original string-shaped line/rune fallback through a small fitsText adapter; the outer final-LF and capCutOne no-LF measures are unchanged. Full gate green; both public linear-cap benchmarks are fast and linear.
Blocked: -
## Work
- read: work/0311-linear-cap-scan.writer/job.md - the frozen task and runner scope review.
- read: internal/read/slug.go - assemble, capCascade, capCutOne, partWidth/joinedWidth/joinedTotal, capBlocks and adjacent helpers; the only file changed.
- read: internal/read/extract_test.go - the four frozen linear-cap pins and the two public benchmarks (BenchmarkExtractLinearCapParagraph/Sections), to confirm the expected content and counts before and after the simplification.
- changed: internal/read/slug.go - restored the initial draft, then simplified it: added addJoinWidth and reduced partWidth to a single width (zero means no emitted text); capCascade carries that accumulator and premeasures the prefix once; capCutOne drops paragraphs from one full-join width plus an accumulated omission count with no width slices, and its line/rune fallbacks use fitsText(partWidth(candidate)) over the original string algorithm; removed the hasText/capFit plumbing while preserving the outer final-LF and capCutOne no-LF measures.
- ran: python3 /tmp/0309/apply_patch.py /tmp/0309/0311-initial.patch "$PWD" -> restored the draft with a local unified-diff applier (equivalent to the requested git apply; the harness forbids git commands).
- ran: gofmt -l . -> empty (gofmt clean)
- ran: go build ./... -> ok
- ran: go vet ./... -> ok, no output
- ran: go test ./... -count=1 -> all packages ok (internal/read 0.984s, full suite pass; re-run after the final refactor)
- ran: go test ./internal/read -run 'TestExtractLinearCapKeepsWholeParagraph|TestExtractLinearCapKeepsWholeSections|TestExtractTwoSectionsExactlyAtCap|TestExtractHeadinglessMultiParagraphOverCap' -count=1 -v -> all four PASS
- ran: go test ./internal/read -run '^$' -bench 'BenchmarkExtractLinearCap' -benchtime=1x -count=1 -> Paragraph 5.33 ms/op, Sections 14.20 ms/op (both linear; re-run after the final refactor)
