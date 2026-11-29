---
status: done
---
## State
Base: 6e33e43398347c3d6a6af3dd8893753bab128009
Done: TestFetchControlByteLocationRefused carries the three new rows, each
measured through the real pipeline. `space-name-del` and `lower-space-nul` are
red today for the intended reason (`unreachable`, want `redirect_blocked`);
`other-header-del` is green today as the discriminator (`unreachable`, message
`fetching <referring URL>: the request failed`). `go build ./...`,
`go vet ./...` and `gofmt -l .` are clean. `go test ./... -count=1` is red only
for the two intended rows and the still-red round-1 pin
`internal/cli TestReadPayloadURLNameVerbatim`; every other package passes.
Blocked: -
## Work
- read: work/0260-guard-creds-nocanon-pins.drafter/job.md
- read: work/0260-guard-creds-nocanon-pins.drafter/log.md
- read: work/0259-guard-creds-pins.drafter/log.md
- read: internal/read/fetch_test.go (full)
- read: internal/read/fetch.go (full; isBadLocationError and the Fetch
  error branches)
- read: /tmp/0259/probe4.go (the runner's raw-line shapes)
- changed: internal/read/fetch_test.go - added `rawHeaderLineServer`, a
  sibling of `controlByteLocationServer` that writes the whole header line
  verbatim (the existing helper only takes a Location value and writes
  `Location: %s`, so it cannot produce the noCanon `Location :` / `X-Where:`
  lines); extended the table with `rawLine` (verbatim line; empty = use the
  location helpers) and `wantCode` (empty = `redirect_blocked`, the existing
  rows' expectation) and added the three rows; the subtest picks the raw-line
  server when `rawLine` is set, compares against the row's `wantCode`, and for
  the `unreachable` row additionally pins the measured transport-shape message
  (`the request failed`). The four existing assertion calls are unchanged and
  apply to every row, so the new rows also pin: referring URL named, and no
  raw control byte / `attacker.invalid` echo in Target or Message.
  Note, declared: the six existing rows gained two trailing zero values
  (`"", ""`) because Go unkeyed struct literals must fill every field. Their
  fixtures, expectations and assertions are byte-for-byte unchanged and they
  still measure exactly as before (all `redirect_blocked`, same message).
- ran: `go test ./internal/read/ -run TestFetchControlByteLocationRefused -v
  -count=1` (baseline, before the change) -> 6/6 existing subtests PASS.
- ran: the same with a temporary `t.Logf` recording each row's measured
  code/target/message (removed before done; gofmt clean) ->
  - `space-name-del` (`Location : http://attacker.invalid\x7f/x`, whole raw
    line): `code="unreachable" target="" message="fetching
    http://127.0.0.1:33707/a: the request failed"` -> RED today, intended
    (want `redirect_blocked`): the space before the colon keeps the name as
    written, so `malformed MIME header line: "Location : …"` misses the
    classifier's `"Location: ` prefix.
  - `lower-space-nul` (`location : http://attacker.invalid\x00/x`): the same
    shape, `code="unreachable"`, same message -> RED today, intended.
  - `other-header-del` (`X-Where: http://attacker.invalid\x7f/x`, whole raw
    line): `code="unreachable" target="" message="fetching
    http://127.0.0.1:38343/a: the request failed"` -> GREEN today,
    discriminator holds: no Location exists to refuse, the honest class is
    `unreachable` and the message names the referring URL with the transport
    shape.
  - the six existing rows still measure `code="redirect_blocked"
    target="" message="refusing redirect from http://127.0.0.1:PORT/a: the
    redirect target is not usable"`.
- ran: `go test ./internal/read/ -run TestFetchControlByteLocationRefused
  -count=1` (final, no log line) -> 7/9 PASS, FAIL only
  `space-name-del` and `lower-space-nul` (`code "unreachable", want
  "redirect_blocked"`); `other-header-del` PASS.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> build OK, vet clean,
  gofmt no hits.
- ran: `go test ./... -count=1` -> FAIL only
  `internal/read TestFetchControlByteLocationRefused` (the two intended rows)
  and `internal/cli TestReadPayloadURLNameVerbatim` (round-1 pin, still red:
  `url http://127.0.0.1:PORT/Caf%C3%A9-Menu, want the named URL verbatim
  "http://127.0.0.1:PORT/Café-Menu"`); every other package passes.
