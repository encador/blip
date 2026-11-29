---
agent: drafter
files:
  - internal/read/fetch_test.go
---

## Why

Final guard pin of runner 0255, from review 0268's triage: a header
name that contains the literal two characters backslash-t (`\t` as
text, no real tab) must stay `unreachable` — the name is not
`location`, exactly like `X-Where`. This is the discriminator that
a hand-rolled escape-matching classifier (the round-3 shape) got
wrong by construction; the unquote-based match gets it right
today. Pin it so no future enumeration attempt regresses it.

## Do

Add one raw-line row to the control-byte table in
internal/read/fetch_test.go:

- `Location\t: http://attacker.invalid\x7f/x` where the name's
  backslash-t is the literal two characters (write the raw line
  with a Go string that spells backslash and 't', not a tab escape),
  followed by a DEL in the value → `unreachable` (the
  table's `wantCode` discriminator shape, like the `other-header-del`
  row), message naming the referring URL with the transport-failure
  shape as measured.

The row is a green-today guard: measure it through the real
pipeline (`go test -run TestFetchControlByteLocationRefused`) and
report what you measure. Do not touch any source file or existing
row; tests only.

## Read

- work/0268-guard-creds-fix3-review.reviewer/log.md - the triaged
  finding this row guards against
- internal/read/fetch_test.go - the table and rawHeaderLineServer
- internal/read/fetch.go - isMalformedLocationLine

## Done when

- the row is written and measured green today for its intended
  reason (unreachable, no raw echo)
- `go build ./... && go vet ./... && gofmt -l .` clean and the full
  suite green
- your log records the measured status

## Stop if

- the fixture cannot be produced through the real pipeline, or the
  measurement contradicts the row's expectation (report it)
