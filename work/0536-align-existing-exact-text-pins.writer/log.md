---
status: done
---
## State
Base: 9cf0ddbade270f99914384ec745b97ffc9744c3b
Done: Updated the two conflicting exact-text assertions and related prose in the named cases; targeted tests and `GOPROXY=off GOSUMDB=off task check` green; only those two test files changed.
Blocked: -
## Work
- read: work/0536-align-existing-exact-text-pins.writer/job.md - task instructions.
- read: work/0511-read-stress-followups.architect/job.md - Task 3 scope and exact-text rules.
- read: internal/read/extract_test.go - TestExtractLinearCapKeepsWholeSections and linearCapSectionsBody fixture.
- read: internal/cli/read_test.go - TestReadPassthroughNeedsJSKeyPresentAndFalse.
- changed: internal/read/extract_test.go - updated TestExtractLinearCapKeepsWholeSections expected chars 1 356 889 -> 1 356 890 and matching comment/messages; heading and outline pins untouched.
- changed: internal/cli/read_test.go - updated TestReadPassthroughNeedsJSKeyPresentAndFalse expected content to exact 29-rune no-LF text and comment; needs_js and content_type pins untouched.
- ran: `go test ./internal/read -run '^TestExtractLinearCapKeepsWholeSections$' -count=1; go test ./internal/cli -run '^TestReadPassthroughNeedsJSKeyPresentAndFalse$' -count=1` (baseline) -> both red as expected: chars 1356890 want 1356889; content no-LF want synthetic LF.
- ran: same targeted two tests after edits -> both pass.
- ran: `GOPROXY=off GOSUMDB=off task check` -> pass (build, test all packages).
