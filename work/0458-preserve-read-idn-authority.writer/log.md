---
status: done
---
## State
Base: 6da89be8ccfa00ccc41cf343573d7e1c1941399a
Done: Restored net/http canonical dial-address IDNA semantics for pooled ClientConn hops; focused IDN test passes and task check is green.
Blocked: -
## Work
- read: work/0458-preserve-read-idn-authority.writer/job.md - frozen task instructions and scope.
- read: work/0458-preserve-read-idn-authority.writer/log.md - existing log with stamped Base.
- read: internal/read/fetch.go - doHop and effectivePort implementation targeted by the job.
- read: internal/read/fetch_test.go - focused TestFetchPoolPreservesIDNAAuthority pin and H2 retry fixture.
- read: /usr/lib/golang/src/net/http/transport.go and /usr/lib/golang/src/net/http/request.go - canonicalAddr/idnaASCIIFromURL and idnaASCII reference semantics.
- read: internal/egress/egress.go, internal/egress/site.go, go.mod - beyond Read: confirm SOCKS target dialing path and existing x/net/idna dependency; no changes needed there.
- changed: internal/read/fetch.go - pooled ClientConn dial address now preserves ASCII hosts and maps non-ASCII hosts via idna.Lookup.ToASCII with raw-host fallback, matching net/http canonicalAddr while leaving request URL and Host/Referer intact.
- ran: timeout --foreground 120s go test ./internal/read -run '^TestFetchPoolPreservesIDNAAuthority$' -count=1 -v -> PASS (single_proxy_control PASS, pool_with_alternate PASS).
- ran: timeout --foreground 300s task check -> PASS (go build ./..., uncached go test ./... all packages ok including internal/read).
