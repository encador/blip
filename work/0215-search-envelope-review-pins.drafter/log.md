---
status: done
---
## State
Base: ef587f4aac8a155780eb5cfcdd7ff11ca4352f54
Done: all three job 0215 additions written and green alongside the whole
existing suite (0212 bodies untouched); go build ./..., go vet ./...,
gofmt -l . (no output) and go test ./... -count=1 all clean.
Blocked: -
## Work
- read: work/0215-search-envelope-review-pins.drafter/job.md
- read: work/0215-search-envelope-review-pins.drafter/log.md
- read: internal/search/search_test.go (existing 0212 idioms, okDo, hostlessResult)
- read: internal/search/sanitise.go (usableResultURL: parse, scheme, Hostname)
- read: internal/search/search.go (rawResult without Score; pre-limit drop loop)
- read: internal/testutil/testutil.go (SearchBody rendering, Fill, Respond)
- read: work/0214-search-envelope-review.reviewer/job.md (review context)
- changed: internal/search/search_test.go - appended job 0215 section with
  TestDefaultLimitWithPreLimitDrop, TestDropPredicateShapes,
  TestStringScoreIsNotASearchFailure; no other line touched.
- ran: go test -overlay /tmp/0215/overlay.json ./internal/search/ -run TestMeasurePins -v -> fixture lint, measured output below
- ran: go test ./internal/search/ -count=1 -run 'TestDefaultLimitWithPreLimitDrop|TestDropPredicateShapes|TestStringScoreIsNotASearchFailure' -v -> all PASS, all green (these are pins of current behaviour)
- ran: go test ./internal/search/ -count=1 -> ok
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> all packages ok, gofmt no output

## Fixture lint (measured through the real search.Do against the fake)

Predicate facts (url.Parse):
- "https://user:pw@/go/x"        scheme=https host=""      hostname=""    err=nil -> dropped (empty host)
- "http://:8080/x"               scheme=http  host=":8080" hostname=""    err=nil -> dropped (empty hostname)
- "https://exa mple.com/x"       err: invalid character " " in host name  -> dropped (parse error, one result, search still succeeds)
- "http:///go/v1/dest?x=1"       scheme=http host="" hostname="" err=nil  -> dropped (the shell in case 1)

1. TestDefaultLimitWithPreLimitDrop: 12 upstream (1 shell first + Fill(11)),
   err=nil, out=10, urls r0..r9 in upstream order -> exactly the default 10,
   all good, drop never consumed a slot. GREEN.
2. TestDropPredicateShapes (Fill(2), bad one between): each shape upstream=3,
   err=nil, out=2, urls [r0 r1] in upstream order; only the bad one dropped,
   the unparseable url is one dropped result, not an unreachable error.
   GREEN on all three subtests.
3. TestStringScoreIsNotASearchFailure (hand-written SearchBody-shaped body,
   one numeric score, one "score":"n/a", lowercase results, empty
   unresponsive): err=nil, out=2, query="nerdctl", unresponsive=[],
   urls=[good odd] in order, per-result key sets both exactly
   [content engines published title truncated url] (no score key).
   GREEN.
