---
agent: worker
milestone: M4 — read views (job 0063, task 1 verification)
files: []
---

# 0065 — verify the task 1 frozen fixtures against the real pipeline

## Why

Read-only verification before the task 1 writer dispatches (architect
job 0063): the frozen view cases were written against contract rules,
and only a probe through the real libraries can prove every pinned
fixture is satisfiable — the M3 run paid three worker cycles on
fixtures readability would never produce.

## Do

In scratch only (`/tmp/0065/` — a scratch Go module with the same
dependency versions as the repo's `go.mod`/`go.sum`, copied so the
probe uses exactly the pinned readability and markdown libraries), run
the frozen fixtures through the real pipeline and report measured
results:

- The four link fixtures from `internal/read/extract_test.go`
  (`linksPage`, `linksFilterPage`, `linksNavPage`, `linksCapPage` —
  copy them verbatim): parse each with
  `codeberg.org/readeck/go-readability/v2` against
  `http://example.org/page` and report (a) whether the anchors survive
  in `article.Node` in the pinned order and count, (b) whether
  relative hrefs arrive resolved absolute or need resolving, (c)
  whether `<nav>`/`<footer>` links are excluded from the article node
  as `TestExtractLinksMainContentOnly` pins, (d) what the
  whitespace-only anchor and `#anchor`/`mailto:` anchors look like in
  the node.
- `bigPage(8, 300)` (copy the helper): report the per-section chunk
  char counts as `splitSections` would produce them (heading line +
  body, trimmed), so the pinned 650-cap math (2 kept, 6 dropped,
  cumulative ≤ 650) can be checked arithmetically.
- `simplePage`: confirm the outline view's pinned entries (`service`,
  `usage`, levels, titles) are exactly what the model builds today.
- The `needs_js` fixture of `TestExtractViewTaxonomyFiresFirst`:
  confirm extraction of that page fails with the body-threshold
  classification (below 500 prose chars, script src present) — the
  taxonomy-before-view ordering must be reachable.
- Then, for each of the 8 frozen cases by name, state whether a real
  implementation can satisfy it, and name any place where the job text
  of `work/0064-views-outline-links.worker/job.md` contradicts what
  the probe measured.

Report the measured numbers; no conclusions without them.

## Read

- `internal/read/extract_test.go` — the frozen cases, fixtures and
  helpers (copy the constants verbatim into scratch).
- `internal/read/views.go`, `internal/read/extract.go`,
  `internal/read/slug.go`, `internal/read/model.go` — the pipeline the
  probe mirrors; `go.mod`/`go.sum` — the pinned dependency versions.
- `work/0064-views-outline-links.worker/job.md` — the task text being
  verified.

## Done when

- A measured report for every point above, in the own log at
  `work/0065-verify-views-probe.worker/log.md`, stating which frozen
  cases a real implementation can satisfy and where the job text
  contradicts the cases.
