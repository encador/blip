---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Task 2 of the M8 defects milestone (architect 0173): blip never
branches on Content-Type, so plain text, raw markdown and JSON go
through the HTML pipeline — newlines lost, markdown punctuation
escaped, a PDF extracted as prose. The contract (DESIGN §7
content-types block, DECISIONS 2026-11-27) is frozen: the branch keys
on the declared media type; `text/html`, `application/xhtml+xml` and
absent/unrecognized types keep today's pipeline; other `text/*` and
`application/json` pass through verbatim on the task-1 absolute-cap
cascade (already landed: `assemble`/`capBlocks` in
`internal/read/slug.go`); `text/markdown` also feeds its own ATX
headings into the section model; every other type refuses the new
`unsupported_type` code, exit 5. These cases are the task's frozen
contract: measure every fixture through the real pipeline before
pinning it.

## Do

Write behavioural, table-driven cases in `internal/read/extract_test.go`
(following the existing idioms of that file), covering the task's case
list. The feature does not exist yet — the cases must fail for their
intended reason (today's pipeline treats every body as HTML), and
everything that exists today must stay green. Note that some cases
(`application/pdf`, `image/png` refusing) will need a code constant
that does not exist yet (`read.CodeUnsupportedType`); reference it and
let the file fail to compile if that is the honest pre-fix state, or,
if a compiling suite is more useful for freezing, pin the refusal
shape via the error message/code string and adjust the constant name
when the writer lands it — your call, recorded in your log.

The pipeline for measurement: the read package's exported surface is
`Fetch`, `Extract`, `ExtractView` (`internal/read/extract.go`,
`views.go`). `FetchResult{FinalURL, Status, ContentType, Body}` is the
input to `Extract`; you can construct `FetchResult` values directly
and call `read.Extract(url, fr, maxChars)` — measure fixtures through
the real `Extract`, never through internals. Use an httptest server
for end-to-end shapes (Content-Type headers, body caps) as the
existing extract_test.go and fetch_test.go already do. Known traps
(AGENTS.md): readability strips headings similar to the page title;
html2md escapes backticks/parens; the section model splits on ATX
headings outside fenced code.

Cases (task 2's frozen list — each measured through the real pipeline
before pinning; a frozen fixture that proves unsatisfiable is
corrected in place, never silently relaxed):

1. `text/plain` fixture with hard line breaks → body verbatim in
   `content`, newlines preserved, no `\#`-style escapes, `title` and
   `lang` empty, `content_type` echoed, `truncated:false` under the
   cap.
2. `text/plain` over `--max-chars` → the task-1 paragraph cascade:
   whole trailing paragraphs dropped first, then the within-item cut,
   marker counting what was omitted, `truncated:true`, chars ≤ cap +
   marker.
3. `text/markdown` fixture with ATX headings → the outline populated
   from the raw headings, `--section`-style selection (ExtractView
   ViewSection) returns that heading's section text verbatim
   (unescaped), fences stay atomic (a fence's content is one unit,
   not split at its blank lines).
4. `application/json` fixture → underscores, brackets and braces
   verbatim in `content` (no `\_` escapes), newlines preserved.
5. `application/pdf` → the error code `unsupported_type`, the message
   naming `application/pdf`, no body bytes in the payload, exit-5
   class (the code constant goes in `internal/read/model.go` — the
   CLI exit mapping is the writer's).
6. `image/png` → `unsupported_type` as well.
7. `text/html` regression fixtures → the existing HTML cases already
   in extract_test.go are the regression suite: keep them all green,
   and add one new explicit HTML-branch case (a body whose markdown
   would differ from its verbatim bytes — e.g. a link or a heading —
   proving the HTML branch still parses rather than passes through).
8. No Content-Type header → today's HTML pipeline unchanged (an HTML
   page with no Content-Type parses and extracts as before).

Also, per the contract: the passthrough branch skips the body
thresholds (a short text/plain body is not `empty`); an empty
passthrough body stays `empty`.

Freeze when done: run `go test ./internal/read/ -count=1` — every new
case fails for its intended reason (or fails to compile on the
constant only), every pre-existing case green. Record in your log each
fixture's measured output before pinning, and the exact assertion set
you froze.

## Read

- `DESIGN.md` §7 content-types block (around line 264) and §7
  taxonomy row `unsupported_type` (around line 381)
- `work/0173-m8-defects.architect/job.md` — task 2 (the contract)
- `internal/read/extract.go`, `internal/read/model.go`,
  `internal/read/views.go`, `internal/read/slug.go` (assemble,
  splitSections, capBlocks — the cascade you ride)
- `internal/read/extract_test.go` — the file you extend, its idioms
- `internal/read/fetch_test.go` — httptest idioms

## Done when

- every case above is pinned in `internal/read/extract_test.go`,
  measured through the real pipeline
- the suite runs: new cases failing for their intended reason,
  everything pre-existing green
- your log records the measurements and the frozen assertions

## Stop if

- a fixture cannot be produced through the real pipeline — report the
  measurement, correct the pin in place before any writer cycle
