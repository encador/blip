---
status: done
---
## State
Base: 51ee6a2b7ce877945c152203396b325de7535f20
Done: Refined the read body-size freeze tests per the job: exact normalized advice clauses on both surfaces; duplicated schema section layers simplified into the existing CLI section selection/cap table with mixed/array-only/no-section controls; extraction full_chars decoding rejects missing/null/fraction; HTML rerun uses the reported size checked against 178. Offline `task check` builds and shows only the expected red categories.
Blocked: -
## Work
- read: work/0532-refine-read-body-size-freeze.writer/job.md - task instructions.
- read: work/0532-refine-read-body-size-freeze.writer/log.md - existing log state and Base.
- read: work/0511-read-stress-followups.architect/job.md - named in ## Read, Task 3 behavior and common smoke limits.
- read: internal/read/extract_test.go - allowed file, existing extract/full_chars tests.
- read: internal/cli/read_test.go - allowed file, existing CLI read/section tests.
- read: internal/cli/cli_test.go - allowed file, existing help/guide advice checks.
- read: Taskfile.yml - beyond ## Read, needed to confirm `task check` stages (build, vet, gofmt check, uncached tests).
- changed: internal/cli/cli_test.go - replaced broad keyword/synonym checkReadSizeAndStreamAdvice with a concise table of exact clauses on the lowercased, backtick-stripped, dash-normalized, whitespace-collapsed text for both `read --help` and `skill show`.
- changed: internal/cli/read_test.go - removed duplicated TestReadFullCharsBodySchema and the redundant explicit full_chars absence block in TestReadMultiMixedExit0 (wantReadFailureEntry exact keys already cover it); folded the reverse+duplicate roomy and metadata-does-not-fit full_chars rows into the existing TestReadSectionSelectionAndCaps table, using existing mixed, array-only exact-key, and no-section controls.
- changed: internal/read/extract_test.go - documentFullChars now rejects missing, null, or fractional full_chars (integer via math.Trunc); Unicode HTML rerun uses the reported full_chars after checking it equals measured 178; removed duplicated TestExtractSectionFullCharsSchema; added full_chars to existing outline/links absence assertions; updated test header comment.
- asserted: pinned advice clauses (normalized: lowercase, no backticks, en/em dash to hyphen, whitespace collapsed): `full_chars counts runes in the complete selected body before the cap`; `for a default read, rerun with --max-chars set to full_chars`; `--section needs extra budget for metadata`; `one successful url returns a one-element json array on stdout`; `one failed url leaves stdout empty and writes a json error to stderr with its specific exit status`; `multiple urls return a json array on stdout in input order`; `check error.code on each failed entry`; `exit 0 if any url succeeds`; `exit 7 if all urls fail`. No 3/4/5-only requirement.
- ran: GOPROXY=off GOSUMDB=off task check (baseline) -> exit 201 after build/vet/gofmt passed; expected red categories: advice keyword checks, missing full_chars across body views, exact decoded passthrough mismatches, whitespace-loss truncated false, and the duplicated section schema test; egress/search ok.
- ran: gofmt -l internal/cli/cli_test.go internal/cli/read_test.go internal/read/extract_test.go -> no output.
- ran: GOPROXY=off GOSUMDB=off task check (after edits) -> exit 201, same expected red categories with the two duplicate schema tests removed and no unrelated red; egress/search ok; final run confirmed 18 missing-clause rows (9 clauses x 2 surfaces), 38 missing-full_chars failures, 5 exact decoded-body mismatches, and 1 whitespace-loss truncation failure. Measured controls retained: 178-rune HTML body, 172-rune reverse-duplicate section full body with 39-rune marker-only response, 226-rune default mixed success, 18/33/12-rune passthrough cases.
