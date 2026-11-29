---
status: done
---
## State
Base: 1a42bdaece6e0b4799d0b81915f7c59f0089358f
Task: 0173 task 3
Done: delivered — the heading-wrapper unwrap (D3) is implemented, reviewed twice, all pins green, project gate green at every commit.
Blocked: -
## Work
- read: work/0192-heading-unwrap.runner/job.md, work/0173-m8-defects.architect/job.md (task 3), DESIGN.md §7 extraction notes, DECISIONS.md 2026-11-27 unwrap entry, internal/read/extract.go, internal/read/extract_test.go
- dispatch: 0193 drafter -> 4 contract cases measured and frozen; only githubWrapper red (the drafter correctly noted cases 2–4 are regression pins by contract, not red — its contradiction report accepted)
- commit: 10c3c6e 0192 heading-unwrap: frozen unwrap cases (D3)
- dispatch: 0194 writer -> unwrapHeadingWrappers/isHeadingWrapper/spliceChildren in extract.go, gate green
- commit: d347e70 0192 heading-unwrap: generic pre-readability wrapper unwrap (D3)
- dispatch: 0195 reviewer -> verdict fix: pre-order traversal never re-judges after inner splice, spliced children never visited (one defect, pinned); 1 comment-only defect; 1 discarded finding; 5 uncovered cases
- dispatch: 0196 drafter -> pinned nestedWrapper (red as intended), commentIgnored, textChildGuard, sectionNoAnchor, linkDenseGuard (measured discriminating: mutant output differs)
- commit: fd4edff 0192 heading-unwrap: pin reviewer's nested-wrapper corner and guard regressions
- dispatch: 0197 writer -> post-order traversal (recurse into snapshotted children, then judge/splice; one pass reaches the fixpoint, documented), comment premise rewritten; gate green, all 9 pins pass
- commit: dca3405 0192 heading-unwrap: post-order unwrap traversal reaches the fixpoint
- dispatch: 0198 reviewer -> verdict keep: post-order fixpoint argument sound, class-free intact; 2 findings (O(d·m) unmeasured, comment wording), 5 composed uncovered corners
- dispatch: 0199 drafter -> pinned nestedSectionChain, deepChain, nestedKeptOuter, scriptInAnchor (needs_js), wrapperInMovedAnchor; gate green
- commit: 544ea31 0192 heading-unwrap: pin the post-order unwrap corners
- gate: GATE=0 at every close (build, vet, gofmt empty, go test -count=1 all ok)
## Decisions
- The drafter job's "every case fails today" line contradicted its own case definitions: cases 2–4 pin today's output byte-identical (regression pins), only githubWrapper is red. Accepted the drafter's transcription; the writer still got the red contract case.
- Reviewer finding "textless permalink anchor renders [](#slug) in content": existing html2md behaviour of the post-unwrap shape, already measured and consistent with the linksFragmentSkip pin; the contract only promises the anchor dies in `--links` (fragment-only skip). Discarded.
- Reviewer comment-only defects (false "cannot carry script" premise, then "drops no element" wording): behaviour correct and now pinned (scriptInAnchor pins needs_js via the whole-tree meta walk); recorded, closed, no dispatch.
- Reviewer's O(d·m) post-order cost on pathological deep chains: unmeasured, driven only by ~25000-deep wrapper chains; the contract carries no performance clause and the 50000-start-tag cap already bounds the page. Discarded — no real input reaches it.
- Reviewer's composed corners: nestedSectionChain/deepChain/nestedKeptOuter are compositions of pinned rules but pinned in full (cheap, and they guard the traversal order specifically).
- 0199 fixture deviation accepted: the reviewer's literal a-in-a markup is split by the HTML5 parser's adoption agency (outline [], no discriminating power — a pre-order regression yields the same output), so the fixture uses `div > h3` (zero-anchor shape, legal per sectionNoAnchor) to keep the moved-subtree claim measurable. Measured: both headings in outline.
- Live spot-check on github.com left to the architect's close, per the task contract.
