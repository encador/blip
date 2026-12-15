---
status: done
---
## State
Base: a79bd1412a7ad41d21689b1806fe393f3ae65d53
Done: Source-mode implementation complete in the four scoped files; `task check` green, frozen tests unchanged, files gofmt-clean.
Blocked: -
## Work
- read: work/0454-enforce-pool-failover.writer/job.md - task contract and scope.
- read: work/0449-pool-failover-contract.architect/job.md - Task 1 contract and acceptance table.
- read: internal/egress/site.go, internal/search/search.go, internal/read/fetch.go, internal/proxyconfig/config.go - scoped implementation.
- read: internal/egress/egress.go, internal/egress/egress_test.go, internal/search/search_test.go, internal/read/fetch_test.go, internal/cli/read_test.go - shared helpers and frozen acceptance tests.
- read: Taskfile.yml, go.mod - check gate and toolchain.
- read: Go stdlib net/http transport.go, clientconn.go, transfer.go, client.go, response.go, request.go, compress/gzip/gunzip.go, net/textproto/reader.go, net/http/internal/http2/transport.go (consulted to pin ClientConn framing, gzip layering, TLS authority and Location/MIME error shapes).
- changed: internal/egress/site.go - added shared framed body reading with raw-layer error tracking and streaming gzip decode (unknown/decoder errors terminal), tightened BodyInterrupted to affirmative transport evidence, and added a read-oriented ClientConn SOCKS transport retaining allowPrivate and address iteration.
- changed: internal/search/search.go - when an alternate remains, explicitly request gzip and route body reads through the framed helper while preserving status-first behavior, caps, diagnostics, cancellation, and separate parser-page rotation.
- changed: internal/read/fetch.go - when an alternate remains, run each hop through single-exchange ClientConn with read's guarded iterating SOCKS dialer, authority/Basic-auth handling, and body-close/pre-response connection cleanup; use framed gzip body reads; generalize malformed-Location classification for raw ClientConn errors; preserve normal http.Client.Do when no alternate remains.
- changed: internal/proxyconfig/config.go - unmap IPv4-mapped IPv6 addresses only in endpointKey so dedup collapses the alias while preserving original spelling, ports and dial/reporting values.
- ran: gofmt -w internal/egress/site.go internal/search/search.go internal/read/fetch.go internal/proxyconfig/config.go -> clean.
- ran: go build ./... -> failed once on a u.Password typo in fetch.go; fixed to u.User.Password(), then green.
- ran: go test ./internal/search ./internal/read ./internal/egress ./internal/proxyconfig -run '<gzip/status/route/pool/mapping cases>' -count=1 -> ok.
- ran: go test ./internal/cli -run '<mapped alias, different ports, pool rotation/fallback/TLS/sampling cases>' -count=1 -> ok.
- ran: go vet ./... -> no output.
- ran: gofmt -l internal/egress/site.go internal/search/search.go internal/read/fetch.go internal/proxyconfig/config.go -> no output.
- ran: task check -> go build, vet, gofmt check, and all uncached tests green (cli, egress, read, search).
