---
agent: writer
files:
  - internal/read/fetch.go
---

## Why

Round 4 of architect 0221 task 5 (runner 0255), from review 0265's
triage: the classifier still enumerates %q escape shapes one at a
time; the runner has decided on the categorical fix.

## Do

Make the two frozen rows green, changing only internal/read/fetch.go.

`isMalformedLocationLine` must stop trimming escape shapes by hand.
The malformed-line error quotes the raw header line with `%q`, and
the quoted line runs to the end of the message: recover the raw
line with `strconv.Unquote` (a failed unquote is simply not a
match), cut it at the first colon, trim trailing spaces and real
tabs from the name, and compare `EqualFold` against `location`.
That closes the whole class by construction — any control byte in
the name (tab, DEL, NUL, two tabs, space-then-tab), any case, any
noCanon spacing — instead of enumerating permutations. The
discriminators keep their behaviour: a malformed non-Location line
(`X-Where`, `Location-Policy`, `X-Via: Location: …`) still cuts at
its own first colon and stays `unreachable`.

Everything else stays as it is: `StripUserinfo` (its boundary rows
measured green), the guard, the Referer, the help text.

The acceptance gate, run exactly as written, must be green end to
end:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

Run it before you report done; your log records the run. Do not
modify any test file; if a frozen case's expectation seems wrong,
stop and report it (never relax a case).

## Read

- work/0266-guard-creds-round4-pins.drafter/log.md - the failing
  rows' measured shapes
- work/0265-guard-creds-fix2-review.reviewer/log.md - the findings
- internal/read/fetch_test.go - the frozen table (read-only)
- internal/read/fetch.go - isMalformedLocationLine today

## Done when

- the acceptance gate above is green, every frozen case with it
- the only changed file is internal/read/fetch.go plus your log
- your log records the gate run

## Stop if

- a frozen case cannot be made green without touching a file outside
  the scope, or a case's expectation contradicts the contract (report
  the measurement, do not relax the case)
