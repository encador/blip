---
status: done
---
## State
Range: d347e70..dca3405
Blocked: - (nothing stopped the run. Nothing was executed: the gate and the nine pins were judged by reading. DESIGN.md §7 and DECISIONS 2026-11-27 are named in the job but barred by the reviewer addendum; the class-free contract was judged from the job's restatement and the isHeadingWrapper doc comment.)
## Work
- read: work/0198-t0192-d3-unwrap-fix.reviewer/job.md
- read: /tmp/0198/diff.patch
- read: internal/read/extract.go
- read: internal/read/extract_test.go (lines 1-1306; 4230-4839: the nine TestExtractHeadingWrapperUnwrap pins and their fixtures)
## Findings
- internal/read/extract.go:172 - post-order re-walks and re-splices the whole child list at every level of a nested chain: a chain of d single-child wrappers around m anchors costs O(d·m) (isHeadingWrapper at 180 and spliceChildren at 181 each touch the m+1 nodes at every level), where pre-order moved each node once. At the 50000 start-tag cap (about 25000 divs, 24000 anchors) that is about 6e8 node visits per page; unmeasured.
- internal/read/extract.go:93 - the comment says the transform "drops no element", but spliceChildren removes the wrapper div/section itself. The meta conclusion still holds (readPageMeta reads no div/section), so only the stated premise is false.
## Uncovered
- `<section><div><h2>Setup</h2><a href="#setup">permalink</a></div></section>` + setupProse, default view: both wrappers spliced, outline is one entry id setup level 2, content has "## Setup" (mixed tags, two levels; pins use div only).
- `<div><div><div><h2>Setup</h2><a href="#setup">x</a></div></div></div>` + setupProse, default view: outline is one entry id setup level 2, content has "## Setup" (three levels; nestedWrapper pins two).
- `<div><div><h2>Setup</h2><a href="#setup">x</a></div><p>prose</p></div>` + setupProse: inner spliced, outer kept because its own p child is outside the shape; outline has setup, content keeps the p paragraph. Measure the exact output before pinning.
- `<div><h2>Setup</h2><a href="#s"><script src="/app.js"></script></a></div>` with no prose, default view: needs_js, not empty; the script inside a wrapper's anchor survives the splice (the comment's a-carries-script premise).
- `<div><h2>Setup</h2><a href="#s"><div><h2>Deep</h2><a href="#d">d</a></div></a></div>` + setupProse: the inner wrapper inside the moved anchor is spliced, so no div wrapper remains in the tree; the Deep outline entry is expected. Heading-inside-anchor rendering is unmeasured; measure before pinning.
