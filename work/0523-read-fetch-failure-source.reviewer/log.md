---
status: done
---
## State
Range: c1f2a6f79d5ab73431010af5eb0eea17b38367a1..088168f0d01d2f2d946a402822481a30d1a66b1e
Blocked: -
## Work
- read: work/0523-read-fetch-failure-source.reviewer/job.md
- read: /tmp/pi-reviewer-0523-r0_t4n6e/diff.patch
- read: internal/read/fetch.go
- read: internal/egress/site.go
- read: internal/egress/egress.go
- read: internal/cli/read.go (lines 230-280 only)
- read: internal/read/fetch_test.go (grep of named patterns only)
- read: internal/cli/read_test.go (grep of named patterns only)
- read: golang.org/x/net@v0.64.0 proxy/socks5.go and internal/socks/socks.go (DialContext proxy-dial path, lines 151-167)
- limitation: internal/cli/help.go judged from the patch hunks only; no source read beyond the diff.
- limitation: tls.AlertError / tls.RecordHeaderError value-vs-pointer shapes in isTLSFailure and the net/http transparent-gzip error shape in bodyFailure were not checked against Go stdlib source (not on the read list); judged from memory.
- limitation: fetch_test.go and read_test.go were grep-only; full frozen test bodies not read.
## Findings
- internal/read/fetch.go, isDNSFailure (patch hunk `+func isDNSFailure`) - a SOCKS route whose proxy endpoint name fails to resolve returns a *net.DNSError from x/net socks DialContext (socks.go:163-166, net.Dialer for the proxy address), which isDNSFailure matches, so the unreachable message says "target DNS name could not be resolved" although the target resolved locally; the misattributed class is reported on exhaustion of the pool.
## Uncovered
- material: SOCKS route (single endpoint) whose proxy host name is unresolvable, target name resolvable - expected unreachable message must not claim the target DNS failed; would catch the finding above.
- material: framed gzip route (two endpoints) with a gzip body whose header is valid and whose stream ends cleanly mid-deflate - expected invalid_response, exit 5, no rotation.
- material: framed gzip route (two endpoints) with the connection cut mid-body (chunked, no terminator) - expected rotation to the second endpoint and unreachable "interrupted" if it fails; guards the interrupted gate.
- material: direct route, no alternate, body that is a corrupt gzip stream - expected invalid_response and CLI exit 5 with single error envelope.
- optional: same-origin redirect from a URL with a #fragment - Referer on the hop has no fragment while final_url keeps it.
