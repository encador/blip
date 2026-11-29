---
status: done
---
## State
Base: 68f6f3ab06d4fb1109890c380d3c8ab145c72801
Done: five pins in internal/search/search_test.go, all green on first run; project gate green; tree carries only the test file and this log.
Blocked: -
## Work
- read: work/0280-doctor-bounds-pins.drafter/job.md
- read: work/0280-doctor-bounds-pins.drafter/log.md
- read: work/0279-doctor-bounds.reviewer/log.md (the five uncovered cases)
- read: internal/search/instance.go (full; Config/Probe/Preflight/readBounded/capRunes call sites)
- read: internal/search/search_test.go (imports and helpers, lines 1-70; Config/Probe pin block 840-960 and 1096-1235; the 0277 doctor cap/echo block 1320-1535)
- read: internal/testutil/testutil.go (lines 1-70, 130-275; Start/Respond/ConfigBody/SearchBody/Fill/jsonstr shapes)
- read: AGENTS.md (project gate and fixture-measurement traps)
- changed: internal/search/search_test.go - added the 0280 block after TestConfigAtCapStillDecodes: TestProbeReasonCappedByRunesNotBytes, TestConfigTwoEnginesWithOverCapName, TestProbeBodyOverCapPrecedesUnresponsiveReason, TestPreflightAndProbeAtCapStillSucceed, TestProbeMatchesUncappedEngineName, one pin per 0279 uncovered case, each logging its fixture and measured facts
- ran: gofmt -l internal/search/ ; go vet ./internal/search/ -> no output (clean)
- ran: go test ./internal/search/ -run '<the five pins>' -count=1 -v -> PASS, 5/5
  - reason 600 runes of "é": fixture 1595-byte body under the 8 MiB cap, reason 600 runes/1200 bytes; measured error 500 runes/1000 bytes, valid UTF-8 true
  - config two engines: fixture 890-byte body under the 8 MiB cap, engines[0].name 501 runes; measured 2 engines in body order, [0].Name the 500-rune prefix, [1] {"brave", false} unchanged
  - over-cap body + unresponsive: fixture 8390020-byte valid body, 1412 bytes over the 8 MiB cap, unresponsive_engines [brave, Suspended]; measured error "search: /search response body over the 8 MiB cap" (names the cap, no "Suspended")
  - at-cap body: fixture 8388608 bytes exactly; measured preflight error nil, probe ok=true results=1 error=""
  - 600-rune name listed unresponsive: fixture 999-byte body under the cap, probe sent engines=600 runes; measured error "Suspended" (9 runes)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build/vet clean, gofmt -l empty, every package ok (cli 0.236s, egress 0.819s, instance 14.115s, read 0.974s, runtime 0.047s, search 2.523s, state 0.002s, config 0.004s)
