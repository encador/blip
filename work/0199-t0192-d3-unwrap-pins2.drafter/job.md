---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

The fix-round review of the D3 unwrap (job 0198, verdict: keep) left five
composed uncovered corners of the post-order traversal. Pin them, measured
through the real pipeline, in the existing `TestExtractHeadingWrapperUnwrap`
table idioms in `internal/read/extract_test.go`. All are expected **green
on the current tree** (the fix already landed, commit dca3405) — they are
regression pins against future traversal changes; measure before pinning and
verify each is green.

## Do

Pin these five (scratch probes in `/tmp/0192/`; AGENTS.md traps — keep
heading text dissimilar to the page `<title>`):

1. **nestedSectionChain** — `<section><div><h2>…</h2><a href="#setup">…</a></div></section>`
   plus ≥500 chars of prose: both wrappers spliced, outline one `setup`
   level-2 entry, content has the `## …` line.
2. **deepChain** — three nested divs around the h2+anchor plus prose:
   unwrapped through, one outline entry.
3. **nestedKeptOuter** — `<div><div>h2+anchor</div><p>prose</p></div>` plus
   prose: inner spliced, outer kept (its `p` is outside the shape) —
   outline carries the heading AND the outer's paragraph stays in content.
4. **scriptInAnchor** — `<div><h2>…</h2><a href="#s"><script src="/app.js"></script></a></div>`
   with **no prose**: `needs_js` (the script src is read by pageMeta from
   the whole tree — this pins the comment premise the fix rewrote), not
   `empty`.
5. **wrapperInMovedAnchor** — a wrapper div nested inside the anchor of an
   outer wrapper (`div > h2 + a > div > h3 + a`) plus prose: the moved
   subtree was visited before the splice, so the inner div is unwrapped
   too — both headings in the outline. Measure the actual rendering of a
   heading inside an anchor before pinning the content; pin the outline
   fact and whatever content the real pipeline produces.

Run the gate: `go build ./... && go vet ./... && gofmt -l . &&
go test ./... -count=1` — all green, including the new pins. Report each
case's measured output.

## Read

- work/0198-t0192-d3-unwrap-fix.reviewer/log.md — the findings you pin
- `internal/read/extract_test.go` — the existing table and idioms
- `internal/read/extract.go` — `unwrapHeadingWrappers` post-order walk
- AGENTS.md — the traps

## Done when

- The five cases are measured, green, and in the table; the full gate
  green; nothing else touched; no commits.

## Stop if

- A case's measured behaviour contradicts the reviewer's stated expectation —
  report the measurement; pin what the pipeline actually does unless it
  breaks the frozen contract, in which case stop and report.
