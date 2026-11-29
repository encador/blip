---
status: done
---
## State
Base: 739ffc2d9d5886603ef41e37e238bb71cd95760c
Done: all six frozen tests green (PlainMarkdownSniff, MarkdownMetaCharset
  both subtests, JSONMetaCharset, LateNonASCII both subtests, BOMStripped
  both subtests, CommaListKeepsHTML) and the whole suite green; project gate
  (`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`)
  clean; `charset.NewReader` reaches no passthrough media type (grep: the
  call sits in `decodeBody` only, which `buildExtraction`'s HTML half calls;
  `buildPassthrough` calls `decodePassthrough`); the body-threshold block,
  the constants and every file beyond internal/read/extract.go untouched.
Blocked: -

## Work
- read: work/0232-passthrough-truths-impl.writer/job.md (whole - the task,
  the contract, the scope guard, the acceptance)
- read: work/0232-passthrough-truths-impl.writer/log.md (the stamped header)
- read: work/0231-passthrough-truths-cases.drafter/log.md (whole - the
  fixtures, the measured pre/post numbers, the case-9 sniff probe that
  proves no existing text/plain pin reaches the markdown branch, and the
  case-3 correction)
- read: work/0230-passthrough-truths.runner/log.md (whole - header only, no
  decisions recorded there; the contract in the job file is what I followed)
- read: DESIGN.md 288-332 (the revised content-types block and the
  extraction notes' "heading line carries ≤3 leading spaces" rule, which the
  sniff's indentation guard mirrors)
- read: DECISIONS.md 40-60 (the 2026-11-28 passthrough row: declared
  parameter only, no prescan, no windows-1252 fallback, BOM stripped, the
  conservative text/plain test, the unrecognized-token rule)
- read: internal/read/extract.go 1-130 (buildExtraction, the threshold block,
  the branch dispatch), 255-345 (declaredMediaType, htmlMediaType,
  passthroughMediaType, buildPassthrough, sectionModel), 505-585
  (decodeBody), 585+ (plainBody)
- read: internal/read/extract_test.go 1-40 (pageResult, simplePage),
  3399-3415 (checkBodyVerbatim), 3426-3800 (the existing content-type pins
  the new code must not disturb: plainHardBreakBody's one "# " line,
  plainCascadeBody, markdownGuide, jsonConfigBody, pdf/png/octet-stream
  refusals, absent header), 4238-4700 (the M9 block: the six frozen tests
  and their fixtures)
- read: internal/read/slug.go 78-150 (splitSections, atxHeading - reused by
  the sniff rather than reimplemented), internal/read/rank.go 275-315
  (fenceStart/fenceEnds - read for the fence shape, not reused: the sniff
  asks only whether a fenced line exists, and `fenceStart` trims all
  indentation, so it cannot enforce the ≤3-space rule)
- read: $(go env GOMODCACHE)/golang.org/x/net@v0.63.0/html/charset/charset.go
  20-140 (Lookup returns (nil, "") for an unknown label; NewReaderLabel
  errors on nil; DetermineEncoding's BOM → parameter → prescan → 1024-byte
  fallback order, which is exactly what the passthrough decode must not
  inherit)
- changed: internal/read/extract.go - added mediaTypeToken/isToken and
  narrowed htmlMediaType to "not a recognized type/subtype token → HTML
  pipeline", so declaredMediaType is unchanged and a comma list or garbage
  no longer slips into passthrough (CommaListKeepsHTML)
- changed: internal/read/extract.go - buildPassthrough now decodes through
  the new decodePassthrough (declared charset label via charset.Lookup +
  charset.NewReaderLabel, else UTF-8 as fetched, then an EF BB BF strip) and
  routes text/markdown|text/x-markdown plus a sniff-passing
  text/plain|text/x-plain body to splitSections + sectionModel; the failing
  and non-markdown paths keep the verbatim preamble (TrimRight "\n") and the
  always-present empty outline
- changed: internal/read/extract.go - added markdownSniff (≤3 leading spaces,
  1-6 # then space/tab/EOL via the existing atxHeading; a fenced line of 3+
  backticks or tildes at ≤3 spaces; pass on ≥1 heading plus a fence or a
  second heading), fenceLine, declaredCharset (case-insensitive charset= over
  the semicolon-separated parameters, trimmed, surrounding double quotes
  stripped; absent/empty → UTF-8)
- changed: internal/read/extract.go - decodeBody's doc comment now says it is
  the HTML branch's decode; its charset.NewReader call is byte-identical
- ran: go build ./... -> ok
- ran: go test ./internal/read/ -run 'TestExtractContentType(PlainMarkdownSniff|PlainSingleHashVerbatim|MarkdownMetaCharset|JSONMetaCharset|LateNonASCII|DeclaredLabel|BOMStripped|CommaListKeepsHTML)' -count=1 -> ok (0.004s), all eight content-type tests of the M9 block green
- ran: go test ./internal/read/ -run 'TestExtractContentType(PlainMarkdownSniff|MarkdownMetaCharset|JSONMetaCharset|LateNonASCII|BOMStripped|CommaListKeepsHTML)$' -v -count=1 -> PASS for all six named tests and all four subtests (MarkdownMetaCharset/undeclared and /declared_parameter, LateNonASCII/markdown and /json, BOMStripped/text%2Fmarkdown and /text%2Fplain)
- ran: go test ./internal/read/ -run 'TestExtractContentType' -count=1 -> ok, every existing content-type pin still green (this is the case-9 regression half: plainHardBreakBody's "# not a heading" line counts one heading and no fence, so it fails the sniff and stays verbatim)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build ok, vet clean, gofmt no output, every package ok (cli, config, egress, instance, read, runtime, search, state)
- ran: grep -n 'charset.NewReader\|decodeBody(\|decodePassthrough(' internal/read/*.go -> charset.NewReader only at extract.go:623 inside decodeBody; decodeBody called only at extract.go:75 (the HTML half of buildExtraction); buildPassthrough calls decodePassthrough at extract.go:342. No passthrough path reaches charset.NewReader
- ran: grep -n 'plainBody(markdown) < bodyThreshold' -A 8 internal/read/extract.go -> block byte-identical to the job's "do not edit" region, and the constants (defaultMaxChars, maxStartTags, bodyThreshold) untouched
- changed: work/0232-passthrough-truths-impl.writer/log.md - this log

## Decisions
- Sniff shape: heading/fence counting is stateless over the lines rather than
  a fence state machine, because a heading inside a fence implies a fence,
  which already satisfies the "fence or second heading" OR - so fence
  atomicity cannot change the pass/fail answer. Headings reuse slug.go's
  atxHeading (after the ≤3-space strip) so the sniff and the splitter agree
  on what a heading line is.
- Fence detection is a local fenceLine, not rank.go's fenceStart: fenceStart
  TrimSpaces the whole line, so a 4-space-indented run would count as a
  fence, contradicting the contract's "≤3 leading spaces". The sniff only
  needs "a fenced line exists", not the opening/closing run pairing.
- UTF-8 fallback needs no utf8.Valid branch: with no transcoding on that
  path, invalid UTF-8 is already "emitted as fetched", which is the contract's
  outcome; a validation branch would only add an unused distinction.
- BOM stripping is one bytes.TrimPrefix of the EF BB BF byte sequence and
  runs after both decode paths: any decoder that yields UTF-8 (including
  UTF-16) encodes U+FEFF as those bytes, so the "strip a leading U+FEFF after
  every decode" rule is covered without a second rune-level check.
- htmlMediaType keeps its "unrecognized → HTML" shape and gains only the
  token test; passthroughMediaType is left alone because it is now only ever
  called with a recognized token (mediaTypeToken + the text/ prefix implies a
  non-empty token subtype).
