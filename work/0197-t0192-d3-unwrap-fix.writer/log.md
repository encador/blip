---
status: done
---
## State
Base: fd4edff6f4ddeed0704a62c57482d4c23dbf75ac
Done: post-order traversal in `unwrapHeadingWrappers`; the reviewer's false-premise comment rewritten; gate fully green with `nestedWrapper` and the eight other pinned cases passing.
Blocked: -
## Work
- read: work/0197-t0192-d3-unwrap-fix.writer/job.md
- read: work/0195-t0192-d3-unwrap.reviewer/log.md - findings 1-4 (traversal order, skipped moved subtrees, the extract.go:94-95 comment defect)
- read: internal/read/extract.go - `unwrapHeadingWrappers`, `isHeadingWrapper`, `spliceChildren`/`insertBefore`/`removeNode`, `buildExtraction`, `readPageMeta`
- read: internal/read/extract_test.go (4190-4750) - the nine pinned cases and the fixture comments
- read: DESIGN.md (270-292) - §7 extraction notes, the class-free shape clause
- read: DECISIONS.md (grep hit, row 2026-11-27) - the decision line the clause restates
- ran: `go test ./internal/read/ -run TestExtractHeadingWrapperUnwrap -count=1` -> FAIL: only `nestedWrapper` red, "outline [], want the one setup heading" (baseline red confirmed at fd4edff)
- changed: internal/read/extract.go - `unwrapHeadingWrappers` made post-order: children are visited first, then the node is judged with `isHeadingWrapper` on the child list the splices left, so an outer wrapper whose only non-matching child was an inner wrapper matches after the inner splice; no separate re-judging pass or fixpoint loop, because a node is judged only after every descendant, so its shape is final and a splice only moves already-transformed children. Documented in the function comment. Sibling snapshot kept (splicing still rewrites the parent's child list).
- changed: internal/read/extract.go - the `buildExtraction` comment above `unwrapHeadingWrappers(doc)` rewritten: the false premise ("a matching wrapper cannot carry title, meta or script") is replaced by the correct reason (readPageMeta walks the whole tree, the splice preserves preorder, so the same nodes are read in the same order), and it now says an `a` accepts any content, so an anchor can carry a script.
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> clean: no vet output, no gofmt hits, every package ok (cli, config, egress, instance 14.1s, read, runtime, search, state)
- ran: `go test ./internal/read/ -run TestExtractHeadingWrapperUnwrap -v -count=1` -> PASS, all nine subtests: githubWrapper, noWrapperRegression, proseChildGuard, linksFragmentSkip, nestedWrapper, commentIgnored, textChildGuard, sectionNoAnchor, linkDenseGuard
- note: finding 4 in the reviewer log (hoisted textless permalink `a` renders as an empty link in content) is not in this job's `## Do`; no pinned case checks it, so it is left for a later job. No test file was touched and no git command was run.
