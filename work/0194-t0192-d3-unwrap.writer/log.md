---
status: done
---
## State
Base: 10c3c6ec9cc92efdfb43eee9182d8674d06144e7
Done: heading-wrapper unwrap implemented in `buildExtraction` before `readPageMeta`/`ParseDocument`; the frozen case `githubWrapper` is green and the three regression pins (`noWrapperRegression`, `proseChildGuard`, `linksFragmentSkip`) stay green; the full gate passes.
Blocked: -
## Work
- read: work/0194-t0192-d3-unwrap.writer/job.md - the task itself
- read: work/0194-t0192-d3-unwrap.writer/log.md - the stamped log to fill in
- read: DESIGN.md lines 250-340 (DESIGN §7 extraction notes) - confirms the frozen shape: div/section, element children = one h1-h6 plus zero or more `a`, direct text all whitespace, generic (no class names, no site list), 15-of-27 headings restored live
- read: DECISIONS.md 2026-11-27 rows (grep) - the unwrap entry and its neighbouring read rows (media-type branch, links bullet) confirm the transform is a pre-readability DOM pass and that links are unaffected
- read: internal/read/extract_test.go lines 4205-4530 - the four frozen cases and their fixture builders (`githubHeadingWrapper`, `bareHeadingAnchor`, `pageShell`, `headingWrapperPage`, `bareHeadingsPage`, `proseChildPage`, `githubShapeLinksPage`, plus `bareHeadingsContent`/`proseChildContent`), so the match shape is measured against the fixtures rather than guessed
- read: internal/read/extract.go (whole file) - `buildExtraction` (the site), `readPageMeta`/`attr`/`textContent` (to check the unwrap cannot disturb meta facts), `articleLinks`/`articleLink` (the fragment-only raw-href skip the hoisted anchors must still hit)
- changed: internal/read/extract.go - added `unwrapHeadingWrappers` (whole-tree snapshot walk), `isHeadingWrapper` (shape test: `ElementNode` `div`/`section`, exactly one `h1`-`h6`, any number of `a`, every `TextNode` whitespace, comments/doctype ignored as neither element nor text per the contract - the "comments ignored is the defensible reading" call is documented in the comment), `spliceChildren`/`insertBefore`/`removeNode` (order-preserving splice of the children into the parent at the wrapper's position, then unlink the wrapper); called directly after `html.Parse` and before `readPageMeta`, documented as: the pass only hoists existing nodes (drops and edits none) so meta facts read identically either way, and a matching wrapper cannot contain title/meta/script because those would be disqualifying element children
- ran: `go test ./internal/read/ -run TestExtractHeadingWrapperUnwrap -count=1 -v` -> PASS: all four subtests green (`githubWrapper`, `noWrapperRegression`, `proseChildGuard`, `linksFragmentSkip`); previously `githubWrapper` failed with an empty outline
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> exit 0, no vet output, no `gofmt -l` hits, every package ok (cli, config, egress, instance, read, runtime, search, state)
