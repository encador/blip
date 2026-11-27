---
agent: reviewer
files:
  - internal/search/instance.go
---

## Why

Review 0120's surviving finding was a comment-only defect in `Preflight`'s
doc (work/0120-preflight-entry-shape-fix-review.reviewer/log.md): the
general sentence claimed a 2xx body "unusable as a search response" is
`KindUnreachable`, overstating — `search.Do` also rejects via its
`rawEnvelope` top-level decode (e.g. `unresponsive_engines` wrongly
shaped), which the preflight deliberately does not mirror. The contract
(DESIGN §8, DECISIONS ddd9c68) names the M2 results-key rules as the
preflight's scope. Writer 0121 corrected the comment; nothing else may
have changed.

## Do

Read the patch at `/tmp/0122/diff.patch` (range `541a18fb68c1185ef3df04ee59c939e29c000542..907d76737a0e5b07eed4d824fb1cba0046683fc6`). Judge the change against the contract;
every finding with evidence, up to five composed uncovered cases.

Acceptance: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1`

Specifically:

1. The diff over `internal/search/instance.go` must be **comment-only** —
   no code line, no signature, no behaviour change. Check the patch
   line by line.
2. The corrected doc must claim only the results-key rules, never
   full-search-response equivalence with `search.Do`: a reader of the
   comment alone must know the preflight mirrors search.Do's results
   steps and nothing else, and that `search.Do`'s `rawEnvelope` decode
   rejections (wrongly shaped `unresponsive_engines`, wrongly shaped
   `query`) are out of the preflight's scope on purpose. Verify every
   claim the new comment makes against the code it describes
   (`Preflight`'s body in instance.go; `Do`, `rawEnvelope`, `rawResult`,
   `resultsValue` in search.go).
3. The results-step claims that survived the edit (raw results-key
   probe, `[]rawResult` unmarshal, no `unresponsive_engines` check, no
   cap or sanitisation) must still be accurate.

No case list is frozen for this task (comment-only, no drafter), so
## Uncovered applies only if you find a behavioural gap the comment
now misrepresents — compose at most five, and note that behaviour
change is out of scope: the preflight deliberately does not mirror the
`rawEnvelope` decode.

## Read

- `/tmp/0122/diff.patch` - the patch under review
- `internal/search/instance.go` - changed by the patch
- `internal/search/search.go` - `Do`, `rawEnvelope`, `rawResult`,
  `resultsValue` — what the comment's claims are measured against
- work/0120-preflight-entry-shape-fix-review.reviewer/log.md - the
  finding this fix rides
- DESIGN.md §8, DECISIONS ddd9c68 - the preflight's contractual scope

## Done when

- Every claim in `Preflight`'s doc is true of the code, and the diff is
  comment-only. Findings, if any, with evidence; uncovered cases, if
  any, composed and constructible.
