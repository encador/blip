---
agent: writer
files:
  - internal/read/extract.go
---

## Why

D3 (architect job 0173, task 3): go-readability's `cleanConditionally`
removes any `div` whose only text sits inside a heading, so heading-wrapper
divs (GitHub's `div.markdown-heading`: an `h2` plus a fragment-anchor `a`)
die with their headings — 27 source headings, 0 in the article. The frozen
fix (DESIGN §7 extraction notes, DECISIONS 2026-11-27) is one generic DOM
pass before `ParseDocument`: a `div` or `section` whose element children are
exactly one `h1`–`h6` plus zero or more `a` elements, and whose direct text
children are all whitespace, is replaced by its children. **No class names,
no site lists, no per-view variants** — anything keyed on a class name or
hostname is refused by the contract.

## Do

Implement the unwrap in `internal/read/extract.go`, in `buildExtraction`:
after `html.Parse` and `readPageMeta` (the meta reads the original tree —
unwrap first is also fine as long as meta facts are unaffected; your call,
document it) and **before** `parser.ParseDocument`. Details:

- Match `div` and `section` nodes only.
- Element children: exactly one `h1`–`h6` plus zero or more `a` elements,
  nothing else — any other element child (prose paragraphs, svg wrappers
  *outside* an `a`, lists) means no match.
- Direct text children: all whitespace (the GitHub shape's newline
  indentation between the heading and the anchor).
- On match, replace the wrapper with its children (splice them into the
  parent at the wrapper's position, in order). The heading and anchors then
  sit at the wrapper's level; the fragment anchor dies later under the
  existing fragment-only/raw-href `#` skip in `articleLink`, untouched.
- Walk the whole tree (including into wrappers — the transform is not
  one-per-document, and a wrapper inside a wrapper's children is rare but
  the walk must not corrupt sibling iteration; snapshot child pointers
  before splicing). Comments and other non-element/non-text nodes: comments
  are not element children; decide and document whether they disqualify
  (the contract only names element and text children — comments ignored is
  the defensible reading; document it in a comment).
- Unwrapping must not change `--links`, meta extraction or the passthrough
  branches (they never reach the HTML parse) — cases 2–4 pin today's
  output byte-identical.

The frozen cases are in `internal/read/extract_test.go`:
`TestExtractHeadingWrapperUnwrap` — `githubWrapper` (red today: outline
empty, wants the 3 wrapped headings unwrapped so they survive readability),
`noWrapperRegression`, `proseChildGuard`, `linksFragmentSkip` (all three
green today as regression pins; your change must keep them green).

Run the gate until fully green: `go build ./... && go vet ./... &&
gofmt -l . && go test ./... -count=1`. Then report. Do not touch
`extract_test.go` — if a pinned case is wrong, report the measurement,
do not edit the test.

## Read

- DESIGN.md §7 extraction notes (~line 278), DECISIONS.md 2026-11-27 unwrap entry
- `internal/read/extract_test.go` — the frozen cases and their fixture builders
- `internal/read/extract.go` — `buildExtraction`, the site of the change
- AGENTS.md — the gate

## Done when

- The project gate is fully green, including the previously-red
  `githubWrapper` case.
- Only `internal/read/extract.go` (and your log) changed; no commits.

## Stop if

- A frozen case cannot be made green without violating the contract
  (class names, site lists, per-view variants) — report the measurement,
  do not force it.
