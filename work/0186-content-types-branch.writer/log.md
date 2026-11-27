---
status: done
---
## State
Base: 2104764355593581987c5d42b597ad46480c5a3b
Done: the content-type branch landed in the three named files; all 13 frozen `TestExtractContentType*` cases green and the full project gate green
Blocked: -
## Work
- read: work/0186-content-types-branch.writer/job.md - the task
- read: work/0186-content-types-branch.writer/log.md - the opened log
- read: DESIGN.md §7 content-types block and the taxonomy row (unsupported_type, exit 5) - the contract the branch implements
- read: DECISIONS.md 2026-11-27 content-types entry (via grep) - branch rules and the measured D4/D5 evidence
- read: work/0173-m8-defects.architect/job.md task 2 - the contract, acceptance and case list
- read: internal/read/extract_test.go (the new content-type block) - the frozen cases and their helper expectations (pageResult, checkBodyVerbatim, marker/cap helpers)
- read: internal/read/extract.go, internal/read/model.go, internal/read/cli/read.go - the files to change
- read: internal/read/slug.go (splitSections, assemble, capCascade, capCutOne, joinParts) - to confirm the passthrough preamble rides the existing cascade and that joinParts adds the one terminating newline
- read: internal/read/views.go - to confirm sectionPayload/outlinePayload consume ex.sections/ex.outline, so raw markdown chunks need no view fork
- changed: internal/read/model.go - added `CodeUnsupportedType = "unsupported_type"` with the DESIGN §7 taxonomy comment (PDF-led class, images/video/octet-stream, message names the media type)
- changed: internal/read/extract.go - buildExtraction now resolves the declared media type (Content-Type up to `;`, trimmed, lowercased) before html.Parse: text/html, application/xhtml+xml, absent and no-slash values fall through to the existing HTML pipeline untouched; other text/* and application/json go to the new buildPassthrough (charset-decoded verbatim body as the headingless preamble, empty meta/links, no start-tag guard, no body thresholds, blank body -> CodeEmpty); text/markdown and text/x-markdown run splitSections on the raw body and populate sections/outline; everything else returns CodeUnsupportedType naming the media type (never the body). Factored the shared outline construction into sectionModel so the HTML and markdown branches build identical model entries. The 5 MiB cap is untouched in fetch.go.
- changed: internal/cli/read.go - mapped CodeUnsupportedType to exitReadUpstream (exit 5) and named it in the exit-5 class comment
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./internal/read/ -run 'TestExtractContentType' -count=1 -> ok, no build/vet/gofmt output
- ran: go test ./internal/read/ -run 'TestExtractContentType' -count=1 -v -> all 13 cases PASS (PlainVerbatim, PlainCapCascade, MarkdownModel, MarkdownSection, JSONVerbatim, PDFRefused, ImageRefused, OctetStreamRefused, HTMLBranchParses, AbsentKeepsHTML, UnrecognizedKeepsHTML, PlainSkipsBodyThresholds, EmptyBodyRefused)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> GATE GREEN: build/vet clean, gofmt -l empty, every package ok (cli, config, egress, instance, read, runtime, search, state); no failures
