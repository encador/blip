---
agent: drafter
files:
  - internal/read/fetch_test.go
  - internal/cli/read_test.go
---

## Why

Round 3 of runner 0255, from review 0262's triage: two real contract
deviations remain in the classifier and the strip; the rest of the
review's findings are discarded (recorded in the runner log):
final_url's canonical rendering is pre-existing and separately
pinned, and the uncovered rows are compositions of already-pinned
rules.

Runner-measured facts (raw-socket 302 against net/http, 2026-11-29):

- A raw header line `Location\t: http://attacker.invalid\x7f/x`
  (real tab in the name): the tab is not a valid header-field byte,
  so textproto rejects the whole line and the `%q` quote renders the
  tab as the two characters `\t`. Today's
  `TrimRight(onlyName, " \t")` trims real tab bytes, which the quote
  never contains, so the match misses → `unreachable` (4); the
  contract ("a 3xx whose Location cannot be used — any reason — is
  redirect_blocked") says `redirect_blocked` (5).
- `StripUserinfo("http://user:pw@127.0.0.1:PORT/Café-Menu")` re-
  renders through `url.String()`, so the payload's `url` is
  `…/Caf%C3%A9-Menu`. The contract (DESIGN §7): the payload's `url`
  is the named URL with userinfo stripped — nothing else may change.

## Do

Write the two frozen cases, joining the existing idioms
(rawHeaderLineServer and the TestFetchControlByteLocationRefused
table in internal/read/fetch_test.go; runCLI/decodeReadArray and the
TestReadStripsUserinfoFromPayload shape in
internal/cli/read_test.go). Measure each through the real pipeline;
both must be red today for their intended reason. Report each
case's measured status in your log.

1. fetch_test.go — a `{"tab-name-del", "Location\t: …\x7f/x", raw
   line}` row in the control-byte table: `redirect_blocked`, message
   names the referring URL, no raw echo (red today: unreachable).
2. cli/read_test.go — a credentialed named URL with a non-ASCII
   path (e.g. `http://user:pw@<loopback>/Café-Menu`, served under
   `--allow-private`): the payload's `url` equals the named URL with
   exactly `user:pw@` removed and everything else verbatim —
   `…/Café-Menu`, not `…/Caf%C3%A9-Menu` — and no credential on
   stdout or stderr (red today: percent-encoded path).

Do not touch any source file or any existing row; tests only.

## Read

- work/0262-guard-creds-fix-review.reviewer/log.md - the findings
- internal/read/fetch_test.go - the table and rawHeaderLineServer
- internal/cli/read_test.go - TestReadStripsUserinfoFromPayload,
  TestReadPayloadURLNameVerbatim
- internal/read/fetch.go - isMalformedLocationLine, StripUserinfo

## Done when

- both cases written and measured, each red today for its intended
  reason
- `go build ./... && go vet ./... && gofmt -l .` clean (the suite
  runs red only for the two intended cases)
- your log records each case's measured status

## Stop if

- a fixture cannot be produced through the real pipeline, or the
  measured facts contradict a case's assumption (report the
  measurement)
