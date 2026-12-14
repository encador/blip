---
status: done
---
## State
Range: 79fb737b40f1ecee65d50fe9d3fbcd9c5d797b94..e0f9b84bd3351fd2b3570749fe202209359847ea
Blocked: -
## Work
- read: work/0447-pool-rotation-review.reviewer/job.md
- read: /tmp/pi-reviewer-0447-coj7voyq/diff.patch
- read: internal/proxyconfig/config.go
- read: internal/egress/site.go
- read: internal/egress/egress_test.go
- read: internal/search/search.go
- read: internal/search/search_test.go
- read: internal/read/fetch.go
- read: internal/read/fetch_test.go
- read: internal/cli/search.go
- read: internal/cli/search_test.go
- read: internal/cli/read.go
- read: internal/cli/read_test.go
- read: internal/cli/help.go
- read: /usr/lib/golang/src/compress/gzip/gunzip.go (stdlib shape consulted for the BodyInterrupted hunk)
## Findings
- internal/egress/site.go:102 - BodyInterrupted defaults to true for unidentified errors, so gzip.ErrChecksum (corrupt-but-complete gzip body, a decoding failure of the answer) rotates search and read through up to four alternates instead of staying terminal, breaking "body-read error rotates only when identified as a network interruption" and the no-rotation rule for malformed compression.
## Uncovered
- material: search CLI with --proxies [202 endpoint, Lite-fixture endpoint] and a query: expect exit 0, envelope proxy_url = winning spelling, proxy_rotations = 1, one request per endpoint; named tests use doRoute with injected transports and canceled-CLI selection, not search.Do's route-to-attempts composition, so a dropped alternate or wrong winning spelling escapes.
- material: read pool of 3 endpoints where the first returns 503 and the second returns a refused redirect: expect one advance (proxy_rotations 1), proxy_url = second spelling, redirect_blocked and no third contact; no named test composes an advance with a later local refusal inside one fetch.
- material: cancel (or expire the 30 s budget) after a rotation has started in a 3+ endpoint pool: expect no attempt after cancellation, the last attempt's classification, and rotations counting only completed advances; named cancellation/expiry tests stop on the first attempt only.
- optional: 200 gzip body with a bad CRC/size trailer (gzip.ErrChecksum) on the first endpoint with a healthy alternate: expect no rotation, zero requests at the alternate, and the unchanged invalid_response/unreachable classification.
- optional: read pool where the first URL rotates to the alternate and extraction then fails (no_match): expect the failure entry to carry proxy_rotations 1 and the winner's proxy_url, with no rotation for the extraction outcome.
