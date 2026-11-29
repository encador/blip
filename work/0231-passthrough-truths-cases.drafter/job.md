---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Architect job 0221, task 2: the "verbatim passthrough" branch is not
verbatim, and raw markdown served `text/plain` (the GitHub-raw class,
a first-class corpus row in the project's own measurement set) never
reaches the section model. Measured on this tree (2026-11-28
verification runs): a `text/markdown` body with `<meta charset=…>`
inside a code sample decodes to mojibake — the passthrough branch runs
`charset.NewReader`'s HTML semantics (meta prescan + windows-1252
fallback) on every media type; a leading BOM eats the first markdown
section and leaks into `content`; `Content-Type: text/html,
text/plain` slips past the branch and dumps raw HTML source as
`content`; `--outline` on a rootless.md-shaped `text/plain` URL
returns `outline: []`.

The contract (DESIGN §7 content types block, revised 2026-11-28) is
settled; this job pins it before any writer cycle. The runner's
implementation decisions, recorded in
work/0230-passthrough-truths.runner/log.md, settle what the contract
leaves open — pin against them:

- **Media-type token.** A Content-Type value (up to `;`, trimmed,
  lowercased — the existing `declaredMediaType`) is a recognized
  `type/subtype` token only when it is exactly one `token/token`: a
  single `/`, both parts non-empty, and every character a RFC 7231
  token char (`A-Z a-z 0-9 ! # $ & ' ^ _ - . + ` — no commas, no
  spaces). Everything else — absent, comma lists (`text/html,
  text/plain`), garbage — is unrecognized and keeps the HTML pipeline.
  A recognized token that is not `text/html`, `application/xhtml+xml`,
  another `text/*`, or `application/json` is refused
  `unsupported_type` as today.
- **Passthrough decode.** The declared `charset` parameter only:
  parsed from the Content-Type after `;` (case-insensitive `charset=`,
  value trimmed, surrounding double quotes stripped). A label
  `charset.Lookup` decodes is honoured via `charset.NewReaderLabel`;
  anything else — absent, empty, unknown — decodes as UTF-8 strict: a
  leading UTF-8 BOM is stripped and a body that is still invalid UTF-8
  is emitted as fetched (the HTML branch's precedent: never fail the
  read on a decode, never invent mojibake). A leading U+FEFF is
  stripped after every decode, before any sniff, split or preamble.
  The HTML branch alone keeps `charset.NewReader` with its meta
  prescan — passthrough never does.
- **The markdown sniff** runs only on `text/plain` (and
  `text/x-plain`) bodies, after the decode: at least one ATX heading
  line — ≤3 leading spaces, then 1–6 `#`, then a space or end of line
  — plus at least one fenced line (a line whose ≤3-space-indented
  start is a run of 3+ backticks or tildes) or a second ATX heading
  line. A body that passes feeds the same markdown branch as
  `text/markdown` (splitSections + sectionModel, so `--outline`,
  `--section`, `--for` work); a body that fails stays verbatim with an
  empty outline. Prose with a single leading `#` line and no fence
  stays verbatim.

## Do

Write the task-2 cases of architect job 0221 (its `job.md`, task 2
section) into `internal/read/extract_test.go`, following the existing
content-type idiom (`pageResult(body, contentType)`, the
`TestExtractContentType*` family, `contentTypedSectionView` for section
views, `checkBodyVerbatim` where it fits). Measure every fixture
through the real pipeline (`go test ./internal/read/ -run <Test>`) on
the untouched tree before pinning — AGENTS.md's fixture traps apply.

The nine cases:

1. **GitHub-raw class.** A rootless.md-shaped body (multiple ATX
   headings, prose, at least one fenced block, a `#`-line inside a
   fence that is not a heading) served `text/plain; charset=utf-8` →
   the markdown branch: outline populated with the real headings,
   `ExtractView` section view on one heading id works and returns the
   section's prose, content verbatim, `content_type` echoed, `--for`
   answerable. Measure today: `outline: []` — the pin must fail on
   today's tree for that reason.
2. **Conservative sniff, negative.** `text/plain` prose with exactly
   one leading `# ` line, no fence, no second heading → verbatim
   passthrough: content byte-identical to the body, `outline: []`,
   `title`/`lang` empty. (The existing
   `TestExtractContentTypePlainVerbatim` fixture has this shape —
   re-measure it green under the new contract and add the explicit
   single-hash case if its coverage is not already exact.)
3. **mdsniff.** A `text/markdown; charset=utf-8` body whose fenced
   code sample contains `<meta charset="windows-1252">`, with
   non-ASCII (e.g. `é`, a CJK rune) in the prose outside the fence →
   decoded UTF-8: no mojibake, headings and prose intact. Measure
   today: mojibake (the meta prescan wins) — pin fails today.
4. **jsonsniff.** An `application/json` body containing a
   `<meta charset=…>`-like string inside a JSON string value, with
   non-ASCII elsewhere → verbatim, UTF-8, no prescan, `outline: []`.
5. **Late non-ASCII.** Two fixtures whose first 1024 bytes are pure
   ASCII with no declaration anywhere — a `text/markdown` one and an
   `application/json` one — each with non-ASCII (e.g. `é` in UTF-8)
   after byte 1024 → UTF-8 decode, no mojibake, content carries the
   non-ASCII rune. Measure today: the fallback path corrupts them.
6. **Declared label honoured.** `text/plain; charset=windows-1252`
   with raw 0xE9 bytes → decoded `é` in content.
7. **mdbom.** A `text/markdown` body (and a `text/plain`
   sniff-passing variant) starting with a UTF-8 BOM followed by a
   first ATX heading and prose → BOM stripped: the first section
   present in the outline, no U+FEFF anywhere in content, the
   section's chars counted without the BOM. Measure today: the BOM
   eats the first section and leaks into content.
8. **Comma list.** `Content-Type: text/html, text/plain` over a real
   HTML document (title, an `<h2>`, prose) → the HTML pipeline: title
   extracted, the outline carries the `<h2>`, content is rendered
   markdown, not raw source. Measure today: raw source dumped as
   content — pin fails today.
9. **Regression re-measure.** Run the whole suite and re-measure every
   existing content-type pin: `text/html` fixtures byte-identical
   (charset.NewReader keeps its meta prescan there); every existing
   `text/markdown` and `application/json` pin unchanged; every
   `text/plain` pin re-measured against the sniff — the
   `plainHashLineOverCapBody`, `plainHashSingleNewlineBody` and
   `plainFor*` fixtures carry a single `#` line each and must stay
   verbatim; any existing pin whose fixture now passes the sniff is
   corrected in place to the contract's numbers, each correction
   recorded in your log as old pin → new pin with the measurement.
   Also re-measure `TestExtractCharsetNoDeclaration`-shaped HTML pins
   (HTML branch untouched).

Every new case must fail on the untouched tree for its intended
reason (mojibake / eaten section / raw source / empty outline /
0xE9 bytes); everything else green at freeze. Run the project gate
(`go build ./... && go vet ./... && gofmt -l . && go test ./...
-count=1`) — only the new cases failing. Commit the test changes on
this branch with this job's scaffold.

## Read

- work/0221-m9-bounded-truths.architect/job.md — task 2 section (the
  contract)
- DESIGN §7's content-types block (2026-11-28 revision)
- work/0230-passthrough-truths.runner/log.md — the runner's settled
  decisions above
- internal/read/extract.go — `declaredMediaType`, `htmlMediaType`,
  `passthroughMediaType`, `buildPassthrough`, `decodeBody`
- internal/read/extract_test.go — the `TestExtractContentType*`
  family, `pageResult`, `contentTypedSectionView`,
  `checkBodyVerbatim`, every existing content-type pin
- AGENTS.md's fixture traps

## Done when

- the nine cases exist and every new case fails on the untouched tree
  for its intended reason; the rest of the suite is green
- the project gate runs with only the new cases failing
- every pin correction from case 9 is listed in your log with the
  measurement

## Stop if

- a fixture cannot be built to the case's shape through the real
  pipeline (report the measurement)
- an existing frozen pin cannot be re-derived under the new contract at
  all (report both numbers — that is the runner's escalation, not a
  pin to relax)
