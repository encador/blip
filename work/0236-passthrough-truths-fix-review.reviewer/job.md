---
agent: reviewer
files: []
---

## Why

Runner 0230 (architect 0221, task 2): the review-fix round for the two
findings of reviewer 0233 — a comma anywhere in the raw Content-Type
now makes the header unrecognized (→ the HTML pipeline), and the
markdown sniff's fence takes its CommonMark shape (a backtick fence
rejects a remainder carrying backticks; fenced lines are skipped so a
fenced `#` is not the sniff's heading). The fix lives in
`internal/read/extract.go` alone; its pins are the review round's
seven tests in `internal/read/extract_test.go` (commit 6b80b31), all
green at HEAD 271767b.

## Do

Read the patch at `/tmp/0236/diff.patch` (range
`6b80b31d9d8885d883c5e4dbd0cf9a5b590d6f45..271767b`). Judge the fix
against the frozen cases and the contract (DESIGN §7 content types,
2026-11-28; the runner's triage decisions in
work/0230-passthrough-truths.runner/log.md): every finding with
evidence, up to five composed uncovered cases. Corners worth probing:
the sniff's fence-open/fence-close interplay (tildes vs backticks, a
closing run shorter than the opening, an unclosed fence to EOF), the
comma rule's reach (a comma inside a quoted parameter value —
malformed by the runner's pinned measure — and the `declaredCharset`
parse against such headers), and any regression the comma gate could
cause on clean single-token headers with parameters. A finding is
only a finding if a real input reaches it and the contract says the
behaviour is wrong. Scope guard: the body-threshold block in
`buildExtraction` is task 4's — flag only if the patch edited it.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1`

## Read

- `/tmp/0236/diff.patch` - the patch under review
- `internal/read/extract.go` - changed by the patch
- `internal/read/extract_test.go` - the contract
- work/0230-passthrough-truths.runner/log.md - the triage decisions
- work/0233-passthrough-truths-review.reviewer/log.md - the original
  findings this fix answers
- work/0234-passthrough-truths-review-pins.drafter/log.md - the
  fixtures and measurements

## Done when

- every finding carries evidence (input, measured or argued
  behaviour, the contract line it breaks)
- the uncovered cases are composed, reachable, and each names its
  contract rule
- your log.md is filled

## Stop if

- the patch cannot be judged without running the pipeline (say what
  you needed to run)
