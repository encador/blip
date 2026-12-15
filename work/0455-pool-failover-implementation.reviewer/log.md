---
status: done
---
## State
Range: a79bd1412a7ad41d21689b1806fe393f3ae65d53..cbdbd78714a4335d9d5fe56484c9f5960bee1e10
Blocked: -
## Work
- read: work/0455-pool-failover-implementation.reviewer/job.md, /tmp/pi-reviewer-0455-msdat7ic/diff.patch, internal/egress/site.go, internal/proxyconfig/config.go, internal/read/fetch.go, internal/search/search.go, internal/egress/egress.go, internal/search/search_test.go, internal/read/fetch_test.go, internal/cli/read_test.go
- read: /usr/lib/golang/src/net/http/clientconn.go, /usr/lib/golang/src/net/http/transport.go, /usr/lib/golang/src/net/http/request.go, /usr/lib/golang/src/net/http/http2.go, /usr/lib/golang/src/net/http/internal/http2/transport.go, /usr/lib/golang/src/net/http/internal/httpcommon/httpcommon.go, /usr/lib/golang/src/crypto/tls/handshake_client.go (stdlib framing, gzip, status, authority equivalence)
- limitation: none
## Findings
- internal/read/fetch.go:310 - the pool's NewClientConn address uses raw u.Hostname() instead of net/http canonicalAddr's IDNA form, so an IDN/Unicode target is resolved and sent as SNI in raw UTF-8; the local SOCKS resolver returns ErrTargetDNS and the pool call ends unreachable without rotating, while direct and single-proxy reads of the same URL succeed (egress.SiteRule deliberately normalizes IDN hosts).
## Uncovered
- material: two-endpoint pool over HTTP/2 where the first origin serves Content-Encoding: gzip with a declared content-length four bytes longer than the bytes it streams before END_STREAM; Fetch/doRoute -> one GET per endpoint, rotations=1 and the alternate's decoded body; the twin with declared == bytes must be terminal with zero alternate GETs. Frozen gzip fixtures are h1-only, so lost or falsely acquired framed-error provenance on h2 escapes.
- material: two-endpoint pool whose first origin writes a raw 302 header line with a DEL or tab in the Location name; Fetch -> redirect_blocked naming the referring URL, no raw header echoed, zero contacts on the alternate. Frozen control-byte fixtures use direct fetchers (no alternate), so the new raw (non-*url.Error) isBadLocationError branch is untested; a miss becomes unreachable plus an unwanted rotation.
- material: pool where URL 1 recovers through a rotation (503 then good), URL 2 on the now-last endpoint answers a complete framed gzip stream missing its four-byte trailer, URL 3 answers a good page; expect URL 2 unreachable with 0 rotations and exactly one GET (no same-endpoint replay), URL 3 still on the winner. Exercises the post-advance hasAlternate=false path's transparent gzip and terminal classification; frozen body-failure tests run only before an advance.
- material: pool whose first endpoint answers 503 with a large announced Content-Length but never sends body bytes nor closes; Fetch/doRoute -> prompt status rotation, exactly one GET on the alternate, no body buffering or hang. Frozen status-precedence fixtures send a complete short garbage gzip body, not a stalled one.
- material: two-endpoint pool with an IDN target (https://café.example/x) whose punycode name alone resolves; Fetch -> the page via the first endpoint with a punycode numeric SOCKS CONNECT and TLS SNI, and direct/single-proxy reads of the same URL succeed. Frozen pool fixtures use ASCII/IP hosts only, so losing net/http's canonicalAddr IDNA normalization (the finding above) escapes.
