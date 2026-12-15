---
status: done
---
## State
Range: 24f69bb7172611c54e2e4d5eaddee2ec7b539e3b..c8daca6d412cf93b656387ee4e9eb7d69ca467b6
Blocked: -
## Work
- read: work/0434-lite-transport-review.reviewer/job.md
- read: /tmp/pi-reviewer-0434-i_ka5xse/diff.patch
- read: internal/egress/egress.go
- read: internal/egress/site.go
- read: internal/egress/egress_test.go
- read: internal/read/fetch.go
- read: internal/cli/read.go
- read: internal/cli/read_test.go
- read: internal/read/fetch_test.go
- read: internal/search/search_test.go
- read: work/0434-lite-transport-review.reviewer/log.md
- limitation: internal/egress/site.go newTransport/NewDirectTransport and internal/read/fetch.go newFetcher hunks - the search package source supplying the exact Lite host/port predicate and the 1 s budget is outside the named read list, so that caller composition is judged only from the job's measured facts
## Findings
- none
## Uncovered
- material: self-signed TLS origin absent from the system store, `read --allow-private https://localhost:<port>` with no proxy and no root seam; expect exit 4/unreachable and zero origin requests. The shared newTransport now always installs TLSClientConfig{RootCAs:nil}, while only the custom-root seam and the SOCKS/SSL_CERT_FILE child pin trust, so a wrong default trust store escapes and ordinary-read TLS verification breaks.
- material: hosts entry mapping lite.duckduckgo.com to 127.0.0.1, run one search through the real transport without the test DialContext override; expect unreachable with no HTTP or other-trap connections. search_test.go replaces DialContext in every fixture, so the exact Lite host/port predicate plus checked IPs is unpinned and a wrong allowPrivate/predicate would dial a private target.
- material: origin that accepts a TCP connection then never sends headers on a followed redirect hop, fetch with no external deadline; expect unreachable at about 30 s, and a stalled connect bounded near 5 s. The budget now lives solely in the caller's context after the unused total timeout was removed, and no named test pins it, so a lost deadline hangs a read chain.
- optional: a predicate allowing only lite.duckduckgo.com:443, request that host on :8443 via NewDirectTransport; expect an "outside the rule" dial refusal and no connect, pinning the new port argument that read ignores and search tests bypass.
