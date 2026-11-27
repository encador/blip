---
agent: drafter
files:
  - internal/search/search_test.go
---

## Why

Review 0214 (of the task-6 fix, range c5dcbc2..ef587f4) found no
defects but five uncovered in-scope cases. Every one becomes a pin
(architect contract triage rule). They extend the frozen six-key /
pre-limit-drop suite already in this file (job 0212's tests, all
currently green).

## Do

Add tests to `internal/search/search_test.go`, in the file's idioms,
measured through the real `search.Do` against the fake. All must be
green on the current code — these are pins of already-correct
behaviour, not failing cases; if one measures red, stop and report the
measurement, do not fix code.

1. Default limit with a drop (table or single test): 11 good results
   (`testutil.Fill(11)`) with one hostless shell first upstream, no
   `Limit` set → exactly 10 results, all good, in upstream order.
2. One table-driven test covering the three predicate shapes the
   shell list misses, each among good results (`testutil.Fill(2)` with
   the bad one between), expecting only the bad one dropped, order
   kept:
   - `https://user:pw@/go/x` (userinfo, empty host),
   - `http://:8080/x` (port-only authority, `Hostname()` empty),
   - `https://exa mple.com/x` (unparseable, `url.Parse` error path —
     one dropped result, NOT an unreachable whole-search error).
3. An upstream result whose `score` is a JSON string (`"score":"n/a"`)
   alongside good results → the search succeeds, no score key in the
   emitted envelope (decode a result object's key set). The fake's
   `SearchBody` always renders score as a number, so install a
   hand-written body with `s.Respond` — copy the fake's rendering
   shape (query, one good result with a numeric-score-style object,
   one with `"score":"n/a"`, `results` spelled lowercase, unresponsive
   empty) and assert both results survive (their urls are fine) with
   exactly the six keys each.

Keep the existing 0212 test names and bodies untouched. Run
`go test ./internal/search/ -count=1` plus the full gate's build/vet/
gofmt; all green. Do not commit, do not touch production code.

## Read

- internal/search/search_test.go — the file to extend; job 0212's
  tests are the pattern
- internal/search/sanitise.go — `usableResultURL`, the predicate the
  shapes exercise
- internal/search/search.go — `rawResult` (score not decoded) and the
  pre-limit drop loop
- internal/testutil/testutil.go — `SearchBody`'s rendering, to imitate
  in the hand-written body

## Done when

- The three additions are green alongside the whole existing suite,
  build/vet/gofmt clean, and your log records each case's measured
  output.

## Stop if

- Any case measures red against the current code — report it, do not
  widen scope or fix code.
