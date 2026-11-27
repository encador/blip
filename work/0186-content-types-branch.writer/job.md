---
agent: writer
files:
  - internal/read/extract.go
  - internal/read/model.go
  - internal/cli/read.go
---

## Why

Task 2 of the M8 defects milestone (architect 0173): the content-type
branch. blip today runs every fetched body through the HTML pipeline;
the frozen contract (DESIGN §7 content-types block, DECISIONS
2026-11-27) branches on the declared media type, passes non-HTML
text and JSON through verbatim on the task-1 absolute-cap cascade
(already landed in slug.go), feeds text/markdown headings into the
section model, and refuses every other media type with the new
`unsupported_type` taxonomy code, exit 5. The case suite is frozen
and committed: 8 cases failing for their intended reason in
`internal/read/extract_test.go` — every case's name and measured
assertion set is the contract; the test file is read-only for you.

## Do

Make the frozen suite green in exactly these files:
`internal/read/extract.go`, `internal/read/model.go`,
`internal/cli/read.go`. The frozen cases (all in
`internal/read/extract_test.go`, each comment carries its measured
facts):

1. `TestExtractContentTypePlainVerbatim` — text/plain passes through
   verbatim: charset-decoded, no start-tag guard, no html.Parse, no
   readability, no html2md escaping, `title`/`lang` empty,
   `content_type` echoed, outline empty (a literal `#` line is not
   a section).
2. `TestExtractContentTypePlainCapCascade` — an over-cap text/plain
   body rides the existing cascade (`assemble`) with the
   whole-paragraphs-first marker form.
3. `TestExtractContentTypeMarkdownModel` /
   `TestExtractContentTypeMarkdownSection` — `text/markdown` (and
   `text/x-markdown`) feeds the raw body to `splitSections`, so the
   outline and `--section` work on its own ATX headings, fences
   atomic, body and section chunks verbatim and unescaped.
4. `TestExtractContentTypeJSONVerbatim` — application/json verbatim.
5. `TestExtractContentTypePDFRefused`, `TestExtractContentTypeImageRefused`,
   `TestExtractContentTypeOctetStreamRefused` — every other media
   type refuses `unsupported_type` (new constant
   `CodeUnsupportedType` in `internal/read/model.go`), the message
   naming the media type, no payload, no body bytes in the message.
   The CLI exit map (`internal/cli/read.go`) maps it to the exit-5
   upstream class and its comment names it; the taxonomy row is exit 5.
6. `TestExtractContentTypeHTMLBranchParses` — text/html keeps today's
   pipeline, parses and renders markdown (regression, green today).
7. `TestExtractContentTypeAbsentKeepsHTML`,
   `TestExtractContentTypeUnrecognizedKeepsHTML` — absent and
   non-media-type headers (no `/` in the value) keep the HTML
   pipeline (regression, green today).
8. `TestExtractContentTypePlainSkipsBodyThresholds`,
   `TestExtractContentTypeEmptyBodyRefused` — the body thresholds do
   not fire in the passthrough branch; an empty passthrough body
   stays `empty`.

Implementation shape, per the task's contract:

- In `buildExtraction` (extract.go), branch on the declared media
  type — the Content-Type up to `;`, trimmed, lowercased — BEFORE
  `html.Parse` (the acceptance greps for this). `text/html`,
  `application/xhtml+xml`, absent and unrecognized values (no `/`)
  fall through to today's pipeline unchanged; other `text/*` and
  `application/json` take the passthrough branch (charset-decode via
  the existing `decodeBody`, no start-tag guard, no body thresholds,
  empty body → `empty`); `text/markdown`/`text/x-markdown`
  additionally run `splitSections` on the raw body and populate the
  outline/section chunks like the HTML branch does; everything else
  returns `&Error{Code: CodeUnsupportedType, Message: ...}` naming
  the media type.
- The passthrough extraction's `meta` is empty (title/lang empty);
  `links` stays empty; the document shell, `assemble` cap cascade
  and views ride unchanged — do not fork the views or the cascade.
- The 5 MiB body cap lives in fetch.go, upstream of the branch —
  leave it there, do not re-implement it downstream.
- The test file's `unsupportedTypeCode` local is the future
  `read.CodeUnsupportedType`; land the constant in model.go with the
  taxonomy comment (DESIGN §7: "a media type read does not extract,
  led by application/pdf and covering images, video and
  octet-stream; the message names the media type"). Do NOT edit the
  test file.

Project gate at close: `go build ./... && go vet ./... &&
gofmt -l . && go test ./... -count=1` — all green. Run the suite
repeatedly in your loop; your green claim is your development loop,
the runner re-runs it.

## Read

- `DESIGN.md` §7 content-types block (around line 264) and taxonomy
  row (around line 381); DECISIONS.md 2026-11-27 content-types entry
- `work/0173-m8-defects.architect/job.md` — task 2 (the contract)
- `internal/read/extract_test.go` — the frozen cases (read-only)
- `internal/read/extract.go`, `internal/read/model.go`,
  `internal/read/slug.go` (splitSections, assemble, capBlocks),
  `internal/read/views.go`, `internal/cli/read.go`
- AGENTS.md — project gate and measured-fixture traps

## Done when

- the full gate is green, every frozen case included
- only the three named files are changed; no commits (the runner
  commits); the tree has exactly those files plus your log modified
- your log records what you changed and the gate's result

## Stop if

- a frozen case cannot be satisfied without changing a file outside
  your scope, or two honest attempts at the same case both fail —
  report the measured failure, do not force a fix
