---
agent: drafter
files:
  - internal/egress/egress_test.go
  - internal/read/fetch_test.go
  - internal/cli/read_test.go
---

## Why

Review 0258 of the task-5 implementation found two behaviour defects
the frozen cases missed, plus boundary rows of the refused-set masks
worth pinning. The runner triaged them: the case-insensitive
`location:` row and the payload re-escaping row are fixes to make;
the control-byte family and the set's edges are the same rules'
representatives, now pinned explicitly. (The reviewer's basic-auth
finding is discarded: DECISIONS 2026-11-28 pins "credentials in a
named URL never leave the machine", so stripping userinfo before the
request is the contract's intent, not a regression.)

Runner-measured raw shapes you can rely on (measured 2026-11-29
through a raw-socket 302 against net/http):

- `Location: http://attacker.invalid\x01/x` and
  `location: http://attacker.invalid\x7f/x` → both
  `net/http: HTTP/1.x transport connection broken: malformed MIME
  header line: "…"` — the lowercase name makes today's
  `"Location: ` match miss, so the DEL row is red today; the 0x01
  row is red today for the same reason.
- `location: ht\ttp://a.invalid/x` → the parse-error shape (Go's
  Header.Get canonicalizes, so the tab row is case-insensitive
  already) → redirect_blocked today.
- `Location: http://ok.invalid/fine` → no error: the raw server is
  usable as a fixture.

## Do

Write the frozen cases below into the three test files, joining the
0256 idioms (controlByteLocationServer and the
TestFetchControlByteLocationRefused table in
internal/read/fetch_test.go; the
TestSiteClientRefusesPinnedNonPublicSet table in
internal/egress/egress_test.go; runCLI/decodeReadArray in
internal/cli/read_test.go). Measure every fixture through the real
pipeline first; pin what the pipeline produces. Every new case must
fail today for its intended reason except the green-today guards
noted. Report each case's measured status in your log.

Cases:

1. fetch_test.go — control-byte table gains two rows (same
   controlByteLocationServer fixture):
   - `{"ctrl-0x01", "http://attacker.invalid\x01/x"}` →
     redirect_blocked (red today: unreachable);
   - `{"lowercase-del", lowercase variant}` — the raw server writes
     `location: http://attacker.invalid\x7f/x` — redirect_blocked
     (red today: the classifier's header-name match is
     case-sensitive). The fixture may need a variant of
     controlByteLocationServer that writes the whole header line, or
     a second helper; your call, keep it in fetch_test.go.
2. fetch_test.go — the same tab row against a lowercase
   `location:` header line → redirect_blocked (green today: the
   parse-error shape is matched before any case sensitivity matters).
   Green-today guard.
3. egress_test.go — refused-set edges, exact masks: 100.64.0.1 and
   100.127.255.255 refused; **100.128.0.1 dialled** (not
   errors.Is ErrPrivate — first address outside CGNAT /10);
   198.18.0.1 and 198.19.255.255 refused; **198.20.0.1 dialled**
   (first address outside benchmarking /15); 240.0.0.1 and
   255.255.255.255 refused. The dialled edges use a short context
   like TestSiteClientDoesNotRefuseGlobalUnicast. Refused rows are
   green today (the set is in place); the dialled edges are
   green-today guards against over-refusal.
4. egress_test.go — IPv4-mapped CGNAT: `[::ffff:100.100.100.200]`
   without allowPrivate → errors.Is ErrPrivate; the plain form is
   already pinned, this row pins unmap-then-CGNAT composition
   (green today).
5. cli/read_test.go — the payload `url` is the named URL verbatim
   when it carries no userinfo: a page whose path contains non-ASCII
   (e.g. /Café-Menu, served by a loopback server under
   `--allow-private`) → the payload's `url` equals the named URL
   exactly as written (no percent re-encoding, no other rewriting).
   Red today: StripUserinfo re-renders through url.String(), so
   `/Café-Menu` reaches the payload as `/Caf%C3%A9-Menu`.

Existing pins stay green, no edits to them. Do not touch any source
file; tests only.

## Read

- work/0258-guard-creds-review.reviewer/log.md - the findings triaged
- work/0255-guard-creds.runner/job.md - the runner job
- internal/read/fetch_test.go - controlByteLocationServer and the
  table to extend
- internal/egress/egress_test.go - the refused-set table to extend
- internal/cli/read_test.go - readPage/runCLI idioms
- internal/read/fetch.go - StripUserinfo, isBadLocationError today

## Done when

- the three test files carry the frozen cases, each fixture measured
  through the real pipeline
- every new case red today for its intended reason except the
  green-today guards (cases 2, 3's refused rows and dialled-edge
  guards, 4)
- `go build ./... && go vet ./... && gofmt -l .` clean (the suite
  runs red by design; only the intended cases may fail)
- your log records each case's measured status

## Stop if

- a fixture cannot be produced through the real pipeline, or the
  measured facts contradict a case's assumption (report the
  measurement)
