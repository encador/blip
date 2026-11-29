---
agent: reviewer
files: []
---

## Why

Runner 0230 (architect 0221, task 2) implements the passthrough branch
truths in `internal/read/extract.go`: the passthrough decode keys on
the declared charset parameter only (a decodable label honoured, else
UTF-8 strict), a leading BOM is stripped, a conservative markdown sniff
(≥1 ATX heading plus a fence or a second heading) feeds `text/plain`
(and `text/x-plain`) bodies into the markdown branch, and a
Content-Type that is not exactly one `type/subtype` token (comma
lists, garbage) is unrecognized and keeps the HTML pipeline. The
contract is DESIGN §7's content-types block (2026-11-28 revision) plus
the runner's settled decisions in
work/0230-passthrough-truths.runner/log.md; the frozen cases are the
six formerly-red tests in `internal/read/extract_test.go`.

## Do

Read the patch at `/tmp/0233/diff.patch` (range
`739ffc2d9d5886603ef41e37e238bb71cd95760c..e84e93b487000bfd483b4e1c4dfa99e0fa632165`).
Judge the change against the frozen cases; every finding with
evidence, up to five composed uncovered cases. Probe corners the
frozen cases may miss — e.g. the sniff's interaction with a BOM, a
quoted charset label, a charset parameter on an HTML Content-Type
(unchanged), a `text/plain` body whose only fence sits inside prose,
and the classification of odd-but-single tokens (`TEXT/PLAIN`,
`text/`, `a/b/c`). A finding is only a finding if a real input reaches
it and the contract (DESIGN §7 content types + the runner log's
decisions) says the behaviour is wrong; a corner no real input reaches,
or the contract leaves open, is a decision for the runner, not a
defect. Scope guard: the body-threshold block in `buildExtraction`
belongs to task 4 — flag only if the patch edited it.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1`

## Read

- `/tmp/0233/diff.patch` - the patch under review
- `internal/read/extract.go` - changed by the patch
- `internal/read/extract_test.go` - the contract (the six frozen tests
  and the existing content-type pins)
- DESIGN §7's content-types block; work/0230-passthrough-truths.runner/log.md
  (the runner's settled decisions: token grammar, decode fallback, sniff shape)
- work/0231-passthrough-truths-cases.drafter/log.md - the measurements

## Done when

- every finding carries evidence (input, measured or argued behaviour,
  the contract line it breaks)
- the uncovered cases are composed, reachable, and each names its
  contract rule
- your log.md is filled (State, Work, Findings, Cases)

## Stop if

- the patch cannot be judged without running the pipeline (say what
  you needed to run)
