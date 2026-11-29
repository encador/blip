---
status: done
---
## State
Base: e84e93b487000bfd483b4e1c4dfa99e0fa632165
Done: the five reviewer-uncovered cases exist in internal/read/extract_test.go as
seven pins (case 1 split into its two headers, case 5 into its twin headers and
its BOM-only half), each measured through read.Extract on HEAD e84e93b before
freezing. The gate runs with only the intended reds: case 1a (finding 1, passthrough
dumps raw source), case 1b (finding 1, unsupported_type refusal), case 2 (finding 2,
span sniffed as a fence, outline [{setup 1 Setup 39}]). Cases 3-5 pin green as
measured. No file outside the job's `files:` and this log was written; nothing
committed (scratch measurement probe was removed before freeze).
Blocked: -
## Work
- read: work/0234-passthrough-truths-review-pins.drafter/job.md
- read: work/0234-passthrough-truths-review-pins.drafter/log.md
- read: work/0233-passthrough-truths-review.reviewer/log.md
- read: work/0230-passthrough-truths.runner/log.md (headers only: its ## Decisions section is empty at HEAD)
- read: internal/read/extract.go (head; declaredMediaType, mediaTypeToken, htmlMediaType,
  passthroughMediaType, buildPassthrough, markdownSniff, fenceLine, decodePassthrough,
  declaredCharset, decodeBody, readPageMeta)
- read: internal/read/slug.go (splitSections, atxHeading - the sniff-to-outline path the
  reviewer left unread)
- read: internal/read/model.go (Document fields, the code constants)
- read: internal/read/fetch_test.go (fetchErr helper)
- read: internal/read/extract_test.go (simplePage/pageResult at the head; the M8 content-type
  block 3370-3900; the F1-F4 follow-up pins 3900-4240; the M9 passthrough block 4235-4700)
- changed: internal/read/extract_test.go - inserted one block (263 lines) after the frozen
  comma-list case, before the D3 wrapper section: the case/measurement header comment, two
  header consts, and seven pins: TestExtractContentTypeCommaInParameterKeepsHTML,
  ...ImageCommaKeepsHTML, ...SpanNotFence, ...FencedHeadingOnly, ...QuotedCharsetLabel,
  ...PlainCaseAndXPlain (two subtests), ...BOMOnlyEmpty. No existing line touched
  (diff against the pre-edit copy: 4707a4708,4969 only).
- ran: (scratch probe, now removed) `go test ./internal/read -run TestZZProbe0234 -v` ->
  every fixture's measured facts, recorded per case below.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` ->
  build clean, vet clean, gofmt no hits; internal/read FAILs on exactly the three intended
  pins, every other package ok (cli, config, egress, instance, runtime, search, state).

## Measurements (real pipeline on HEAD e84e93b, before freezing)

- Case 1a `text/plain; charset=utf-8, text/html` + simplePage -> PASSTHROUGH (red, finding 1):
  title "", lang "", outline [], chars 491, content the raw source beginning
  "<!doctype html>\n<html lang=\"en\">..." - declaredMediaType cuts at ";" so the comma is
  never seen. Frozen want: HTML pipeline (title "Sample Page", lang "en", outline
  service/usage, the 182-rune markdown rendering - the numbers the frozen comma-list case
  already pins for this page). Failure at run: "content \"<!doctype html>...\", want the HTML
  branch's markdown rendering \"## Service...\"".
- Case 1b `image/png; x, text/html` + simplePage -> REFUSED unsupported_type "read does not
  extract the media type \"image/png\"" (red, finding 1). Frozen want: HTML pipeline, the
  payload byte-identical to the same page with no Content-Type. Failure at run: "a
  comma-bearing Content-Type must keep the HTML pipeline, not refuse: unsupported_type...".
- Case 2 `# Setup\n\n```npm install``` installs it.\n` (40 runes, text/plain) -> MARKDOWN
  BRANCH (red, finding 2): outline [{ID:setup Level:1 Title:Setup Chars:39}], content
  "# Setup\n\n```npm install``` installs it.\n", chars 40. Frozen want: verbatim, outline [].
  Failure at run: "outline [{setup 1 Setup 39}], want empty: a code span is not a fence".
  (Content is byte-identical on both branches for this fixture, so the red is on the outline.)
- Case 3 "```\n# not a heading\n```\n\ntail prose\n" (36 runes, text/plain) -> verbatim,
  outline [], chars 36, truncated false (green; pinned as measured).
- Case 4 `text/plain; charset="windows-1252"` + "Caf\xe9 notes: the quoted label is
  honoured.\n" -> content "Café notes: the quoted label is honoured.\n", chars 42, outline [],
  header echoed (green; pinned as measured).
- Case 5 "TEXT/PLAIN; charset=utf-8" and "text/x-plain; charset=utf-8" + two-heading body
  (62 runes) -> markdown branch, outline [{alpha 1 Alpha 29} {bravo 1 Bravo 30}], content
  verbatim, chars 62 (green; pinned as measured).
- Case 5b BOM-only "\xEF\xBB\xBF" as `text/plain; charset=utf-8` -> Error code "empty",
  message "nothing extractable on the page" (green; pinned as measured).

## Case list -> pin map (no assertion outside a case line)

1. comma in the parameter section -> 1a TestExtractContentTypeCommaInParameterKeepsHTML
   (title, outline, rendered markdown, no raw markup), 1b ...ImageCommaKeepsHTML (HTML
   payload equal to the absent-header run).
2. span, not fence -> ...SpanNotFence (checkBodyVerbatim, span intact, outline []).
3. fenced heading only -> ...FencedHeadingOnly (checkBodyVerbatim, outline []).
4. quoted charset label -> ...QuotedCharsetLabel (é decoded, 42 runes).
5. case and the x-plain twin -> ...PlainCaseAndXPlain (two subtests, outline populated);
   BOM-only -> ...BOMOnlyEmpty (CodeEmpty).
