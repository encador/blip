---
agent: reviewer
milestone: M4 — read views (job 0063, task 1 comment-fix review)
files: []
---

# 0072 — review the keepVerbatimHref comment fix

## Why

The comment-only fix for review 0070's finding 1 landed in commit
`daf4648` (worker 0071). It is a write commit, so it gets its review:
here the judgement is whether the comment now states the truth of the
code and the frozen pins.

## Do

Read the patch at `/tmp/0071/diff.patch` (range `5beb482..daf4648`,
file `internal/read/extract.go`). Judge:

- The comment matches the implemented rule exactly: scheme decides
  alone; http(s) kept as written whatever follows the terminator;
  control bytes matter only where no clean scheme stands behind them;
  tab/LF/CR stripping is classification-only.
- The comment claims nothing the frozen cases contradict
  (`TestExtractLinksControlByteAfterSchemeKept`,
  `TestExtractLinksLeadingControlByteDropped`,
  `TestExtractLinksTabInHTTPSchemeKeptAsWritten`,
  `TestExtractLinksLFInMalformedRelativeKept`,
  `TestExtractLinksMalformedHrefKept`).
- The diff touches comment text only — no code change hiding in it.

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0071/diff.patch` — the patch under review.
- `internal/read/extract.go` — `keepVerbatimHref` and its callers.
- `internal/read/extract_test.go` — the frozen link cases named above.

## Done when

- A report in the own log at `work/0072-review-t0071.review/log.md`:
  findings with evidence (or none), and an explicit verdict that the
  comment states the truth and the diff is comment-only.
