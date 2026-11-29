---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

The fix review (work/0245) composed corners around the CRLF closer
fix; the runner measured the contract-relevant ones and settled which
are pinned. Three discriminate the seam and are green on this tree
(post-fix); they become regression guards in the task's own test
block. A fourth composed case (a lone CR ending a body with no LF)
does not discriminate — pre-fix and post-fix give the same outline
(the fence is open at EOF either way) — and is skipped, recorded in
the runner's log; the capBlocks interplay the reviewer named is
pre-existing M4 cascade behaviour outside this task's scope, also
recorded there, not pinned here.

## Do

Add to `internal/read/extract_test.go`, beside
`TestExtractMarkdownCRLFCloser`, three guards measured through the
real pipeline (`read.Extract`, `text/markdown`; a `text/plain`
subtest only if the sniff passes — measure it):

1. **CRLF opener, LF closer.** Body `"## Top\r\n\r\n```\r\n##
   hidden\n```\n## After\n\nprose\n"` → outline `[top, after]`,
   no `hidden` entry, both ids `--section`-selectable.
2. **Spaces then CR on the closer.** Body `"## Top\r\n\r\n```\r\n##
   hidden\r\n```   \r\n## After\r\n"` (three spaces before the CR)
   → the tail trims empty, the fence closes → outline `[top,
   after]`.
3. **Text mid-tail keeps the fence open.** Body `"## Top\r\n\r\n
   ```\r\n## hidden\r\n``` x\r\n## still hidden\r\n```\r\n##
   After\r\n"` → `"``` x\r"` is content, not a closer → outline
   `[top, after]`, neither `hidden` nor `still hidden` an entry.

Pin the measured outline values exactly (ids, levels, titles; chunk
sizes only where you measured them stable). All three should be
green on this tree — measure first and record the numbers; if any
measures red, stop and report the measurement. Run the project gate
(`go build ./... && go vet ./... && gofmt -l . && go test ./...
-count=1`) — fully green. Do not run git; the runner commits.

## Read

- work/0245-crlf-fix-review.reviewer/log.md — the composed corners
- work/0243-splitter-review-pins.drafter/log.md — the CRLF pin's
  idiom and restraint calls
- internal/read/extract_test.go — TestExtractMarkdownCRLFCloser and
  the task block
- internal/read/slug.go — splitFenceEnds (the seam under guard)

## Done when

- the three guards exist, green as measured, the whole suite green
  at the gate, the measurements recorded in your log

## Stop if

- any of the three measures red on this tree (report the measurement
  — the runner decides, no silent pin of a wrong value)
