---
status: done
---
## State
Base: dca34050b56a63403a8ee01481cfa3bbcb3ce8ea
Done: The five corner pins are measured through the real pipeline, in
internal/read/extract_test.go, and green on dca3405. Four join the
TestExtractHeadingWrapperUnwrap table (nestedSectionChain, deepChain,
nestedKeptOuter, wrapperInMovedAnchor); the needs_js one
(scriptInAnchor) is a standalone test beside the table, because the
table harness fatals on any error and needs_js is an error outcome - the
file's idiom for that outcome is TestExtractNeedsJS/fetchErr. Full gate
green, no other file touched, no commits.
Blocked: - (nothing stopped the run). One fixture deviation, recorded
below: case 5's literal markup nests two a elements, which the parser
cannot represent, so the inner wrapper was written without its own
anchor. The case's outline claim is measured and pinned either way.
## Work
- read: work/0199-t0192-d3-unwrap-pins2.drafter/job.md
- read: work/0198-t0192-d3-unwrap-fix.reviewer/log.md
- read: internal/read/extract.go (unwrapHeadingWrappers, isHeadingWrapper,
  spliceChildren, buildExtraction, readPageMeta, plainBody)
- read: internal/read/extract_test.go (imports/head, 141-200, 4200-4950:
  the unwrap fixture block, the table, and the file tail)
- read: internal/read/fetch_test.go:54 (fetchErr)
- changed: internal/read/extract_test.go - added
  nestedKeptOuterNoteProse to the shared prose const block; added five
  fixtures with their measured numbers (nestedSectionChainPage,
  deepChainPage, nestedKeptOuterPage, scriptInAnchorPage,
  wrapperInMovedAnchorPage); added four table cases to
  TestExtractHeadingWrapperUnwrap and the standalone
  TestExtractHeadingWrapperScriptInAnchor; nothing else in the file
  changed (a transient measurement probe and a temporary net/html import
  were removed before the gate).
## Measurements (through the real pipeline, default view)
- nestedSectionChain - `<section><div><h2>Setup</h2><a…#setup>…</a></div></section>`
  + setupProse: outline `[{setup 2 Setup 648}]`, chars 649, truncated false;
  content opens `## Setup\n\n[](#setup)\n\n` then the three prose
  paragraphs. Both wrappers spliced; links `[]`.
- deepChain - three nested divs round the same h2+anchor + setupProse:
  outline `[{setup 2 Setup 648}]`, chars 649; content opens
  `## Setup\n\n[](#setup)\n\n`. Unwrapped through.
- nestedKeptOuter - `<div><div>h2+anchor</div><p>note</p></div>` +
  setupProse: outline `[{setup 2 Setup 759}]`, chars 760; content opens
  `## Setup\n\n<note paragraph>\n\n` then the shared prose. Inner spliced,
  outer kept, its p in content.
- scriptInAnchor - `<div><h2>Setup</h2><a href="#s"><script src="/app.js"></script></a></div>`,
  no prose: doc nil, error `needs_js: the page has almost no text; its
  content is built by scripts` (code "needs_js"), not empty.
- wrapperInMovedAnchor - `<div><h2>Setup</h2><a href="#setup"><div><h3>Deep</h3></div></a></div>`
  + setupProse: outline `[{setup 2 Setup 8} {deep 3 Deep 646}]`, chars 657;
  content opens `## Setup\n\n### [Deep](#setup)\n\n`. A heading inside an
  anchor renders as a heading whose text is a link to the enclosing
  anchor's raw href (fragment left unresolved).
## Deviation, case 5
The job's literal shape `div > h2 + a > div > h3 + a` puts an `a` inside an
`a`, which HTML5 does not nest: measured on the literal markup the parser
splits the outer anchor, leaving `div > h2 + a(empty) + div > a > h3 + a`.
The div then has no direct heading child, no wrapper matches, and the
measured page is outline `[]`, chars 627, prose only - it would pin the
parser's adoption-agency rewrite, not the traversal, and a pre-order
regression would produce the same output (no discriminating power).
The fixture therefore writes the inner wrapper as `div > h3` - the shape
accepts zero anchors (the sectionNoAnchor pin) - so the case's actual
claim (a wrapper inside a moved subtree is spliced too, both headings in
the outline) is measured: outline setup 2 / deep 3, as pinned above.
Recorded with the same reasoning in the fixture's doc comment.
## Gate
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
- build: ok; vet: clean; gofmt -l: no output; tests: every package ok
  (internal/read 0.104s), including TestExtractHeadingWrapperUnwrap with
  all 13 subtests and TestExtractHeadingWrapperScriptInAnchor.
Neither the new pins nor any existing case fails: the five corners are
regression pins on the post-order fix that already landed in dca3405.
