---
status: done
---
## State
Done: every probe point measured in scratch `/tmp/0065/` against the pinned
readability/markdown versions; all 8 frozen view cases are satisfiable, with two
off-by-one arithmetic comments in fixtures and two precision issues in the job
text named below. No repository code or test was changed.
Blocked: -
## Work
- read: `work/0065-verify-views-probe.worker/job.md` (this task).
- read: `internal/read/extract_test.go` — frozen cases, fixtures and helpers copied verbatim.
- read: `internal/read/views.go`, `internal/read/extract.go`, `internal/read/slug.go`,
  `internal/read/model.go` — the pipeline the scratch probe mirrors.
- read: `go.mod`, `go.sum` — copied into scratch so the probe uses readability
  v2.1.3, html-to-markdown v2.5.2, x/net v0.63.0 exactly.
- read: `work/0064-views-outline-links.worker/job.md` — the task text being verified.
- read: `internal/read/fetch.go` (first 160 lines) — beyond `## Read`: needed the
  `FetchResult`, `Error` and `CodeTooLarge` definitions so the copied
  `extract.go`/`model.go` compile without the egress engine.
- changed: `work/0065-verify-views-probe.worker/log.md` — this report, the only
  repository path written.
- scratch: `/tmp/0065/go.mod`, `go.sum` copied; `/tmp/0065/read/extract.go`,
  `slug.go`, `model.go` copied verbatim; added only `/tmp/0065/read/fetchstub.go`
  (`FetchResult`, `Error`, `CodeTooLarge`), `fixtures.go` (verbatim constants and
  `bigPage`) and `probe.go`/`main.go` (probe harness).

### Scratch setup and probe command

    cp /home/pi.guest/dev/blip/go.mod /home/pi.guest/dev/blip/go.sum /tmp/0065/
    cp /home/pi.guest/dev/blip/internal/read/{extract,slug,model}.go /tmp/0065/read/
    cd /tmp/0065 && gofmt -w . && go run .

Result: `go run` exits 0; output below is the measured `/tmp/0065/probe.out`.
`go version` = go1.27.3, matching the repo's `go 1.27.3`.

### simplePage — outline model today

`read.AnalyzeExtract(simplePage, 0)`:

- `parse_ok=true article_node=true plain=172 has_script=false`
- content = `"## Service\n\nThe service handles requests with care and answers politely every time it is called.\n\n## Usage\n\nRun the tool once, then read the output it printed on stdout for details.\n"`
- `chars=182 truncated=false`
- outline = `[{ID:service Level:2 Title:Service Chars:96} {ID:usage Level:2 Title:Usage Chars:83}]`
- chunks = `[96 83]`

This is exactly the outline `TestExtractOutlineView` pins (`service`/`usage`,
level 2, `Service`/`Usage`, nonzero chars), and the same entries
`TestExtractDocumentShape` already pins.

### bigPage(8, 300) — splitSections chunk sizes and the 650 cap

Copied `bigPage(8, 300)` through the real extraction/split:

- `parse_ok=true article_node=true plain=2423 has_script=false`
- `preamble_len=0`
- chunks: S1..S8 each **306** runes; cumulative **2448** runes
  (`[306 306 306 306 306 306 306 306]`); outline `Chars` are the same eight 306s.
- prefix sums: 0, 306, 612, 918, 1224, 1530, 1836, 2142, 2448.
- job-0064 outline cap simulation at 650: **kept 2, dropped 6, cumulative 612,
  dropped sum 1836, truncated=true**, marker =
  `"… 6 sections omitted (1836 chars)"`, content =
  `"… 6 sections omitted (1836 chars)\n"`.
- comparison, M3 `Extract(..., maxChars=650)`: content starts `"## S1"`,
  `truncated=true`, content length 650 (two sections plus the M3 marker).

Arithmetic check: 2×306 = 612 ≤ 650; 3×306 = 918 > 650, so exactly 2 kept and
6 dropped. The test comment's "~307" and "614" are one/two runes high (actual
306 and 612), but no assertion pins those numbers; the pinned outcome
(2 kept, 6 dropped, cumulative ≤ 650) holds.

### linksPage

Real `article.Node` (rendered):

    <div id="readability-page-1" class="page"><article>
    <h2>Guide</h2>
    <p>See the <a href="http://example.org/docs/intro">introduction</a> first, then the
    <a href="http://other.example.org/manual">manual</a> for every detail
    about how the service is configured and maintained over time.</p>
    </article></div>

- anchors in node, in document order, count 2:
  - `raw_href="http://example.org/docs/intro"`, text `"introduction"` (became absolute; `abs_raw=true`)
  - `raw_href="http://other.example.org/manual"`, text `"manual"` (absolute)
- collector result = `[{introduction http://example.org/docs/intro} {manual http://other.example.org/manual}]`.
- outline = `[{ID:guide Level:2 Title:Guide Chars:200}]`.

So (a) both anchors survive in pinned order/count, (b) readability already
resolved these relative hrefs to absolute, and the resolved values match the
pinned `read.Link`s; the links view's outline pin (`guide`, length 1) is also
satisfied.

### linksFilterPage

Real `article.Node` keeps four anchors, in order:

1. `raw_href="http://example.org/one"`, text `"one"` — absolute already.
2. `raw_href="#anchor"`, text `"fragment"` — **left raw** (`abs_raw=false`);
   `base.ResolveReference` gives `http://example.org/page#anchor`.
3. `raw_href="mailto:x@example.org"`, text `"mail"` — absolute, scheme `mailto`.
4. `raw_href="http://example.org/empty-text"`, text `"   "` (three spaces),
   collapsed/trimmed `""` — resolved absolute with empty text.

Applying job 0064's filters (empty text, fragment-only, non-http(s)) gives
collector = `[{one http://example.org/one}]`, exactly the pin in
`TestExtractLinksFiltering`.

Note for implementation: readability does **not** normalize the fragment-only
`#anchor`; it must be recognised from the raw href (or by comparing the
resolved URL with the base), not from "the href is already absolute".

### linksNavPage

Real `article.Node` is:

    <div id="readability-page-1" class="page"><article>

    <p>The inner <a href="http://example.org/inner">inner link</a> belongs to the main
    content, with surrounding prose long enough that the extraction keeps
    the whole paragraph as it stands here.</p>
    </article></div>

- nav and footer are absent from the article node; the `<h1>Main</h1>` is also
  dropped by readability.
- anchors in node: count 1, `raw_href="http://example.org/inner"` (absolute),
  text `"inner link"`.
- collector = `[{inner link http://example.org/inner}]`, exactly
  `TestExtractLinksMainContentOnly`'s pin.
- outline = `[]` (because the h1 was dropped). This case does not pin an outline,
  so it is still satisfiable; it does mean a links view's "outline populated"
  can legitimately be an empty outline for this page.

### linksCapPage

Real `article.Node` keeps all five anchors, in order `l1`..`l5`; every raw href
is already absolute (`http://example.org/l1` ... `/l5`), text is the 20-letter
run. Measured per entry:

- text chars = 20
- URL chars = 21 (`"http://example.org/l1"`, not 22)
- per-entry cumulative = **41** (not 42)

Cap 90 simulation: **kept 2, dropped 3, cumulative 82, dropped sum 123,
truncated=true**, marker = `"… 3 links omitted (123 chars)"`, content =
`"… 3 links omitted (123 chars)\n"`; kept URLs are l1 and l2 in order. This
satisfies every assertion in `TestExtractLinksViewSmallCap` (2 entries,
truncated, marker prefix/suffix, l1/l2 order). The fixture comment "22-char URL
… 42 chars per entry … 84" is off by one; 90 still keeps exactly two and drops
three, so no assertion is affected.

### needs_js fixture (`TestExtractViewTaxonomyFiresFirst`)

Measured through the real pipeline:

- `parse_ok=true`, `article_node=true`, parse/markdown errors empty
- markdown = `"Loading\n"`, `plain=7` (< 500)
- `has_script=true`
- `Extract` result: `error_code="needs_js"`, message
  `"the page has almost no text; its content is built by scripts"`
- body-threshold branch reached: `plain 7 < 500`, script src present, article
  node present → **true**.

So extraction fails at the body-threshold classification (not the
`extractionFailure` fallback), and `needs_js` is reachable before a view runs,
as `TestExtractViewTaxonomyFiresFirst` requires.

### Frozen cases, one by one

All 8 are satisfiable by a real implementation on the measured data:

1. `TestExtractOutlineView` — satisfiable. `simplePage` yields exactly the pinned
   2-entry outline (`service`/`usage`, level 2, titles, nonzero chars); the view
   only has to emit empty content/chars=0 and empty non-nil sections/links while
   keeping metadata (title measured `"Sample Page"`).
2. `TestExtractOutlineViewSmallCap` — satisfiable. 8 chunks × 306 = 2448;
   a 650 cap on cumulative entry Chars keeps the first 2 (612), drops the last
   6 (1836), marker `"… 6 sections omitted (1836 chars)"`, content with that
   marker plus `\n`, truncated=true, kept entry Chars nonzero.
3. `TestExtractLinksView` — satisfiable. `linksPage` article node has the 2
   pinned anchors in order with absolute resolved hrefs; outline is
   `[{guide …}]`; view returns content empty, truncated=false.
4. `TestExtractLinksFiltering` — satisfiable. The node has 4 anchors; after
   empty-text/fragment-only/non-http(s) filtering only
   `{one, http://example.org/one}` remains, exactly as pinned.
5. `TestExtractLinksMainContentOnly` — satisfiable. The `nav` and `footer`
   anchors never reach `article.Node`; only the inner link remains, exactly as
   pinned. (The h1 is also dropped, so the links outline here is empty; the case
   does not assert it.)
6. `TestExtractLinksViewSmallCap` — satisfiable. Five 41-rune entries; cap 90
   keeps 2 (82) and drops 3 (123), URLs l1/l2 in order, marker
   `"… 3 links omitted (123 chars)"` with the pinned prefix/suffix, truncated=true.
   The "42/84" comment is off by one, the assertions are not.
7. `TestExtractViewTaxonomyFiresFirst` — satisfiable. The `needs_js` fixture
   fails at the body threshold (plain=7 < 500, script src present, article node
   present), so the taxonomy can fire before the outline view.
8. `TestExtractViewDefaultMatchesExtract` — satisfiable and already passing:
   the repo test run below shows PASS; the artifact refactor can preserve it by
   returning `Extract` unchanged for `ViewDefault`.

### Where job 0064's text and the measurement differ

No case is unsatisfiable, but the job text is imprecise in two places and one
fixture comment is arithmetically wrong:

- Job 0064 says readability already resolves relative hrefs so "the hrefs in
  `article.Node` may be absolute already". Measured: true for `/docs/intro`,
  `/manual`, `/one`, `/inner`, `/l1`..`/l5`, but **false for the fragment-only
  `#anchor`, which stays raw**. An implementation must test fragment-only
  against the raw href (or against the base URL) before/independently of
  resolution; resolving first turns it into `http://example.org/page#anchor`,
  which a naive "has scheme" check would wrongly keep.
- Job 0064 says the links view has "outline populated". Measured: for
  `linksNavPage`, readability drops the h1, so the links view's outline is
  legitimately empty. This is not pinned by that case; "populated" should be
  read as "built from the model", not "non-empty".
- Fixture arithmetic comments: `TestExtractOutlineViewSmallCap` says ~307 per
  section / 614 for two, measured 306 / 612; `TestExtractLinksViewSmallCap` says
  22-char URL / 42 per entry / 84 for two, measured 21 / 41 / 82. Both caps still
  produce the asserted keep/drop counts and markers, and job 0064 states no
  contradictory exact number.

### Frozen tests run as written in the repo (read-only)

    go test ./internal/read/ -count=1 -run 'TestExtractOutlineView$|TestExtractOutlineViewSmallCap$|TestExtractLinksView$|TestExtractLinksFiltering$|TestExtractLinksMainContentOnly$|TestExtractLinksViewSmallCap$|TestExtractViewTaxonomyFiresFirst$|TestExtractViewDefaultMatchesExtract$' -v

Result: 7 FAIL, each at the stub (`not_implemented: read views are not
implemented`), and `TestExtractViewDefaultMatchesExtract` PASS. This confirms the
frozen file compiles and the only current blocker is the stub; the probe above
shows every fixture's data is otherwise satisfiable.
