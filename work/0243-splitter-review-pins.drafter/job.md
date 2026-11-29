---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

The task-3 review (work/0242-splitter-truths-review.reviewer) judged
the committed splitter change and returned one finding plus five
uncovered cases. The runner re-measured every one through the real
pipeline on this tree (probe, /tmp/0238):

- **The finding is real and red.** A CRLF markdown body
  (`text/markdown` and `text/plain` both — decodeBody keeps the `\r`)
  reaches `splitSections` with its line endings intact;
  `splitFenceEnds` rejects a `` ``` `` closer that carries the
  trailing `\r`, so the fence never closes and every later heading is
  swallowed (measured: a body with `## Top`, a fenced block and
  `## After` yields outline `[top]` only, `## After` hidden). The old
  `TrimSpace`-based toggle closed it; the pin must fail today for
  exactly that reason.
- **The five uncovered cases behave correctly today** (measured, all
  green): pin them as regression guards in the task's own test block.

## Do

Add to `internal/read/extract_test.go`, in the task-3 test block's
idiom, measured through the real pipeline (`read.Extract`, the
`text/markdown` and `text/plain` content types):

1. **CRLF closer (red today).** A CRLF body: `## Top`, prose, a
   three-backtick fence containing `## hidden inside`, closer
   `` ```\r ``, then `## After` and prose → outline exactly
   `[top, after]`, both selectable; run it over `text/markdown` and
   the sniff-passing `text/plain` variant. Measure today: `[top]`
   only, `after` hidden — red for that reason.
2. **Longer closer (green).** A three-backtick fence closed by a
   five-backtick run, with a `## hidden` inside and `## Shown` after
   → outline `[top, shown]`, `## hidden` not an entry (a close run
   may be longer than the opener).
3. **Indent edges (green).** A 3-space-indented opener, a 4-space
   line inside (no closer, not a heading), a 3-space closer, with
   `## hidden`/`## still hidden` inside and `## shown` after →
   outline `[top, shown]` (measured; note `shown`'s title is the raw
   lowercase form — pin the measured values).
4. **Cross-base ids (green).** Headings `## A`, `## A`, `## A-2`,
   `## A` → ids `a`, `a-2`, `a-2-2`, `a-3` in document order
   (measured) — the suffixed collision advances the counter, never
   reusing an assigned id.
5. **Tab-indented fence (green).** A `\t``` ` line is no opener
   (CommonMark counts the tab as four columns), so `## Real` between
   two tab-fence-looking lines is an entry → outline
   `[top, real, after]` (measured).
6. **Headingless indented body (green).** A body with no heading
   whose first line is four-space-indented → outline `[]`, content
   the body verbatim with the indent kept (measured).

Pin case 1's failure and the five green measurements exactly as
measured; re-run the whole suite and the project gate
(`go build ./... && go vet ./... && gofmt -l . && go test ./...
-count=1`) — only the new CRLF test failing at freeze. Do not run
git; the runner commits.

## Read

- work/0242-splitter-truths-review.reviewer/{job.md,log.md} — the
  finding and the composed cases
- work/0238-splitter-truths.runner/log.md — the task record and
  settled decisions
- internal/read/slug.go — splitFenceStart/splitFenceEnds (the `\r`
  seam), idSink
- internal/read/extract_test.go — the task-3 test block's idiom
- internal/read/extract.go — decodeBody (why `\r` survives to the
  splitter)

## Done when

- the six pins exist; the CRLF case fails today for its intended
  reason (hidden `after`), the five guards pass as measured; the
  rest of the suite green at the gate

## Stop if

- a pin cannot be produced through the real pipeline (report the
  measurement)
