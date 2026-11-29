---
agent: drafter
files:
  - internal/read/fetch_test.go
---

## Why

Runner-measured corner of the round-1 fix (2026-11-29, raw-socket 302
against net/http): `net/textproto` canonicalizes a valid header name
in place before quoting the malformed line, so a lowercase
`location:` still surfaces as `"Location: …"` — but the **noCanon**
path (a space before the colon, go.dev/issue/34540) leaves the name
as written, and today's case-sensitive `"Location: ` match misses
it. Measured raw errors:

- `Location : http://attacker.invalid\x7f/x` → `… malformed MIME
  header line: "Location : http://attacker.invalid\x7f/x"` →
  today `unreachable` (4), must be `redirect_blocked` (5).
- `location : http://attacker.invalid\x00/x` → the same shape, name
  lowercase → today `unreachable`, must be `redirect_blocked`.
- `X-Where: http://attacker.invalid\x7f/x` → `… malformed MIME
  header line: "X-Where: http://attacker.invalid\x7f/x"` → this is
  NOT a Location refusal: the response is broken by a malformed
  non-Location header, no Location exists to refuse, and the honest
  class is `unreachable`. Green today; pin it so the fix cannot
  over-match.

## Do

Extend `TestFetchControlByteLocationRefused` in
internal/read/fetch_test.go with two rows plus one discriminator,
joining the existing table idiom (the helper may need a whole-line
variant that writes the raw header line verbatim —
`controlByteLocationServer` already takes the location value and
writes `Location: %s`; a `rawLine` field or a sibling helper is your
call, keep it in this file):

1. `{"space-name-del", "Location : http://attacker.invalid\x7f/x"`
   written as the whole raw header line → `redirect_blocked`, message
   names the referring URL, no raw echo (red today: unreachable).
2. `{"lower-space-nul", "location : http://attacker.invalid\x00/x"`
   → the same refusal (red today: unreachable).
3. `{"other-header-del", "X-Where: http://attacker.invalid\x7f/x"`
   → `unreachable` (green-today discriminator: a malformed non-
   Location header breaks the response; there is no Location to
   refuse). The assertions differ from the other rows — code
   `unreachable`, and the message names the referring URL with "the
   request failed" or the transport shape as measured — so this row
   likely needs its own `wantCode` field in the table.

Measure every row through the real pipeline (`go test -run
TestFetchControlByteLocationRefused`) and pin what it produces. Cases
1 and 2 must be red today for their intended reason; case 3 stays
green. Do not touch any source file; tests only. Do not edit the
existing rows.

## Read

- work/0259-guard-creds-pins.drafter/log.md - the round-1 pins and
  the canonicalization measurement
- internal/read/fetch_test.go - the table to extend
- internal/read/fetch.go - isBadLocationError today
- /tmp/0259/probe4.go - the runner's raw-shape measurements

## Done when

- the table carries the three rows, each measured through the real
  pipeline, 1 and 2 red today for their intended reason, 3 green
- `go build ./... && go vet ./... && gofmt -l .` clean (the suite may
  run red only for the intended rows plus the still-red round-1 pin
  TestReadPayloadURLNameVerbatim)
- your log records each row's measured status

## Stop if

- a fixture cannot be produced through the real pipeline, or the
  measured facts contradict a row's assumption (report the
  measurement)
