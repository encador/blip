---
status: done
---
## State
Range: b2e5c6c1a6c6acd8f7aaa040b0f79f81f5fa90c9..f2c65e4e43e727b73210357c2181576b0783790f
Blocked: -
## Work
- read: work/0527-read-dns-tls-correction.reviewer/job.md
- read: /tmp/pi-reviewer-0527-iqgu9wpq/diff.patch
- read: work/0527-read-dns-tls-correction.reviewer/log.md
- read: internal/read/fetch.go (full)
- read: internal/egress/site.go (full)
- read: internal/read/fetch_test.go (lines 1-1490, 1775-1815, 2200-2265; DNS and scheme-mismatch pins located by grep)
- limitation: fetch_test.go lines 1490-1775 and 1815-2200 and 2265-end not read; pinned-case coverage judged from the grep hits and the two DNS subtests and the scheme-mismatch table row only.
- limitation: http.ErrSchemeMismatch's Go-source origin not consulted; sentinel behaviour is taken from the frozen "scheme" pin (job states it is verified under fixture).
- limitation: runtime behaviour not run (no shell); candidate smoke is outside this review.
## Findings
- none
## Uncovered
- optional: plain-HTTP reply to a TLS ClientHello through a two-endpoint SOCKS pool: first endpoint rotates to the second, and on exhaustion the result is unreachable with a "TLS failure" message, no raw text, Rotations 1. The pinned scheme case is direct only, and the pool path uses the NewClientConn transport, which may surface a different TLS error shape.
- optional: pooled proxy hostname resolution failure on the first endpoint with a working second endpoint: the fetch succeeds with Rotations 1 and ProxyURL the second endpoint, confirming DNS errors from the proxy rotate rather than classify. Not seen in the read portion of the test file.
