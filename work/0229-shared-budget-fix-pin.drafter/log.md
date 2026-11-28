---
status: done
---
## State
Base: 752a0c0fbe1d1fdba7cda8403d1f1d58239c5f9e
Done: pin written in the M9 section, measured green; three triaged-away
  cases recorded; project gate green.
Blocked: -
## Work
- read: work/0229-shared-budget-fix-pin.drafter/job.md
- read: work/0229-shared-budget-fix-pin.drafter/log.md
- read: work/0228-shared-budget-fix-review.reviewer/log.md
- read: internal/read/views.go (full)
- read: internal/read/extract_test.go (1-40, 760-820, 5539-5913)
- ran: grep for M9/zeroRemainderPage/linksCapPage helpers, view helpers,
  TestReadBadMaxCharsRefused; sed internal/cli/read_test.go:290-315 ->
  negative --max-chars is refused at the CLI (invalid_flag, exit 2)
- ran: go test ./internal/read -run TestProbeNoAnchorZeroRemainder -v
  (scratch probe, default cap) -> 2 entries, weights 15 (cutoff) + 19
  (trailing) = 34, content "", links=[] non-nil, truncated=false, chars=0
- ran: same probe at cap 34 -> identical: outline whole, content "",
  links=[] non-nil, truncated=false, chars 0
- ran: same probe at cap 33 -> 1 entry (15), content
  "… 1 outline entries omitted (19 chars)\n", truncated=true, chars=39
  (boundary check: 34 really is exact fit, the pin is not vacuous)
- changed: internal/read/extract_test.go - removed the scratch probe and
  added noAnchorRemainderPage + TestExtractLinksViewZeroRemainderNothingToDrop
  in the M9 section after TestExtractLinksViewZeroRemainderNoPhantomEntry
- ran: gofmt -l internal/read/extract_test.go -> no output
- ran: go test ./internal/read -run TestExtractLinksViewZeroRemainder -v
  -count=1 -> PASS, PASS
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1
  -> build ok, vet clean, gofmt clean, every package ok

## Pin
TestExtractLinksViewZeroRemainderNothingToDrop, fixture
noAnchorRemainderPage (two headings, no anchors), cap 34 = the measured
outline weight sum. Measurement through the real pipeline (ExtractView,
ViewLinks, http://example.org/page):

    outline[0] cutoff   weight 15
    outline[1] trailing weight 19
    sum 34, content "", links [] (non-nil), chars 0, truncated false

State: GREEN on the current tree. Every clause of reviewer case 4 holds:
outline whole with no outline marker, links an empty non-nil array, no
links-omitted marker (nothing to drop), content empty, chars 0,
truncated false. At cap 33 the second entry drops, so 34 is the exact
boundary.

## Triaged away (verbatim from reviewer 0228 "Uncovered", plus triage)
1. "zeroRemainderPage at cap 34 (both headings fit the outline exactly,
   remainder 0): ExtractView ViewLinks gives Outline len 2 with no outline
   marker, Links empty non-nil, Content "… 1 links omitted (33 chars)\n",
   Truncated true. Not pinned: the pin at cap 15 leaves outline truncated."
   Triage: same rule as the existing zero-remainder pin at cap 15 (whole
   outline, zero remainder -> whole-links marker), only the outline's own
   fit differs; permutations already pinned.
2. "zeroRemainderPage at maxChars -1 (negative cap through ExtractView,
   which defaults only 0): no panic, Outline empty, Links empty non-nil,
   Content holds "… 1 links omitted (33 chars)" and "… 2 outline entries
   omitted (34 chars)" (containment only), Truncated true. Old code sliced
   urlRunes[:-1] and panicked here. Constructibility: the API accepts it;
   whether the CLI can pass a negative cap was not in my view."
   Triage: unreachable through the real pipeline - the CLI refuses
   --max-chars < 0 (internal/cli/read.go, invalid_flag exit 2), pinned by
   TestReadBadMaxCharsRefused (internal/cli/read_test.go:296).
3. "linksCapPage with the cap set to exactly its one outline entry's
   measured weight (zero remainder, five links): Content "… 5 links omitted
   (205 chars)\n" with the 205 summing all five weights, Links empty,
   Truncated true. Pins cover only one dropped link at zero remainder.
   Outline weight must be measured first."
   Triage: pure permutation of rules already pinned - exact fit -> no
   marker, zero remainder -> whole-links marker; only the dropped-link
   count (five vs one) differs.
