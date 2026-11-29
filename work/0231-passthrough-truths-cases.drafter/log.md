---
status: done
---
## State
Base: 752412a9bd494439645adac1cbf6d86f18f3cdb9
Done: all nine cases of architect 0221 task 2 are in
  internal/read/extract_test.go as eight new tests in the new
  "M9 passthrough truths" block: cases 1-8 each have their test, case 9 is
  the regression re-measure (below). Measured on the untouched tree: cases
  1, 3, 4, 5, 7, 8 RED for the intended reason (empty outline / meta-prescan
  mojibake / JSON prescan mojibake / 1024-byte fallback mojibake / BOM-eaten
  first section + empty outline / raw source); cases 2 and 6 GREEN as their
  case lines expect. Case 3 was corrected in place at runner direction from
  the `text/markdown; charset=utf-8` header (green today, no defect) to the
  same body served exactly `text/markdown` with no charset parameter (red
  today on the prescan), the declared header kept as a green sub-case - see
  "Contradiction" below. Case 9: every existing content-type pin re-measured
  green, and no existing pin needed correcting - no existing text/plain
  fixture passes the sniff (probe output below). Project gate: build ok, vet
  clean, gofmt clean, whole suite green except the six pinning tests that
  fail on the untouched tree. No git run: the drafter role forbids it and
  0229's precedent puts the commit with the runner (see "Not committed").
Blocked: -> (none; the case-3 contradiction was resolved by the correction,
  not smoothed over)

## Contradiction (case 3) - corrected in place at runner direction
As first written, case 3 specified `text/markdown; charset=utf-8` and
predicted today's measurement would be mojibake. Measured, it was GREEN:
x/net/html/charset.DetermineEncoding checks the Content-Type's charset
parameter BEFORE the meta prescan, so a declared `charset=utf-8` wins and
the body decodes correctly. That was reported at freeze rather than pinned
as something else; the defect fires only when the header carries no charset
parameter.

Correction (runner direction): the main fixture now serves the same body as
`text/markdown` with NO charset parameter - Content-Type exactly
"text/markdown" - keeping the same assertions (no mojibake, café/naïve/日本語
prose, populated outline, UTF-8 titles). One test, two subtests:

- `undeclared` ("text/markdown"): measured on the untouched tree 186 runes,
  content "cafÃ©, naÃ¯ve and æ—¥æœ¬èªž", outline [encoding-notes 1 106,
  a-sample-that-looks-like-markup 2 77] - RED for the prescan reason (the
  mojibake assertion fires on "Ã©"). Post-fix target (UTF-8 strict, no
  prescan) is 178 runes, outline [encoding-notes 1 98,
  a-sample-that-looks-like-markup 2 77], content equal to the body.
- `declared parameter` ("text/markdown; charset=utf-8"): measured 178
  runes, outline [98, 77], prose intact - GREEN today and under the
  contract (parameter honoured, prescan never reached), kept because the
  contract names both halves.

Old fixture -> new fixture: `pageResult(body, "text/markdown; charset=utf-8")`
-> `pageResult(body, "text/markdown")` for the main pin; the old header is
retained as the green sub-case. No other frozen test touched.

## Not committed
The task message asks for a commit on task/0230-passthrough-truths; the
drafter role instructions (and 0229's job text: "Do not run git; the runner
commits") reserve the commit and the tree check for the runner. No git
command beyond reading the branch name at the start. The working tree
carries exactly one modified file - internal/read/extract_test.go - and the
untracked work/0231-passthrough-truths-cases.drafter/ dir.

## Work
- read: work/0231-passthrough-truths-cases.drafter/job.md (whole)
- read: work/0231-passthrough-truths-cases.drafter/log.md
- read: work/0221-m9-bounded-truths.architect/job.md (80-180, 260-340: the
  task-2 contract and its case list)
- read: work/0230-passthrough-truths.runner/job.md (whole), log.md (whole -
  only the header, no decisions recorded yet)
- read: work/0229-shared-budget-fix-pin.drafter/{job.md,log.md} and
  work/0226-shared-budget-review-pins.drafter/log.md - the corrected-case /
  blocked-case idiom this log follows
- read: DESIGN.md 285-340 (the revised content-types block)
- read: DECISIONS.md:49 (the 2026-11-28 passthrough decision row)
- read: internal/read/extract.go (20-120, 255-400, 500-600: declaredMediaType,
  htmlMediaType, passthroughMediaType, buildPassthrough, sectionModel,
  document, decodeBody, plainBody)
- read: internal/read/views.go (1-430: ExtractView, budget, defaultPayload,
  outlinePayload, sectionPayload, forPayload)
- read: internal/read/extract_test.go (1-40, 3380-4400: pageResult,
  checkBodyVerbatim, the whole TestExtractContentType* family,
  contentTypedSectionView, the marker helpers)
- read: $(go env GOMODCACHE)/golang.org/x/net@v0.63.0/html/charset/charset.go
  (DetermineEncoding/NewReader: BOM, then the Content-Type parameter, then
  the meta prescan, then the 1024-byte UTF-8/windows-1252 fallback - the
  order case 3's measurement contradicts)
- ran: grep for the mdsniff/jsonsniff/mlate/jsonlate/mdbom/rootless fixture
  names -> none exist in the tree; all fixtures built here from the case
  lines
- changed: internal/read/extract_test.go - added the "M9 passthrough
  truths" block (8 fixtures, 8 tests, cases 1-8 of the case list) after
  TestExtractContentTypeMarkdownSectionHeadingOverCap; no existing line
  altered, no existing pin corrected (case 9 measured that none needs it)
- ran: go test ./internal/read/ -run TestMeasurePassthrough -v (temporary
  probe, deleted) -> per-fixture measurements, all listed under "Lint"
- ran: go test ./internal/read/ -run TestProbeSniffShape -v (temporary
  probe, deleted) -> ATX-heading / fence counts per fixture, all listed
  under "Case 9"
- read: internal/read/extract_test.go (4238-4438, 4478-4553: case 3 and
  the block's table idiom), internal/read/extract.go (decodeBody,
  buildPassthrough, declaredMediaType - confirmed the untouched tree)
- ran: go test ./internal/read/ -run TestProbeCase3Headers -v (temporary
  probe, deleted) -> per-header measurement of the case-3 body: text/markdown
  186 runes, mojibake, outline [encoding-notes 1 106, a-sample... 2 77];
  text/markdown; charset=utf-8 178 runes, UTF-8 prose, outline [98, 77];
  text/plain; charset=utf-8 178 runes, outline []
- changed: internal/read/extract_test.go - case 3 corrected in place:
  fixture served exactly "text/markdown" (no charset parameter) with the
  old "text/markdown; charset=utf-8" header kept as a green sub-case; the
  test turned into a two-row table with the same assertions; fixture and
  test comments updated to the measured pre/post numbers. No other test
  touched.
- ran: go test ./internal/read/ -run 'TestExtractContentType(PlainMarkdownSniff|
  PlainSingleHashVerbatim|MarkdownMetaCharset|JSONMetaCharset|LateNonASCII|
  DeclaredLabel|BOMStripped|CommaListKeepsHTML)' -v -count=1 -> 2 PASS
  (PlainSingleHashVerbatim, DeclaredLabel), MarkdownMetaCharset undeclared
  RED on "Ã©" and declared-parameter PASS, the other four RED - each
  failure message the intended reason
- ran: go test ./internal/read/ -count=1 -> exactly the six pinning tests
  fail (case 3 now among them)
- ran: go build ./... && go vet ./... && gofmt -l . -> build ok, vet clean,
  gofmt no output
- ran: go test ./... -count=1 -> cli, config, egress, instance, runtime,
  search, state all ok; internal/read fails on the six pinning tests only

## Lint (every fixture measured through read.Extract / read.ExtractView)
Case 1 fixture githubRawMarkdownBody (text/plain; charset=utf-8):
  today outline [], content 477 runes = the body verbatim, content_type
  echoed, title/lang empty. Target (same body as text/markdown): outline
  [release-checklist 1 136, preparing-the-branch 2 224,
  publishing-the-notes 2 112]; --section publishing-the-notes -> sections
  [{publishing-the-notes 2 112}], content 113 runes = chunk + newline;
  --for "measurement table" -> sections [{publishing-the-notes 2 112}],
  same 113-rune content. Pinned numbers = the text/markdown measurements.
Case 2 fixture plainSingleHashBody: content 153 runes verbatim, outline [],
  title/lang empty, content_type echoed - green today.
Case 3 fixture markdownMetaCharsetBody (corrected: served exactly
  "text/markdown", no charset parameter): today 186 runes, content
  "cafÃ©, naÃ¯ve and æ—¥æœ¬èªž", outline [encoding-notes 1 106,
  a-sample-that-looks-like-markup 2 77] - RED on the mojibake assertion.
  Post-fix target 178 runes, outline [encoding-notes 1 98,
  a-sample-that-looks-like-markup 2 77], content = the body. Declared
  sub-case ("text/markdown; charset=utf-8"): 178 runes, outline [98, 77],
  prose UTF-8 - green today and under the contract.
Case 4 fixture jsonMetaCharsetBody (application/json): today 133 runes,
  content "ZÃ¼rich", "cafÃ©" (prescan reads the single-quoted meta).
  Post-fix target 131 runes = the body verbatim, outline []. The
  double-quoted form (charset=\"windows-1252\") was measured too: it stays
  green today because a JSON string cannot carry an unescaped quote and
  the escaped value is not a declaration the prescan reads - hence the
  single-quoted HTML form.
Case 5 fixtures: lateMarkdownBody() 1270 bytes, first non-ASCII byte at
  offset 1231 (beyond the 1024-byte window), today 1270 runes with
  "cafÃ©"; post-fix 1269 runes, outline [late-rune-note 1 1268].
  lateJSONBody() 1380 bytes, first non-ASCII byte at offset 1360, today
  1380 runes with "cafÃ©"; post-fix 1379 runes, outline [].
Case 6 fixture plainWindows1252Body (52 bytes, one raw 0xE9, header
  text/plain; charset=windows-1252): content "Café notes for the operator:
  the label is honoured.\n", 52 runes - green today.
Case 7 fixture markdownBOMBody: today as text/markdown outline
  [{second-section 2 47}] and content carrying U+FEFF (131 runes); today
  as text/plain outline [], same leaked BOM. Post-fix target from the
  BOM-stripped body as text/markdown: outline
  [first-section-after-the-bom 1 80, second-section 2 47], content 130
  runes = the stripped body verbatim, no U+FEFF.
Case 8 fixture simplePage with header "text/html, text/plain": today the
  whole 491-rune raw source as content, outline [], title/lang empty.
  HTML pipeline target (same page as text/html): content 182 runes
  "## Service\n\n...\n\n## Usage\n\n...\n", title "Sample Page", lang
  "en", outline [service 2 96, usage 2 83].

## Case 9 (regression re-measure, sniff probe over every fixture body)
plainHardBreakBody        headings=1 fences=0 sniff=false
plainCascadeBody          headings=0 fences=0 sniff=false
"tiny notes\n"            headings=0 fences=0 sniff=false
""                        headings=0 fences=0 sniff=false
plainHashLineOverCapBody  headings=1 fences=0 sniff=false
plainHashSingleNewlineBody headings=1 fences=0 sniff=false
plainForHashLineOverCap   headings=1 fences=0 sniff=false
plainForHashSingleNewline headings=1 fences=0 sniff=false
jsonConfigBody            headings=0 fences=0 sniff=false
So no existing text/plain pin (nor the application/json one) reaches the
markdown branch under the new sniff: none is corrected in place, and every
existing content-type pin re-measured green in the full run (text/html
fixtures unchanged - the HTML branch keeps charset.NewReader, no edit
touches it).

## New-case results on the untouched tree
RED   TestExtractContentTypePlainMarkdownSniff   outline [], want the three
      headings - the empty outline PLAN M8's acceptance line contradicted
RED   TestExtractContentTypeJSONMetaCharset      "ZÃ¼rich"/"cafÃ©": the meta
      prescan runs on application/json
RED   TestExtractContentTypeLateNonASCII          both subtests: "cafÃ©" from
      the 1024-byte windows-1252 fallback
RED   TestExtractContentTypeBOMStripped          text/markdown loses the
      first section (outline [second-section]) and leaks U+FEFF;
      text/plain has no outline at all
RED   TestExtractContentTypeCommaListKeepsHTML   491-rune raw source as
      content instead of the 182-rune rendering
GREEN TestExtractContentTypePlainSingleHashVerbatim  (case 2: expected green)
GREEN TestExtractContentTypeDeclaredLabel           (case 6: already honoured
      by charset.NewReader; the contract keeps it)
RED   TestExtractContentTypeMarkdownMetaCharset     (case 3, undeclared
      subtest: "cafÃ©" / 186 runes from the meta prescan; declared-parameter
      subtest green as pinned)
