---
agent: writer
files:
  - internal/search/sanitise.go
  - internal/search/search.go
---

## Why

Task 6 of architect job 0173 (D10/D11, the search envelope hygiene).
The frozen cases are already committed and failing in
`internal/search/search_test.go` (commit c5dcbc2, job 0212):
`TestHostlessResultsEmptyEnvelope`, `TestHostlessResultDroppedAmongGood`,
`TestDropDoesNotConsumeLimit`, `TestResultKeySetExactlySix`, and the
re-frozen key list in `TestEnvelopeShapeAndKeys`. The contract is
DESIGN §6 and DECISIONS 2026-11-27: six keys, `score` deleted not
renamed, the pre-limit hostless-url drop, all-dropped → `results: []`.

## Do

Make the frozen cases pass by changing only these two files:

1. `Result` (search.go) loses its `Score` field and its `rawResult`
   decode-side `Score` too (the upstream `score` key is dropped by
   not being decoded — exactly like the UI-only keys). The struct
   comment changes from "seven keys" to six keys, array position is
   the rank.
2. A result whose `url` does not parse as an http(s) URL with a
   non-empty host is dropped BEFORE limit slicing, so a drop never
   consumes the limit. A small predicate (e.g. `usableResultURL` in
   sanitise.go) using `net/url.Parse`: scheme http or https, host
   non-empty. The fake's brave-shell `http:///go/v1/dest?x=1` class,
   empty urls, `ftp://`, relative and protocol-relative urls all fail
   the predicate (measured in job 0212's lint).
3. When every result is dropped, `env.Results` stays the non-nil empty
   slice it is built as — the CLI already exits 3 on
   `len(env.Results) == 0`, no CLI change is in scope.

Update the touched doc comments to match (seven→six keys, the drop
rule). No test edits, no testutil edits, no CLI edits — out of scope.

Run `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`
to green, and the task's acceptance grep: no `Score` field in
internal/search (`grep -rn 'Score' internal/search/` shows no struct
field; the only allowed hits are nothing at all in production files).
Do not commit.

## Read

- work/0173-m8-defects.architect/job.md — task 6, the contract
- DESIGN.md §6 lines ~185–200 — the frozen envelope
- internal/search/search_test.go — the frozen cases, by name above
- internal/search/sanitise.go, internal/search/search.go — today's code

## Done when

- The full project gate is green, all five frozen failures gone, the
  acceptance grep clean, and your log records the run.

## Stop if

- A frozen case cannot be satisfied within these two files — report
  why, do not widen the scope.
