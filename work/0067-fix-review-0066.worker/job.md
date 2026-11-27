---
agent: worker
milestone: M4 — read views (job 0063, task 1 fix-forward)
files:
  - internal/read/extract.go
  - internal/read/views.go
---

# 0067 — fix review 0066's accepted findings

## Why

Review 0066 found two defects in task 1's delivered code; both are
accepted. The failing frozen case
`TestExtractLinksMalformedHrefKept` (added after the review,
`internal/read/extract_test.go`) pins the first; the second is a
comment that overclaims.

## Do

- **Malformed hrefs are data, not drops.** `articleLink` in
  `internal/read/extract.go` currently drops an anchor whose href
  fails `url.Parse` (e.g. `/deal%2` — review 0066-1, measured:
  readability passes absolute http hrefs through unparsed and keeps
  malformed-href anchors in the article node). Per DESIGN §7's links
  bullet (DECISIONS 2026-11-25): an href that cannot be parsed or
  resolved is emitted **as written** — the raw href string in the
  `URL` field, no resolution. The frozen case pins both an absolute
  (`http://example.org/50%-off`) and a relative (`/deal%2`) example.
  The skip list is unchanged: fragment-only, non-http(s) schemes and
  empty-text anchors are still dropped, and only those.
- **Comment correction** in `internal/read/extract.go` (~line 145):
  "Navigation and footer never reach this node." overclaims —
  readability removes `footer` and `aside` from the article
  (go-readability parser.go:528, 530) but nothing removes `nav`, so a
  `<nav>` inside the article candidate keeps its anchors. Correct the
  comment to state what is true: the article node is the main-content
  region readability extracted; links outside it (nav/footer *around*
  the article, as the frozen `linksNavPage` case pins) never arrive,
  and in-article markup is content by definition. Do not change the
  behaviour — the frozen case pins the current one.

Probe nothing new: both points are already measured on the record
(review 0066's library citations; the scratch measurement in
`internal/read/extract_test.go`'s case comment).

## Read

- `internal/read/extract_test.go` — the failing frozen case
  `TestExtractLinksMalformedHrefKept` (the contract for the fix) and
  the five green review pins around it.
- `internal/read/extract.go` — `articleLink`, `articleLinks`,
  `collapseSpace`; the comment at the artifact's link collection.
- `internal/read/views.go` — `linksPayload` (the consumer of the
  collected links; no change expected there).
- `DESIGN.md` §7 links bullet and `DECISIONS.md` 2026-11-25 — the
  verbatim-href rule.

## Write

- `internal/read/extract.go` (both points), `internal/read/views.go`
  only if the fix touches it, and the own log at
  `work/0067-fix-review-0066.worker/log.md`. Nothing else: no test
  edits, no other files, no commits.

## Done when

- `TestExtractLinksMalformedHrefKept` is green, the full suite is
  green, `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- The frozen case cannot be satisfied without breaking another pin —
  stop with the measured evidence; do not trade pins.

## Do not

- Behaviour beyond the two named points. Test edits of any kind.
