---
status: done
---
## State
Base: 8c0bf23b054202170e918bf5dcedd1268e8e384a
Done: Both frozen pins green and the full format-gated acceptance clean; blockText's two consumers audited.
Blocked: -
## Work
- read: `work/0323-preserve-marker-edge-only.writer/job.md` - the whole of the instructions.
- read: `work/0323-preserve-marker-edge-only.writer/log.md` - the stamped Base, kept as written.
- read: `internal/read/extract.go` - blockText, fenceIndent/fenceOpen/fenceClose, markdownSniff.
- read: `internal/read/slug.go` - capBlocks/capCutOne/assemble, splitSections, blockText call site.
- read: `internal/read/rank.go` - splitParagraphs, packParagraphs, rankingText, blockText call site.
- read: `internal/read/views.go` - beyond `## Read`: needed to confirm how the default and `--for` views route the preamble into capBlocks and splitParagraphs (case B is default cap, case A is `--for` packing).
- read: `internal/read/extract_test.go` (ranges 5200-5260, 7540-7700, 7900-8271; greps for indented-marker fixtures) - beyond `## Read` only to check which existing indented/fence pins reach blockText, so a trim change could be judged against them.
- grep: `internal/cli/read_test.go` and `work/03*/log.md` - located the frozen CLI pin and the prior measured expectations; no files opened in full.
- changed: `internal/read/extract.go` - added `markerShape`, a trim-only shape primitive (leading whitespace then a 3+ backtick/tilde run) distinct from fenceOpen/fenceClose recognition; `blockText` now protects a delimiter-shaped first content line's indent for both raw and non-raw blocks (case B: a complete refused inline span whose short rune cut would otherwise synthesize a fence), trims the ordinary leading edge of a raw block whose first line is prose (case A: a later marker no longer suppresses the first-line trim), and keeps raw blocks' stored trailing data untouched.
- changed: `internal/read/slug.go` - only `capBlocks`' doc comment, to state the precise block-edge rule; no code change, so the cap path is behaviourally unchanged apart from blockText.
- changed: `internal/read/rank.go` - only `splitParagraphs`' doc comment, same reason; no code change.
- ran: `go test ./internal/read -run 'TestExtractForFenceMarkerProseTrim|TestExtractCapIndentedInlineSpanKeepsIndent' -count=1 -v` -> before: both FAIL (A kept "    Keep this opening paragraph.", B first line "```long inline"); after: both PASS.
- ran: `go test ./internal/read -run 'TestExtractRawLineFence|TestExtractForFenceMarkerProseTrim|TestExtractCapIndentedInlineSpanKeepsIndent' -count=1` -> PASS (all 11 raw-line fence pins plus the two new ones).
- ran: `go test ./internal/cli -run 'TestReadForRawLineFenceQueries' -count=1 -v` -> PASS (all 5 subtests).
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> clean: build and vet silent, `gofmt -l .` no output, every package ok (cli, config, egress, instance 16.1s, read, runtime, search, state).
- audit: `blockText` has exactly its two audited call sites - `slug.go:810` in capBlocks and `rank.go:160` in splitParagraphs; `markerShape` is called only from blockText, so no recognizer reads it.
- audit: fenceOpen/fenceClose are byte-identical to before and remain the only recognition: markdownSniff (`extract.go:431/436`), splitSections (`slug.go:126/130`), capBlocks (`slug.go:819/824`, plus the trimmed-shape raw flag at 834), hasFence (`slug.go:852`), splitParagraphs (`rank.go:169/174/189`), rankingText (`rank.go:291/296`). The trim decision never rebuilds a trimmed opener; markerShape sees the raw line only.
- audit: protected cases re-checked - `TestExtractRawLineFenceIndentedFenceCap` keeps both 2-space delimiter indents (92 chars), `TestExtractRawLineFenceCRLFCloserFor` keeps the disqualifying double CR on the passage's last line, `TestExtractRawLineFenceIndentedMarkerCap` keeps the four-space/tab marker literal, `TestExtractRawLineFenceIndentedProse{Cap,For}` and `TestExtractMarkdownHeadinglessIndentedBody` keep their previous trims, and the GFM/table, join, budget, ATX and needs_js paths were untouched.
