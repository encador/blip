---
agent: reviewer
milestone: M4 — read views (job 0063, task 1 second fix review)
files: []
---

# 0070 — review the control-byte classification fix

## Why

The fix for review 0068's control-byte defect landed in commit
`a0a3662` (worker 0069). The frozen cases in
`internal/read/extract_test.go` are the contract.

## Do

Read the patch at `/tmp/0069/diff.patch` (range `78147c8..a0a3662`,
file `internal/read/extract.go`). Judge:

- The classification: tab/LF/CR stripped (WHATWG), http(s) kept as
  written, other schemes skipped, no-scheme hrefs kept only without
  other control bytes — against the frozen cases
  `TestExtractLinksControlByteSchemeDropped`,
  `TestExtractLinksMalformedHrefKept`,
  `TestExtractLinksUnparseableFTPDropped`,
  `TestExtractLinksUppercaseSchemeKeptAsWritten`.
- The parseable path is untouched: fragment-only, non-http(s) and
  empty-text skips exactly as pinned
  (`TestExtractLinksFiltering`, `TestExtractLinksView`).
- Coverage: any in-scope case this patch leaves uncovered — name each;
  a failing in-scope case rejects the run.
- No behaviour beyond the named classification changed.

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0069/diff.patch` — the patch under review.
- `internal/read/extract.go` in full.
- `internal/read/extract_test.go` — the frozen link cases (the
  contract; never restate what they pin).
- `net/url`'s scheme grammar in the Go stdlib source when the scheme
  classification's judgement depends on it.

## Done when

- A report in the own log at `work/0070-review-t0069.review/log.md`:
  findings with evidence, uncovered in-scope cases named, an explicit
  verdict on whether the frozen cases are satisfied with no extra
  behaviour change.
