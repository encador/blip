---
status: done
---
## State
Range: 32530ec406a452f1660615f588e4a1fa7374897b..fe3e3174c6c37ddc7acd83d8266aa3d45edb4983
Blocked: -
## Work
- read: work/0441-lite-socks-transport-review.reviewer/job.md
- read: /tmp/pi-reviewer-0441-6c4wcbxw/diff.patch
- read: internal/egress/site.go
- read: internal/search/search.go
- read: internal/search/search_test.go
- read: internal/cli/read_test.go
- read: go.mod
- read: /usr/lib/golang/src/net/http/transport.go
- read: /usr/lib/golang/src/net/http/clientconn.go
- read: /usr/lib/golang/src/net/http/http2.go
- read: /usr/lib/golang/src/net/http/internal/http2/transport.go
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.63.0/proxy/socks5.go
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.63.0/internal/socks/socks.go
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.63.0/internal/socks/client.go
- limitation: internal/search/search.go `Do` hunk - the caller that validates the winning SOCKS5/SOCKS5H URL and passes `endpoint` is outside the read list (shared input resolution was a separate slice), so the parse/`u.Host` path is judged against the job's settled rule that the input is already validated, not against caller code.
## Findings
- none
## Uncovered
- material: `Do(ctx, "Go net/http", "socks5h://127.0.0.1:PORT")` with the fixed Lite hostname mapped to a local TEST-NET address and a synthetic SOCKS tunneling to a local H2 origin certified for lite.duckduckgo.com -> one CONNECT with only a checked numeric ip:443, one request with Host/SNI lite.duckduckgo.com and the pinned header profile, organic `Envelope`, zero direct dials. search_test.go only calls `do` with direct transports, so ignoring `endpoint` (direct fallback) or altering Host/SNI/numeric target escapes the named tests.
- material: `Do` with a validated endpoint from a two-member pool where Lite resolves to two usable addresses and the proxy refuses the first CONNECT -> exactly one proxy TCP accept and one CONNECT, `KindUnreachable`, no second address/endpoint and no direct fallback. Protects `singleAttempt` on the new conn transport, which neither named test file exercises.
- material: `Do` with a validated endpoint and Lite resolving only to a loopback/private address -> `KindUnreachable` with zero proxy accepts, zero SOCKS CONNECTs and zero origin hits, error text disclosing neither endpoint nor IP. Protects the mandatory pre-connect guard on the `allowPrivate=false` conn transport; search_test.go only refuses out-of-origin URLs before dial.
- material: `Do` with a validated endpoint whose proxy stalls the SOCKS greeting, cancelling `ctx` once the greeting starts -> prompt `KindUnreachable`, proxy observes the handshake socket closed, no direct fallback. Protects the unwrapped NewClientConn context path (verified in net/http/clientconn.go and x/net/internal/socks/client.go); read_test.go's cancellation test covers only the `socksTransport` wrapper.
- material: read with `--proxy <one endpoint>` and `--allow-private` for a hostname resolving to two usable addresses where the first SOCKS CONNECT is refused -> read still iterates to the second address at the same endpoint and succeeds. Protects the changed `if err == nil || d.singleAttempt` condition keeping `singleAttempt=false` for the pooled read transport; read_test.go pins no-fallback and one chosen pool member, not address iteration.
