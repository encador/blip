---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

The reviewer of task 4 (work/0204-gfm-tables.reviewer, patch 6590d45)
found the two new splitParagraphs rules interact: a fence is tracked
before the row rule, so a pipe line inside a fenced code block must be
content, never a row unit. The fix orders the checks that way, but no
frozen fixture puts a pipe line inside a fence — the interaction is
unpinned.

## Do

Add one test case to `internal/read/extract_test.go` only, joining the
0201/0202 block idiom:

`TestExtractForPipeRowsInsideFence` — a page whose single section
carries a fenced code block (a `<pre><code>` whose body contains
several `| a | b |`-shaped lines and a blank line among them, sized so
that without the fence rule it could be split), plus a short trailing
paragraph carrying the query term.

Assert, from a measured run through the real pipeline (the fix is
already on the branch, so measure the green output and pin it):

- the whole fence is one `--for` unit: opening and closing delimiter
  lines both present in the same passage, the pipe lines and the blank
  line inside it (never returned as row units, never split);
- no passage opens on a pipe line or carries a pipe line as its first
  line;
- the trailing paragraph is its own passage.

Run the case before writing final assertions to confirm it is green
today (the rules' order makes it so) — this is a regression pin for
the interaction, not a red case. Do not commit. Do not weaken or edit
any existing test.

## Read

- `internal/read/rank.go` — splitParagraphs (fence check before the
  row rule), fenceStart/fenceEnds
- the 0201/0202 block in `internal/read/extract_test.go`
- `work/0204-gfm-tables.reviewer/log.md` — the finding this pin answers

## Done when

- the case is measured through the real pipeline, green, pinned in the
  file; the full gate stays green and nothing outside the test file
  changed

## Stop if

- the measured output shows the interaction does NOT hold (a pipe line
  inside a fence split out as a row unit) — report the measured
  passages verbatim, that is a fix job
