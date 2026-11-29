---
status: done
---
## State
Base: 2455d2c3ae551ebea1eed9f3c108c3d7dbc09a7f
Done: all four `## Do` items implemented in `internal/read/slug.go`; the three failing pins are green, the full project gate is green, no test or out-of-scope path touched.
Blocked: -
## Work
- read: work/0179-abs-cap-fix.writer/job.md - the task and its files: list
- read: work/0177-abs-cap-review.reviewer/log.md - the four findings the job freezes
- read: internal/read/extract_test.go (full) - the outcome pins, especially cases 1-3 at 2893/2918/2966 and the job-0175 pins at 435/2632/2768
- read: internal/read/slug.go (full) - assemble, capCascade, capCutOne, splitSections fence precedent
- read: internal/read/rank.go (full) - splitParagraphs' flawed toggle, fenceStart/fenceEnds line shapes
- read: AGENTS.md - the html2md four-backtick fence trap
- read: internal/read/extract.go - beyond `## Read`: how assemble's bool becomes Document.Truncated, to confirm the fix surfaces rather than being overridden
- read: internal/read/views.go (140-280) - beyond `## Read`: capCascade's other two callers (--section, --for) use r.truncated() already, so the fence/atomicity change had to be judged against their pins too
- changed: internal/read/slug.go - `assemble` returns `r.truncated()` instead of hard-coded `true`, so a body landing exactly at the fit measure with nothing dropped/cut reports `truncated:false` (item 1; joinedWidth untouched)
- changed: internal/read/slug.go - `capCutOne` now splits with a new `capBlocks` splitter and treats a first block containing a fence as atomic: when it does not fit it drops whole and is counted as a dropped paragraph, leaving only the heading line or only the marker (item 2); the old `splitParagraphs` use was the cut-inside-fence bug
- changed: internal/read/slug.go - added `capBlocks`, `hasFence`, `capFenceStart`, `capFenceEnd`: CommonMark fence rule (3+ backticks or tildes open; only the same char at least as long, alone on its line, closes), so a four-backtick fence with an inner ``` and blank line stays one block (item 3); rank.go's `splitParagraphs` untouched
- changed: internal/read/slug.go - the line cut is now a binary search on the fitting line count instead of re-joining/re-counting the paragraph per removed line (item 4); the rune cut is unchanged
- ran: `go test ./internal/read/ -run 'TestExtractExactAtJoinedWidthCap|TestExtractOversizeFenceAtomic|TestExtractFourBacktickFenceAtomic' -v -count=1` -> all three PASS (before the change all three failed with the review's messages)
- ran: `go test ./internal/read/ -run 'TestExtractExactlyAtCap|TestExtractHeadinglessOversizePage|TestExtractSingleLineOverCap|TestExtractForFenceNeverSplit|TestExtractForPreambleFenceAtomic|TestExtractForLongFenceAtomic|TestExtractForLongFenceWithBlankLineAtomic|TestExtractForLanguageFenceAtomic' -count=1` -> ok
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> exit 0, no vet output, no gofmt hit; packages ok: cli, config, egress, instance, read, runtime, search, state (blip/build/testutil have no test files)
