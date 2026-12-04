---
agent: writer
files:
  - internal/read/extract.go
  - internal/read/slug.go
  - internal/read/rank.go
---

## Why

Second review measured two related but distinct edge cases: a later indented marker suppresses ordinary first prose line trim, while an indented line-start inline span loses indent before rune-cut, inventing a fence. No gate failures outside the two new pins.

## Do

Resolve block-edge trim precisely for cap and packing. Protect leading indent only when the first content line begins with a 3+ delimiter-shaped run after whitespace (even a complete inline span; a short rune-cut can drop its ending ticks). Later lines' indentation already survives ordinary block trimming; a later marker must not disable trim for preceding ordinary prose. Preserve exact fence line data including valid indent, trailing space/tab/CR and disqualifying double CR, and keep ordinary existing trim when it cannot affect marker lines. Use the same raw opener/closer as only recognition; if useful factor the initial mark/run scan as a shared shape primitive, distinct from opener/closer rules. Avoid needing the hypothetical complete opener on a trimmed line for this decision. No generic change to nonindented inline-span cap, GFM rows, joins, budgets, ATX, needs_js, tests, or files outside allowlist. No commit.

## Read

- `internal/read/{extract,slug,rank}.go`: blockText, capBlocks/rune fallback and splitParagraphs, shared recognition.
- `internal/read/extract_test.go`: frozen failing `TestExtractForFenceMarkerProseTrim`, `TestExtractCapIndentedInlineSpanKeepsIndent`; keep previous `TestExtractRawLineFence*` and CLI frozen `TestReadForRawLineFenceQueries` green.

## Done when

Two pins green and format-gated `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` clean. Audit the named consumers again; log evidence.

## Stop if

A fix would disturb an existing pin outside the corrections or exceed scope.
