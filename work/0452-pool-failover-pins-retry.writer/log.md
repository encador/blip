---
status: done
---
## State
Base: 0b2b89af50174cff32fe68a27e58765bfbc3b3ca
Done: Tests-mode pins written in the four allowlisted test files only; obsolete equality-only `BodyInterrupted` helper test removed. Baseline `task check` builds/vets/formats clean and runs 434 top-level + 358 subtest passes with 5 top-level/2 subtest intended failures (decoder-only gzip search+read, HTTP/1.1 read replay, HTTP/2 read replay, mapped-alias dedup). `go test ./... -count=1 -skip` over the five red test names exits 0 with all existing tests and controls green. No source changed; no commit.
Blocked: -
## Work
- read: work/0452-pool-failover-pins-retry.writer/job.md, work/0452-pool-failover-pins-retry.writer/log.md
- read: work/0449-pool-failover-contract.architect/job.md (Task 1 fixture table)
- read: internal/egress/egress.go, internal/egress/site.go, internal/egress/egress_test.go
- read: internal/search/search.go, internal/search/search_test.go
- read: internal/read/fetch.go, internal/read/fetch_test.go
- read: internal/cli/read_test.go
- read: internal/proxyconfig/config.go (selection/spelling/dedup behavior)
- read: Taskfile.yml (beyond Read; to understand task check stages when logging baseline)
- read: work/0451-pool-failover-pins.writer/job.md (beyond Read; prior interrupted dispatch context)
- read: work/0448-pool-rotation-explore.tester/log.md (beyond Read; linked baseline exploration evidence)
- changed: internal/egress/egress_test.go - removed obsolete equality-only `TestBodyInterruptedClassification` and its now-unused flate/gzip/os imports; public read/search body behavior is pinned at their boundaries.
- changed: internal/search/search_test.go - added gzip valid/decoder-only/wire-short route outcomes and terminal-status-with-failing-body precedence tests.
- changed: internal/read/fetch_test.go - added gzip outcomes, compressed decoded-size cap, terminal-status/failing-body, HTTP/1.1 /first-/second-/later replay trap, and trusted HTTP/2 REFUSED_STREAM same-route trap with healthy HTTP/2 alternate via subprocess root injection.
- changed: internal/cli/read_test.go - added padded IPv4 plus mapped-IPv6 alias dedup (two URLs, exit 7, empty stderr) and different-port distinctness in both pool line orders.
- ran: `go run /tmp/0450/gzipprobe.go` -> full gzip 49 bytes, four-trailer-byte-short 45 bytes; valid decoded 24 bytes no error, complete-short and wire-short both produced 24 decoded bytes + `io.ErrUnexpectedEOF`, confirming the baseline equality collision.
- ran: `go test ./internal/search -count=1 -v -run '^(TestSearchGzipBodyOutcomes|TestSearchTerminalStatusPrecedesFailingBody)$'` -> valid gzip and wire-short subtests pass; decoder-only baseline fails after 2 GETs (1 first + 1 alternate), rotation 1, success envelope; status-precedence subtests pass.
- ran: `go test ./internal/read -count=1 -v -run '^(TestFetchGzipBodyOutcomes|TestFetchCompressedTooLarge|TestFetchTerminalStatusPrecedesFailingBody)$'` -> valid gzip, wire-short, compressed cap and status-precedence subtests pass; decoder-only baseline fails with success via alternate after 2 origin calls, 1/1 endpoint connections, rotation 1.
- ran: `go test ./internal/read -count=1 -v -run '^TestFetchPoolDoesNotReplayFailedHop$'` -> baseline fails: second URL returned trapped replay payload via first endpoint with rotation 0; measured paths first=[/first /second /second /later], second=[].
- ran: `go test ./internal/read -count=1 -v -run '^TestFetchProxyHTTP2NoSameRouteReplay$'` -> baseline fails: REFUSED_STREAM replayed on same route, first endpoint saw 2 streams and returned trapped HTTP/2 response with rotation 0; trusted root/hostname verification and HTTP/2 negotiation measured by the fixture child.
- ran: `go test ./internal/cli -count=1 -v -run '^(TestReadPoolMappedIPv4AliasDedup|TestReadPoolDifferentPortsRemainDistinct)$'` -> different-port subtests pass in both orders; alias baseline fails with 3 listener accepts vs 2 (observed rotation 1, and on a shuffled-order run mapped spelling reported instead of first trimmed IPv4).
- ran: `go test ./... -count=1 -skip '^(TestSearchGzipBodyOutcomes|TestFetchGzipBodyOutcomes|TestFetchPoolDoesNotReplayFailedHop|TestFetchProxyHTTP2NoSameRouteReplay|TestReadPoolMappedIPv4AliasDedup)$'` -> exit 0, all packages ok (cli, egress, read, search).
- ran: `go vet ./...` -> clean.
- ran: `task check` -> exit 201: build, vet and gofmt clean; uncached tests failed only intended new cases: search decoder-only gzip, read decoder-only gzip, read HTTP/1.1 replay, read HTTP/2 replay, CLI mapped-alias dedup. JSON test run count: 434 top-level pass, 358 subtest pass, 5 top-level fail, 2 subtest fail, 0 skipped.
- fixture limits: all fixtures synthetic loopback; no live provider or real pool. TLS roots are injected only into the subprocess child via SSL_CERT_FILE with an empty SSL_CERT_DIR; successful-hop tunnel/connection counts are deliberately not asserted.
