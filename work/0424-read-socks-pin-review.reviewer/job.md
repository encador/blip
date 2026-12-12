---
agent: reviewer
files: []
---

## Why

Review only supplemental CLI pins: a whitespace-only selected pool fails exit 2 `invalid_flag` with redacted diagnostics and no loopback HTTP; an allowed IPv6 literal traverses SOCKS as a numeric IPv6 CONNECT; cancellation on HTTP and HTTPS closes an already-stalling SOCKS handshake in bounded time, with exit 4. HTTPS intentionally stalls before TLS, so no cert is needed for the cancellation case; the prior trusted/untrusted TLS+HTTP/2 tests remain intact. The focus tests pass under race detection; the HTTPS cancellation pin fails with an overlay removing the production request-context preservation. Uniform selection uses the standard library's `rand/v2.IntN` directly over the endpoint slice; no statistical distribution or successive-choice assertion is desired. No source behavior changed in this range.

## Do

Review `5773c2ffbe29b4202ce4291f0e9b07cb2e25006d..13b8f49fa64651f85423cb10096309d465cfd62a` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0424-6m4evs8d/diff.patch` - patch
- `internal/cli/read_test.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
