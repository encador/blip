---
status: done
---
## State
Base: d319a13a609ff180c974ca26fb13aa6b37589b5a
Task: 0173 task 6
Done: delivered — all frozen cases green, project gate green, acceptance grep clean
Blocked: -
## Work
- read: work/0211-search-envelope.runner/job.md, work/0173-m8-defects.architect/job.md (task 6), DESIGN.md §6 (lines 180–205), DECISIONS.md 2026-11-27 rows, internal/search/{search.go,sanitise.go,search_test.go}, internal/cli/search.go, internal/cli/search_test.go, internal/testutil/testutil.go
- dispatch: 0212 drafter (search-envelope-tests) -> five frozen failing cases (empty-envelope, drop-among-good, drop-vs-limit, six-key set, re-frozen wantResKeys/r.Score), all failing for the intended reason; committed as c5dcbc2
- dispatch: 0213 writer (search-envelope-sixkeys) -> Score deleted from Result and rawResult, usableResultURL predicate, drop before limit slicing; tree matched the job scope exactly; acceptance re-run by me: full gate green, grep clean; committed as ef587f4
- dispatch: 0214 reviewer (search-envelope-review) -> findings: none; five uncovered in-scope cases
- dispatch: 0215 drafter (search-envelope-review-pins) -> all five pinned green (predicate shapes folded into one table test); committed as 6bcb0ea
- commit: c5dcbc2 0212 search-envelope-tests: frozen failing cases
- commit: ef587f4 0213 search-envelope-sixkeys: score deleted, pre-limit hostless drop
- commit: 6bcb0ea 0215 search-envelope-review-pins: review-0214 uncovered cases pinned
## Decisions
- The fake's own `Score` field and rendered `"score":` key stay in internal/testutil: a real instance emits score, so keeping it in fixture surface proves the client drops it; the architect job's note puts the fake's shape outside the contract. No testutil edit was needed anywhere.
- The all-dropped exit-3 case is pinned at the envelope level only (`results: []`, non-nil, marshals as `"results":[]`): internal/cli/search.go already exits 3 on `len(env.Results)==0` (verified by reading it), and the CLI is outside this task's writer scope, so no CLI change or CLI test was made.
- Triage of review 0214's five uncovered cases: all pinned, none discarded. The three predicate shapes (userinfo-empty-host, port-only authority, unparseable url) are the same rule in different dresses, so they were folded into one table-driven test (TestDropPredicateShapes) per the contract's representative-composition allowance; the default-limit-with-drop and the string upstream score ("dropped by not decoding" rule — previously a decode type error) are each real unpinned behaviours and got their own tests.
- TestEnvelopeShapeAndKeys was the only pre-existing test edited: its `r.Score` assertion and seven-key `wantResKeys` were re-frozen to the six-key contract (the drafter's frozen scope named exactly those two assertions).
