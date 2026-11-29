---
status: done
---
## State
Base: 271767b53542eacf7f38a5da1a048ee62e3737d0
Done: the four reviewer-0236 uncovered cases pinned in internal/read/extract_test.go, each measured through the real read.Extract on HEAD 271767b; the project gate is green with no reds (all four measured to the contract, so all four are regression pins).
Blocked: -
## Work
- read: work/0237-passthrough-truths-fix-pins.drafter/job.md
- read: work/0237-passthrough-truths-fix-pins.drafter/log.md
- read: work/0236-passthrough-truths-fix-review.reviewer/log.md
- read: work/0230-passthrough-truths.runner/log.md (only the stamped header - the file carries no triage text)
- read: internal/read/extract.go (buildExtraction, declaredMediaType, mediaTypeToken, htmlMediaType, commaContentType, passthroughMediaType, buildPassthrough, markdownSniff, fenceLine, fenceClose, sectionModel, document)
- read: internal/read/extract_test.go (helpers pageResult/checkBodyVerbatim/shortContent, simplePage, the task-2 idiom and the 0234 review pins at 4663-4970)
- read: internal/read/model.go (Document fields and failure codes)
- changed: internal/read/extract_test.go - added the 0237 pin block after TestExtractContentTypeBOMOnlyEmpty: plainTildeFenceBody/TestExtractContentTypeFenceCloserSameCharacter (case 1), plainShortRunFenceBody/TestExtractContentTypeFenceCloserShorterRun (case 2), plainIndentedCloserBody/TestExtractContentTypeFenceIndentedCloser (case 3), plainQuotedCommaBody/TestExtractContentTypeCommaInQuotedParameterKeepsHTML (case 4), each with its measured HEAD facts in the fixture and case comments.
- ran: probe via `go test ./internal/read -run TestProbe0237* -overlay=/tmp/0237/overlay*.json` (a /tmp probe file mapped over the package; no repo file touched) -> the measurements below.
- ran: `go test ./internal/read -run 'TestExtractContentType(FenceCloserSameCharacter|FenceCloserShorterRun|FenceIndentedCloser|CommaInQuotedParameterKeepsHTML)$' -v -count=1` -> 4 PASS.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> exit 0; no vet output, no gofmt hit, every package ok.
## Measurements (real read.Extract, HEAD 271767b)
- case 1, "~~~\n# A\n```\n# B\n~~~\n" as text/plain; charset=utf-8 -> content byte-identical to the 20-rune body, chars 20, outline [], title "", lang "", truncated false, content_type echoed. The ``` line does not close the ~~~ fence, so the sniff refuses the body: verbatim. Matches the contract -> pinned green.
- case 2, "````text\n# Inner\n```\n# Still inner\n````\n" as text/plain; charset=utf-8 -> content byte-identical to the 40-rune body, chars 40, outline [], title "", lang "", truncated false, content_type echoed. The 3-backtick run does not close the 4-backtick fence: verbatim. Matches the contract -> pinned green.
- case 3, "```\n# A\n    ```\n# B\n" as text/plain; charset=utf-8 -> content byte-identical to the 20-rune body, chars 20, outline [], title "", lang "", truncated false, content_type echoed. The four-space line is no closer, "# B" stays fenced: verbatim. Matches the contract -> pinned green.
- case 4, two soft-wrapped prose lines (131 runes, no heading, no fence) as `text/plain; format="flowed, x"` -> HTML pipeline: content the 131-rune one-line rendering ("...this line and continues...", the wrap becomes a space), chars 131, outline [], title "", lang "", truncated false, content_type echoed; NOT the byte-identical body. Reference runs on the same body: absent Content-Type -> the identical 131-rune HTML rendering; text/plain -> the byte-identical 131-rune two-line body (the passthrough). Matches the contract -> pinned green.
- fixture note: a one-line 114-rune prose body measures byte-identical under both branches (HTML over plain prose renders the same text), so it cannot express the case's red condition; the soft wrap was chosen because it is still plain prose with no markdown-special character and makes the HTML render observably not the body.
