---
status: done
---
## State
Base: a291454b7f33cdbe6f65cbab608baafb8619b615
Done: all eight cases transcribed into `internal/read/extract_test.go` (one test per case, job-0175 idioms); every fixture measured through the real pipeline first; 5 measured regression pins green, 3 pins fail for their intended reason (cases 1, 2, 3). File compiles, `go vet ./...` and `gofmt -l .` clean.
Blocked: -
## Work
- read: work/0178-abs-cap-review-pins.drafter/job.md
- read: work/0178-abs-cap-review-pins.drafter/log.md
- read: work/0177-abs-cap-review.reviewer/log.md
- read: internal/read/extract_test.go (job-0175 section 2400-2795, helpers 1-20, 755-790, 1348-1380, linksCapPage 917-1045, forTiesPage 1527-1700, section/fence pins 1660-1800)
- read: internal/read/slug.go (1-200, 400-705: assemble, capCascade, capCutOne, joinedWidth, content/marker forms)
- read: internal/read/views.go (full: linksPayload/cutLink, sectionPayload, forPayload, capItems)
- read: internal/read/rank.go (1-220: passageChunks, splitParagraphs fence rule, rankPassages)
- read: internal/read/extract.go (1-80: Extract, buildExtraction)
- read: internal/read/model.go (Document/Section/Link types)
- read: DESIGN.md (283-352, the §7 view-payload/absolute-cap block)
- read: AGENTS.md (project root, the html2md fence trap)
- read: /home/pi.guest/go/pkg/mod/codeberg.org/readeck/go-readability@.../parser.go (720-740, 2340-2350: textSimilarity/headerDuplicatesTitle, to keep titles clear of the heading-strip trap)
- changed: internal/read/extract_test.go - appended the job-0178 section: 8 fixtures (atCapWordPage, oversizeCodeText/oversizeFencePage, oversizeFenceSectionPage, fourBacktickCodeText/fourBacktickFencePage, preambleOversizeHeadingPreamble/preambleOversizeHeadingPage, lineCutSectionPage) with measured sizes in their comments, plus one test per case: TestExtractExactAtJoinedWidthCap, TestExtractOversizeFenceAtomic (two variants), TestExtractFourBacktickFenceAtomic, TestExtractLinksURLExactlyAtCap, TestExtractPreambleOversizeHeadingSection, TestExtractSectionViewLineAndParagraphCut, TestExtractForViewOversizePassageCut, TestExtractLinksURLAloneOverCap.
- ran: scratch /tmp/0178-abs-cap-review-pins/ (temporary TestZZMeasure0178 in the same file, then replaced by the pins) -> measurements below.
- ran: `go test ./internal/read/ -run TestZZMeasure0178 -v` -> per fixture (chars, truncated, content):
  - case1 atCapWordPage cap400: chars=401 truncated=true, content=400 `w` runes + "\n", no marker (today: truncated:true, nothing dropped or cut -> pin fails on truncated).
  - case2a oversizeFencePage cap400: markdown=1814 (fence block 1813), content="```\nline-00…line-05…\n… 1449 chars omitted\n" (mid-fence cut, unbalanced) -> expected marker-only form absent; pin fails.
  - case2b oversizeFenceSectionPage cap400: preamble 64 runes, section chunk 1829 (heading 14 + 2 + fence 1813), content=preamble+"## Fenced Body"+cut fence+"… 1509 chars omitted" (mid-fence cut) -> expected 1-paragraph/1813 marker absent; pin fails on variant 1 first.
  - case3 fourBacktickFencePage cap400: pipeline really emits the ````-run (outer ````, inner ``` pair, blank line); chunk 1794 (heading 15 + 2 + fence 1777); content="## Nested Block\n\n````\n…tail-03…\n\n… 1445 chars omitted\n" -> unbalanced split fence; pin fails.
  - case4 linksCapPage cap21: links=[{Text:"", URL:"http://example.org/l1"}], content="… 4 links omitted (164 chars)\n… 20 chars omitted\n", chars=49 truncated=true -> matches expected; regression pin green.
  - case5 preambleOversizeHeadingPage cap200: preamble 100 runes, heading line 138, joined 240; content=preamble+"\n\n… 1 sections omitted (138 chars)\n", chars=135 truncated=true -> matches expected; green.
  - case6 lineCutSectionPage `--section broken-lines` cap200 (probe): heading 15, first paragraph 198 (lines 63/64/65 + two hard-break pairs), second 66; content="## Broken Lines\n\n"+first two lines+"\n\n… 1 paragraphs omitted (66 chars)\n… 68 chars omitted\n", chars=202 truncated=true, sections[0]=broken-lines -> matches expected (N=66, T=68); green.
  - case7 forTiesPage `--for alpha` cap40: sections=[{first Chars:40}], content="## First\n\nAlpha appears here once in the\n\n… 1 passages omitted (68 chars)\n… 28 chars omitted\n", chars=93 truncated=true -> matches expected; green.
  - case8 longTextLinkPage cap10: links=[{Text:"", URL:"http://exa"}], content="… 73 chars omitted\n", chars=19 truncated=true -> matches expected; green.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean (no output).
- ran: `go test ./... -count=1` -> only internal/read fails, and only on the three intended pins: TestExtractExactAtJoinedWidthCap (truncated:true at 401/400 runes, nothing dropped), TestExtractOversizeFenceAtomic (fence cut mid-block, "… 1449 chars omitted", not the whole-block marker), TestExtractFourBacktickFenceAtomic (````-fence split, unbalanced). All other packages green; the five regression pins and the job-0175 pins stay green.
## Notes
- Case 2's second variant (preamble + oversize-fence section) is asserted as: preamble kept, "## Fenced Body" kept, no fence line, marker `… 1 paragraphs omitted (1813 chars)`. Its fixture facts are measured (chunk 1829 = 14 + 2 + 1813); the marker itself is the pinned expectation variant 1 fails before reaching.
- Case 3's "complete or none" is pinned as "none": the fence alone is 1777 runes against a 400-char cap, so an atomic block can only drop whole (asserted: no backtick line, no "tail-27", marker 1 paragraph / 1777 chars).
- The pre-existing helpers (`markerMatch`, `checkCapBound`, `linksView`, `sectionView`, `forView`, `longTextLinkPage`, `linksCapPage`, `forTiesPage`, `oversizeHeading`) are reused unchanged; no implementation file was touched.
