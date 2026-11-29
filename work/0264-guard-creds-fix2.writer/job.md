---
agent: writer
files:
  - internal/read/fetch.go
---

## Why

Round 3 of architect 0221 task 5 (runner 0255), from review 0262's
triage: two frozen pins are red for their intended reasons.

## Do

Make both frozen pins green, changing only internal/read/fetch.go.

1. `isMalformedLocationLine` — the `%q` quote of a malformed line
   renders a real tab in the header name as the two characters
   `\t`, so `TrimRight(onlyName, " \t")` trims tab bytes the quote
   never contains and a `Location\t: …\x7f` line misses →
   `unreachable`. Fix the name comparison: trim trailing spaces,
   then a trailing literal `\t` (the two characters backslash-t
   that %q produces), then `EqualFold` against `location`. Nothing
   else changes: `X-Where`, `Location-Policy`, `X-Via: Location:`
   still cut at the first colon and stay `unreachable`.
2. `StripUserinfo` — strip the userinfo textually instead of
   re-rendering: when the parse succeeds and `u.User != nil`, cut
   the userinfo substring out of the raw string (the raw authority
   runs from after `://` to the first `/`, `?` or `#`; the userinfo
   ends at the last `@` inside it), so a credentialed named URL
   with a non-ASCII path reaches the payload as the named URL with
   exactly the `user:pw@` part removed and everything else
   byte-identical. Unparseable input and userinfo-free input keep
   returning raw unchanged. Keep the function's exported shape.

The acceptance gate, run exactly as written, must be green end to
end:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

Run it before you report done; your log records the run. Do not
modify any test file; if a frozen case's expectation seems wrong,
stop and report it (never relax a case).

## Read

- work/0263-guard-creds-round3-pins.drafter/log.md - the failing
  pins' measured shapes
- work/0262-guard-creds-fix-review.reviewer/log.md - the findings
- internal/read/fetch_test.go, internal/cli/read_test.go - the
  frozen cases (read-only)
- internal/read/fetch.go - isMalformedLocationLine, StripUserinfo
- DESIGN.md §7 credentials, redirect refusal paragraph

## Done when

- the acceptance gate above is green, every frozen case with it
- the only changed file is internal/read/fetch.go plus your log
- your log records the gate run

## Stop if

- a frozen case cannot be made green without touching a file outside
  the scope, or a case's expectation contradicts the contract (report
  the measurement, do not relax the case)
