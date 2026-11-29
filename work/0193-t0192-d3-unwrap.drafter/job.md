---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

D3 of the M8 measurement run (architect job 0173, task 3): go-readability's
`cleanConditionally` removes any `div` whose only text sits inside a heading,
so GitHub's `div.markdown-heading` wrappers (heading + fragment anchor) die
with their headings — 27 source headings, 0 in the article. The frozen fix
(DESIGN §7 extraction notes, DECISIONS 2026-11-27) is a generic DOM unwrap
before `ParseDocument`: a `div`/`section` whose element children are exactly
one `h1`–`h6` plus zero or more `a` elements, and whose direct text children
are all whitespace, is replaced by its children. No class names, no site
list. The transform does not exist yet — every case below must fail today.

## Do

Write the four contract cases as table-driven tests in
`internal/read/extract_test.go`, in the existing idioms of that file (the
`page(...)` / fetch-result helpers it already uses). Every fixture must be
**measured through the real pipeline** (`go test ./internal/read/...` and,
if you need to see today's actual output, a small `go run` scratch probe —
scratch in `/tmp/0192/`) before you pin the asserted facts. Known traps
(AGENTS.md): go-readability strips headings whose text is ≥0.75 similar to
the page title — make fixture heading text dissimilar to the `<title>`;
fragment hrefs stay unresolved, so fragment detection sees the raw href.

Cases (from the task contract):

1. **githubWrapper** — the measured GitHub shape: a body whose sections are
   `div > (h2 + a(href="#fragment") > svg)` around each heading, with
   enough prose to pass the body threshold. Today the headings die in the
   article (0 survive). Pin: after the fix, the headings survive
   readability, and the outline carries them. Assert today's failing fact
   (outline empty / headings absent) as the frozen pre-state the test pins
   post-fix — write the assertion for the post-fix behaviour; it must fail
   on the current tree.
2. **noWrapperRegression** — a page whose headings are already bare
   children of the content region (no wrapper divs). Pin: output
   byte-identical to today (record today's measured output as the frozen
   expectation).
3. **proseChildGuard** — a `div` wrapping a heading AND prose paragraphs.
   Pin: the div is untouched — its paragraphs still appear in the output,
   and the heading is present but still inside the div's rendering (i.e.
   output identical to today's measured output for that fixture).
4. **linksFragmentSkip** — the unwrapped GitHub-shape page, `--links` view
   (or the links pipeline as the existing tests drive it, e.g.
   `read.Extract` + the links view function the tests already use): the
   fragment-only anchors (`href="#…"`) are skipped, real content links
   (an `a href="https://…"`) are kept. Assert the link list contains the
   real links and no fragment-only anchor. Measure what today's pipeline
   does with the anchor `a>svg` (svg only, no text) — if today it is
   already dropped for having no text, pin that fact; the case's
   post-fix point is that the unwrap does not add it back.

Run the full suite: the four new cases fail for their intended reasons
(today's pipeline strips the wrapped headings / the unwrap does not exist),
everything else green. Freeze that state and report the measured outputs
per case plus the exact assertion list.

## Read

- `work/0193-t0192-d3-unwrap.drafter/` sibling job `work/0192-heading-unwrap.runner/job.md` and the architect job `work/0173-m8-defects.architect/job.md` task 3 (the contract)
- DESIGN.md §7 extraction notes (line ~278), DECISIONS.md 2026-11-27 unwrap entry
- `internal/read/extract.go` — `buildExtraction` (the unwrap goes before `ParseDocument`)
- `internal/read/extract_test.go` — the existing idioms and helpers
- AGENTS.md fixture traps

## Done when

- The four cases are in `internal/read/extract_test.go`, measured, failing
  today for their intended reasons, all other tests green.
- Nothing outside `internal/read/extract_test.go` and your log is touched;
  no commits (the runner commits).

## Stop if

- A fixture cannot be made to show the measured behaviour through the real
  pipeline — report the measurement, do not pin an assumed output.
