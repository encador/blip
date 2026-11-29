---
agent: writer
files:
  - internal/read/extract.go
---

## Why

Architect job 0221, task 2, executed by runner 0230: the passthrough
branch's truths are pinned red in
`internal/read/extract_test.go` (commit 739ffc2) — six failing tests:
`TestExtractContentTypePlainMarkdownSniff`,
`TestExtractContentTypeMarkdownMetaCharset` (undeclared subtest),
`TestExtractContentTypeJSONMetaCharset`,
`TestExtractContentTypeLateNonASCII`,
`TestExtractContentTypeBOMStripped`,
`TestExtractContentTypeCommaListKeepsHTML`. This job turns them
green in `internal/read/extract.go` — and only there.

The contract (DESIGN §7 content types, revised 2026-11-28) and the
runner's settled decisions
(work/0230-passthrough-truths.runner/log.md):

- **Media-type token.** `declaredMediaType` is unchanged (Content-Type
  up to `;`, trimmed, lowercased). It is a recognized `type/subtype`
  token only when it is exactly one `token/token`: a single `/`, both
  parts non-empty, every character an RFC 7231 token char — no commas,
  no spaces. Absent, comma lists (`text/html, text/plain`) and garbage
  are unrecognized → the HTML pipeline (with `text/html` and
  `application/xhtml+xml` as today). A recognized token that is
  neither HTML, another `text/*`, nor `application/json` is refused
  `unsupported_type` as today.
- **Passthrough decode.** The declared `charset` parameter only:
  parse the Content-Type after `;` (case-insensitive `charset=`, value
  trimmed, surrounding double quotes stripped). A label
  `charset.Lookup` decodes → `charset.NewReaderLabel`; anything else
  (absent, empty, unknown) → UTF-8: strip a leading UTF-8 BOM
  (EF BB BF); if the body is still invalid UTF-8, emit the bytes as
  fetched (never fail the read on a decode, never invent mojibake —
  the HTML branch's precedent). After every decode, strip a leading
  U+FEFF before any sniff, split or preamble. `charset.NewReader` with
  its meta prescan lives in the HTML branch alone — passthrough never
  reaches it.
- **Markdown sniff.** Runs only on `text/plain` and `text/x-plain`
  bodies, after the decode: at least one ATX heading line (≤3 leading
  spaces, 1–6 `#`, then a space or end of line) plus at least one
  fenced line (≤3 leading spaces, then a run of 3+ backticks or
  tildes) or a second ATX heading line. Passing → the same markdown
  branch as `text/markdown` (`splitSections` + `sectionModel`);
  failing → verbatim preamble with an empty outline.

## Do

Implement the above in `internal/read/extract.go`. Everything you need
lives in the decode/branch half of the file: `declaredMediaType`,
`htmlMediaType`, `passthroughMediaType`, `buildPassthrough`,
`decodeBody`. Notes:

- `decodeBody` (the HTML branch) keeps its `charset.NewReader` call
  unchanged. Introduce a separate passthrough decode — the acceptance
  grep is that `charset.NewReader` reaches no passthrough media type.
- Keep `buildPassthrough`'s existing empty-body (`empty`) and
  `text/markdown` / `text/x-markdown` behaviour; add the
  sniff-passing `text/plain` / `text/x-plain` path to the same
  markdown branch, with the sniff failing paths keeping today's
  verbatim shape (preamble trimmed of trailing newlines, `outline`
  the always-present empty list).
- **Scope guard:** task 4 of the same architect job owns the body
  thresholds in this file next (`buildExtraction`'s
  `plainBody(markdown) < bodyThreshold` block and the
  `extractionFailure`/needs_js half). Do not edit that block, the
  constants, or anything outside the media-type classification,
  decode and passthrough branch. `internal/read/slug.go`,
  `views.go` and every other file are out of scope.

Run the frozen suite until the six tests pass and the rest stays
green; the gate is `go build ./... && go vet ./... && gofmt -l . &&
go test ./... -count=1`. Do not commit; the runner commits. Fill your
`log.md` (`## State`, `## Work`, `## Decisions`) as you go.

## Read

- work/0231-passthrough-truths-cases.drafter/log.md — the fixtures,
  the measurements, the frozen pins
- internal/read/extract_test.go — the six failing tests and the
  existing content-type pins
- internal/read/extract.go — the branch and decode half you own
- DESIGN §7's content-types block; work/0230-passthrough-truths.runner/log.md
- golang.org/x/net/html/charset (`Lookup`, `NewReaderLabel`)

## Done when

- the six frozen tests are green and the whole suite is green
- the project gate runs clean
- `charset.NewReader` reaches no passthrough media type (grep-level
  true), and the threshold block is untouched

## Stop if

- a frozen pin cannot be made green without contradicting another
  frozen pin (report both — that is the runner's escalation)
- the scope guard forbids a change the contract requires (report
  what and why)
