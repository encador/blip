---
status: done
---
## State
Range: 0b2b89af50174cff32fe68a27e58765bfbc3b3ca..16c0aab9d35a9def278f7b2c79caff001047bc3f
Blocked: -
## Work
- read: work/0453-pool-failover-test-freeze.reviewer/job.md; /tmp/pi-reviewer-0453-be1_4scc/diff.patch; internal/cli/read_test.go; internal/egress/egress_test.go; internal/egress/egress.go; internal/search/search_test.go; internal/search/search.go; internal/read/fetch_test.go; internal/read/fetch.go; internal/proxyconfig/config.go; work/0453-pool-failover-test-freeze.reviewer/log.md
## Findings
- none
## Uncovered
- material: three-endpoint read pool where GET /x first serves truncated gzip with Content-Length 4 greater (rotates), the alternate serves the same truncated gzip with matching Content-Length, and a third endpoint is healthy -> Fetch must stop with unreachable/"the response body could not be read", ProxyURL the alternate, Rotations 1, third listener zero accepts; the two-endpoint gzip group cannot see a decoder-only error being misclassified to rotate again after a rotation.
- material: search doRoute with routeAttemptServer(..., true, testGzipReply(truncated, len(truncated))) on HTTP/2 plus an organic H2 alternate -> invalid_response with the body-read reason, first endpoint 1 GET, alternate 0, no envelope; the new gzip group is H1-only, so a fix that separates wire from decoder errors only on the H1/ClientConn body path can keep rotating on H2's truncated-trailer unexpected EOF.
- material: read over TLS/ALPN h2 with the truncated-gzip decoder-only body (expect unreachable, no rotation, alternate untouched) and with the 4-byte wire shortfall (expect exactly one rotation and the alternate payload, Accept-Encoding gzip on both GETs); the H2 fixture only exercises a pre-header RST_STREAM, so an H1-specific body-classification fix escapes the read H2 compression contract.
- material: a single-endpoint HTTP/2 origin that sends REFUSED_STREAM before headers and traps a replay with a successful body -> Fetch returns unreachable with exactly 1 request stream and 0 rotations, never the trapped body; the H2 test always supplies a healthy alternate, so surfacing the pre-header error only when an alternate exists would replay on exhaustion.
- optional: CLI pool with the padded IPv4 line, its mapped alias, and one genuinely distinct third endpoint, plus a URL whose first attempt fails -> exactly one rotation to the third endpoint, winner's trimmed spelling in proxy_url, and one accept on the alias listener; composes dedup with rotation metadata instead of only all-rejecting pools.
