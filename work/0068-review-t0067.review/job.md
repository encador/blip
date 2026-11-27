---
agent: reviewer
milestone: M4 — read views (job 0063, task 1 fix review)
files: []
---

# 0068 — review the task 1 fix-forward

## Why

The fix for review 0066's accepted findings landed in commit `64fcb7a`
(worker 0067): malformed hrefs emitted as written, plus a comment
correction. The frozen cases in `internal/read/extract_test.go` are
the contract.

## Do

Read the patch at `/tmp/0067/diff.patch` (range `ff85d14..64fcb7a`,
file `internal/read/extract.go`). Judge:

- The verbatim-href path: does `articleLink` now emit an unparseable
  href as written, and is the skip list still exactly fragment-only,
  non-http(s) and empty-text — including for hrefs that fail parse
  (the new `rawScheme` helper reads a scheme off an unparseable
  string; check its grammar against `url.Parse`'s own)?
- The comment correction states only what is true of the pipeline
  (readability removes `footer`/`aside`, not in-article `nav`).
- Coverage: any in-scope case this small patch leaves uncovered —
  name each; a failing in-scope case rejects the run.
- No behaviour beyond the two named points changed (the default view
  and every other pin are the boundary; the full frozen suite is the
  contract, never restate what it pins).

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0067/diff.patch` — the patch under review, range
  `ff85d14..64fcb7a`.
- `internal/read/extract.go` in full; `internal/read/views.go` (the
  consumer).
- `internal/read/extract_test.go` — the frozen cases, in particular
  `TestExtractLinksMalformedHrefKept`, `TestExtractLinksFiltering`,
  `TestExtractLinksMainContentOnly`, `TestExtractLinksView`.
- `net/url`'s scheme parsing in the Go stdlib source when `rawScheme`'s
  judgement depends on it; go-readability in the module cache (version
  per `go.mod`) for the comment's claims.

## Done when

- A report in the own log at `work/0068-review-t0067.review/log.md`:
  findings with evidence, uncovered in-scope cases named, and an
  explicit verdict on whether the patch satisfies the frozen cases
  with no extra behaviour change.
