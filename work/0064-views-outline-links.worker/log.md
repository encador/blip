---
status: done
---
## State
Done: `Extract` sits behind an extraction artifact (front matter, section
chunks, outline entries, main-content links); `ExtractView` implements
`ViewOutline` and `ViewLinks` with the per-view cap composition; all 8 frozen
view cases are green, the default view is still byte-identical to `Extract`,
`ViewSection`/`ViewFor` still answer `not_implemented`. Full gate green.
Blocked: -
## Work
- read: `work/0064-views-outline-links.worker/job.md` (this task).
- read: `internal/read/extract_test.go` — the 8 frozen cases and the helpers
  (`pageResult`, `bigPage`, `simplePage`, `linksPage`, `linksFilterPage`,
  `linksNavPage`, `linksCapPage`); no test was edited.
- read: `internal/read/views.go` — the stub replaced.
- read: `internal/read/extract.go` — `Extract` split into the artifact; the
  rest untouched.
- read: `internal/read/model.go` — `Document`/`Section`/`Link`; needed no
  change (its comments already describe the M4 views).
- read: `internal/read/slug.go` (lines 430-524) — `assemble`, `joinParts`,
  `chunks`, `sectionChars`, `mdSection`, `idSink`, to reuse the M3 marker and
  chunk accounting rather than reinvent them.
- read: `DESIGN.md` §7 (lines 195-330) — the view-payload block, the
  taxonomy table and the "cap rounds down to whole items" contract.
- read: `go.mod` — module path and the pinned readability/markdown versions.
- read: `work/0065-verify-views-probe.worker/log.md` — beyond `## Read`: the
  job cites probe 0065's measurements (306 chars/section, 41 chars/link,
  fragment-only hrefs left unresolved), so I checked its figures against my
  own probe; they agree (see the probe section below).
- changed: `internal/read/extract.go` — `Extract` now builds an `extraction`
  artifact and fills the document from it; added `buildExtraction`,
  `(*extraction).document`, `articleLinks`, `articleLink`, `collapseSpace`.
  No observable change to `Extract`: same fields, same values, same order.
- changed: `internal/read/views.go` — `ExtractView` dispatches: default to
  `Extract`, outline and links to their payload builders, everything else to
  the unchanged `not_implemented` stub (before any pipeline work, so the stub
  answer for `--section`/`--for` cannot drift). Added `outlinePayload`,
  `linksPayload`, `capItems` (one cap rule shared by both views: whole
  leading items, whole trailing items dropped, first-item-exceeds keeps that
  item whole, marker never charged) and `truncationMarker` (built with
  `joinParts`, so it ends in the body's `\n` exactly as in M3).
- changed: `work/0064-views-outline-links.worker/log.md` — this log.
- scratch: `/tmp/0064/` is a copy of `go.mod`/`go.sum`/`internal` plus two
  probe tests (`probe0064_test.go`, `probe0064b_test.go`) in package
  `read_test`, so the probes use the frozen fixtures verbatim through the
  public `ExtractView`/`Extract` API. Nothing was written to the repository
  outside the `files:` list.

### Design decisions worth naming

- The artifact is `extraction{meta, preamble, sections, outline, links}`, and
  every view fills a shell from `(*extraction).document`, which already sets
  `Outline: ex.outline`, `Sections: []Section{}`, `Links: []Link{}`. A view
  replaces only the fields it owns, so "empty by default, never `null`" holds
  for all three views without a per-view literal.
- The taxonomy stays where it was: `buildExtraction` decodes, pre-scans,
  parses, extracts, renders and classifies the body (`needs_js`/`empty`)
  before returning. `ExtractView` therefore cannot answer a view on a page
  that should have failed; `TestExtractViewTaxonomyFiresFirst` passes for the
  intended reason (body threshold, script present), not by ordering luck.
- Links are collected from `article.Node` with a pre-order walk of `<a>`
  elements, which is document order by construction (the readability node
  already excludes nav/footer, so no region filter is needed on top).
  Fragment-only and empty hrefs are rejected on the raw attribute before
  resolution — probe 0065's finding that readability leaves `#…` unresolved
  makes a post-resolution scheme check wrong. Resolution is
  `base.ResolveReference` against the userinfo-stripped `final_url` base
  (already computed as `pageURL` for the readability parser); an href that
  readability already made absolute resolves to itself.
- `chars` is `runeCount(doc.Content)` in every view, so it is 0 when content
  is empty and the marker's rune count when the cap fired (34 for the outline
  small-cap marker, 30 for the links one — measured below).
- `capItems` returns `truncated=true` even when a forced first-item keep leaves
  nothing dropped (one entry, cap below it): that matches M3's `assemble`,
  which returns `truncated=true` with no marker when the overflow was not
  droppable.
- First bug found and fixed in my own code before anything was reported green:
  the dropped-chars sum was `total - used`, which in the first-item-exceeds
  case included the kept entry (marker said `7 sections omitted (2448 chars)`
  where the seven dropped entries are 2142). Changed to sum `weights[kept:]`
  directly, matching `assemble`'s `sectionChars(dropped)`. Re-measured:
  `… 7 sections omitted (2142 chars)`.

### Probe (`/tmp/0064/`, real readability + html-to-markdown)

    cp -a go.mod go.sum internal /tmp/0064/      # frozen tests included
    cd /tmp/0064 && go test ./internal/read/ -run 'TestProbe0064' -count=1 -v

Output (excerpt, measured):

    bigPage(8,300) outline chars=[306 306 306 306 306 306 306 306] cumulative=2448
      cap 650 -> kept=2 keptChars=[306 306] truncated=true
                 content="… 6 sections omitted (1836 chars)\n" chars=34
    linksPage: outline=1 links(2)=[{introduction http://example.org/docs/intro}
                                    {manual http://other.example.org/manual}] text+url=[41 37]
    linksFilterPage: outline=1 links(1)=[{one http://example.org/one}] text+url=[25]
    linksNavPage: outline=0 links(1)=[{inner link http://example.org/inner}] text+url=[34]
    linksCapPage: outline=0 links(5)=[l1..l5, in order] text+url=[41 41 41 41 41]
    linksCapPage cap 90 -> kept=2 links=[l1 l2] truncated=true
                 content="… 3 links omitted (123 chars)\n" chars=30

Edge probe (`TestProbe0064Edges`):

    outline cap 100        -> kept=1 truncated=true content="… 7 sections omitted (2142 chars)\n"
    outline 1 section cap 100 -> kept=1 truncated=true content=""   (nothing droppable, no marker)
    links view, no links   -> links=[] sections=[] content="" truncated=false   (marshals as [], not null)
    ViewSection            -> not_implemented: read views are not implemented
    ViewFor                -> not_implemented: read views are not implemented
    default==extract on linksPage: true

So every anchor survives extraction in the pinned order and count, and the cap
arithmetic is exactly as the fixtures assume. The fixture comments are one/two
runes high (`~307` per section vs measured 306; `22-char URL`/`42 per entry`
vs measured 21/41) and `linksNavPage`'s outline is empty because readability
drops the `<h1>`; none of those numbers is asserted, both caps still produce
the pinned keep/drop counts and markers, and no frozen fixture needed a change.
This reproduces probe 0065's figures independently.

### Commands and results

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1
      -> no build/vet output, gofmt printed nothing, every package ok:
         cli, config, egress, read, search, state (0 failures)

    go test ./internal/read/ -count=1 -run '<the 8 frozen view cases>' -v
      -> PASS: TestExtractOutlineView, TestExtractOutlineViewSmallCap,
         TestExtractLinksView, TestExtractLinksFiltering,
         TestExtractLinksMainContentOnly, TestExtractLinksViewSmallCap,
         TestExtractViewTaxonomyFiresFirst, TestExtractViewDefaultMatchesExtract
         (ok github.com/encador/blip/internal/read 0.008s)

    go test ./internal/read/ -count=1
      -> ok github.com/encador/blip/internal/read 0.042s

Baseline before the change, for the record: the same 8-case run failed 7 of 8
with `not_implemented: read views are not implemented` (default-view pin
passing). Not committed; no git command was run.
