---
status: done
---
## State
Done: `TestExtractForInlineCodeSpansScore` green, every grammar pin green, full
suite green, `go build ./... && go vet ./... && gofmt -l .` clean. The only
file changed is `internal/read/rank.go`.
Blocked: -

## Work
- read: `work/0080-ranking-grammar.worker/job.md` — the task.
- read: `internal/read/rank.go` — `rankingText`, `fenceStart`/`fenceEnds`,
  `stripDestinations`, `destinationEnd` (the code to change).
- read: `internal/read/extract_test.go:1638-2094` — the frozen pins named in
  `## Read`; the failing contract is `TestExtractForInlineCodeSpansScore`
  (line 1984), which needs `request` to score from
  `` `handlers[i](request)` ``.
- read: `internal/read/slug.go:160-300` — `inlinePieces`' code-span scanner
  (run of N backticks closes on the next run of exactly N, a longer run is
  inner text and is skipped whole) and `unescapeBackticks`.
- read: `/home/pi.guest/go/pkg/mod/github.com/!johannes!kaufmann/html-to-markdown/v2@v2.5.2/plugin/commonmark/render_code.go`
  — beyond `## Read`; read to know what an inline `<code>` element becomes in
  the extracted markdown (the passage text `rankingText` scans). It writes
  `<code>x</code>` as `` `x` `` where the fence length is one more than the
  longest backtick run in the content, so the test's span is a single
  unescaped backtick pair.
- read: `/home/pi.guest/go/pkg/mod/github.com/!johannes!kaufmann/html-to-markdown/v2@v2.5.2/ESCAPING.md`,
  `.../plugin/commonmark/commonmark.go:154-176`, `.../internal/escape/*` —
  beyond `## Read`; read to establish that html2md escapes a literal prose
  backtick as `` \` `` (commonmark.go's `EscapedChar` list includes '`'),
  which matters for the escaped-backtick note below.
- changed: `internal/read/rank.go` — `stripDestinations` now scans runs of
  backticks: an opening run of N is closed by the next run of exactly N
  (`codeSpanEnd`, mirroring slug.go's `inlinePieces`), and the whole span is
  copied verbatim, so a `](destination)` shape inside inline code is no
  longer stripped; an unpaired run stays literal text and scanning continues.
  Nothing else in the grammar moved: fences (`fenceStart`/`fenceEnds`),
  `destinationEnd`, paragraph packing and the BM25 length term are untouched,
  and the length term still measures the stripped text (the span body now
  counts, which is the point of the pin). The old `i = end; i++` became
  `i = end + 1` because the loop's post-increment was dropped to allow the
  multi-byte span copy; behaviour of that branch is byte-identical.
  `rankingText`'s comment was extended to state the span rule next to the
  fence rule.
- ran: `go test ./internal/read/ -run TestExtractForInlineCodeSpansScore -count=1 -v`
  before the change -> `FAIL ... no_match: no passage matched "request"`
  (the `](request)` tail of `handlers[i](request)` was stripped, so the
  token never reached the index).
- ran: `go test ./internal/read -run 'TestExtractFor' -count=1 -v` after the
  change -> all 26 `TestExtractFor*` cases PASS, `TestExtractForInlineCodeSpansScore`
  among them.
- ran: `go build ./... && go vet ./... && gofmt -l . ; echo exit` ->
  no build/vet output, `gofmt -l` empty, exit 0.
- ran: `go test ./... -count=1` -> all packages ok (`internal/cli`,
  `internal/config`, `internal/egress`, `internal/read`, `internal/search`,
  `internal/state`), no failures.
- ran: the nine named grammar pins in one `go test -run` invocation, `-v` ->
  `TestExtractForFenceNeverSplit`, `TestExtractForParenDestinationStripped`,
  `TestExtractForCodeTextScores`, `TestExtractForLongFenceAtomic`,
  `TestExtractForInlineCodeSpansScore`, `TestExtractForLongFenceWithBlankLineAtomic`,
  `TestExtractForLinkedImageLabelsScore`, `TestExtractForHeadingLinkLabelScores`,
  `TestExtractForMultilineLabelScores` — all PASS.
- ran: `/tmp/0080-ranking-grammar.worker/htmlcheck` (scratch module importing
  the same html2md v2.5.2 with base+commonmark plugins and smart escaping) on
  three snippets -> `<code>handlers[i](request)</code>` becomes
  `Register with `handlers[i](request)` before use.`; prose `don`t` becomes
  ``the don\`t [label](https://a.io/zebra) pair``; a pair of literal prose
  backticks becomes ``one \` and [label](https://a.io/zebra) two \` end``.

## Note for the architect (not changed, outside the job's grammar)

The scanner added here recognises a span delimiter on a raw backtick run, as
`## Do` specifies ("a run of N backticks closes on the next run of N") and as
`inlinePieces` behaves after `unescapeBackticks`. html2md writes a *literal*
prose backtick as `` \` ``, so a line such as
``one \` and [label](https://a.io/zebra) two \` end`` (measured above) reads as
an escaped literal in markdown but is paired as a span here, and the
destination inside it is then not stripped — i.e. `zebra` would score. No
frozen pin covers a literal backtick in prose (grep for ``\`` in
`*_test.go` finds none), so nothing is traded today; `slug.go` has the same
latent shape. If the grammar should treat `\`` as escaped literal text rather
than a delimiter, that is a new decision for the architect, and I did not make
it.
