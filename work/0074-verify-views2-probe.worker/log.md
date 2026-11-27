---
status: done
---

## State
Done: measured every fixture named in the job through the real
readability/markdown pipeline in `/tmp/0074/` (scratch module on the
repo's pinned `go.mod`/`go.sum`), and judged all 17 frozen task-2 cases.
Three findings: (1) the frozen cases are not all satisfiable under job
0073's zero-score rule, (2) the ties case is only satisfiable if BM25's
document length is rune count (term count ranks the wrong passage
first), and (3) job 0073 does not state that length unit.
Blocked: -

## Work
- read: `internal/read/extract_test.go` (all 1631 lines; fixtures and
  the 17 frozen cases), `internal/read/extract.go`,
  `internal/read/slug.go`, `internal/read/views.go`, `go.mod`,
  `go.sum`, `work/0073-section-for.worker/job.md`.
- read: `internal/read/model.go` - the `Section`/`Document` fields the
  payload checks use; needed to read the measured shapes.
- copied into scratch (compile deps only, not read for behaviour):
  `internal/read/fetch.go`, `internal/egress/*.go`,
  `internal/build/*.go` - `internal/read` imports `egress`, which
  imports `build`, so the scratch copy would not compile without them.
- changed: `/tmp/0074/internal/read/probe_test.go` (scratch only) -
  fixtures copied verbatim, plus a measurement harness mirroring job
  0073's chunking/BM25 rules and both selection policies. No repository
  file changed.
- ran: `cd /tmp/0074 && go test ./internal/read -run TestProbeReport
  -v -count=1` -> `PASS` (`ok ... 0.005s`; one probe test). Full output
  in `/tmp/0074/probe-output.txt`.
- ran: `cd /home/pi.guest/dev/blip && go test ./internal/read -run
  'TestExtractSection|TestExtractFor' -count=1` -> `FAIL`, 17 failures,
  every one `not_implemented: read views are not implemented`
  (`internal/read/views.go:54`). The frozen cases are red as expected
  before task 2; this also confirms the scope is the 17 listed below.

### Measured pipeline output

Scratch fixture constants are verbatim copies of
`internal/read/extract_test.go:1314` (`sectionPage`) and
`:1452` (`forRankPage`); the inline pages are verbatim copies of the
corresponding test bodies (`:1505`, `:1523`, `:1551`, `:1568`, `:1590`).
Pipeline: `buildExtraction` (`internal/read/extract.go:61`) =
decode, readability, html-to-markdown, `plainBody` threshold,
`splitSections` (`internal/read/slug.go:78`), `idSink`
(`internal/read/slug.go:31`), `assemble` (`internal/read/slug.go:454`).

#### `sectionPage` (`extract_test.go:1314`)
- preamble empty; readability keeps all 6 sections.
- ids in order: `service, setup, service-2, service-2-2,
  using-service, using-service-2` - exactly the six the job names.
  (The id-sink result is the comment's prediction at `:1311`.)
- chunk chars in order: **90, 79, 87, 95, 82, 88**.
- `--section` matched `service` + `setup` in document order = weights
  `[90 79]`, sum **169**. Cap 120 keeps `service` (90), drops `setup`
  (79), marker `… 1 sections omitted (79 chars)`, `truncated: true`;
  content is
  `"## Service\n\nThe service ... time.\n\n… 1 sections omitted (79 chars)\n"`,
  so prefix `## Service\n` and suffix ` chars)\n` both hold.
- The job's small-cap pin is therefore exact: service chunk 90 <= 120,
  and the two chunks' sum 169 > 120.

#### `forRankPage` (`extract_test.go:1452`)
- 3 chunks, one passage per section, heading line included:
  **containers 162, cooking 117, gardening 127** chars.
- Query `containers image engine`, BM25 as specified (k1=1.2, b=0.75,
  idf=`ln(1+(N-df+0.5)/(df+0.5))`), containers is first in both
  document-length variants measured:
  - term-count length: containers **3.138213509**, cooking 0,
    gardening 0;
  - rune-count length: containers **3.093151557**, cooking 0,
    gardening 0.
- Cap 200 over the rank order `[162 117 127]`: keeps containers (162),
  drops the other two (**244** chars), marker
  `… 2 passages omitted (244 chars)`, `truncated: true`. This pin only
  works if the two zero-score passages are in the ranked list; with
  positive-score-only selection the list is just containers (162) and
  the cap never fires (`truncated: false`, no marker).

#### Chunking fixture (`TestExtractForChunking`, `extract_test.go:1523`)
- measured p1=**424**, p2=**383**, p3=**376** chars.
- greedy chunking (heading line included, <= 900) gives **2** chunks:
  - chunk 0 = `## Long` + p1 + p2 = **818** chars (packed, <= 900);
  - chunk 1 = `## Long` + p3 = **385** chars (own chunk).
- Query `sentinel-one`: chunk 0 scores **1.217143684** (term length) /
  **1.208367637** (rune length); chunk 1 scores **0**. Only the packed
  chunk is hit, and its content contains both `sentinel-one` and
  `second paragraph carries`; chunk 1's content contains
  `third paragraph holds`.
- With job 0073's zero-score fill rule, this page returns **2**
  sections (packed + third). The frozen case at `:1540` requires
  `len(doc.Sections) == 1`; that is only true with
  positive-score-only selection.

#### Oversize fixture (`TestExtractForOversizeParagraphWhole`, `extract_test.go:1551`)
- the single paragraph is **1652** chars; its chunk (heading line plus
  paragraph) is **1661** chars, i.e. one whole chunk over 900 (never
  split). Query `oversize` scores it **0.287682072** in both length
  variants; only one chunk exists, so both policies return one
  passage. The case requires `Chars > 900`; measured 1661, so it is
  satisfiable.

#### Preamble fixture (`TestExtractForPreambleRankable`, `extract_test.go:1568`)
- readability keeps the pre-heading paragraph as article text:
  preamble = `The preamble paragraph mentions quokkas uniquely before
  any heading exists in this document at all.` (**99** chars);
  `splitSections` puts it in the preamble, and a heading-less chunk can
  be built from it.
- chunks = **2** (preamble 99, `## Later` 84). Query `quokkas`:
  preamble **0.663010347** (term length) / **0.670658627** (rune
  length), Later **0**. Preamble ranks first and its content has no
  heading line.
- With zero-score fill, however, the result is **2** sections and the
  content includes `## Later`; the frozen case at `:1585` asserts
  `!strings.Contains(doc.Content, "##")`. That assertion is only true
  with positive-score-only selection.

#### Ties fixture (`TestExtractForTiesByDocumentOrder`, `extract_test.go:1505`)
- 3 chunks; chars **68, 68, 62** in document order.
- Query `alpha`: first two chunks each have tf=1, same idf.
  - **term-count document length** (standard BM25): lengths 12 vs 11,
    so the scores differ - first **0.458959158**, second
    **0.475727625** -> rank order **second, first**. That contradicts
    the frozen case at `:1518`, which requires first then second.
  - **rune-count document length**: lengths 68 vs 68, so the scores are
    exactly equal - first **0.464248483**, second **0.464248483** ->
    stable document order gives **first, second**, matching the case.
- The case also requires `len(doc.Sections) == 3` (`:1515`), so it is
  satisfiable only with the zero-score third passage included *and*
  with a length measure that makes the first two equal (rune count, or
  any equivalent). The job's BM25 text does not name a length measure.

#### Fewer-than-three fixture (`TestExtractForFewerThanThree`, `extract_test.go:1590`)
- 2 chunks (alpha 62, beta 59 chars); both score above zero for
  `apples bread`: term-length **0.693147181 / 0.693147181** (exact tie,
  document order alpha,beta), rune-length **0.700249637 (beta)** >
  **0.686187354 (alpha)**. Either way `len(doc.Sections) == 2`, which
  is the case's only assertion (`:1599`), so it is satisfiable under
  either length unit and either selection policy.

### The 17 frozen cases, one by one

| # | case (`extract_test.go`) | satisfiable? | measured basis |
|---|---|---|---|
| 1 | `TestExtractSectionByID` `:1329` | **yes** | id `service` unique; its chunk is the section's own `## Service` text (90 chars, no duplicate) |
| 2 | `TestExtractSectionByTitle` `:1349` | **yes** | no id `Setup`; title `Setup` is section 1, chunk contains `follow the steps` |
| 3 | `TestExtractSectionIDWinsOverTitleCollision` `:1362` | **yes** | arg `service-2` is section 2's id (the second `Service`); section 3's *title* is `service-2` but its id is `service-2-2`; id match gives `second service section`, not `literally titled` |
| 4 | `TestExtractSectionDuplicateTitlesFirstMatch` `:1378` | **yes** | title `Using Service` occurs at sections 4 and 5; first match is id `using-service`, chunk has `First using-service` |
| 5 | `TestExtractSectionDocumentOrder` `:1391` | **yes** | args `setup`,`service` match sections 0 and 1; document order is `service` (90) then `setup` (79); content starts `## Service\n` and contains `follow the steps` |
| 6 | `TestExtractSectionMissingAmongSeveral` `:1407` | **yes** | no id/title matches `nope` or `gone-forever`; matching rule can name both in `no_section` (rule, not pipeline) |
| 7 | `TestExtractSectionMissingSingle` `:1420` | **yes** | no id/title match `missing-section`; `no_section` names it |
| 8 | `TestExtractSectionSmallCap` `:1431` | **yes** | weights `[90 79]`, cap 120 -> service kept, setup dropped, marker `1 sections omitted (79 chars)`, suffix ` chars)\n` |
| 9 | `TestExtractForRanking` `:1467` | **only with zero-fill** | 3 chunks, only containers positive (3.138), but case requires 3 sections; positive-only returns 1 |
| 10 | `TestExtractForDeterminism` `:1488` | **yes** | same input, same measured order both runs; no map iteration involved |
| 11 | `TestExtractForTiesByDocumentOrder` `:1505` | **only with zero-fill + rune-length BM25** | 3 chunks; term-count length ranks second before first (scores 0.475727625 vs 0.458959158); rune-count lengths 68/68 tie exactly at 0.464248483 and document order gives first,second; zero-fill also needed for the third (`:1515`, `:1518`) |
| 12 | `TestExtractForChunking` `:1523` | **only with positive-score-only** | 2 chunks measured (818 packed, 385 third); zero-fill returns 2 sections, case requires 1 (`content` would also carry `third paragraph holds`) (`:1540`) |
| 13 | `TestExtractForOversizeParagraphWhole` `:1551` | **yes** | one chunk, 1661 chars > 900; query hits it; both policies return 1 |
| 14 | `TestExtractForPreambleRankable` `:1568` | **only with positive-score-only** | 2 chunks; preamble 99 chars ranks first; zero-fill adds `## Later`, making `content` contain `##`, which the case forbids (`:1585`) |
| 15 | `TestExtractForFewerThanThree` `:1590` | **yes** | 2 chunks, both positive (term tie 0.693/0.693 or rune beta 0.700 > alpha 0.686); returns 2 under both policies |
| 16 | `TestExtractForNoMatch` `:1604` | **yes** | `xyzzy-unheard-of` terms hit no chunk; all scores 0 -> `no_match` under either policy |
| 17 | `TestExtractForSmallCap` `:1617` | **only with zero-fill** | 3 passages 162/117/127; cap 200 keeps containers and drops 2 (244) (`:1624`); positive-only gives one passage (162) and `truncated: false`, no marker, so the case fails |

### Where job 0073 contradicts the measurements

1. **Zero-score selection.** `work/0073-section-for.worker/job.md:58-59`
   says zero-score chunks fill the top 3 "unless fewer than 3 chunks
   scored above zero". That rule:
   - satisfies #9 (`:1467`), #11 (`:1515`), #17 (`:1624`);
   - contradicts #12 (`:1540`), where 2 chunks exist and 1 positive ->
     fill returns 2, not the required 1; and
   - contradicts #14 (`:1585`), where fill returns the zero-score
     `## Later` passage and the content then contains `##`, which the
     case forbids.
   Conversely, positive-score-only selection satisfies #12 and #14 but
   fails #9, #11 and #17. **No single zero-score policy satisfies all
   17 cases.** Measured reconciliation (not in the job text): pad
   zero-score chunks only when the document has **at least 3 chunks**
   (or, equivalently, return only scored passages when fewer than 3
   chunks exist). Under that rule the measured outputs are: #9 3,
   #11 3, #17 3 (cap drops to 1 with marker), #12 1, #14 1, #15 2,
   #13 1, #16 no_match - i.e. all 17 pass, but the rule is an open
   decision the job does not state.
2. **BM25 document length.** `job.md:51-54` gives k1, b and idf but not
   the length term. With the standard total-term length the ties
   fixture is not a tie: second (0.475727625) outranks first
   (0.458959158), so #11 fails. With rune-count lengths the two are
   exactly equal (0.464248483 each, 68 chars each) and document order
   gives first,second, so #11 passes. The frozen case therefore pins a
   length measure the job text leaves open; a real implementation using
   the ordinary term-count BM25 cannot satisfy it.
3. **No contradiction found in the chunking/passage rules.** The
   measured chunking matches `job.md:46-50`: p1+p2 packed at 818 <= 900,
   p3 its own 385-char chunk, the oversize paragraph whole at 1661, and
   the 99-char preamble heading-less and rankable. The `--section`
   matching/cap rules also measure cleanly: the ids are exactly the six
   named, and the 120 cap keeps service (90) while dropping setup (79).

### Not verified / limits

- I did not implement `ExtractView` task 2. Satisfiability above is the
  scratch mirror of job 0073's stated rules over the real extraction
  artifact (`/tmp/0074/.../probe_test.go`), not the task-2 code.
- The section id-vs-title matching and the all-or-nothing `no_section`
  message are not produced by the extraction artifact; those cases are
  judged from the measured ids/titles and the stated matching rule, and
  a real implementation could still get the message wording or
  ordering wrong (the cases only require substrings).
- The payload/cap composition (`joinParts` + raw marker) was measured
  with the raw marker string, which yields the single trailing newline
  the section cap case asserts (`:1442`); passing
  `truncationMarker` (which already ends in `\n`) into `joinParts`
  would double it and fail that suffix, so the writer must pass the
  bare marker.
