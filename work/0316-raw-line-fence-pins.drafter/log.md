---
status: done
---
## State
Base: 7ad936922b9f79b8cea72871082aebc0a967e7ca
Done: All four cases transcribed into the allowed test files; case 1/2/4 extract pins and case 1/2/3 CLI --for pins added; every red subtest fails for its intended baseline and the unfenced negative control is green.
Blocked: -
## Work
- read: work/0316-raw-line-fence-pins.drafter/job.md, work/0316-raw-line-fence-pins.drafter/log.md, work/0308-read-bounds-and-fences.architect/job.md, /home/pi.guest/.pi/agent/skills/jobs/SKILL.md
- read: internal/read/extract_test.go, internal/cli/read_test.go, internal/cli/cli_test.go
- read: internal/read/extract.go, internal/read/slug.go, internal/read/rank.go, internal/read/views.go
- changed: internal/read/extract_test.go - added TestExtractRawLineFenceMarkdownViews (case 1 LF/CRLF default+outline), TestExtractRawLineFencePlainSniff (case 2 default+outline), TestExtractRawLineFenceIndentedMarkerCap (case 4 four spaces and leading tab), plus the case 1 fixture helper; existing real-fence pins untouched.
- changed: internal/cli/read_test.go - added TestReadForRawLineFenceQueries with case 1 LF, case 1 CRLF, case 2 text/plain, case 3 headingless fence, and the case 3 unfenced no_match control, in their own subtests.
- ran: `go test ./internal/read -overlay /tmp/0316/overlay-read.json -run TestMeasureReadPins -count=1 -v` -> lint measured through read.Extract/ExtractView: case 1 LF and CRLF default+outline ids [opening not-a-section] (closing missing), default content still carries "## Not a section"; case 1 --for fencedtoken no_match. case 2 text/plain default+outline [opening not-a-section], --for no_match. case 3 headingless --for no_match; unfenced paragraph --for no_match. case 4 spaces and tab content only "… 1 paragraphs omitted (334 chars)\n", outline [], truncated true.
- ran: `go test ./internal/cli -overlay /tmp/0316/overlay-cli.json -run TestMeasureCLIPins -count=1 -v` -> lint measured through the public read command: case 1 LF, case 1 CRLF, case 2 text/plain, case 3 headingless fence each exit 3 no_match; case 3 unfenced paragraph exit 3 no_match.
- ran: `go test ./internal/read -run TestExtractRawLineFence -count=1 -v` -> red as intended: LF/CRLF default and outline wrong outline ids; text/plain default and outline wrong outline; four-space and tab cap cases marker-only. Measured failing text: "outline ids [opening not-a-section]", "outline [{opening 2 Opening 29} {not-a-section 2 Not a section 45}]", "content \"… 1 paragraphs omitted (334 chars)\\n\"".
- ran: `go test ./internal/cli -run TestReadForRawLineFenceQueries -count=1 -v` -> red as intended: case 1 LF/CRLF, case 2 and case 3 positive all exit 3 no_match; case 3 unfenced paragraph subtest PASS.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./internal/read ./internal/cli -run '^$' -count=1` -> clean: no vet or gofmt hits; both test packages compile.
- ran: `go test ./... -count=1` -> only the new red subtests fail (both test packages); every other package passes, so no existing pin was disturbed.
