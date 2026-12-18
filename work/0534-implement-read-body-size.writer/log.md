---
status: done
---
## State
Base: b46ee2a33c1ac7366c9b0044c62d1cb6bbdc9e56
Done: Task 3 implementation landed in the allowed source files: exact decoded passthrough defaults when they fit, full_chars on default/section body payloads, and updated read help/skill guide advice. All Task 3 freeze cases and existing view/help controls pass; the offline gate still fails only two older frozen assertions that conflict with the exact-text contract (below).
Blocked: Two pre-existing frozen tests require the old normalized body and cannot be reconciled with the exact decoded passthrough contract without editing frozen tests (outside source mode scope):
- internal/read/extract_test.go:6469 TestExtractLinearCapKeepsWholeSections builds a 1,356,890-rune text/markdown body ending "\n\n" and asserts chars == 1,356,889 at cap 1,500,000. The job requires attaching that fitting original decoded body byte for byte, so emitted content/chars are 1,356,890; the old test expects the normalized joined body (one trailing newline dropped). Cannot satisfy both without changing the test or violating byte-for-byte emission for any markdown body ending with extra newlines (also required by TestExtractPassthroughExactCapTable).
- internal/cli/read_test.go:756 TestReadPassthroughNeedsJSKeyPresentAndFalse reads text/plain "Release notes are plain text." (no final LF) under the default cap and asserts content "Release notes are plain text.\n". The exact decoded passthrough contract requires emitting the body byte-for-byte including a missing final LF, so content is "Release notes are plain text." (29 runes); the old test expects the added newline (30 runes).
No other failures; go build, go vet and gofmt -l are clean.
## Work
- read: work/0534-implement-read-body-size.writer/job.md - task instructions.
- read: work/0534-implement-read-body-size.writer/log.md - stamped log state.
- read: work/0511-read-stress-followups.architect/job.md - Task 3 contract.
- read: internal/read/extract.go - extraction pipeline, passthrough branch, decoding and section model.
- read: internal/read/model.go - document payload and contentData schema.
- read: internal/read/slug.go - join/assemble/cap and joinedTotal rules.
- read: internal/read/views.go - default, outline, links and section payloads.
- read: internal/cli/help.go - read help reference.
- read: internal/cli/skill.go - agent guide and skill behavior.
- read: internal/read/extract_test.go - frozen extraction, full_chars, HTML/section and help-related cases.
- read: internal/cli/read_test.go - frozen CLI stream, section, view and help cases.
- read: internal/cli/cli_test.go - frozen guide/advice and skill cases.
- read: Taskfile.yml - beyond Read, to confirm `task check` stages (build, vet, gofmt check, uncached tests).
- read: work/0529-read-body-size.runner/log.md - beyond Read, to confirm the measured expected baseline red categories before implementation.
- read: work/0531-review-read-body-size-freeze.reviewer/log.md, work/0533-review-refined-read-freeze.reviewer/log.md - beyond Read, to check whether the conflicting old assertions had been triaged.
- read: work/0532-refine-read-body-size-freeze.writer/job.md, work/0532-refine-read-body-size-freeze.writer/log.md, work/0530-pin-read-body-size.writer/log.md - beyond Read, to confirm freeze intent and that these two old assertions were not updated.
- changed: internal/read/extract.go - added the decoded passthrough string to extraction, populated only by the verbatim branch so its guaranteed nonempty body distinguishes HTML.
- changed: internal/read/model.go - added int full_chars to contentData and made setContent record content runes plus the uncapped full selected-body count.
- changed: internal/read/views.go - defaultPayload attaches fitting passthrough byte-for-byte, marks previews truncated on cascade omission or any difference from the original, and reports HTML full_chars via joinedTotal; sectionPayload counts all deduplicated document-order matched chunks with joinedTotal before metadata/content allocation while reusing the part slice for the existing fit.
- changed: internal/cli/help.go - updated read help to teach full_chars, default rerun at full_chars, extra section metadata budget, single success/failure streams, multi-URL streams/exits after argument validation, and successful array-only/marker-only forms.
- changed: internal/cli/skill.go - updated only skillGuide to teach full_chars usage/reread budget and single/multi URL stream and exit rules; skill operation behavior and wrapper left alone.
- ran: gofmt -w internal/read/extract.go internal/read/model.go internal/read/views.go internal/cli/help.go internal/cli/skill.go -> formatted.
- ran: GOPROXY=off GOSUMDB=off go test ./internal/read ./internal/cli -count=1 -> exit 1; only TestExtractLinearCapKeepsWholeSections (chars 1356890 vs want 1356889) and TestReadPassthroughNeedsJSKeyPresentAndFalse (content lacks expected added newline) failed; all other read/cli tests passed.
- ran: GOPROXY=off GOSUMDB=off go test ./internal/read ./internal/cli -count=1 -run 'TestExtractPassthroughExactCapTable|TestExtractPassthroughSmallCapAndFullChars|TestExtractUnicodeHTMLSmallCapAndFullChars|TestReadSectionSelectionAndCaps|TestReadHelpFullCharsAndStreams|TestSkillShowGuide|TestExtractContentTypePlainVerbatim|TestExtractOutlineView|TestExtractLinksView' -v -> exit 0; all Task 3 freeze, section full_chars, help/guide clause and selected existing control tests passed (log /tmp/0529/0534/focused.log).
- ran: GOPROXY=off GOSUMDB=off task check -> exit 201 after go build, go vet and gofmt check passed; uncached tests failed only the two conflicting frozen assertions above (log /tmp/0529/0534/check.log).
