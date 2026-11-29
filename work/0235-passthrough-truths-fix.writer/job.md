---
agent: writer
files:
  - internal/read/extract.go
---

## Why

Runner 0230 (architect 0221, task 2): reviewer 0233 found two defects
in the task-2 implementation of `internal/read/extract.go`; their pins
are frozen red in `internal/read/extract_test.go` (commit 6b80b31):

- `TestExtractContentTypeCommaInParameterKeepsHTML` —
  `text/plain; charset=utf-8, text/html` rides the passthrough
  (`declaredMediaType` cuts at `;` before the token check sees the
  comma) and dumps raw HTML as content. Also
  `TestExtractContentTypeImageCommaKeepsHTML` — `image/png; x,
  text/html` is refused `unsupported_type` instead of the HTML
  pipeline.
- `TestExtractContentTypeSpanNotFence` — the sniff's `fenceLine`
  accepts a line-start ``` code span ("```npm install``` installs
  it.") as a fence, so a `# Setup` body takes the markdown branch.

The rest of the suite is green; the three green pins from the same
review round (quoted charset label, `TEXT/PLAIN`/`text/x-plain`,
BOM-only empty, fenced-heading-only) must stay green.

The settled fix rules (runner log, triage of 0233):

- **Unrecognized means the whole raw header is judged.** A
  Content-Type is unrecognized unless the pre-`;` media type is one
  `type/subtype` token AND the raw header value carries no comma
  anywhere (a comma inside a parameter value is malformed by the same
  measure — no real parameter syntax carries one). Unrecognized → the
  HTML pipeline, whatever the pre-`;` portion said.
- **The sniff's fence takes its CommonMark shape.** A fence line is
  ≤3 leading spaces, then a run of 3+ backticks whose remainder
  carries no backtick, or a run of 3+ tildes — ```` ```go ```` stays
  a fence (language-tagged fences are the GitHub-raw class), a span is
  not. The sniff becomes fence-aware: once a fence opens, its lines
  are skipped until the closing run (same character, at least as
  long), so a `#` line inside a fence is never counted as the sniff's
  heading.

## Do

Turn the three red pins green in `internal/read/extract.go` — and only
there — without touching any other frozen pin. The whole suite must
be green. **Scope guard as before:** the body-threshold block in
`buildExtraction` is task 4's; `slug.go`, `views.go` and every other
file are out of scope.

Run the project gate (`go build ./... && go vet ./... && gofmt -l . &&
go test ./... -count=1`) until it is fully green. Do not commit; the
runner commits. Fill your log.md.

## Read

- work/0234-passthrough-truths-review-pins.drafter/log.md — the
  fixtures, the measurements, the reds' failure text
- work/0233-passthrough-truths-review.reviewer/log.md — the findings
- internal/read/extract.go — `htmlMediaType`, `markdownSniff`,
  `fenceLine`, `declaredCharset`
- internal/read/extract_test.go — the red pins and the neighbouring
  green ones

## Done when

- the three red pins are green and the whole suite is green
- the project gate runs clean

## Stop if

- a pin cannot be made green without contradicting another frozen pin
  (report both)
- the fix requires editing outside the scope guard (report what)
