---
status: done
---
## State

Done: the ranking-text mechanism from `## Do` is implemented in
`internal/read/rank.go`: the pass is fence-aware (matched fence lengths),
link/image destinations outside fences are stripped with balanced-paren
parsing, and the BM25 length term now measures the same stripped text the
tokenizer sees. `TestExtractForPlainLengthParity` is green and every other
`internal/read` case is green.

Blocked: two of the three frozen pins,
`TestExtractForParenDestinationStripped` (`extract_test.go:1834`) and
`TestExtractForCodeTextScores` (`extract_test.go:1855`), cannot pass from
the allowed files, for a reason the job's three points do not cover, and
one of them does not exercise the defect it targets:

1. **Their heading never reaches extraction.** Both fixtures give the
   `<h2>` the same text as `<title>` (`<h2>Parens</h2>` / `<title>Parens</title>`
   at `extract_test.go:1837-1838`; `<h2>Handlers</h2>` / `<title>Handlers</title>`
   at `extract_test.go:1859-1860`). go-readability deletes such a heading:
   `headerDuplicatesTitle` removes an h1/h2 whose text is >0.75 similar to
   the article title (`parser.go:2343-2352` of
   `codeberg.org/readeck/go-readability@v0.0.0-20260615104154-29522a0e224f`,
   called at `parser.go:843`). The markdown handed to `splitSections` has no
   heading at all, so `splitSections` returns no sections and the only
   passage is the heading-less preamble, whose parent `Section` is the zero
   value — hence the measured `sections [{ 0  123}]` / `[{ 0  97}]` and the
   `ID` assertions on "parens"/"handlers" that can never hold. Renaming
   either heading (title unchanged) makes both cases pass, measured below.
   Restoring the heading means changing extraction/readability behaviour
   (outside the three named points, and `extract.go` is writable only for a
   `stripLinkTargets` upgrade), or changing the fixtures (a test edit).

2. **The paren fixture does not exercise balanced-paren parsing.** html2md
   percent-encodes destination parens, so the fixture's markdown is
   `[label text](https://a.io/Foo_%28bar%29/zebra)` — no literal `)`
   before the closing one, so `stripLinkTargets`' first-`)` rule already
   drops the whole destination and `zebra` already scores `no_match` on the
   pre-fix code (measured). The case cannot distinguish the old rule from
   the balanced one; a fixture that pinned this would need a literal paren
   in the destination, which this HTML→markdown pipeline does not produce.

Question for the architect: should the two fixtures be corrected (h2 text
distinct from `<title>`, and the paren fixture given a destination whose
literal parens survive conversion), or should extraction be allowed to
keep a heading that duplicates the title? I changed no tests and did not
touch extraction.

## Work

- read: `work/0078-fix-review-0077.worker/job.md` — the task.
- read: `internal/read/extract_test.go` (for-view cases ~1476-1960, helper
  `forView` at 1302, threshold pins named below) — the contract.
- read: `internal/read/rank.go` — `splitParagraphs`, tokenizer,
  `rankPassages` length term.
- read: `internal/read/extract.go` — `stripLinkTargets`, `plainBody`.
- read: `internal/read/slug.go` (`linkLabel` 366-414, `escapable` 164-166)
  — the balanced-destination grammar to reuse.
- read: `internal/read/views.go` (145-230) — beyond `## Read`: needed to
  establish that an empty-ID `Sections` entry is the zero-value preamble
  parent, which is how the heading loss surfaced.
- read: `/home/pi.guest/go/pkg/mod/codeberg.org/readeck/go-readability@v0.0.0-20260615104154-29522a0e224f/parser.go`
  (390-412, 843-849, 2337-2352) — beyond `## Read`: needed to prove why the
  h2 vanishes before `splitSections`.
- changed: `internal/read/rank.go` — replaced the in-loop
  `stripLinkTargets(p.text)` + `runeCount(p.text)` with one
  `rankingText(p.text)` used for both tokens and the BM25 length term, so a
  destination length cannot move a score (the parity pin); added
  `fenceStart`/`fenceEnds` (N-marker opens, ≥N closes) and
  `stripDestinations`/`destinationEnd` (balanced parens, backslash escapes,
  left untouched inside a fence). Destination parsing follows `linkLabel`'s
  grammar; `stripLinkTargets` in `extract.go` was left as is (the job's
  own option), so `plainBody` and the M3 threshold pins are unchanged.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> no output from any
  of the three (clean).
- ran: `go test ./... -count=1` -> every package `ok` except
  `internal/read`: `--- FAIL: TestExtractForParenDestinationStripped
  (extract_test.go:1851: sections [{ 0  123}], want the label match)` and
  `--- FAIL: TestExtractForCodeTextScores (extract_test.go:1868: sections
  [{ 0  97}], want the code-text match)`; exit 1. These are the same failure
  messages measured before the change, i.e. the mechanism neither caused nor
  can remove them.
- ran: `go test ./internal/read/ -run 'TestExtractForPlainLengthParity|
  TestExtractForLinkTargetsNeverScore|TestExtractForFenceNeverSplit|
  TestExtractForLongFenceAtomic' -v` -> all PASS (parity was FAIL before:
  `sections [{second ...} {first ...}], want the exact tie resolved by
  document order`).
- ran: `go test ./internal/read/ -run 'TestExtractNeedsJSPlainTextThreshold|
  TestExtractLinkHeavyProsePasses|TestExtractImageOnlyPage' -v` -> all PASS
  (the M3 threshold pins; `stripLinkTargets` untouched).
- ran (scratch `/tmp/0078-fix-review-0077.worker/repo`, a copy of the tree,
  ad-hoc test calling the unexported `rankingText`, never written into the
  repo): `Read [label](https://a.io/Foo_(bar)/zebra) now` -> `Read [label
  now`; `[label](https://a.io/a\)b/zebra)` -> `[label`; unbalanced
  `[label](http://a.io/x` -> unchanged; ```` ```\ndispatch[0](request)\n```\n
  after [x](y) ```` -> the fenced line untouched, the trailing link
  stripped; an inner line of three backticks inside a four-backtick fence
  kept inert. -> PASS, the mechanism behaves as specified.
- ran (scratch, same copy): the two frozen pages with the `<h2>` renamed to
  "Dispatch Notes"/"Link Notes" (titles unchanged) through the real
  `ExtractView` -> code case: `sections [{ID:dispatch-notes ...}]` for query
  "request"; paren case: `[{ID:link-notes ...}]` for "label" and
  `no_match` for "zebra". -> PASS. Repeated against the pre-fix copy: the
  same three results, proving neither pin tests a mechanism point — the code
  text already scored, and the percent-encoded destination already dropped
  whole.
- ran (scratch, pre-fix copy): `read.Extract` on the paren page, printing the
  markdown before `splitSections` -> `Read the [label
  text](https://a.io/Foo_%28bar%29/zebra) ...` with no `## Parens` heading.
  Same for the code page: `## Handlers` absent, code fence plus paragraph
  only.
- ran: `go test ./internal/read/ -run 'TestExtractForPlainLengthParity|
  TestExtractForParenDestinationStripped|TestExtractForCodeTextScores' -v`
  before the change -> parity failed on section order, the other two on the
  empty-ID preamble section (the messages quoted above).
