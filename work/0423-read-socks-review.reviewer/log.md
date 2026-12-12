---
status: done
---
## State
Range: e558918bc8c6fa385fb2073b0d8e44a1c22abcb3..5773c2ffbe29b4202ce4291f0e9b07cb2e25006d
Blocked: -
## Work
- read: /tmp/pi-reviewer-0423-rlpksrpq/diff.patch
- read: internal/cli/help.go
- read: internal/cli/read.go
- read: internal/egress/site.go
- read: internal/read/fetch.go
- read: internal/read/model.go
- read: internal/cli/cli_test.go
- read: internal/cli/read_test.go
- read: internal/read/fetch_test.go
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.63.0/proxy/proxy.go
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.63.0/proxy/socks5.go
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.63.0/internal/socks/socks.go
- read: /home/pi.guest/go/pkg/mod/golang.org/x/net@v0.63.0/internal/socks/client.go
- limitation: internal/cli/read.go proxy Select/Endpoints/draw hunk (the `len(endpoints) != 0` guard) - internal/proxyconfig source is not in the read list, so whether a zero-endpoint pool returns an error or an empty list (which would silently select direct egress) cannot be judged.
## Findings
- none
## Uncovered
- material: pool file whose lines are all blank/whitespace, `--proxies FILE --allow-private` against the loopback origin; run `read`; expect exit 2 `invalid_flag`, empty stdout and no origin hit, never a direct success without `proxy_url`. Tests cover a blank flag value and a missing file, not an empty pool; an empty-list fall-through would break the no-direct-fallback rule.
- material: cancel the parent context while a stalled SOCKS handshake is on the HTTPS/HTTP2 dial path (`https` loopback origin, `--proxy`, `--allow-private`, trusted roots); expect the handshake connection closed within ~2s and exit 4 `unreachable`. `TestReadProxyCancellationClosesHandshake` uses only `http` (HTTP/1.1 dial); dropping the stored request context on net/http's h2 dial path would escape it and let explicit SOCKS work outlive the chain.
- material: pool of 3+ working endpoints drawn over many invocations against the loopback origin; expect `proxy_url` to vary over all entries and each invocation's sole CONNECT recipient to equal its reported endpoint. Existing tests accept one of two endpoints being chosen once, so an always-first or otherwise non-uniform draw escapes and breaks uniform selection.
- optional: IPv6 literal target `http://[::1]:port` with `--allow-private` and `--proxy`; expect a numeric IPv6 CONNECT (AddrTypeIPv6) recorded as `[::1]:port`, no domain-type CONNECT, and one document carrying `proxy_url`; pins numeric local resolution for IPv6 destinations.
- optional: `read -` with a two-URL stdin list and `--proxy`; expect both entries share the reported `proxy_url` and a single endpoint receives both numeric CONNECTs, pinning one draw per invocation for stdin-derived targets too.
