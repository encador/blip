---
agent: reviewer
files: []
---

## Why

Review native search exchange with the shared guarded transport, preserving read's existing pooled behavior. Search origin is fixed HTTPS Lite:443; native NewClientConn + one ClientConn.RoundTrip is required to exclude HTTP/2 transport retries and redirect processing. A winning explicitly validated SOCKS5 or SOCKS5H URL contributes only the proxy address; local DNS and pre-connect non-public address refusal remain mandatory; SOCKS must receive only a checked numeric origin on 443, with original HTTP Host/TLS SNI and verified cert. Proxy endpoints may be private. One selected endpoint, no retry even after refused SOCKS CONNECT across usable DNS addresses, no direct fallback, 1 s connect/DNS/negotiation and 30 s total; cancellation closes the handshake. Search errors disclose no endpoint, path, query or raw Location/body. Read's original address iteration at a *single* selected proxy, pooled dial context wrapper, redirect policy and metadata stay unchanged.

Measured artifact in private net/mount namespace: fixed Lite hostname on local TEST-NET, H2 and normal cert verification, synthetic private SOCKS on loopback. Proxied organic and one selected pool member for recognized emptiness; exact Host/SNI/header profile and numeric target; 200 challenge and 4 status-only redirects (including different port/host and malformed Location) did not follow; direct and SOCKS each refused private host resolution before either TCP connection or SOCKS, and refused trusted wrong name and untrusted CA before HTTP. Refused proxy TCP, refused SOCKS with two resolved addresses and two pool choices (one proxy connection/CONNECT in total), timed and canceled SOCKS greeting (1.012 s and 0.012 s, sockets closed), and a tunneled H2 REFUSED_STREAM (one CONNECT, stream and TLS connection) all exited 4 without leaks or fallback. Read TLS same-origin redirect and Referer, metadata for both routes, gate/race tests green. Shared input resolution and CLI error/stream mapping were a separate review slice.

## Do

Review `32530ec406a452f1660615f588e4a1fa7374897b..fe3e3174c6c37ddc7acd83d8266aa3d45edb4983` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0441-6c4wcbxw/diff.patch` - patch
- `internal/egress/site.go` - source at review head
- `internal/search/search.go` - source at review head
- `internal/search/search_test.go` - frozen test at review head
- `internal/cli/read_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
