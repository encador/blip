---
status: done
---
## State
Base: 026fa8b3ae6f8543be9865274225de411d2be622
Done: appended the three job-0181 cases to internal/read/extract_test.go, each
  fixture measured through the real pipeline first; cases 1 and 2 green
  regression pins, case 3 fails for its intended reason; file compiles,
  go vet and gofmt clean, no other test changed outcome.
Blocked: -
## Work
- read: work/0181-abs-cap-fix-review-pins.drafter/job.md
- read: work/0181-abs-cap-fix-review-pins.drafter/log.md
- read: work/0180-abs-cap-fix-review.reviewer/log.md
- read: internal/read/extract_test.go (1-45; 2390-2570; 2560-3146; grep of the Test funcs)
- read: internal/read/slug.go (40-180: splitSections; 430-818: capCascade, capCutOne, capBlocks, hasFence, joinedWidth, joinParts)
- read: internal/read/extract.go (80-220: splitSections call, Outline chars, link walk)
- read: DESIGN.md §7 (cap block, view-payload and cap-composition blocks)
- changed: internal/read/extract_test.go - appended the job-0181 section: 3 fixtures (preambleFenceDefaultPage, linesCutFencePage, twoSectionsAtCapPage) and 3 tests (TestExtractPreambleFenceDefaultView, TestExtractLinesCutAndFenceDropped, TestExtractTwoSectionsExactlyAtCap) in the job-0175/0178 idioms; a temporary probe test used for measurement was removed before the final write.
- note: /tmp/0181-abs-cap-fix-review-pins/ scratch (head copy of the file, no repo writes beyond the test file).

## Measured facts (probe transcripts, real pipeline through read.Extract)
- case 1 preambleFenceDefaultPage, cap 400: preamble fence block 1120 runes
  (21 code lines of 52 runes + 21 newlines = 1113 between the fence lines),
  "## Tiny" chunk 38 runes (outline {tiny 2 Tiny 38}). Content exactly
  "… 1 sections, 1 paragraphs omitted (1158 chars)\n", chars 48,
  truncated true, no fence line. GREEN - matches the case line (C = 1120+38).
- case 2 linesCutFencePage, cap 100: chunk 242 (outline {tail 2 Tail 242});
  first paragraph 201 runes over three hard-broken lines of 64/65/66, fence
  block 30 runes. Content "## Tail\n\nTail line one …section.\n\n… 1 paragraphs
  omitted (30 chars)\n… 137 chars omitted\n", chars 129, truncated true. GREEN.
  F = 30, X = 137 as measured by the runner's probe (two marker lines, the
  whole-item line first).
  Trap hit first: title "Tail Cut" made go-readability strip the "## Tail"
  heading (AGENTS.md similarity 0.75/containment trap) and the page came out
  headingless (outline []). Fixture retitled "Hard Line Notes"; heading kept.
- case 3 twoSectionsAtCapPage: outline chunks measured 101 ("Alpha Section",
  83-rune paragraph) and 109 ("Bravo Section", 91-rune paragraph); joined
  width 101+2+109 = 212, so the cap is 212; full content with the terminator
  213 runes. Today at cap 212: content "## Alpha Section\n…\n\n… 1 sections
  omitted (109 chars)\n", chars 136, truncated true - the last section drops
  whole. RED for the intended reason (the item-fit measure whole() counts the
  terminator newline: whole(2) = 213 > 212). After the fix the fit measure is
  212 <= 212, so kept = 2, nothing dropped, chars 213, no marker.

## Ran
- go test ./internal/read -run 'TestExtract(PreambleFenceDefaultView|LinesCutAndFenceDropped|TwoSectionsExactlyAtCap)' -v -count=1
  -> case 1 PASS, case 2 PASS, case 3 FAIL with "the joined content lands
  exactly at the cap: nothing was dropped or cut, truncated must be false"
  (the pin's intended failure; outline 101/109 assertion passes first).
- go build ./... && go vet ./... && gofmt -l . -> clean (no vet output, no
  gofmt hits).
- go test ./... -count=1 -> only internal/read fails, on
  TestExtractTwoSectionsExactlyAtCap, for its intended reason; all other
  packages ok, no other read test changed outcome.
