---
agent: worker
milestone: M4 — read views (job 0063, task 1)
files:
  - internal/read/views.go
  - internal/read/extract.go
  - internal/read/model.go
---

# 0064 — views plumbing, outline + links, the list cap

## Why

Task 1 of M4 (architect job 0063): the outline and links views onto the
document model, plus the extraction artifact both need. The frozen cases
in `internal/read/extract_test.go` are the contract: 7 failing on the
`not_implemented` stub (`internal/read/views.go`) plus the
default-view-equivalence pin that already passes.

## Do

- Refactor `Extract` behind an extraction artifact that keeps what the
  views need and `assemble` discards today: the section chunks (each
  heading line + its body) and the main-content links collected from the
  readability article node. `Extract`'s observable behaviour must not
  change: `TestExtractViewDefaultMatchesExtract` pins the default view
  byte-identical to `Extract`, and every existing pin stays green.
- Implement `ExtractView` for `ViewOutline` and `ViewLinks` per
  DESIGN §7's view-payload block (added 2026-11-25):
  - **outline**: `outline` populated with the unchanged model entries,
    `content` empty, `sections` and `links` empty non-nil (they marshal
    as `[]`, never `null`). The cap bounds the **cumulative `Chars` of
    outline entries**: whole trailing entries are dropped, marker
    `… N sections omitted (N chars)` in `content`, `truncated: true`.
    First-item-exceeds rule as in M3's `assemble`: when not even the
    first entry fits, it is kept whole and the rest dropped; the marker
    is never charged against the cap.
  - **links**: collected from the article node in document order;
    anchor text is the anchor's own text, whitespace-collapsed and
    trimmed; hrefs resolved absolute against the userinfo-stripped
    `final_url` base — 0053's finding is that readability already
    resolves relative hrefs against the parse base, so the hrefs in
    `article.Node` may be absolute already; the pinned outcome is the
    absolute URL either way. Skip fragment-only hrefs, non-http(s)
    schemes and empty-text anchors; no dedup. Fragment-only detection
    must see the raw href (probe 0065 measured that readability leaves
    `#…` hrefs unresolved, so a post-resolution scheme check would not
    catch them). `content` empty,
    `outline` populated, `sections` empty non-nil. The cap bounds the
    **cumulative text+url chars** per entry, same whole-item,
    first-item-exceeds and marker rules (`… N links omitted (N chars)`).
  - `chars` is always the rune count of `content` (0 for untruncated
    list views, the marker's length when the cap fired) — the M3
    invariant, unchanged.
  - The failure taxonomy fires before any view
    (`TestExtractViewTaxonomyFiresFirst`): `needs_js`/`empty`
    classification happens while building the artifact, never after.
  - `ViewSection` and `ViewFor` stay `not_implemented` — task 2 owns
    them; do not change their stub answers.
- Probe first in scratch (`/tmp/0064/`): run the four link fixtures and
  `bigPage(8, 300)` through the real readability pipeline and confirm
  the anchors survive extraction in the pinned order and count and the
  outline chunk sizes give the pinned cap math (~307 chars per
  section). If a frozen fixture cannot be satisfied by any real
  implementation, stop with the measured evidence; do not touch the
  test.

## Read

- `internal/read/extract_test.go` — the frozen cases:
  `TestExtractOutlineView`, `TestExtractOutlineViewSmallCap`,
  `TestExtractLinksView`, `TestExtractLinksFiltering`,
  `TestExtractLinksMainContentOnly`, `TestExtractLinksViewSmallCap`,
  `TestExtractViewTaxonomyFiresFirst`,
  `TestExtractViewDefaultMatchesExtract`; and the helpers they use
  (`pageResult`, `fetchErr`, `simplePage`, `bigPage`).
- `internal/read/views.go` — the stub being replaced (`View`,
  `ViewKind`, `ExtractView`).
- `internal/read/extract.go` — `Extract`, `splitSections`, `assemble`,
  `joinParts`, `readPageMeta`, `baseURL`;
  `internal/read/slug.go` — `mdSection`, `idSink`;
  `internal/read/model.go` — `Document`, `Section`, `Link`.
- `DESIGN.md` §7 — the view-payload block and the taxonomy table: the
  contract the frozen cases pin.

## Write

- `internal/read/views.go`, `internal/read/extract.go`,
  `internal/read/model.go`, and the own log at
  `work/0064-views-outline-links.worker/log.md`. Nothing else: no test
  edits, no other files, no commits.

## Done when

- The 8 frozen cases above are green
  (`go test ./internal/read/ -count=1`), the full suite is green, and
  `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- A frozen fixture proves unsatisfiable against the real readability
  pipeline — stop with the measured evidence in the log; do not patch
  the test.
- The default view cannot stay byte-identical without distorting the
  artifact — stop and name the conflict; do not trade the M3 pins away.

## Do not

- Task 2 territory: `ViewSection`, `ViewFor`, BM25, chunk ranking —
  leave them `not_implemented`. CLI flag work. Test edits of any kind.
