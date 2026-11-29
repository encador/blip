---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Reviewer 0236 (range 6b80b31..271767b, the sniff/comma fix in
`internal/read/extract.go`) returned one finding and four uncovered
cases. The runner's triage (work/0230-passthrough-truths.runner/log.md):

- **The finding is not this task's**: the span line toggling
  `splitSections` is the splitter's CommonMark fence shape — task 3's
  contract and file (`slug.go`). No dispatch.
- **The four uncovered cases are pinned here.** Cases 1–3 probe the
  sniff's fence-close rule (same character, run at least as long,
  closer at ≤3 leading spaces); case 4 probes the comma rule's reach
  into a quoted parameter value. Each is measured at HEAD 271767b
  first: a case that measures to the contract's shape is pinned green;
  a case that measures against it is pinned red for that reason (and
  the runner will dispatch the fix).

The contract rules (DESIGN §7 content types + the runner's pinned
decisions): the sniff's fence closes only on a run of the same
character at least as long as the opening run, at ≤3 leading spaces; a
comma anywhere in the raw Content-Type — including inside a quoted
parameter value, malformed by the same measure — makes the header
unrecognized → the HTML pipeline.

## Do

Pin the four cases in `internal/read/extract_test.go` (the task-2
content-type idiom), measuring each through the real pipeline at HEAD
before freezing:

1. **Tilde opener, backtick inner line.** `text/plain` body
   `"~~~\n# A\n```\n# B\n~~~\n"` → the sniff must not treat the ``` line
   as closing the `~~~` fence: the fenced `# A`/`# B` are not counted,
   no heading survives outside → verbatim, `outline: []`.
2. **Closing run shorter than the opener.** `text/plain` body
   `"````text\n# Inner\n```\n# Still inner\n````\n"` → the ``` run does
   not close the 4-backtick fence → verbatim, `outline: []`.
3. **Indented closer.** `text/plain` body `"```\n# A\n    ```\n# B\n"`
   → the four-space line is not a closer, `# B` stays fenced →
   verbatim, `outline: []`.
4. **Quoted comma.** A plain-prose `text/plain` body (no headings, no
   fences) with `Content-Type: text/plain; format="flowed, x"` → the
   HTML pipeline over the prose body (measure what the HTML branch
   makes of it and pin the honest shape: it must not be the verbatim
   passthrough — `title`/`lang` from the HTML render or the rendered
   content, never the byte-identical body with empty title and
   `outline: []`... measure first and pin what the contract's HTML
   classification actually produces; the red condition is "verbatim
   passthrough").

Re-run the project gate: only the cases that measured against the
contract may be red, everything else green. Do not commit; the runner
commits. Fill your log.md with each measurement.

## Read

- work/0236-passthrough-truths-fix-review.reviewer/log.md — the cases
- work/0230-passthrough-truths.runner/log.md — the triage
- internal/read/extract.go — `markdownSniff`, `fenceLine`,
  `fenceClose`, `commaContentType`
- internal/read/extract_test.go — the task-2 idiom and the review
  pins from 0234

## Done when

- the four pins exist with their measurements recorded
- the gate runs with only the intended reds, everything else green

## Stop if

- a case cannot be produced through the real pipeline (report the
  measurement)
