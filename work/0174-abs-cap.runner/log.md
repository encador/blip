---
status: done
---
## State
Base: 97f2afa1a23f31c8d65f774e2d8e2ad0837beed7
Task: 0173 task 1
Done: delivered - the absolute --max-chars cascade is implemented and pinned; project gate green; acceptance greps clean
Blocked: -
## Work
- read: work/0173-m8-defects.architect/job.md, DESIGN §7 cap/flag/view-payload blocks, DECISIONS 2026-11-27 absolute-cap entry, internal/read/{slug,views,extract,rank}.go, internal/read/extract_test.go
- dispatch: 0175 drafter -> 8 new cases + 8 keep-it-whole fixtures re-frozen, all measured; committed 373f3c4
- dispatch: 0176 writer -> cascade in slug.go/views.go, gate green, tree check clean; committed 0bd3a9a
- dispatch: 0177 reviewer -> 4 findings (truncated lie, mid-fence cut, O(lines×size) line loop, four-backtick split) + 5 uncovered cases
- dispatch: 0178 drafter -> pins: 3 failing (findings) + 5 measured-green corners; committed 2455d2c
- dispatch: 0179 writer -> fix round (slug.go): cascade-own truncated flag, atomic fences, CommonMark capBlocks splitter, binary line search; committed 095f559
- dispatch: 0180 reviewer (fix-round diff) -> 1 finding (lead prose dropped with a fence in one block) + 4 uncovered
- dispatch: 0181 drafter -> pins: 2 green corners (preamble fence default view; lines cut + fence dropped) + 1 at-cap item-fit pin; committed 4f68af2
- dispatch: 0182 writer -> BLOCKED: the at-cap pin contradicts the pre-existing M3 pin TestExtractForJoinChargeBoundary (the item-fit loop charges the terminator; the pin demanded it free); slug.go restored to base
- dispatch: 0183 drafter -> corrected the mis-derived pin to the charged convention (cap 213 keeps both / cap 212 drops the second, mirroring the M3 boundary pair); committed bc67274, whole suite green
- commit: 1de4ca2, 06aa1c0, 8823c81, 3666597, 79e7998, b858e4a, 54ed671 (job scaffolds); 373f3c4 (pins), 0bd3a9a (impl), 2455d2c (review pins), 095f559 (fix), 4f68af2 (round-2 pins), bc67274 (pin correction)
- verify: final gate `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` exit 0; acceptance greps: the one surviving `return full, false` in assemble is the marked fits-the-cap branch; no keep-it-whole comment survives in slug.go/views.go
## Decisions
- View-cap cases live in internal/read/extract_test.go (no views_test.go exists); the architect's conditional resolved to the existing file.
- Outline corner: entries are never cut, so a first entry alone over the cap drops entirely and is counted (outline empty, whole-item marker) — the honest reading of "the cap selects entries".
- Links cut: the cut lands on the text first, the URL kept whole whenever it fits alongside any text; a URL alone over the cap is rune-cut with the text emptied.
- Composed marker (whole items dropped AND a within-item line/rune tail cut): two marker lines, whole-item (or mixed) form first, tail-cut last — the contract defines the mixed sections+paragraphs form but no sections+tailcut single form; pins assert both fragments by containment and the implementation emits exactly this shape.
- Fences are atomic at every cascade level: an atomic block that does not fit drops whole and is counted as a dropped paragraph (a headingless one-fence body over cap yields the marker alone); never an unbalanced fence. The cascade uses its own CommonMark splitter (capBlocks) because rank.go's splitParagraphs toggles on any ``` prefix — its four-backtick blindness is pre-existing --for chunking surface (rank.go is task 4's file), left untouched and noted for the architect's task-4 fold-in.
- Reviewer 0180's finding (lead prose dropped together with a fence in one block) discarded as unreachable: measured through the real pipeline, html2md always separates a paragraph from a code fence with a blank line, so the block never mixes lead prose and a fence opener; the measured output already keeps the lead line.
- The reviewer's O(lines×size) line-cut finding was fixed (binary search) without a pin: not agent-visible behaviour.
- At-cap convention (resolved against my own first instinct): the item-fit loop charges the content's terminator newline (the pre-existing M3 pin TestExtractForJoinChargeBoundary froze that boundary, and the architect's case 9 keeps it unchanged); the CUT path does not (the 0175 pins froze rune cuts landing exactly at the cap). My 0181 pin initially demanded the terminator-free convention in the item loop; writer 0182 blocked on the contradiction; the pin was corrected (0183) to the charged convention — a body landing exactly on the cap by the fit measure keeps everything only at cap+terminator.
