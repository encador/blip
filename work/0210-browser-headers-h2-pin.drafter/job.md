---
agent: drafter
files:
  - internal/read/fetch_test.go
---

## Why

The reviewer of work/0209 (patch 7a20a54..602aea9) found no defects but
one in-scope uncovered case with real content: the read transport's new
`ForceAttemptHTTP2` (internal/egress/site.go) is not exercised by any
test — every read pin runs over plain httptest HTTP/1.1, so the
contract's "on a transport with HTTP/2" (DESIGN §7, task 5) is unproven.
The other four uncovered cases the reviewer composed are pure
compositions of already-pinned, patch-untouched rules and are discarded
(recorded in the runner log).

## Do

Add one test to internal/read/fetch_test.go, in the file's idioms:

`TestFetchNegotiatesHTTP2`: an httptest server started with
`httptest.NewUnstartedServer`, `EnableHTTP2 = true` and `StartTLS()`
(negotiates h2 over TLS), fetched via
`read.NewFetcherWithTLSRoot(x509 pool, true, url)` — the existing
TLS-root seam; the file already has the idiom for building the pool
from the server's certificate (find and reuse it; the package imports
crypto/x509 already).

Assert, measured through the real pipeline before pinning:

- the fetch succeeds (200, body as served);
- the server observed `r.ProtoMajor == 2` (the read wire negotiated
  HTTP/2 — this is the ForceAttemptHTTP2 effect; without it the custom
  dialer keeps the transport on HTTP/1.1);
- the request carries the pinned browser set — reuse the file's
  existing header-assertion helper so the pinned set is asserted over
  h2 exactly as over h1.

Measure first: run the case against the current tree (patch applied) —
it must be green; then confirm it is a live pin by observing the
failure mode if you temporarily remove ForceAttemptHTTP2 in a scratch
copy only (never commit that). If the case cannot be made to negotiate
h2 through the real seams (e.g. the guard or the TLS-root seam blocks
it), stop and report the evidence instead of pinning something weaker.

Freeze: the whole suite green including the new test, project gate
green (`go build ./... && go vet ./... && gofmt -l . && go test
./... -count=1`). Commit with subject
`0210 browser-headers-h2-pin: <what>` and body
`Log: work/0210-browser-headers-h2-pin.drafter/log.md`. Only
internal/read/fetch_test.go plus your job/log may change.

## Read

- work/0209-browser-headers.reviewer/log.md — the uncovered case
- internal/read/fetch_test.go — the idioms (TLS-root seam, header
  assertion helper)
- internal/egress/site.go — newSiteClient's ForceAttemptHTTP2

## Done when

- the h2 pin is measured, green, and committed; everything else green

## Stop if

- the case cannot be produced through the public seams, or measuring
  shows ForceAttemptHTTP2 has no observable effect on the read wire
