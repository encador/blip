---
agent: reviewer
files:
  - internal/read/extract.go
---

## Why

The review of the D3 unwrap (job 0195) found the traversal-order defect
(judged pre-order, spliced children never visited, nested wrappers never
re-judged); the pinned red case `nestedWrapper` (commit fd4edff) froze it.
This patch (the fix, writer job 0197) switches `unwrapHeadingWrappers` to
post-order — recurse into a snapshotted child list first, then judge and
splice — and rewrites the false `buildExtraction` comment premise.

## Do

Read the patch at `/tmp/0198/diff.patch` (range
`d347e70..dca3405`, `internal/read/extract.go` only). Judge the fix
against the frozen cases — all nine `TestExtractHeadingWrapperUnwrap`
pins, in `internal/read/extract_test.go` — and the class-free contract
(DESIGN §7 extraction notes, DECISIONS 2026-11-27: exactly one h1–h6 plus
zero or more `a` element children, all-whitespace direct text, div/section
only; no class names, no site lists). Scrutinize the post-order argument
itself: does one pass really reach the fixpoint (a wrapper judged only
after all descendants — is the child list it is judged on final? do splices
above a visited node invalidate any snapshot?), and are sibling-iteration
safety, the comment rewrite (the `a`-carries-script premise), and all
nine pins sound? Every finding with evidence, up to five composed
uncovered cases stated as pinable fixtures.

Acceptance: `Project gate green including all nine TestExtractHeadingWrapperUnwrap pins; post-order traversal reaches the fixpoint with no re-judging loop; class-free contract intact`

## Read

- `/tmp/0198/diff.patch` - the patch under review
- `internal/read/extract.go` - the changed file in full, for context
- `internal/read/extract_test.go` - the contract: the nine pinned cases
- DESIGN.md §7 extraction notes; DECISIONS.md 2026-11-27 unwrap entry

## Done when

- Every finding carries evidence and is stated as a pinable fixture;
  verdict: keep / fix / block.
