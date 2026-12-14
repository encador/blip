---
status: working
---
## State
Base: 084b22d69acfcbb7f2142ee87df5845e4c2a1929
Done: Added focused IDNA-authority pin in internal/read/fetch_test.go; single-proxy HTTP/2 control green, pooled-alternate case independently red for the normalized-authority regression; task check outcome reported below.
Blocked: -
## Work
- read: work/0456-read-idn-authority-pin.writer/job.md, work/0456-read-idn-authority-pin.writer/log.md, internal/read/fetch_test.go, internal/read/fetch.go, work/0449-pool-failover-contract.architect/job.md; internal/egress/site.go (to trace SOCKS dialer, IDNA normalization and NewClientConn transport behavior); work/0455-pool-failover-implementation.reviewer/{job,log}.md and /tmp/0450/idn-repro/{single,pool}.{out,err}, events (prior measured café.example fixture); Taskfile.yml (to report task check stages); Go stdlib net/http transport/clientconn/request/internal h2/httpcommon, vendored httpguts and idna, net/conf sources (why NewClientConn and h2 authority differ for fullwidth host).
- changed: internal/read/fetch_test.go - appended TestFetchIDNChild subprocess and TestFetchPoolPreservesIDNAAuthority with subtests single proxy control and pool with alternate; added parameterized testReadTLSFixtureCertFor (testReadTLSFixtureCert delegates with localhost unchanged), newTestDNSServer synthetic A-label-only UDP resolver, and assertNumericLoopbackTarget; asserts numeric loopback CONNECT, verified TLS/HTTP/2, Host/SNI xn--caf-dma.example:48233, pinned read headers/payload, and (pool) no alternate accepts/connects and 0 rotations.
- measured: fullwidth ｌocalhost was rejected as fixture because normal single-proxy Client.Do hung: idna.Lookup maps it to localhost while stdlib h2 idna.ToASCII maps it to xn--ocalhost-6h39b, causing h2 connection-key mismatch; switched to local synthetic A-label-only resolver answering only xn--caf-dma.example -> 127.0.0.1 for Unicode target https://café.example:48233/idna (no external DNS, no platform config edits).
- ran: gofmt -d internal/read/fetch_test.go -> no output (clean).
- ran: go test ./internal/read -run 'TestFetchPoolPreservesIDNAAuthority/single_proxy_control$' -count=1 -v -> PASS (control: origin 1 request HTTP/2.0 Host/SNI xn--caf-dma.example, numeric loopback CONNECT, payload asserted, first proxy 1 accept, rotations 0).
- ran: go test ./internal/read -run 'TestFetchPoolPreservesIDNAAuthority/pool_with_alternate$' -count=1 -v -> FAIL expected: unreachable fetching https://café.example:48233/idna, origin requests 0, first proxy accepts 0 targets [], alternate accepts 0 targets []; want HTTP/2 success via normalized A-label authority with no alternate contact.
- ran: go test ./internal/read -run '^TestFetchPoolPreservesIDNAAuthority$' -count=1 -v -> single_proxy_control PASS, pool_with_alternate FAIL.
- ran: timeout --foreground 180s task check -> exit 201: build, vet and formatter stages passed; all other packages passed; internal/read failed only TestFetchPoolPreservesIDNAAuthority/pool_with_alternate (expected red).
