---
status: done
---
## State
Base: e9a72eac6b91066fa3b625d1bc8adb74c6185c88
Done: all 3 of the job's pins exist and are measured through the real
      pipeline: pin 2 (the section-entries marker) and pin 3 (the --for
      entry-draw empty path) are GREEN on the base tree; pin 1 (the
      zero-remainder phantom link) was re-executed after the runner
      corrected its case line in place and now exists too, RED for the
      phantom-link reason the case pins. The three triaged-away
      compositions are recorded below, unpinned, with the reason each is
      a composition. Gate runs with exactly pin 1 failing.
Blocked: -> (was case 1; resolved by the runner's in-place correction of
      the case line to the cut-outline variant - see "Blocked (resolved)"
      below, kept with the original measurement).

## Blocked (resolved)
Case 1, "the zero-remainder phantom link". Original case line asked
      for a cap "equal to the measured outline weight sum" (remainder 0,
      outline draws whole) AND for content "carrying the outline-entries
      marker and the whole-links marker". Measured: an exact whole-outline
      fill drops nothing, so it emits NO outline-entries marker; only a
      cut outline emits one. Both halves are measurable, but not in one
      fixture:
      (A) one-heading page "Zero Remainder Notes" / h2 "Cutoff" + link
        text "phantom" (7) to /phantom (resolved 26) = 33; outline 1
        entry, weight 15, chars 89. Cap 15 (whole outline): outline kept
        1/15, remainder 0, today links [{"text":"","url":""}], content
        "… 33 chars omitted\n", chars 19, truncated true. Honest shape
        from the case line minus the outline marker: links [], content
        "… 1 links omitted (33 chars)\n".
      (B) two-heading page (adds h2 "Trailing", entry weight 19; whole
        outline 34). Cap 34 (= whole outline sum): identical to (A), no
        outline marker. Cap 15 (= first entry exactly, second drops):
        outline kept 1, today links [{"text":"","url":""}], content
        "… 33 chars omitted\n\n… 1 outline entries omitted (19 chars)\n",
        chars 59, truncated true. Honest shape with BOTH markers: links
        [], content "… 1 links omitted (33 chars)\n\n… 1 outline entries
        omitted (19 chars)\n".
      So (A) honours "max-chars equal to the measured outline weight sum"
      and violates the outline-marker clause; (B) honours the full marker
      clause but its cap is the first entry's weight, not the outline
      sum (34). Which did you mean: (A) single marker at the exact whole
      outline fill, or (B) both markers with the outline cut at the exact
      drawn-weight fill? Both fail on the base tree for the phantom-link
      reason; I did not pick one, because dropping a named marker (A) or
      silently changing the cap premise (B) is a decision, not a
      transcription.
Resolution: the runner corrected the case line in place to variant (B),
      the cut-outline shape: two-heading page, outline weight 34, entries
      15 and 19, cap 15 - first entry exactly fills, second drops with its
      outline marker, links remainder 0. That is what is pinned and
      measured red below, now measured on the fixture written into the
      test file, not only on the deleted probe.

## Work
- read: work/0226-shared-budget-review-pins.drafter/job.md
- read: work/0225-shared-budget-review.reviewer/log.md (whole)
- read: work/0223-shared-budget-cases.drafter/log.md (whole)
- read: internal/read/views.go (whole: linksPayload/cutLink for pin 1,
  budget.drawEntries/capItems for pins 2-3, sectionPayload/forPayload)
- read: internal/read/extract_test.go (lines 1-60, 760-800, 1370-1430,
  1530-1575, 1955-1995, 2440-2500, 2570-2610, 5539-5796; grep of the
  helper and M9 test names)
- read: /home/pi.guest/.pi/agent/skills/jobs/SKILL.md (status values)
- changed: internal/read/extract_test.go - appended
  TestExtractSectionViewEntryMarkerOnly (pin 2) and
  TestExtractForViewEntryDrawEmptyPath (pin 3) to the M9 section,
  following its measured-constant + comment idiom; no existing pin touched
- scratch: internal/read/zz_probe_0226_test.go (temporary probe, run then
  DELETED before the gate; not in the tree)
- ran: probe 0226 (temporary test, deleted after use; full output in
  /tmp/0226-shared-budget-review-pins.drafter/probe.txt), fixture facts:
     one-heading zero-remainder page: outline 1 entry cutoff(15), link
       33 = 7 text + 26 resolved url; default view content 90 runes
     two-heading zero-remainder page: outline 2 entries cutoff(15)+
       trailing(19) = 34
     links @15 (whole outline of A) -> outline 1/15, links
       [{"text":"","url":""}], content "… 33 chars omitted\n", chars 19,
       truncated true, NO outline marker  <- pin 1 variant A today
     links @34 (whole outline of B) -> same shape, no outline marker
     links @15 (B, outline cut) -> outline 1, links phantom, content
       "… 33 chars omitted\n\n… 1 outline entries omitted (19 chars)\n",
       chars 59, truncated true          <- pin 1 variant B today
     links @16 (B) -> outline 1 + marker, links [{"text":"","url":"h"}],
       content "… 32 chars omitted\n… 1 outline entries omitted (19)\n"
     sectionPage outline 6 entries 17+13+19+23+29+31 = 132, service
       entry 17 (id 7 + title 7 + level 1 + chars 90 = 2 digits)
     section service @148 -> outline 6/132, sections [], content
       "… 1 section entries omitted (17 chars)\n", chars 39,
       truncated true                 <- pin 2, GREEN today
     section service @149 -> entry fits, cascade drops the chunk instead:
       content "… 1 sections omitted (90 chars)\n", chars 32, sections []
       (the 148/149 boundary; not pinned, outside the case line)
     forTiesPage outline first(13)+second(15)+third(13) = 41, ranked
       parent entries 13/15 = 28 (68-rune passages, 2 chars digits)
     for alpha @53 -> outline 3/41, sections [], content
       "… 2 section entries omitted (28 chars)\n", chars 39, truncated
       true, no passage text, no error  <- pin 3, GREEN today
     for alpha @54 -> one entry fits: content "… 1 passages omitted
       (68 chars)\n\n… 1 section entries omitted (15 chars)\n"
- read: work/0226-shared-budget-review-pins.drafter/job.md (again, after
  the runner's in-place correction of case 1)
- read: /tmp/0226-shared-budget-review-pins.drafter/probe.txt (probe 0226,
  for the pin-1 fixture shape and its measured weights)
- read: internal/read/extract_test.go (helpers linksView/outlineWeight/
  outlineWeightSum/sectionView/forView/shortContent, longTextLinkPage
  idiom, pins 2-3 at 5798-5872, M9 section head)
- changed: internal/read/extract_test.go - added zeroRemainderPage() and
  TestExtractLinksViewZeroRemainderNoPhantomEntry (pin 1) ahead of pin 2
  in the M9 section, following the measured-constant + comment idiom; no
  existing pin touched
- scratch: internal/read/zz_probe_0226c_test.go (temporary probe, run then
  DELETED before the gate; not in the tree; output in
  /tmp/0226-shared-budget-review-pins.drafter/probe-c.txt)
- ran: probe 0226c on zeroRemainderPage() as written -> whole outline
  N=2 weights cutoff(15)+trailing(19)=34; --links @15 -> outline keeps
  cutoff(15) only, links [{"text":"","url":""}] (the phantom), content
  "… 33 chars omitted\n\n… 1 outline entries omitted (19 chars)\n",
  chars 59, truncated true - fixture facts match the corrected case line
- ran: go test ./internal/read/ -run
  TestExtractLinksViewZeroRemainderNoPhantomEntry -count=1 -v -> FAIL,
  "links [{ }], want an empty array: the zero remainder produces no link,
  not a phantom empty text+url entry" (the intended red)
- ran: gofmt -l . ; go vet ./... -> clean
- ran: go test ./internal/read/ -run
  'TestExtractSectionViewEntryMarkerOnly|TestExtractForViewEntryDrawEmptyPath'
  -count=1 -v -> both PASS (pins 2 and 3 green on the base tree)
- ran: project gate `go build ./... && go vet ./... && gofmt -l . && go
  test ./... -count=1` -> build ok, vet no output, gofmt no hits; exactly
  one failing test, the new red pin:
  --- FAIL: TestExtractLinksViewZeroRemainderNoPhantomEntry
      extract_test.go:5832: links [{ }], want an empty array: the zero
      remainder produces no link, not a phantom empty text+url entry
  every other package ok (cli 0.187s, config, egress, instance 14.112s,
  runtime, search 1.544s, state; read 0.243s with only the pin red).
  Pins 2 and 3 stay green in the same run.
- note: no git run (role: the commit and the tree check are the runner's).
  Tree: internal/read/extract_test.go modified, nothing else; the
  pre-existing untracked `blip` binary is untouched.

## Pins written (job §Do 2-3, the job's order)

2. TestExtractSectionViewEntryMarkerOnly - sectionPage,
   --section service, cap 148 (= outline 132 + service entry 17 - 1,
   measured): outline 6 entries / 132 runes kept, sections [], content
   exactly "… 1 section entries omitted (17 chars)\n", chars 39 =
   the marker's runes, truncated true. GREEN on base (reviewer's 148/17
   sizing measured exactly; the marker noun is "section entries").
3. TestExtractForViewEntryDrawEmptyPath - forTiesPage, --for alpha,
   cap 53 (= outline 41 + first ranked entry 13 - 1, measured): outline
   3 entries / 41 runes kept, the two ranked parent entries weigh 28,
   sections [], content exactly "… 2 section entries omitted (28
   chars)\n", no "Alpha" passage text, chars 39, truncated true, and no
   no_match error (the query ranked; the entry draw dropped the passage
   before the cascade). GREEN on base.
1. TestExtractLinksViewZeroRemainderNoPhantomEntry - zeroRemainderPage()
   (two headings: Cutoff 15, Trailing 19; outline 34; one link, 7-rune
   text + 26-rune resolved url = 33; measured probe 0226, re-measured
   probe 0226c on the fixture as written), --links at cap 15: outline
   keeps only cutoff (15), the trailing entry drops with "… 1 outline
   entries omitted (19 chars)", links must be an empty non-nil array, and
   content must carry both that fragment and "… 1 links omitted (33
   chars)"; truncated true. RED on base: today links is one phantom
   entry [{"text":"","url":""}] and content is "… 33 chars omitted\n\n…
   1 outline entries omitted (19 chars)\n" (chars 59, truncated true),
   i.e. an empty field drawn from a zero remainder instead of nothing and
   the whole-links marker.

## Triaged-away compositions (recorded, no pins)

- A --links payload carrying both field markers (a links marker and an
  outline-entry marker in one content). Composition: the field-marker
  composition and its order are already pinned by
  TestExtractDefaultViewHeadingFarmPressure (an emptied outline plus a
  content-side marker in one payload, field marker last) and
  TestExtractOutlineViewSharedBudgetTrailingDrop (a cut outline emitting
  the outline-entry marker); the links draw's own marker,
  TestExtractLinksViewRemainderAfterOutline / ...SingleLinkOverCap. The
  composition adds no rule that `budget.compose` (payload markers, then
  field markers) does not already pin.
- The outline emptied while a matched section is emitted (--section).
  Composition: the emptied/cut outline plus its marker is pinned by
  TestExtractOutlineViewSharedBudgetTrailingDrop, and the section view's
  matched entry plus its chunk under a remainder is pinned by
  TestExtractSectionViewOversizeMatchCut and TestExtractSectionSmallCap.
  Two independently pinned draws whose allocation order (outline, then
  sections metadata, then content) is the rule already pinned by case 5
  and the corrected --section caps.
- The link-whole-below-outline-weight corner (links stay whole, outline
  marker, content the marker only). Composition: the outline-all-dropped
  marker is pinned by TestExtractOutlineViewFirstItemExceeds and
  TestExtractOutlineViewSharedBudgetTrailingDrop; the link draw from a
  remainder - whole at the boundary, cut one rune under it - is pinned by
  TestExtractLinksViewRemainderAfterOutline. Nothing new is exercised by
  putting the two draws in that order.
