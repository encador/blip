---
status: done
---

## State
Done: `ExtractView` now implements `ViewSection` and `ViewFor`;
all 17 frozen task-2 cases pass, the full gate is clean.
Blocked: -

## Work
- read: `work/0073-section-for.worker/job.md` - the task.
- read: `internal/read/extract_test.go` (all 1635 lines; the 17 frozen
  task-2 cases, the fixtures `sectionPage`, `forRankPage`, `forTiesPage`,
  and the helpers `sectionView`, `forView`).
- read: `internal/read/views.go` - the stub, `View`, `ExtractView`,
  `capItems`, `truncationMarker`.
- read: `internal/read/extract.go` - the `extraction` artifact,
  `buildExtraction`, `document`, `joinParts` use.
- read: `internal/read/model.go`, `internal/read/slug.go` - `Section`,
  the codes, `mdSection`, `splitSections`, `joinParts`.
- read: `internal/read/fetch.go` (`type Error`, `FetchResult`) and the
  `fetchErr` helper in `fetch_test.go` - needed after `view.go` used
  `*Error` for `not_implemented`; the new codes the cases assert with
  `errors.As` live on the same type.
- read: `DESIGN.md` §7 (view-payload block) - confirms positive-only
  ranking, rune-length BM25, id-before-title matching and the per-view
  payload/cap rules the job states.
- read: `work/0074-verify-views2-probe.worker/log.md` - its measured
  chunk chars (sectionPage 90/79, forRankPage 162/117/127, ties 68/68/62,
  chunking 818+385, oversize 1661, preamble 99) informed the expected
  shapes. Its satisfiability table is stale: it was written against an
  older revision of the frozen cases and claims no single zero-score
  policy fits (needing zero-fill for Ranking/Ties/SmallCap and
  positive-only for Chunking/Preamble). The current cases all require
  positive-only (Ranking `len==1`, Ties `len==2`, SmallCap on
  `forTiesPage` at cap 120, Chunking `len==1`, Preamble forbids `##`),
  exactly the job's rule and DESIGN §7. No contradiction remains; the
  stale table changed nothing.
- changed: `internal/read/rank.go` (new) - passage chunking and BM25:
  preamble as one heading-less passage; each section's chunk split at
  blank lines after its heading line and packed greedily under 900 runes
  (heading line carried by every passage; an oversize paragraph stays
  one whole passage; the first paragraph always joins the heading);
  tokenizer = lowercase runs of letters/digits/marks; BM25 with k1=1.2,
  b=0.75, `idf=ln(1+(N-df+0.5)/(df+0.5))`, length = rune count of the
  chunk text including the heading; distinct query terms summed once;
  positive scores only, `sort.SliceStable` over document-ordered chunks
  so exact ties keep document order, top 3.
- changed: `internal/read/views.go` - header comment updated (section/for
  no longer stubbed); `ExtractView` gained `ViewSection`/`ViewFor`
  branches (each builds the artifact once, so the failure taxonomy still
  fires first); `sectionPayload` with `matchSection` (exact id anywhere
  wins, else first exact title in document order; all-or-nothing
  `no_section` naming every missing value with `no section named "a",
  "b"`), marked sections in document order, content joined by `joinParts`
  in the same order, cap over their `Chars`; `forPayload` with
  positive-ranked passages, per-passage parent id/level/title and the
  passage's `Chars`, content joined in rank order (heading line included
  in the passage text; preamble has none), all-zero `no_match` naming the
  query, cap dropping the rank tail; the marker text factored into
  `omissionMarker` (bare, no trailing newline) so `joinParts` adds the
  single newline the cap cases assert, while `truncationMarker` keeps its
  exact prior output. `chars` is the rune count of `content` in both.
- changed: `work/0073-section-for.worker/log.md` - this log.
- not changed: `internal/read/extract.go`, any test, any other file. The
  artifact needed no seam: `ex.preamble`, `ex.sections`, `ex.outline` and
  `ex.document` carried everything both views need.
- ran: `cd /home/pi.guest/dev/blip && go build ./... && go vet ./... &&
  gofmt -l . && go test ./internal/read/ -count=1` -> clean, `ok
  github.com/encador/blip/internal/read 0.054s`.
- ran: `cd /home/pi.guest/dev/blip && go test ./internal/read/ -run
  'TestExtractSection|TestExtractFor' -count=1 -v` -> all 17 `--- PASS`
  (8 section + 9 for), `ok ... 0.007s`; no skips.
- ran: `cd /home/pi.guest/dev/blip && go build ./... && go vet ./... &&
  gofmt -l . && go test ./... -count=1` -> clean, every package `ok`
  (cli, config, egress, read, search, state), no `gofmt -l` hit.
- no scratch probe was needed: every frozen case passed on the first
  full run against the real pipeline, so `/tmp/0073/` was not used.
