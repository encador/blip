---
status: done
---
## State
Base: ad76a9fc86e1da94c35f0a3bba384a108d027812
Done: all four frozen case-tests written and failing for their intended reason; the two `TestEnvelopeShapeAndKeys` pins re-frozen (six keys, no `score`); every other search test and `internal/cli` green.
Blocked: -
## Work
- read: work/0212-search-envelope-tests.drafter/job.md
- read: work/0173-m8-defects.architect/job.md (task 6, the frozen cases)
- read: DESIGN.md §6 (six-key envelope + url rule)
- read: DECISIONS.md 2026-11-27 row (six-key entry, D10/D11)
- read: internal/search/search_test.go (idioms: `canned`, `okDo`, `onlyRequest`, decode-shape pattern)
- read: internal/search/search.go, internal/search/sanitise.go (today's defects, context only)
- read: internal/testutil/testutil.go (`Result.URL` passed through verbatim; `Score` fixture field)
- changed: internal/search/search_test.go - added `hostlessResult` helper and four case tests (`TestHostlessResultsEmptyEnvelope`, `TestHostlessResultDroppedAmongGood`, `TestDropDoesNotConsumeLimit`, `TestResultKeySetExactlySix`); re-froze `wantResKeys` to six keys (no `score`), dropped the `r.Score` assertion, comment seven->six; imports `slices`, `sort`. `testutil.Result.Score` fixtures untouched (fixture surface, allowed).
- ran: `gofmt -l internal/search/search_test.go` -> no output (clean)
- ran: `go run /tmp/0212/urls.go` -> all 10 hostless shapes (brave-shell `http:///go/v1/...`, `http://`, `https://`, `""`, `ftp://`, `/path`, `//host/x`, `mailto:`) measured `ok=http(s)+host:false`; `https://example.com/r0` true
- ran: `go build ./... && go vet ./... && gofmt -l .` -> BUILD-OK, VET-ALL-OK, no gofmt hits
- ran: `go test ./internal/search/ -count=1` -> 5 FAIL, rest green; per case below
- ran: `go test ./internal/cli/ -count=1` -> ok 0.049s

## Measured failures per case (today's code)

Case 1 — hostless shells -> empty envelope (`TestHostlessResultsEmptyEnvelope`):
    search_test.go:1375: 10 results survived, want all 10 hostless shells dropped
  Fixture lint: the fake emitted all ten urls verbatim and today's pipeline
  carried all ten into `env.Results` (count 10 measured) — the shape reaches
  the client as the brave-shell class does. Intended reason: no url filter.
  Exit-3 half is CLI-level (`internal/cli/search.go:169` already exits 3 on
  `len(env.Results)==0`); the test comment says so and pins the empty envelope
  (`results` non-nil, marshals `"results":[]`).

Case 2 — hostless among good, upstream order (`TestHostlessResultDroppedAmongGood`):
    search_test.go:1408: 4 results, want the 3 good ones (the hostless shell dropped)
  Fixture lint: measured 4 results, i.e. `good0, shell(http:///go/v1/dest?x=1), good1, good2`
  all survive today. Intended reason: no url filter.

Case 3 — `--limit 3`, one drop among four good (`TestDropDoesNotConsumeLimit`):
    search_test.go:1434: --limit 3 result 0 = {"shell", "http:///go/v1/dest?x=1"}, want the good result {"title 0", "https://example.com/r0"} in upstream order
  Fixture lint: measured today's slice is `[shell, good0, good1]` — the shell
  consumes one of the three slots. Note the count alone (3) is identical with
  and without the fix, so the order assertion is the one that fails; the last
  assertion in the loop pins `good2` as the third result, which today's tail
  (`good1`) would also fail. Intended reason: drop consumes the limit.

Case 4 — exactly six keys, `score` absent (`TestResultKeySetExactlySix`):
    search_test.go:1466: result 0 carries a score key (map[content:Docker-compatible CLI for containerd. engines:[google] published:<nil> score:3.2 title:nerdctl truncated:false url:https://example.com/nerdctl]); score is deleted, not renamed — the array position is the rank
  Fixture lint: `canned` measured through `search.Do` yields the seven-key map
  above (score 3.2), so the fixture produces the defect. Decode-shape assertion
  (`map[string]any`, sorted key-set compare), never a substring grep for keys;
  the only substring use is the `"results":[]` literal in case 1, as the case
  line words it.

Re-frozen pre-existing pins (`TestEnvelopeShapeAndKeys`, the only two edits):
    search_test.go:148: result keys = map[content:Docker-compatible CLI for containerd. engines:[google] published:<nil> score:3.2 title:nerdctl truncated:false url:https://example.com/nerdctl], want exactly [title url content truncated engines published]
  `wantResKeys` now six keys without `score`; the `r.Score != 3.2` assertion is
  replaced by the engines-only check (it would not compile once `Score` leaves
  `Result`). Both fail/intend on the score key as specified.

Case 5 — regressions unchanged (no new test written; existing pins):
  `TestSanitising`, `TestSanitiseOrder`, `TestContentCapIsFiveHundredRunes`,
  `TestUnknownBangsFromEchoedQuery`, `TestZeroResults` all PASS.
  `unresponsive_engines` passthrough is asserted inside `TestEnvelopeShapeAndKeys`
  before the key-set check and PASSES there; that test fails later on the six-key
  pin, as the job expects.
