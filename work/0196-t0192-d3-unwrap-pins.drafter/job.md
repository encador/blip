---
agent: drafter
files:
  - internal/read/extract_test.go
---

## Why

The reviewer of the D3 unwrap (job 0195, verdict: fix) found one real
traversal-order defect — a wrapper nested inside another wrapper is judged
before the inner splice, so the outer is never re-judged (and spliced
children are never visited) — plus four uncovered contract corners. Your
job is to pin them, measured through the real pipeline, in the existing
`TestExtractHeadingWrapperUnwrap` idioms (`internal/read/extract_test.go`).

## Do

Add the reviewer's uncovered cases as measured pins (scratch probes in
`/tmp/0192/` if you need to see today's output; measure before pinning,
never assume — AGENTS.md traps apply: keep heading text dissimilar to the
page `<title>`):

1. **nestedWrapper** — `<article>` holding an outer `div` whose only
   element child is the GitHub-shape inner wrapper
   (`div > h2 + a[href="#setup"]>svg`), plus ≥500 chars of prose to pass
   the body threshold. Expected under the contract's fixpoint reading:
   unwrapped through — outline carries `setup` level 2, content has the
   `## Setup` line. **This must fail on the current tree** (the reviewer's
   finding 1) — verify it does.
2. **commentIgnored** — `div` with `<!-- permalink -->` between the h2 and
   the anchor. Expected: unwrapped, outline `setup` level 2 (the
   comment-ignored reading the writer documented). Regression pin —
   measure today's behaviour and pin it.
3. **textChildGuard** — `div` with direct non-whitespace text ("Intro")
   beside the h2. Expected: the div is kept, content still carries
   "Intro". Regression pin.
4. **sectionNoAnchor** — `<section><h2>Setup</h2></section>` plus prose.
   Expected: unwrapped, outline `setup` level 2. Regression pin.
5. **linkDenseGuard** (pin only if it discriminates) — a `div` wrapping an
   h2 plus a link-dense `ul` (ten short anchors). First **measure both
   today's output and a thought experiment**: would a guard-free mutant
   (unwrap any div with exactly one heading, ignoring other element
   children) change the output? If today's output is identical under the
   mutant, the pin is worthless — report that and do not add it. If it
   discriminates, pin today's output (the div untouched).

Every new case joins the existing table in
`TestExtractHeadingWrapperUnwrap`. After writing: run the gate
(`go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`).
Intended state: `nestedWrapper` red for its reason, the regression pins
green, everything else green. Report each case's measured output and
whether case 5 discriminates.

## Read

- `internal/read/extract_test.go` — the existing unwrap cases and idioms
- `internal/read/extract.go` — `unwrapHeadingWrappers` (the code under pin)
- work/0195-t0192-d3-unwrap.reviewer/log.md — the findings you are pinning
- AGENTS.md — the fixture traps

## Done when

- The cases are measured and in the table; `nestedWrapper` red for its
  intended reason; all other tests green; nothing else touched; no commits.

## Stop if

- A fixture cannot be made to show the expected behaviour through the real
  pipeline — report the measurement, do not pin an assumption.
