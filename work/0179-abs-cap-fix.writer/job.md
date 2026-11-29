---
agent: writer
files:
  - internal/read/slug.go
---

## Why

The review round over the absolute-cap cascade (runner
`work/0174-abs-cap.runner`, reviewer 0177, pins draftered in 0178)
found three defects in `slug.go`'s cascade, all measured and frozen
as failing pins in `internal/read/extract_test.go`:

- `TestExtractExactAtJoinedWidthCap` — a body that lands exactly at
  the cap by the cascade's fit measure (the trailing-newline gap
  between `joinParts` and `joinedWidth`) returns `truncated:true`
  with no marker and nothing dropped: `assemble` hard-codes `true`
  instead of the cascade's own outcome.
- `TestExtractOversizeFenceAtomic` — a fenced code block is cut
  inside (lines, runes), emitting an unbalanced fence.
- `TestExtractFourBacktickFenceAtomic` — `capCutOne` splits
  paragraphs with `splitParagraphs` (rank.go), whose fence toggle
  fires on ANY ```/~~~ prefix, so a four-backtick fence (html2md's
  answer to embedded triple-backtick fences) with an inner ``` line
  and a blank line splits mid-fence.

## Do

Fix `slug.go` so the three pins go green, without regressing any
green test (the gate is the referee):

1. `assemble` must return the cascade's own truncation outcome, not
   a hard-coded `true`: when the cascade dropped or cut nothing,
   `truncated` is false and the content is the whole body. (The
   one-newline terminator overshoot in that corner is accepted —
   the pins allow it; do not change the cut path's `joinedWidth`
   measure, the rune-cut-exactly-at-cap pins depend on it.)
2. Fences are atomic at every level of the cascade: a fenced code
   block is never cut inside and never leaves an unbalanced fence.
   When an atomic block (with the heading line, or alone) does not
   fit the cap it drops whole and is counted as a dropped paragraph
   — `… N paragraphs omitted (C chars)` — even when that leaves only
   the marker (a headingless body that is one oversize fence) or
   only the heading line.
3. The cascade must not split inside a four-backtick (or longer)
   fence: the paragraph split used by `capCutOne` must track fences
   the CommonMark way — a fence opens with a run of 3+ backticks or
   tildes, and only a line of the same character with a run at
   least as long, alone on its line, closes it. `rank.go`'s
   `splitParagraphs` is out of scope (its blindness is pre-existing
   `--for` chunking surface, not this task's): give the cascade its
   own block splitter in `slug.go` with the correct fence rule and
   per-block atomicity, and use it from `capCutOne` only.
4. While in there, the line-cut loop re-joins and re-counts the
   whole paragraph once per line removed (O(lines × size)); make it
   a binary search on the line count, like the rune cut already is.

Keep every green pin green, including the job-0175 pins
(`TestExtractExactlyAtCap`, `TestExtractHeadinglessOversizePage`,
`TestExtractSingleLineOverCap`, the fence-atomic pins of `--for`
chunking which do not go through `capCutOne`, and the rest) and the
five green corner pins from 0178. The unchanged markers'
byte-exact texts are pinned; do not alter them.

## Read

- `work/0177-abs-cap-review.reviewer/log.md` - the findings
- `internal/read/extract_test.go` - the pins; read-only
- `internal/read/slug.go` - `assemble`, `capCascade`, `capCutOne`,
  `splitSections` (the fence-tracking precedent)
- `internal/read/rank.go` - `splitParagraphs` (the flawed splitter
  you are replacing for the cascade, and the fence line shape)
- `AGENTS.md` (project root) - the html2md fence trap

## Done when

- the project gate is green: `go build ./... && go vet ./... &&
  gofmt -l . && go test ./... -count=1`
- the three named pins pass and every other test stays green
- your log is `status: done` with the gate output recorded

## Stop if

- a pin cannot be made green without changing it or without a file
  outside `files:`
- two green pins contradict each other (measure both, report the
  exact conflict)
