---
status: done
---
## State
Range: 24f69bb7172611c54e2e4d5eaddee2ec7b539e3b..c8daca6d412cf93b656387ee4e9eb7d69ca467b6
Blocked: -
## Work
- read: work/0433-lite-search-review.reviewer/job.md
- read: /tmp/pi-reviewer-0433-gjviy0cc/diff.patch
- read: internal/search/search.go
- read: internal/search/lite.go
- read: internal/search/sanitise.go
- read: internal/search/search_test.go
- read: internal/search/testdata/lite-empty.html
- read: internal/search/testdata/lite-organic.html
- read: internal/search/testdata/lite-challenge.html
- read: /usr/lib/golang/src/net/http/clientconn.go
- limitation: internal/search/search.go newDirectTransport/openOrigin hunks - the egress.NewDirectTransport and egress.NewBrowserRequest sources are outside the read list, so the 1 s connect/DNS budget, the meaning of the (false, nil) arguments and the host/port address-check callback cannot be checked directly; local pins cover Chrome headers, no ambient proxy, TLS verification and HTTP/2, and the job's measured facts cover the built artifact. ClientConn.RoundTrip's no-retry/no-redirect and caller-must-close semantics were verified in the Go standard library source above.
## Findings
- none
## Uncovered
- material: 200 whose only organic row is a wrapper whose uddg decodes to an unusable destination (userinfo, relative, or >4096 runes), or to another /l/ wrapper; do() must drop it and return invalid_response, with no second unwrap and no result carrying a non-HTTP(S) URL. Currently only direct (unwrapped) invalid destinations are pinned, so a regression in post-unwrap validation or "unwrapped once" escapes.
- material: local TLS server closes the connection before headers while a dial/connection counter runs; do() must return unreachable after exactly one dial, with no second connection. "closed before headers" pins the kind but not the connection count, so a regression back to a pooled Transport.RoundTrip retry escapes the one-native-ClientConn.RoundTrip invariant.
- material: 200 with a hidden a.result-link row (inline display:none or hidden ancestor) alongside one visible usable row; do() must return only the visible row's result (and with only the hidden row plus a no-results message, invalid_response). Hidden content is ignored only in the empty-phrase pins, so a regression in visible() for organic candidates escapes.
- optional: uncompressed body of exactly 8 MiB + 1, and a valid organic page padded to exactly 8 MiB; the former must be too_large and the latter must still parse, pinning the raw/decoded cap boundary (only gzip-compressed overflow is pinned).
- optional: 3xx or too_large response where the server observes its connection closing after do() returns; expect the single connection closed with no idle/leaked conn, pinning the conn.Close()/resp.Body.Close() cleanup on early returns.
