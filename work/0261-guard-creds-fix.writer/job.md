---
agent: writer
files:
  - internal/read/fetch.go
  - internal/cli/read.go
---

## Why

Round 2 of architect 0221 task 5 (runner 0255), from review 0258's
triage: three frozen pins are red for their intended reasons, plus
one cosmetic help-text defect.

## Do

Make the frozen cases green, changing only the two files above.

1. internal/read/fetch.go — `isBadLocationError`'s MIME-shape match
   must not depend on the header name's case or canonical form.
   Measured shapes (raw-socket 302 against net/http, 2026-11-29):
   `net/textproto` canonicalizes a valid header name in place before
   quoting the malformed line, so plain lowercase `location:` already
   surfaces as `"Location: …"` — but a space before the colon (the
   noCanon path) leaves the name as written. Today's
   `malformed MIME header line: "Location: ` prefix misses
   `"Location : http://attacker.invalid\x7f/x"` and
   `"location : http://attacker.invalid\x00/x"`, so both rows are
   `unreachable` and must become `redirect_blocked` via the existing
   `badLocationRefusal`. The match may key on the MIME-error prefix
   and then compare the quoted line's header name case-insensitively
   up to its colon, tolerating spaces before the colon; the
   discriminator row `X-Where: …\x7f` must stay `unreachable` (a
   malformed non-Location header breaks the response — there is no
   Location to refuse), so never match on anything but the name
   `location` modulo case and spacing.
2. internal/read/fetch.go — `StripUserinfo` must return the named
   URL verbatim when it carries no userinfo: today it re-renders
   through `url.String()`, so a non-ASCII path reaches the payload
   percent-encoded (`/Café-Menu` → `/Caf%C3%A9-Menu`,
   TestReadPayloadURLNameVerbatim). Strip only when `u.User != nil`;
   unparseable input already returns raw unchanged. When userinfo is
   present, the stripped re-render stays as it is.
3. internal/cli/read.go — the `--allow-private` help text names
   "(loopback, private, link-local, CGNAT, benchmarking, multicast)"
   and omits 240/4 with broadcast, 192.0.0.0/24, 192.88.99.0/24 and
   unspecified, and cites an internal DESIGN section to a user. Make
   it self-contained and truthful for the whole set, e.g. "permit
   loopback, private, link-local and other non-public targets
   (shared-address, benchmarking, reserved and multicast ranges)".
   Keep it one line in both the usage block and the flag help.

The acceptance gate, run exactly as written, must be green end to
end:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

Run it before you report done; your log records the run. Do not
modify any test file; if a frozen case's expectation seems wrong,
stop and report it (never relax a case).

## Read

- work/0260-guard-creds-nocanon-pins.drafter/log.md - the failing
  rows' measured shapes
- work/0258-guard-creds-review.reviewer/log.md - the findings behind
  this round
- internal/read/fetch_test.go - the frozen table (read-only)
- internal/read/fetch.go - isBadLocationError, StripUserinfo today
- internal/cli/read.go - the help text
- DESIGN.md §7 credentials, §11.3 refused set

## Done when

- the acceptance gate above is green, every frozen case with it
- the only changed files are the two named above plus your log
- your log records the gate run

## Stop if

- a frozen case cannot be made green without touching a file outside
  the scope, or a case's expectation contradicts the contract (report
  the measurement, do not relax the case)
