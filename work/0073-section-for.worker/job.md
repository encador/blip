---
agent: worker
milestone: M4 — read views (job 0063, task 2)
files:
  - internal/read/views.go
  - internal/read/rank.go
  - internal/read/extract.go
---

# 0073 — section selection and for ranking

## Why

Task 2 of M4 (architect job 0063): the `--section` and `--for` views.
The frozen cases in `internal/read/extract_test.go` (17, all failing
on the `not_implemented` stub) are the contract.

## Do

Implement `ExtractView` for `ViewSection` and `ViewFor` per DESIGN
§7's view-payload block, on the extraction artifact task 1 built.

**`--section`** (`View.Sections`, argument order preserved by the
caller):

- Matching per argument, in order: (1) a section whose `ID` equals
  the argument exactly; (2) otherwise the first section in document
  order whose `Title` equals the argument exactly. Id wins over a
  title collision, first match wins on duplicate titles.
- All-or-nothing: collect every argument that matched nothing; if
  there is one, the URL fails with `*read.Error{Code: CodeNoSection}`
  and a message naming every missing value (`no section named "a", "b"`
  idiom; the values are caller input, safe to quote).
- Matched sections: `sections` carries the matched outline entries in
  **document order** (argument order is irrelevant), `content` is
  their markdown chunks joined in the same order (the `joinParts`
  idiom, heading line included). `outline` stays populated; `links`
  stays empty.
- The cap drops whole matched sections from the end with the M3
  rules: first-item-exceeds keeps the first match whole, marker
  `… N sections omitted (N chars)` in `content`, never charged against
  the cap, `truncated: true`.

**`--for`** (`View.ForQuery`):

- Chunks: the preamble is one heading-less chunk; each section splits
  at paragraph boundaries (blank lines in its chunk markdown, after
  the heading line) and packs greedily while the passage text —
  heading line plus paragraphs — stays ≤ 900 runes; a single paragraph
  over 900 is one whole chunk, never split.
- Ranking: BM25 over the chunks. Terms are lowercase runs of letters,
  digits and marks, from both query and chunk text; constants k1=1.2,
  b=0.75, idf=ln(1+(N-df+0.5)/(df+0.5)); the length unit is the
  **rune count of the chunk text** (heading included — blip counts
  chars as runes everywhere, and rune lengths are what make exact ties
  possible; probe 0074 measured term-count lengths breaking the
  frozen tie). Rank by score descending, ties by document order.
- **Positive only**: a passage is returned only when its chunk
  carries at least one query term; up to 3 by rank. Zero-score chunks
  are never filler — the model has no score field, so a filler passage
  would look ranked (probe 0074 proved no fill policy satisfies the
  frozen cases).
- **Every score zero** (no chunk carries any query term — including a
  query with no terms) is `*read.Error{Code: CodeNoMatch}` with a
  message naming the query (`no passage matched "…"` idiom; caller
  input, safe to quote).
- Output: `sections` carries one entry per passage in rank order —
  the parent section's `ID`/`Level`/`Title` and the passage's own
  `Chars`; a preamble passage carries the empty parent (`ID` `""`,
  `Level` 0, `Title` `""`). `content` is the passages in rank order,
  each under its parent heading line (`## Title` idiom); a preamble
  passage carries no heading line. `outline` stays populated.
- The cap drops whole passages from the rank tail — the lowest-ranked
  first — with the marker `… N passages omitted (N chars)`,
  first-item-exceeds, never charged, `truncated: true`.

`chars` stays the rune count of `content` in every view. The failure
taxonomy still fires before any view. Nothing about task 1's views,
the default view, `Extract` or the CLI changes.

Probe in scratch (`/tmp/0073/`) what the frozen fixtures need through
the real pipeline if the artifact's shape leaves any doubt (probe
0074's measurements are on the record and are the ground truth); stop
with measured evidence if a frozen case cannot be satisfied, and never
touch a test.

## Read

- `internal/read/extract_test.go` — the 17 frozen cases (the
  contract), the fixtures `sectionPage`, `forRankPage`, and the
  helpers `sectionView`, `forView`; the task 1 view cases around them
  are the boundary that must stay green.
- `internal/read/views.go` — the stub being completed (`View`,
  `ViewKind`, `ExtractView`, the task 1 payload helpers `capItems`,
  `truncationMarker`).
- `internal/read/extract.go` — the extraction artifact (section
  chunks, preamble), `joinParts`; `internal/read/slug.go` —
  `mdSection`; `internal/read/model.go` — `Section`, `Link`,
  `CodeNoSection`, `CodeNoMatch`.
- `DESIGN.md` §7 — the view-payload block and taxonomy table.
- `work/0074-verify-views2-probe.worker/log.md` — the measured
  satisfiability report for these fixtures, if it exists when you
  start.

## Write

- `internal/read/views.go`, `internal/read/rank.go` (new),
  `internal/read/extract.go` only if the artifact needs a seam, and
  the own log at `work/0073-section-for.worker/log.md`. Nothing else:
  no test edits, no other files, no commits.

## Done when

- The 17 frozen cases are green (`go test ./internal/read/
  -count=1`), the full suite (task 1's cases included) is green, and
  `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- A frozen fixture proves unsatisfiable against the real pipeline —
  stop with the measured evidence; do not patch the test.
- The ranking or matching rules above contradict a frozen case — the
  case wins; stop and name the contradiction instead of inventing a
  resolution.

## Do not

- CLI flag work (task 3). Behaviour changes to task 1's views, the
  default view or `Extract`. Test edits of any kind.
