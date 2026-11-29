---
status: done
---
## State
Base: 6a127fe1d40bf73f11f09d7f40113e7ec7cb88cd
Done: All frozen cases are written into the three test files and every
fixture measured through the real pipeline. `go build ./...`, `go vet ./...`
and `gofmt -l .` are clean; `go test ./... -count=1` is red only for the
intended case 5 (`TestReadPayloadURLNameVerbatim`). Cases 2, 3 (refused rows
and dialled edges) and 4 are green today as the job says; case 5 is red for
its intended reason. Case 1's two rows are the block below: they are green
today, not red, and no fixture prescribed by the case can change that.
Blocked: Case 1's `ctrl-0x01` and `lowercase-del` rows (a) are green today
and (b) are not among the job's green-today guards. Measured through
`Fetcher.Fetch` (temporary `t.Logf`, removed after measuring):
  - ctrl-0x01 (capital `Location:`, byte 0x01): PASS today —
    `code="redirect_blocked" message="refusing redirect from
    http://127.0.0.1:PORT/a: the redirect target is not usable"`
    `target=""`; the job expects red-today `unreachable`.
  - lowercase-del (`location: http://attacker.invalid\x7f/x`): PASS today —
    the same `redirect_blocked`, message and empty target; the job expects
    red-today `unreachable` because the classifier's header-name match is
    case-sensitive.
Evidence for why no prescribed fixture can make them red: on this toolchain
(go1.27.3, the module's `go 1.27.3`) `net/textproto.readMIMEHeader`
canonicalises the header name in place (`canonicalMIMEHeaderKey` on a
sub-slice of the same line buffer, `/usr/lib/golang/src/net/textproto/
reader.go:561-569`) before `%q`-quoting the rejected line. A lowercase wire
name therefore still surfaces as `"Location: …"`, so
`isBadLocationError`'s case-sensitive `"Location: ` prefix matches.
Measured with `/tmp/0259/probe2.go` through a raw-socket 302 against
net/http:
  - `Location: http://attacker.invalid\x01/x` →
    `net/http: HTTP/1.x transport connection broken: malformed MIME header
    line: "Location: http://attacker.invalid\x01/x"` — prefix-match true.
  - `location: http://attacker.invalid\x7f/x` →
    `… malformed MIME header line: "Location:
    http://attacker.invalid\x7f/x"` — prefix-match true (name canonicalised).
  - `location: http://attacker.invalid\t/x` →
    `failed to parse Location header "…": … invalid control character in
    URL` — the parse-error shape (case 2, green today as stated).
Direct `textproto.ReadMIMEHeader` on a lowercase DEL line gives the same
canonicalised quote. So the review's case-sensitivity finding does not
reproduce on this Go version, and the rows cannot be "red today for
unreachable" for any fixture that keeps the case's header line and helper.
Question for the architect: keep the two rows as green-today guards (their
assertions already transcribe the case's outcome, `redirect_blocked`), or
re-scope the review finding / case 1 since the stdlib canonicalises the
name before blip's classifier sees the line?

## Work
- read: work/0259-guard-creds-pins.drafter/job.md
- read: work/0259-guard-creds-pins.drafter/log.md
- read: work/0258-guard-creds-review.reviewer/log.md
- read: work/0255-guard-creds.runner/job.md
- read: internal/read/fetch_test.go (full)
- read: internal/read/fetch.go (full)
- read: internal/egress/egress_test.go (full)
- read: internal/egress/site.go (full)
- read: internal/cli/read_test.go (head, tail and the payload/url idioms)
- read: internal/cli/read.go (runRead and the strip-before-fetch path)
- read: /usr/lib/golang/src/net/textproto/reader.go (readMIMEHeader,
  canonicalMIMEHeaderKey)
- read: /home/pi.guest/.pi/agent/skills/jobs/SKILL.md (log conventions)
- changed: internal/read/fetch_test.go - added lowercaseControlByteLocationServer
  (same raw 302, `location:` header name) and three rows to
  TestFetchControlByteLocationRefused: `ctrl-0x01`, `lowercase-del`,
  `lowercase-tab`; table gains per-row lowercase/rowByte fields whose zero
  values leave the existing rows' assertions unchanged, and the echo check
  covers each new row's own byte.
- changed: internal/egress/egress_test.go - added
  TestSiteClientRefusesPinnedSetEdges (100.64.0.1, 100.127.255.255,
  198.18.0.1, 198.19.255.255, 240.0.0.1, 255.255.255.255 refused, each
  wrapping ErrPrivate), TestSiteClientRefusesIPv4MappedCGNAT
  (`::ffff:100.100.100.200` → ErrPrivate), and
  TestSiteClientDoesNotRefusePinnedSetOutsideEdges (100.128.0.1, 198.20.0.1
  dialled with a short context, error not ErrPrivate).
- changed: internal/cli/read_test.go - added TestReadPayloadURLNameVerbatim:
  a loopback page named with `/Café-Menu`, read under `--allow-private`,
  asserts the payload's `url` equals the named URL exactly as written.
- ran: `/tmp/0259/probe.go` (raw 302 with capital/lowercase header names) ->
  capital and lowercase control-byte lines both yield the malformed-MIME-line
  text with the canonical `Location:` name; tab yields the
  `failed to parse Location header` shape.
- ran: `/tmp/0259/tp/main.go` (textproto.ReadMIMEHeader directly) ->
  lowercase DEL/NUL lines are quoted as `"Location: …"` (name canonicalised).
- ran: `/tmp/0259/u/main.go` (url.Parse/String round-trip) ->
  `/Café-Menu` renders as `/Caf%C3%A9-Menu`, and a pre-encoded
  `/Caf%C3%A9-Menu` is stable.
- ran: `/tmp/0259/probe2.go` -> prints the three transport messages above and
  the classifier prefix verdict (true, true, false).
- ran: `go test ./internal/read/ -run TestFetchControlByteLocationRefused -v -count=1`
  -> tab, del, nul, ctrl-0x01, lowercase-del, lowercase-tab all PASS today;
  a temporary t.Logf recorded each code as `redirect_blocked` with the
  referring-URL message and empty Target (line removed afterwards, gofmt
  clean).
- ran: `go test ./internal/egress/ -run
  'TestSiteClientRefusesPinnedSetEdges|TestSiteClientDoesNotRefusePinnedSetOutsideEdges|TestSiteClientRefusesIPv4MappedCGNAT'
  -v -count=1` -> 9/9 subtests PASS; the two dialled edges fail as transport
  errors after 0.20s / 0.21s, never ErrPrivate.
- ran: `go test ./internal/cli/ -run TestReadPayloadURLNameVerbatim -v -count=1`
  -> FAIL for the intended reason:
  `url http://127.0.0.1:PORT/Caf%C3%A9-Menu, want the named URL verbatim
  "http://127.0.0.1:PORT/Café-Menu"`.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> build OK, vet clean,
  gofmt no hits.
- ran: `go test ./... -count=1` -> only
  `internal/cli TestReadPayloadURLNameVerbatim` fails (case 5); every other
  package passes.
