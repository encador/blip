---
status: done
---
## State
Range: 51ee6a2b7ce877945c152203396b325de7535f20..b024c552b5c0d6f41a59a72372f9d82c327a7c8c
Blocked: -
## Work
- read: work/0533-review-refined-read-freeze.reviewer/job.md
- read: /tmp/pi-reviewer-0533-nmauyo66/diff.patch
- read: internal/cli/read_test.go (helpers 128-330, readSectionSelectPage ~1959, TestReadSingleSuccessArrayAlways ~328)
- read: internal/read/extract_test.go (sectionPage ~1556, narrowSectionPage ~1945, full_chars helpers ~928-970, outline/links views ~250-280, 1000-1065)
- read: internal/cli/cli_test.go (checkReadSizeAndStreamAdvice ~498-530 from patch hunk; no other lines opened)
- limitation: the clause strings in checkReadSizeAndStreamAdvice are judged only as test assertions; the help/skill-show text they match is not in the read list, so whether each exact clause is satisfiable by the wording is unverified (runner reports these as the intended exact-text reds).
- limitation: the CLI cap-1 case and TestReadSectionSelectionAndCaps loop are judged from the patch hunk plus the helpers; the full TestReadSectionSelectionAndCaps body beyond the hunk was not opened.
## Findings
- none
## Uncovered
- material: section view full_chars excludes non-selected content. Removed TestExtractSectionFullCharsSchema was the only library check that a section body's full_chars (345) excludes the preamble and other sections; with the preamble-free CLI readSectionSelectPage, a regression counting the whole document for section views would pass. Input: narrowSectionPage(), args other, cut-here, other, maxChars 0; expected full_chars 345 and content without "Preamble prose".
- material: stderr emptiness on the moved reverse-duplicate cases. The removed TestReadFullCharsBodySchema asserted errb.Len()==0 for the roomy and metadata-empty runs; the merged loop in TestReadSectionSelectionAndCaps asserts exit 0 only. Input: `read --section setup --section service --section service --max-chars 1 <page>`; expected empty stderr. A stray stderr write on truncation would escape.
- optional: single successful default body (TestReadSingleSuccessArrayAlways) checks full_chars key presence via exact key set but not its value 226; the value is only pinned via the mixed-exit case (line ~780).
