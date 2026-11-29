---
status: done
---
## State
Base: 6b80b31beef4c3f5f1534c933eba648742ebb95c
Done: the three red pins (CommaInParameterKeepsHTML, ImageCommaKeepsHTML, SpanNotFence) are
green and the four neighbouring green pins from the same review round stay green; the whole
suite is green and the project gate (`go build ./... && go vet ./... && gofmt -l . &&
go test ./... -count=1`) runs clean. Only internal/read/extract.go was written; nothing
committed (the runner commits).
Blocked: -
## Work
- read: work/0235-passthrough-truths-fix.writer/job.md
- read: work/0235-passthrough-truths-fix.writer/log.md (the Base stamp)
- read: work/0234-passthrough-truths-review-pins.drafter/log.md (the seven fixtures, their
  measured facts on HEAD e84e93b, and the failure text each red pin prints)
- read: work/0233-passthrough-truths-review.reviewer/log.md (findings 1 and 2, the
  uncovered cases the pins were built from)
- read: internal/read/extract.go (buildExtraction, declaredMediaType, mediaTypeToken,
  isToken, htmlMediaType, passthroughMediaType, buildPassthrough, markdownSniff,
  fenceLine, sectionModel; the surrounding payload helpers only as far as their names)
- read: internal/read/extract_test.go (the seven review pins 4708-4990; the frozen
  content-type block above them via grep for the comma-list / image/png literals, to
  check the fix does not touch a pin expecting a refusal)
- ran: grep for fenceLine / markdownSniff / declaredMediaType / mediaTypeToken /
  htmlMediaType / passthroughMediaType across the tree -> no call site outside
  extract.go, so both changes stay internal to the file
- changed: internal/read/extract.go - added `commaContentType(contentType string) bool`
  (a comma anywhere in the raw header) and gated the passthrough/refusal branch on
  `!htmlMediaType(mediaType) && !commaContentType(fr.ContentType)`, so
  "text/plain; charset=utf-8, text/html" and "image/png; x, text/html" both fall through
  to the HTML pipeline and the pre-";" cut can no longer hide a comma (finding 1); noted
  the raw-header judgement on buildExtraction and declaredMediaType.
- changed: internal/read/extract.go - `fenceLine` now returns the fence character and
  run length and enforces the CommonMark shape (3+ backticks whose remainder carries no
  backtick, or 3+ tildes), so a line-start code span is no fence while "```go" stays
  one; added `fenceClose(line, mark, run)` (same character, at least as long, nothing
  else but spaces/tabs) and made `markdownSniff` fence-aware: once a fence opens its
  lines are skipped to the close, so a "#" line inside a fence is never counted as the
  sniff's heading (finding 2); both function doc comments rewritten to the new rule.
- ran: `go test ./internal/read -run 'TestExtractContentType(CommaInParameterKeepsHTML|
  ImageCommaKeepsHTML|SpanNotFence|FencedHeadingOnly|QuotedCharsetLabel|
  PlainCaseAndXPlain|BOMOnlyEmpty)$' -count=1 -v` -> PASS on all seven (the four green
  twins included), ok github.com/encador/blip/internal/read 0.004s
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> build
  clean, vet clean, gofmt no hits, every package ok (cli, config, egress, instance,
  read, runtime, search, state); no test file touched, the body-threshold block in
  buildExtraction, slug.go and views.go left alone.

## Notes on the fix

- Comma rule: judged on `fr.ContentType` (the raw value), not on the pre-";" media type
  `declaredMediaType` returns - that string only drives the media-type class once the
  header is recognized. Absent header still yields "" -> htmlMediaType true, and a bare
  "image/png" still refuses with the same message (frozen case 6), because neither
  carries a comma.
- Fence rule: the ≤3-space indent gate stays where it was, so `fenceLine` still receives
  the line with its indentation stripped; `fenceClose` therefore needs no indent logic.
  An indent>3 line inside a fence is skipped as before, which matches CommonMark (a
  closing fence may carry at most three spaces).
