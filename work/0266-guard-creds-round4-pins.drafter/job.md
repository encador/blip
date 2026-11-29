---
agent: drafter
files:
  - internal/read/fetch_test.go
  - internal/cli/read_test.go
---

## Why

Round 4 of runner 0255, from review 0265's triage. The classifier
still enumerates %q escape shapes one at a time (one `\t`, spaces
only); the runner has decided on the categorical fix — unquote the
%q-quoted line and compare the raw name — so the pins below take
one representative per remaining rule, not each permutation:

- a Location name with a second control byte (`location\x7f:`),
  lowercase — today `unreachable`, must be `redirect_blocked`;
- a Location name with space then tab (`Location \t:`) — today
  `unreachable`, must be `redirect_blocked`;
- the textual userinfo cut's own boundary rules: an `@` in the
  query or fragment of a credentialed URL stays untouched, and a
  double `@` inside the userinfo cuts at the last one (Go's
  net/url treats the last `@` of the authority as the delimiter).

## Do

Write the frozen cases, joining the existing idioms (the
raw-line rows of TestFetchControlByteLocationRefused in
internal/read/fetch_test.go; the payload assertions of
TestReadStripsUserinfoKeepsPathVerbatim in
internal/cli/read_test.go). Measure each through the real
pipeline; every case must be red today for its intended reason
(the boundary rows may measure green if today's code already
satisfies them — report what you measure, never assume). Report
each case's measured status in your log.

1. fetch_test.go — two raw-line rows in the control-byte table:
   - `location\x7f: http://attacker.invalid\x7f/x` (lowercase name,
     DEL in the name and in the value) → `redirect_blocked`,
     message names the referring URL, no raw echo;
   - `Location \t: http://attacker.invalid\x7f/x` (space then real
     tab before the colon) → `redirect_blocked`, same assertions.
2. cli/read_test.go — credentialed named URL with `@` in the query
   and fragment (e.g.
   `http://user:pw@<loopback>/Café-Menu?to=a@b#f@g`, served under
   `--allow-private`): payload `url` equals the named URL with
   exactly `user:pw@` removed, the query and fragment intact, no
   credential on either stream.
3. cli/read_test.go — double `@` inside the userinfo
   (`http://user:pw@evil@<loopback>/x`): payload `url` equals
   `http://<loopback>/x` — the cut is at the last `@` — and
   neither `pw` nor `evil` appears on stdout or stderr.

Do not touch any source file or any existing row; tests only. If a
row needs the served page, reuse the readPage idiom.

## Read

- work/0265-guard-creds-fix2-review.reviewer/log.md - the findings
- internal/read/fetch_test.go - the raw-line table
- internal/cli/read_test.go - the userinfo-strip payload tests
- internal/read/fetch.go - isMalformedLocationLine, StripUserinfo

## Done when

- the cases are written and measured; case 1's rows red today for
  their intended reason; cases 2 and 3 report their measured status
- `go build ./... && go vet ./... && gofmt -l .` clean (the suite
  runs red only for the intended cases)
- your log records each case's measured status

## Stop if

- a fixture cannot be produced through the real pipeline, or the
  measured facts contradict a case's assumption (report the
  measurement)
