---
status: done
---
## State
Base: 80c06cbf6873898713ce350fe118fec82ca3ab55
Done: the ten task-1 cases of architect job 0221 are in the two drafter
      files (six extract-level, four CLI-level); every fixture was measured
      through the real pipeline before pinning; every existing view-cap pin
      the shared budget shifts was re-capped in place (16 in
      extract_test.go, 1 in read_test.go) and every pin the contract keeps
      was left byte-identical. Gate: build/vet/gofmt clean; 25 tests fail
      and only those (22 read, 3 cli) - the 10 new cases plus the 16
      corrected pins - each for the shared-budget reason.
      NOT committed, on role instructions: "No git, at all. The commit and
      the tree check are the runner's." The job's Do says to commit with the
      scaffold commit; that step is the runner's here. Tree: only the two
      test files modified (plus the pre-existing untracked `blip` binary,
      which was in the tree before this job started - not mine, untouched).
Blocked: -
## Work
- read: work/0223-shared-budget-cases.drafter/job.md
- read: work/0221-m9-bounded-truths.architect/job.md (## Why, ## Do task 1,
  its case list, and the closing bars)
- read: work/0222-shared-budget.runner/job.md and log.md (the log carries no
  recorded decisions yet; the decisions are the ones the drafter job pins)
- read: DESIGN.md §7 - the `--max-chars` row, the view-flag block, the
  "View payloads and cap composition" block, the markers block
- read: internal/read/views.go, internal/read/model.go, internal/read/slug.go
  (capCascade, capCutOne, capResult.content), internal/read/extract.go
  (Extract, buildExtraction, the guards), internal/cli/read.go (readView)
- read: internal/read/extract_test.go (all cap/view pins and the fixture
  builders), internal/cli/read_test.go (all cap/view pins)
- read: AGENTS.md (the pipeline fixture traps), ~/plans/blip/stress-test.md
  §1-4 (the frozen bars)
- changed: internal/read/extract_test.go - reItemsMarker gains the nouns
  `outline entries`/`section entries`; 16 shifted pins re-capped (table
  below); two outline-view pins rewritten to the entry-weight contract; the
  M9 task-1 section appended: asyncioPage()/asyncioTitles, outlineWeight(),
  outlineWeightSum(), and cases 2-7
- changed: internal/cli/read_test.go - cases 1, 8, 9 appended
  (readHeadingFarmPage(), readShortSectionPage(), TestReadLinksViewPayloadBounded,
  TestReadExplicitFalseViewFlag, TestReadOutlineMaxCharsZeroIsDefault) and
  TestReadViewMaxCharsComposes re-capped 90 -> 112
- ran: go build ./... && go vet ./... && gofmt -l . -> clean (no output)
- ran: go test ./... -count=1 (baseline, before edits) -> all packages ok,
  so every failure below is caused by the new pins
- ran: probe 0223 (temporary *_test.go in each package, deleted after use;
  outputs kept in /tmp/0223-shared-budget-cases.drafter/{lint-read,lint-cli}.txt)
  -> fixture lint, per fixture:
     asyncioPage entries=60 W=2052 first=coroutines last=performance-notes
       chunkchars=3771..3795
     asyncioPage cap=20000 kept=60 used=2052 omitted=0
     asyncioPage cap=1000 kept=30 used=976 omitted=30 droppedw=1076
     asyncioPage section chars cum: 3776/7552/11344/15124/18907/22684
     bigPage(5000,60) entries=5000 W=62786 chunkchars=66..72
       cap=1 kept=0 droppedw=62786 ; cap=500 kept=57 used=495 omitted=4943
       droppedw=62291 ; links=0
     readShortSectionPage(60) entries=60 W=1122 chunkchars=66..68
       cap=400 kept=22 used=400 omitted=38 ; cap=20000 kept=60
     longTextLinkPage entries=1 W=18 (link 60 text + 23 url = 83)
     linksCapPage entries=0 W=0 ; readLinksCapPage entries=1 W=22 ;
     readBodyPage entries=2 W=32
     mixedFirstSectionPage W=78 ; oversizeHeadingPage W=274 ;
     preambleOversizeHeadingPage W=274 ; narrowSectionPage W=33 (S=20) ;
     lineCutSectionPage W=28 (S=28) ; twoSectionsAtCapPage W=60 (30+30) ;
     sectionPage W=132 (S=30 for setup+service) ; forTiesPage W=41 (S=28
     for the two tied passages) ; markdownHeadingOverCapBody W=132 (S=119) ;
     bigPage(8,300) W=64 (8/entry) ; bigPage(3,3000) W=27 (9/entry) ;
     linesCutFencePage W=12 ; preambleFenceDefaultPage W=11 ;
     oversizeFenceSectionPage W=27 ; fourBacktickFencePage W=29 ;
     oversizeFirstSectionPage W=23
- ran: blip read --allow-private --links --max-chars 1 on bigPage(5000,60)
  served over HTTP (untouched tree) -> exit 0, 258 060 bytes on stdout,
  chars 0, truncated false, outline 5000 - case 1's frozen defect
- ran: same fixture, default view cap 1 -> content
  "… 5000 sections omitted (357786 chars)", outline 5000 (case 2's bar);
  default view cap 500 -> 7 sections kept, chars 515 (case 6's bar)
- ran: asyncioPage, --outline --max-chars 20000 (untouched tree) -> 5 of 60
  entries, "… 55 sections omitted (207929 chars)", truncated true (case 3's
  bar); --max-chars 1000 -> 0 entries, "… 60 sections omitted (226836 chars)"
  (case 4's bar); default view cap 20000 -> 5 sections kept, chars 18954
  (case 5's bar)
- ran: longTextLinkPage --links cap 101/100/48 (untouched tree) -> 101 and
  100 both keep the whole 83-rune link unmarked (truncated false); 48 cuts
  to 30 runes ("… 35 chars omitted") - the outline is not charged yet, so
  case 7's boundary pin fails today
- ran: gate at freeze -> `go build ./... && go vet ./... && gofmt -l .`
  clean; `go test ./... -count=1`: cli and read FAIL, config/egress/
  instance/runtime/search/state ok. Failing, all for the shared-budget
  reason: read = TestExtractOutlineViewSharedBudgetAllEntries,
  ...TrailingDrop, TestExtractDefaultViewAsyncioOutlineCharged,
  TestExtractDefaultViewFarmCapOne, TestExtractDefaultViewHeadingFarmPressure,
  TestExtractLinksViewRemainderAfterOutline (the 6 new extract cases) plus
  the 16 corrected pins listed below; cli = TestReadLinksViewPayloadBounded
  (258 057 bytes today), TestReadExplicitFalseViewFlag (today exit 2),
  TestReadOutlineMaxCharsZeroIsDefault (today "… 54 sections omitted
  (3666 chars)"). No other test fails.

## Cases written (job §Do 1-9, in the job's order)

extract_test.go (6):
1. (CLI) TestReadLinksViewPayloadBounded - case 1: farm, --links
   --max-chars 1, stdout < 2000 bytes, outline empty, content
   "… 5000 outline entries omitted (62786 chars)", truncated true, exit 0.
2. TestExtractDefaultViewFarmCapOne - case 2: farm, default view, cap 1:
   outline empty, content carries "… 5000 sections omitted (357786 chars)"
   and ends with the outline-entry marker (field markers after the cascade
   content), truncated true.
3. TestExtractOutlineViewSharedBudgetAllEntries - case 3: asyncioPage,
   --outline cap 20000: 60 entries, truncated false, content "", chars 0,
   weight sum 2052.
4. TestExtractOutlineViewSharedBudgetTrailingDrop - case 4: --outline cap
   1000: 30 entries (976 runes), marker exactly
   "… 30 outline entries omitted (1076 chars)\n", truncated true.
5. TestExtractDefaultViewAsyncioOutlineCharged - case 5: default view, cap
   20000: 60 entries, no outline marker, content keeps 4 sections and drops
   "… 56 sections omitted (211712 chars)", chars <= cap + marker and >=
   cap - W - widest section.
6. TestExtractDefaultViewHeadingFarmPressure - case 6: farm, default view,
   cap 500: 57 entries kept, 4943 dropped (62291 runes), content keeps only
   the first heading line and reports the sections marker too.
7. TestExtractLinksViewRemainderAfterOutline - case 7: --links on
   longTextLinkPage: 18+83=101 keeps the link whole and unmarked, 100 cuts
   exactly one text rune ("… 1 chars omitted").
8. (CLI) TestReadExplicitFalseViewFlag - case 8: --outline=false --links ->
   links view exit 0; --outline=false --section service -> section view
   exit 0; --outline=false alone -> default view exit 0; --outline=true
   --links -> exit 2 invalid_flag naming both.
9. (CLI) TestReadOutlineMaxCharsZeroIsDefault - case 9: --outline
   --max-chars 0 on the 60-heading page -> 60 entries, truncated false
   (the outline-budget dimension: W=1122 fits 20000); --max-chars 400 ->
   fewer entries, truncated true, outline-entry marker.
10. Case 10 is the correction sweep below.

## Pin corrections (old -> new, with the measurement that forced it)

Every number below was measured through the real pipeline on the untouched
tree (probe 0223). New cap = old cap + the weight the shared budget charges
before the field under test.

| test | old pin | new pin | measurement |
|---|---|---|---|
| TestExtractOversizeFirstSectionMixed | cap 450 | cap 528 | mixedFirstSectionPage outline W=78 (24+27+27); 528-78=450 |
| TestExtractHeadingLineAloneOverCap | cap 50 | cap 324 | oversizeHeadingPage W=274 (long heading id+title); 324-274=50 |
| TestExtractPreambleOversizeHeadingSection | cap 200 | cap 474 | same fixture, W=274; 474-274=200 |
| TestExtractSectionViewOversizeMatchCut | cap 120 | cap 173 | narrowSectionPage W=33 + matched entry S=20; 173-53=120 |
| TestExtractLinksViewSingleLinkOverCap | cap 30 | cap 48 | longTextLinkPage W=18; 48-18=30 |
| TestExtractLinksURLAloneOverCap | cap 10 | cap 28 | longTextLinkPage W=18; 28-18=10 |
| TestExtractSectionViewLineAndParagraphCut | cap 200 | cap 256 | lineCutSectionPage W=28 + S=28; 256-56=200 |
| TestExtractForViewOversizePassageCut | cap 40 | cap 109 | forTiesPage W=41 + two passage entries S=28 (13+15); 109-69=40 |
| TestExtractSectionSmallCap | cap 120 | cap 282 | sectionPage W=132 + S=30 (17+13); 282-162=120 |
| TestExtractSectionCapChargesJoins | cap 170 | cap 332 | same; 332-162=170 |
| TestExtractSectionFirstItemExceeds | cap 50 | cap 212 | same; 212-162=50 |
| TestExtractForJoinChargeBoundary | caps 139/138 | caps 208/207 | forTiesPage W=41 + S=28; -69 keeps the 139/138 join boundary |
| TestExtractTwoSectionsExactlyAtCap | caps 213/212 | caps 273/272 | twoSectionsAtCapPage W=60 (30+30); -60 keeps 213/212 |
| TestExtractOversizePreambleOneSection | cap 0 (20000) | cap 20011 | that page's one-entry outline W=11; 20011-11=20000 |
| TestExtractContentTypeMarkdownSectionHeadingOverCap | cap 40 | cap 291 | markdownHeadingOverCapBody W=132 + S=119; 291-251=40 |
| TestExtractOutlineViewSmallCap | cap 650, 2 kept, "… 6 sections omitted (1836 chars)" | cap 20, 2 kept, "… 6 outline entries omitted (48 chars)" | an entry now weighs 8 (bigPage(8,300): id+title+level+3 chars digits); 8 entries = 64, 2 = 16, 6 = 48 |
| TestExtractOutlineViewFirstItemExceeds | cap 1000, 0 kept, "… 3 sections omitted (9018 chars)" | cap 8, 0 kept, "… 3 outline entries omitted (27 chars)" | bigPage(3,3000) entries weigh 9 each; 8 fits none, 3 = 27 |
| TestReadViewMaxCharsComposes (cli) | --max-chars 90 | --max-chars 112 | readLinksCapPage W=22; 112-22=90 keeps the 2-link boundary |

Pins the new contract keeps, re-measured and left byte-identical (content
budget still selects the same items): TestExtractStructuralTruncationDefault
(20000-72=19928 keeps six sections, marker "2 sections omitted (6012)"),
...SmallCap (6100-72=6028 keeps two), TestExtractSingleOversizeSection,
TestExtractOversizeFirstSectionMarker (20000-23 still keeps heading+P1 and
drops 2 paragraphs), TestExtractHeadinglessOversizePage,
TestExtractHeadinglessMultiParagraph/SingleParagraph/SingleLine (headingless,
W=0), TestExtractExactlyAtCap (W=0), TestExtractExactAtJoinedWidthCap (W=0),
TestExtractOversizeFenceAtomic, TestExtractFourBacktickFenceAtomic,
TestExtractLinesCutAndFenceDropped, TestExtractPreambleFenceDefaultView,
TestExtractLinksViewSmallCap/CapBoundary/URLExactlyAtCap (linksCapPage has
no h1/h2 section: W=0), TestExtractContentTypePlainCapCascade and the
text/plain markdown pins (W=0), TestReadMaxCharsFlag (6100-72=6028 still
truncates), and every cap-0 metadata/view pin.

## Notes for the runner

- Sections-entry charging reading: for --section/--for I charged the
  view's `sections` metadata entries as the job words it - "then the view's
  `sections` metadata entries (same rule)", i.e. the candidate entry list is
  fitted (whole trailing entries drop, weight-sum charged) before the main
  field takes the remainder, exactly as the outline is. That is what the
  17 corrected caps above encode: e.g. forTiesPage's two tied passages
  charge 28 runes even when the content cascade then emits one. If the
  writer charges only the entries of the items the cascade finally emits, the
  --section/--for caps in the table would be 13-17 runes high each (the entry
  of the dropped item); the rest of the pins are unaffected.
- Readability trap measured while building case 9's fixture: a 60-heading
  page titled "Topic Index" loses "Topic 1" (readability strips the leading
  heading as a title repeat) - 59 entries. The CLI fixture is titled
  "Index Page" and measurably keeps all 60.
- The repo root carries an untracked `blip` binary from the earlier
  stress-test session (present before this job, untouched here); my probe
  binary was built under /tmp/0223-shared-budget-cases.drafter/.
