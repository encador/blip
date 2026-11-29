---
agent: writer
files:
  - internal/read/extract.go
---

## Why

The review of the D3 unwrap (job 0195, verdict: fix) found one real defect
in `unwrapHeadingWrappers` (internal/read/extract.go): the walk judges each
child **before** recursing into it, so a wrapper whose only non-matching
child is another wrapper is judged once and never re-judged after the inner
splice; and the spliced-out children are never visited, so a wrapper nested
inside a moved subtree is never unwrapped. Both are one defect: traversal
order. It is now pinned red by
`TestExtractHeadingWrapperUnwrap/nestedWrapper` (commit fd4edff).

## Do

Fix the traversal order in `unwrapHeadingWrappers` so the transform reaches
a fixpoint over the contract's shape rule (DESIGN §7 extraction notes,
DECISIONS 2026-11-27): post-order (recurse into children first, then judge
the node) plus re-judging a node whose children changed — or iterate to
fixpoint; your call, document it. The contract is unchanged and class-free:
a `div`/`section` whose element children are exactly one `h1`–`h6` plus zero
or more `a`, and whose direct text children are all whitespace, is replaced
by its children. No class names, no site lists, no per-view variants.

Also fix the comment defect the reviewer filed (extract.go ~line 94-95): the
comment claims a matching wrapper cannot carry title/meta/script; that
premise is false — an `a` accepts any content, so a script can sit inside a
wrapper's anchor. The conclusion (meta unaffected) holds for the right
reason: `readPageMeta` walks the whole tree and the splice preserves preorder.
Rewrite the comment to say that.

All existing pins must stay green — including the new regression pins from
fd4edff (`commentIgnored`, `textChildGuard`, `sectionNoAnchor`,
`linkDenseGuard`) and the original four. Run the gate until fully green:
`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`.
Do not touch `extract_test.go`; if a pin is wrong, report, do not edit.

## Read

- work/0195-t0192-d3-unwrap.reviewer/log.md — the findings (1, 2, 3)
- `internal/read/extract.go` — `unwrapHeadingWrappers`, `isHeadingWrapper`, the splicing helpers
- `internal/read/extract_test.go` — `TestExtractHeadingWrapperUnwrap`, the nine pinned cases
- DESIGN.md §7 extraction notes — the contract

## Done when

- The project gate is fully green (`nestedWrapper` now passes).
- Only `internal/read/extract.go` (and your log) changed; no commits.

## Stop if

- The pin cannot be made green without violating the class-free contract —
  report the measurement.
