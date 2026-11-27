---
agent: worker
milestone: M4 — read views (job 0063, task 2 second fix-forward)
files:
  - internal/read/rank.go
  - internal/read/extract.go
---

# 0078 — complete the ranking-text rule (review 0077)

## Why

Review 0077 proved the targets-never-score rule is implemented
half-way in `internal/read/rank.go` (worker 0076): the BM25 **length
term** still measures the markdown with destinations, the strip
inherits `stripLinkTargets`' first-`)` rule (a parened destination
leaks its tail into the tokens), and the strip runs inside fenced
code, eating call syntax like `dispatch(handler)(request)`. Three
frozen cases in `internal/read/extract_test.go` fail against the
current code: `TestExtractForPlainLengthParity`,
`TestExtractForParenDestinationStripped`,
`TestExtractForCodeTextScores`.

## Do

One mechanism, spelled out completely so nothing is left to invent:

- **The ranking text of a passage is its plain prose**: link and
  image labels and all ordinary text (code blocks included — their
  text is content) score; link and image **destinations** never do.
- The strip is **fence-aware**: inside a fenced code block nothing is
  stripped (use the fence tracking `splitParagraphs` already has;
  match fence lengths — a `…` block opens with N backticks and closes
  only on ≥ N backticks, which is what keeps an inner ``` line inert,
  already green). Outside fences, strip `](destination)` runs with
  **balanced-paren** parsing — the slug.go `linkLabel` destination
  grammar (depth counting, backslash escapes) is the pattern; the
  first-`)` rule of `extract.go`'s `stripLinkTargets` is the defect it
  replaces.
- Whether to upgrade `stripLinkTargets` in `extract.go` itself (its
  plainBody use has the same paren hole) or build the balanced
  version in `rank.go` is yours — but if `stripLinkTargets` is
  upgraded, the M3 threshold pins must stay green (`plainBody`'s
  coarse 500-char classification is the boundary; run them).
- **The BM25 length term measures the same plain text the tokenizer
  sees** (the stripped text), so a long URL cannot move a passage's
  score — the frozen parity case pins the exact tie.

## Read

- `internal/read/extract_test.go` — the three failing frozen cases
  (the contract) and the five green siblings around them.
- `internal/read/rank.go` — `splitParagraphs` (the fence tracking to
  reuse), the tokenizer, `rankPassages`' length term;
  `internal/read/extract.go` — `stripLinkTargets`;
  `internal/read/slug.go` — `linkLabel`'s balanced destination
  parsing (the pattern).

## Write

- `internal/read/rank.go`, `internal/read/extract.go` only if
  `stripLinkTargets` is upgraded in place, and the own log at
  `work/0078-fix-review-0077.worker/log.md`. Nothing else: no test
  edits, no other files, no commits.

## Done when

- The three failing frozen cases are green, the full suite (the M3
  threshold pins included, if `stripLinkTargets` is upgraded) is
  green, and `go build ./... && go vet ./... && gofmt -l .` is clean.

## Stop if

- One fix cannot satisfy a frozen pin without breaking another —
  stop with the measured evidence; do not trade pins.

## Do not

- Behaviour beyond the three named points. Test edits of any kind.
