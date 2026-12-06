---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

Measured three independent review defects on committed candidate and green representatives for unresolved coverage. Preserve old prose trim and ATX behavior; do not normalize a fence line into a closer.

## Do

Add public boundary pins in `internal/read/extract_test.go` using fixture idioms; measure literals before pinning, keep existing pins unchanged, no source edits. Baselines:
1. `text/plain`, `#\r\n## B\r\nbody\r\n`, outline IDs `section`, `b` on original base, red on candidate (`[]`).
2. `text/markdown`, `## A\r\n\r\n` + three backticks and `go\r\n` + `slot[key](fencedtoken)\r\n` + three backticks and `\r\r\n`. Public `--for` view returns one matching passage under `a`; its last line still carries both CRs before LF (one remaining CR is non-whitespace for fence classification). Candidate red because it emits bare backticks before LF. Do not pin the assembled heading's terminator. Exercise the actual public view, not helper behavior.
3. Unrelated prose: four spaces + `Keep this opening paragraph.\n\n` plus `Tail text ` repeated 30 times, final LF. Default cap 30 preserves original base's `Keep this opening paragraph.\n\n… 1 paragraphs omitted (299 chars)\n`. Candidate cuts the opening line because of added indent and produces a second marker. Public `--for opening` over four spaces + `Keep this opening paragraph.\n\nTail text\n` keeps base content without the first-line indent; candidate adds it. Both red on candidate.
4. Green representative: `text/markdown` lines `## A`, blank, triple backticks + `go`, four-space-indented triple backticks, `## B`, blank, `slot[key](fencedtoken)`, final LF, no real closer. One outline and ranked passage under `a`, containing the would-be closer, hidden heading, internal blank and token. The variant with real closer and the separate unclosed block were independently measured; combined form should also be green.
5. Green cap representative: `text/markdown` body `Keep this.\n\n  ` + triple backticks + `go\n` + `alpha ` repeated 12 times + `\n\nbeta\n  ` + triple backticks + `\n`. Cap 50 keeps `Keep this.` and one paragraph omission marker; no part of valid two-space fence shown (measured candidate 92 chars omitted; don't pin that count if it depended on stripping valid leading indentation; compare with exact fixture). Empty outline, truncated.

## Read

- `internal/read/extract_test.go` public fixture idioms and existing fence pins.

## Done when

Log names and independently measured reds/greens. No commits. If required use scratch under `/tmp/0315/`.

## Stop if

A fixture cannot reproduce the intended public behavior after checking the literal or an existing assertion would need rewriting.
