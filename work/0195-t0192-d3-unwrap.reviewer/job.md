---
agent: reviewer
files:
  - internal/read/extract.go
---

## Why

D3 of the M8 measurement run (architect job 0173, task 3): go-readability
strips heading-wrapper divs with their headings (GitHub's
`div.markdown-heading`: 27 source headings → 0 in the article). The frozen
fix (DESIGN §7 extraction notes, DECISIONS 2026-11-27) is one generic DOM
unwrap before `ParseDocument`: a `div`/`section` whose element children are
exactly one `h1`–`h6` plus zero or more `a`, and whose direct text children
are all whitespace, is replaced by its children. The contract is class-free
— no class names, no site lists, no per-view variants; a proposal of either
is refused, not filed as a finding.

## Do

Read the patch at `/tmp/0195/diff.patch` (range `10c3c6e..d347e70`: the
frozen test cases, then the `unwrapHeadingWrappers` transform in
`internal/read/extract.go`). Judge the change against the frozen cases
(`TestExtractHeadingWrapperUnwrap`: githubWrapper, noWrapperRegression,
proseChildGuard, linksFragmentSkip) and the contract. Every finding with
evidence, up to five composed uncovered cases — constructible inputs the
transform mishandles measured against the contract's shape rule. Judge in
particular:

- the element-child rule (exactly one h1–h6, other children only `a`,
  any other element child disqualifies) and the whitespace-text rule;
- the splice: sibling-iteration safety (snapshot vs live pointers),
  nested wrappers, wrappers in `<table>`/odd parents, comment handling
  (the writer documented comments as ignored — is that reading sound?);
- generality: nothing keys on class names, hostnames, or view;
- the regression pins: noWrapperRegression, proseChildGuard,
  linksFragmentSkip must remain genuinely pinned (byte-identical today);
- meta extraction unaffected (the writer moved/kept `readPageMeta` — is
  the documented rationale sound?).

Acceptance: `Project gate: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1, all green including TestExtractHeadingWrapperUnwrap; grep: no class-name or hostname keying in the unwrap, no site list`

## Read

- `/tmp/0195/diff.patch` - the patch under review
- `internal/read/extract.go` - changed by the patch (full file for context)
- `internal/read/extract_test.go` - the contract: the frozen cases
- DESIGN.md §7 extraction notes (~line 278); DECISIONS.md 2026-11-27 unwrap entry - the frozen contract
- AGENTS.md - the gate and the fixture traps

## Done when

- Every finding carries evidence (a constructible input, the measured
  behaviour, the contract clause it breaks), and every uncovered case is
  stated as a fixture the drafter can pin. Verdict: keep / fix / block.
