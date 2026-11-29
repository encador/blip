---
status: done
---
## State
Base: d347e70f48692de11e5a5351ecf9797db49cc0e3
Done: five cases measured and added to TestExtractHeadingWrapperUnwrap; nestedWrapper red for its reason, commentIgnored / textChildGuard / sectionNoAnchor / linkDenseGuard green; full gate run (only nestedWrapper red).
Blocked: -
## Work
- read: work/0196-t0192-d3-unwrap-pins.drafter/job.md
- read: work/0195-t0192-d3-unwrap.reviewer/log.md
- read: internal/read/extract.go (lines 1-240: unwrapHeadingWrappers, isHeadingWrapper, spliceChildren, buildExtraction, body threshold; lines 319-400 sectionModel, document, articleLinks; lines 559-590 plainBody)
- read: internal/read/extract_test.go (lines 1-40 helpers pageResult/shortContent, 4190-4518 the existing TestExtractHeadingWrapperUnwrap fixtures and cases)
- read: go.mod; internal/read/views.go (grep for ExtractView)
- changed: internal/read/extract_test.go - added fixtures setupPermalinkAnchor, setupProse, linkDenseList, nestedWrapperPage, commentIgnoredPage, textChildGuardPage, sectionNoAnchorPage, linkDenseGuardPage, and five cases in the existing table.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build and vet clean, gofmt empty, whole suite green except TestExtractHeadingWrapperUnwrap/nestedWrapper.
- probe notes: all probes were temporary TestProbe* functions appended to internal/read/extract_test.go (the only writable path) and removed; the final file contains no PROBE marker. No git commands run.
- ran: go test ./internal/read/ -run TestExtractHeadingWrapperUnwrap -count=1 -v -> githubWrapper PASS, noWrapperRegression PASS, proseChildGuard PASS, linksFragmentSkip PASS, nestedWrapper FAIL (outline [], want the one setup heading), commentIgnored PASS, textChildGuard PASS, sectionNoAnchor PASS, linkDenseGuard PASS.
## Measurements (per fixture, through read.ExtractView on today's tree)
- nestedWrapper: outline [], content 627 runes, no "## Setup", no links. The outer div is judged before the inner splice and never re-judged; readability then drops the kept outer div with its heading. The same page with both wrappers spliced measures outline [{setup,2,Setup,648}], content 649 runes with "## Setup". Pinned expected: one outline entry setup level 2 and the "## Setup" line; it fails today as the job requires.
  - Fixture note: the case line's ">=500 chars of prose" is load-bearing. With two paragraphs (~439 runes, i.e. under the threshold) the same nested fixture already yields outline setup level 2 and "## Setup" today (readability keeps the outer div), so it would not fail; the shared three-paragraph prose (627 runes) is what makes the reviewer's finding visible.
- commentIgnored: outline [{setup,2,Setup,648}], content 649 runes, "## Setup" present (the hoisted textless permalink also renders an empty link line; not asserted - contract unsettled per reviewer finding 4), links empty. Pinned: outline entry + 649 chars + "## Setup".
- textChildGuard: outline [{setup,2,Setup,636}], content 644 runes opening "Intro\n\n## Setup", Intro present, links empty. Pinned: outline entry + 644 chars + "Intro\n\n## Setup" prefix. (Guard-free mutant output is byte-identical, so this is a regression pin only, not a discriminating one.)
- sectionNoAnchor: outline [{setup,2,Setup,636}], content 637 runes, "## Setup" present, links empty. Pinned: outline entry + 637 chars + "## Setup" prefix.
- linkDenseGuard: outline [], content 627 runes prose only, links empty - the ul keeps the div out of the shape, readability drops the kept div whole. Pinned: empty outline + exact prose-only content + 627 chars.
## Case 5 discrimination
Discriminates. Today: div kept, outline [], 627 runes, 0 links. Guard-free mutant (div spliced, measured by feeding the hand-spliced DOM through the same pipeline): outline [{setup,2,Setup,970}], 971 runes, the ten anchors present. So the pin was added, pinning today's output (the div untouched).
## Suite state
Expected red: TestExtractHeadingWrapperUnwrap/nestedWrapper only. Everything else in the repo is green. Nothing but internal/read/extract_test.go and this log was written; probes lived only inside extract_test.go and were removed.
