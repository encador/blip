---
status: done
---
## State
Base: 4a6bfb27079ca7a20f003bd155dacaae55922076
Done: Added the M29 Task 2 offline tests-mode contract to internal/read/fetch_test.go and internal/cli/read_test.go, measured every new fixture against baseline, and ran targeted tests plus task check. Only approved test files and this log changed; no commits; gofmt clean.
Blocked: -
## Work
- read: work/0519-read-fetch-failure-pins.writer/job.md - frozen task instructions.
- read: internal/read/fetch.go - fetch implementation and error rendering baseline.
- read: internal/read/fetch_test.go - existing Fetch tables, gzip helper, fake SOCKS and local DNS/TLS fixtures; edited.
- read: internal/egress/site.go - existing ErrTargetDNS/rotation/decompression signals and direct/SOCKS transports.
- read: internal/cli/read.go - CLI read error envelope, exit mapping and multi-URL routing fields.
- read: internal/cli/read_test.go - existing CLI helpers, proxy fixtures and help checks; edited.
- read: internal/cli/help.go - existing read exit-5 help entry.
- read: AGENTS.md - project test and acceptance-gate rules (job Read list).
- read: DESIGN.md §7 - read contract, redirect/Referer, failure taxonomy and invalid_response rules.
- read: work/0511-read-stress-followups.architect/job.md - Task 2 contract and offline smoke limits.
- read: internal/cli/cli_test.go - why: reuse existing runCLI/runHelp/helpExitEntry helper idioms.
- read: internal/cli/cli.go - why: verify failAs single-line JSON error envelope and exit handling.
- read: Taskfile.yml - why: verify task check stages (build, vet, gofmt, uncached tests).
- changed: internal/read/fetch_test.go - extended gzip pool table with malformed-header/checksum/missing-trailer invalid_response cases, added direct+single-proxy transparent gzip cases, same/cross-origin Referer fragment/auth/payload checks, failure message classes with redaction checks, synthetic local-NXDOMAIN child fixture for direct and pooled DNS, fresh cancellation/deadline fixtures, plain short Content-Length interruption, and replaced the ambient DNS refusal control with the local resolver fixture.
- changed: internal/cli/read_test.go - added same/cross-origin payload URL fragment + on-wire Referer/auth test, single gzip corruption exit-5/streams/one-line JSON test, mixed proxied gzip failure/success routing/no-body-keys test, and read help exit-5 invalid_response check.
- changed: work/0519-read-fetch-failure-pins.writer/log.md - recorded baseline measurements, changes and results.
- ran: `mkdir -p /tmp/0518/0519` and overlay probes `/tmp/0518/0519/{read_probe_test.go,cli_probe_test.go,overlay.json}` -> disposable scratch only, no repo writes.
- ran: `go test -overlay=/tmp/0518/0519/overlay.json ./internal/read -run 'TestProbe(Referer|FailureClasses|DNS|Gzip)$' -count=1 -v` -> baseline: same-origin Referer leaks `#frag%20one` while cross-origin sends none; named/final URLs retain their fragments without userinfo; closed-port, untrusted-TLS, cancellation and deadline failures are `unreachable` with generic `the request failed`; plain short Content-Length is `unreachable` with generic `the response body could not be read`; synthetic DNS NXDOMAIN direct/pooled is generic `unreachable` with 0/0 SOCKS accepts and pooled 0 rotations; pooled malformed gzip header, corrupted checksum and complete-length missing trailer are all generic `unreachable`, calls=1, connects=1/0, rotations=0; wire shortfall rotates once to the alternate with the alternate payload; direct/single-proxy transparent malformed header, corrupted checksum and missing trailer are all generic `unreachable`.
- ran: `go test -overlay=/tmp/0518/0519/overlay.json ./internal/cli -run 'TestProbeCLI(GzipSingle|GzipMixedProxy|Help|Referer)$' -count=1 -v` -> baseline: single gzip corruption exit 4 with empty stdout and one-line stderr `unreachable`; mixed proxied failure/success exit 0/empty stderr with failed entry `unreachable`, shared proxy_url, proxy_rotations=0, accepts 2/0; read exit-5 help entry lacks `invalid_response`; same-origin CLI Referer leaks source fragment while cross-origin payload keeps fragments and regains no Referer.
- ran: `go test ./internal/read ./internal/cli -count=1` before edits -> `ok` both packages (baseline controls green).
- ran: `go test ./internal/read -run 'TestFetch(RefererKeepsPathQueryDropsFragment|FailureMessageClasses|GzipBodyOutcomes|GzipTransparentRouteOutcomes|RouteTerminalRefusals|ControlByteLocationRefused)$' -count=1 -v` -> intended reds: same-origin Referer fragment leak; gzip pool malformed header/checksum/missing trailer expect invalid_response but got unreachable; transparent direct/single-proxy malformed header/checksum expect invalid_response but got unreachable; refusal/DNS direct+pooled/TLS/cancellation/deadline/interrupted-transfer message classes missing from baseline generic messages. Passing controls: malformed non-Location header generic fallback; synthetic-DNS route terminal refusal; valid gzip and wire-shortfall rotation; transparent valid gzip; transparent missing-trailer ambiguous generic fallback; cross-origin auth/Referer/fragment controls.
- ran: `go test ./internal/cli -run 'TestRead(PayloadRetainsFragmentsAndDropsRefererFragment|SingleGzipCorruptionExitFive|MixedProxiedGzipFailurePreservesRouting|HelpExitFiveNamesInvalidResponse|HelpExitFiveNamesItsDesignCauses)$' -count=1 -v` -> intended reds: CLI same-origin Referer fragment leak; single gzip corruption exit 4 generic unreachable instead of exit 5 invalid_response; mixed proxied gzip failure entry unreachable instead of invalid_response; read help exit-5 entry missing invalid_response. Passing controls: cross-origin payload fragment/auth/Referer; existing read exit-5 causes help check.
- ran: `gofmt -l internal/read/fetch_test.go internal/cli/read_test.go` -> clean (no output).
- ran: `go test ./internal/read ./internal/cli -count=1` after edits -> only the listed intended-red tests fail; all other package tests and controls pass (read 1.876s, cli 5.660s).
- ran: `task check` -> exit 201; `go build ./...`, vet and gofmt stages passed; uncached tests failed only on the intended-red tests above, with `internal/egress` and `internal/search` passing.
