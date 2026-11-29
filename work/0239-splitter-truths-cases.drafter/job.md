---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Architect job 0221, task 3: the section splitter's fence tracking is
not CommonMark and it lies on ordinary pages. Measured on this tree
(2026-11-28 verification runs, scratch under /tmp/blip-test/, the
`fence` fixture in agents/multi.json): a 4-backtick fence's contents
become a fake outline entry (`fake-heading-inside-code`, selectable,
presented as a section) on an HTML page and on raw markdown both; a
line-start ```` ```code``` ```` code span toggles the fence state and
hides every subsequent real heading from the outline and `--section`;
four-space-indented code becomes a heading with its indentation
stripped by chunk trimming, and a markdown preamble's first-line
indent is lost the same way; duplicate-heading id assignment is O(n²)
— 20 000 repeated headings burn ~20 s on a valid 5 MiB / 50k-tag page.

The contract (DESIGN §7 extraction notes, revised 2026-11-28;
DECISIONS 2026-11-28) is settled: a fence opens only on a line-start
run of 3+ backticks or tildes with ≤3 leading spaces and nothing but
whitespace after the run, closes only on a run of the same character
at least as long; a line-start code span is never a fence; a heading
line carries ≤3 leading spaces, deeper indentation is code; chunk
trimming never strips a code line's indentation; id assignment is
linear with assigned ids unchanged (`same`, `same-2`, … in document
order).

The runner's implementation decisions, recorded in
work/0238-splitter-truths.runner/log.md, settle what the contract
leaves open — pin against them:

- **Fence classifier, local to splitSections.** The opener test is
  applied to the raw line: count leading spaces; a tab disqualifies
  (CommonMark tab = 4 columns); more than 3 spaces disqualifies; then a
  run of 3+ backticks or tildes; then the rest of the line must be
  whitespace only. The close test is the same char, run at least as
  long, nothing but whitespace after. rank.go's `fenceStart`
  (TrimSpace, no indent bound) and slug.go's `capFenceStart` (used by
  the cap cascade) are NOT changed and NOT reused — the writer's scope
  is slug.go's splitSections only. Measured on this tree: html2md
  emits bare ```` ``` ```` fences with no info string, so the
  whitespace-only opener rule holds on the HTML path.
- **Heading indent.** A line is heading-candidate only with ≤3
  leading spaces (tab disqualifies); `atxHeading` keeps its existing
  shape once handed the line.
- **Trim.** The preamble and each chunk are trimmed of blank lines
  only: leading and trailing whitespace-only lines drop, content
  lines (their indentation included) are kept verbatim. The
  headingless case rides the same rule.
- **id sink.** A per-base counter plus the used set: first occurrence
  keeps the base, the n-th takes `base-(n+1)`; a cross-base collision
  (a heading whose slug is literally another base's suffix form)
  advances the counter until unused — assigned ids identical to the
  old rescan loop's.

## Do

Write the task-3 cases of architect job 0221 (its `job.md`, task 3
section) into `internal/read/extract_test.go`, in the existing
outline/section-fixture idiom (`pageResult`, the content-type
section-view helpers, the measured table-comment style of the M9
blocks). Measure every fixture through the real pipeline
(`go test ./internal/read/ -run <Test> -v`) on the untouched tree
before pinning — AGENTS.md's fixture traps apply (go-readability
strips headings similar to the page title; html2md answers embedded
code fences with longer backtick runs, never tildes).

The seven cases:

1. **HTML fence.** A `text/html` page whose article carries a fenced
   block rendered by html2md as a 4-backtick fence (embed a
   triple-backtick fence inside the `<pre>` so html2md answers with
   four backticks — measure what it actually emits) containing a
   `## fake heading inside code` line and an inner ``` line, between
   two real `## Before` / `## After` headings → outline exactly the
   real headings, no `fake-heading-inside-code` entry, content
   carries the 4-backtick block intact. Measure today: the fake entry
   is present (the multi.json fixture's measurement is the precedent).
2. **mdfence4 (raw markdown).** The same shape served
   `text/markdown` (and the sniff-passing `text/plain` variant if it
   aids the pin) → the same assertions on the passthrough path.
3. **mdspan.** A markdown body whose first content line is a
   line-start ```` ```code``` ```` code span (html2md renders such a
   span behind a longer delimiter run — or write the span shape
   directly in raw markdown), followed by real headings and prose →
   every subsequent real heading present in the outline and
   selectable through `--section`. Measure today: the span line
   toggles the fence state and every later heading vanishes.
4. **mdindent.** A markdown body with a four-space-indented
   `    ## indented code` line (and/or an indented code run) between
   real headings → no section for it; the indented line stays in the
   previous section's content with its indentation. Measure today: it
   is a heading with the indent stripped.
5. **mdlead.** A markdown body whose preamble (before the first
   heading) starts with an indented first line (e.g. three leading
   spaces) → the preamble's first-line indent preserved in `content`.
   Measure today: TrimSpace eats it.
6. **Duplicates.** A body of 20 000 repeated `## same` headings
   (small prose each) → the outline has 20 000 entries with ids
   `same`, `same-2`, … `same-20000` in document order (assert the
   first three and the last, and the count); the run completes well
   inside the test — measure the wall time on the untouched tree and
   record it in your log (today ~20 s; the pin asserts the ids and
   count, not a wall-clock bound).
7. **Regression re-measure.** Run the whole suite; re-measure every
   existing outline/section/fence pin — the M4 grammar pins (fences
   atomic, code spans, destination stripping, the escaped-backtick
   family), every `markdownGuide`-shaped fixture, every
   content-type pin from task 2, and the cap-cascade fixtures. Any
   existing pin whose measured numbers change under the new contract
   is corrected in place, each correction recorded in your log as old
   pin → new pin with the measurement. A frozen pin that cannot be
   re-derived at all is a stop, not a relaxation.

Every new case must fail on the untouched tree for its intended
reason (fake entry / hidden heading / indented-code section / lost
indent); everything else green at freeze — except that case 6's ids
may already be correct on the untouched tree (the rescan loop
produces the same ids, only slowly); pin it anyway and record the
wall-time measurement. Run the project gate
(`go build ./... && go vet ./... && gofmt -l . && go test ./...
-count=1`) — only the new cases failing. Do not run git; the runner
commits.

## Read

- work/0221-m9-bounded-truths.architect/job.md — task 3 section (the
  contract)
- DESIGN.md §7 extraction notes (the 2026-11-28 revision) and the
  limitations block; DECISIONS.md's 2026-11-28 splitter row
- work/0238-splitter-truths.runner/log.md — the runner's settled
  decisions above
- internal/read/slug.go — splitSections, atxHeading, newIDSink,
  the chunk/preamble trimming, capFenceStart (NOT in scope)
- internal/read/extract.go — sectionModel, the two splitSections
  call sites (HTML and passthrough)
- internal/read/extract_test.go — the outline/section fixture
  families, the M9 blocks' table idiom, the M4 grammar pins
- /tmp/blip-test/agents/multi.json — the `fence` fixture's measured
  fake-entry output (the case-1 precedent)

## Done when

- the seven cases exist and every new case fails on the untouched
  tree for its intended reason (case 6 possibly green on ids —
  measured and recorded); the rest of the suite is green
- the project gate runs with only the new cases failing
- every pin correction from case 7 is listed in your log with the
  measurement

## Stop if

- a fixture cannot be built to the case's shape through the real
  pipeline (report the measurement)
- a frozen M4 pin cannot be re-derived under the new contract at all
  (report both numbers — that is the runner's escalation, not a pin
  to relax)
