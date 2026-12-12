---
status: done
---
## State
Base: e558918bc8c6fa385fb2073b0d8e44a1c22abcb3
Done: Pinned M22 task 3's read SOCKS5 contract in `internal/cli/read_test.go`: direct omission and ambient/search-env isolation, the four-input precedence table (valid and unusable lower inputs), singleton flag/env/file forms, blank env, invalid-selection redaction with no fetch, help over invalid input, one-endpoint multi-entry routing across two origin ports plus an allowed redirect, `proxy_url` on success and error entries, private target refusal/`--allow-private`, private proxy for a TEST-NET target, `socks5h` local resolution, forbidden hops, failing/stalled/no-alternate pools, and trusted/untrusted TLS with Host/SNI/certificate/HTTP-2 checks. Baseline measured: direct rows and the direct TLS fixture rows are green; all 10 new proxy top-level cases are red at this base because `--proxy`/`--proxies` are unknown flags or the read env is ignored. Omitted pins: read help's documentation of `--proxy`, `--proxies` and `proxy_url` (the job's Do asks only that help win over invalid input), and package-level `read.NewFetcherWithProxy` cases in `internal/read/fetch_test.go` (the planned symbol does not exist at this base, so a call would break compilation; TLS roots are isolated in a CLI child instead).
Blocked: -
## Work
- read: `work/0422-read-socks-cases.writer/job.md` - the frozen task and acceptance.
- read: `work/0422-read-socks-cases.writer/log.md` - the stamped starting log.
- read: `internal/cli/read_test.go` - existing read CLI idioms, helpers and the file the new cases join.
- read: `internal/cli/cli_test.go` - `runCLI`, `decodeErr`, `runHelp`, `wantSectionUsage` and the help/version contracts.
- read: `internal/read/fetch_test.go` - existing TLS/browser/redirect fixtures and the `NewFetcher*` seams.
- read: `internal/proxyconfig/config.go` - the shared loader's precedence, validation, redaction and line-number errors.
- read: `AGENTS.md` - project gate and pipeline caveats.
- read: `internal/cli/read.go` - beyond `## Read`: current read flags, view/URL validation, fetch loop and payload shape, to place the new cases and measure the base reds.
- read: `internal/read/fetch.go` - beyond `## Read`: current direct transport, site rule, redirect policy and error taxonomy, to design the SOCKS/TLS fixtures.
- read: `internal/read/model.go` - beyond `## Read`: the document payload's JSON fields and the optional `proxy_url` placement.
- read: `internal/egress/site.go` and `internal/egress/egress.go` - beyond `## Read`: the private-address set (TEST-NET 192.0.2.1 is allowed), browser headers and the existing custom-dialer HTTP/2 behavior.
- read: `internal/cli/search_test.go` (first 80 lines) - beyond `## Read`: `isolate` and `stdinOf`, since `cli_test.go` does not define them.
- read: `internal/cli/config_test.go` (first 120 lines) - beyond `## Read`: `isolateConfigEnv` and its use of `isolate`.
- read: `internal/cli/instance_test.go` (proxy-fixture snippets around the `testCLIProxy*` helpers) - beyond `## Read`: existing local SOCKS/precedence test idiom.
- read: `go.mod`, `Taskfile.yml` - beyond `## Read`: Go version and `task check` stages.
- read: `work/0421-read-socks-proxy.runner/job.md` - beyond `## Read`: points at the source contract.
- read: `work/0413-managed-proxies-and-doctor.architect/job.md` - beyond `## Read`: task 3's exact precedence, `proxy_url`, guard, TLS, no-fallback and fixture contract.
- read (grep context only): `internal/cli/help.go`, `internal/cli/instance.go` - existing proxy flag/help wording.
- changed: `internal/cli/read_test.go` - added local SOCKS5/origin/TLS fixtures, bounded runners, the M22 proxy cases and a direct TLS baseline; no production file changed.
- changed: `internal/read/fetch_test.go` - left unchanged by design: the planned proxy constructor is absent at this base, so those TLS pins live in the CLI child that isolates `SSL_CERT_FILE`/`SSL_CERT_DIR` instead.
- changed: `work/0422-read-socks-cases.writer/log.md` - this record.
- ran: `go run . read --proxy socks5://127.0.0.1:9999 http://127.0.0.1:1/` -> CLI exit 2, `unknown flag: --proxy`; the same with `--proxies` -> exit 2, `unknown flag: --proxies`.
- ran: `gofmt -l internal/cli/read_test.go internal/read/fetch_test.go` -> initially listed `read_test.go`; after `gofmt -w internal/cli/read_test.go`, no output.
- ran: `go vet ./internal/cli ./internal/read`, later `go vet ./...` -> clean.
- ran: `go test ./internal/cli -run '^TestReadDirectResultOmitsProxyURLAndIgnoresAmbientRouting$' -count=1 -v` -> PASS all four rows (direct, blank read env, ambient proxy vars, search settings); direct result omits `proxy_url` and the SOCKS fixture receives no connection.
- ran: `go test ./internal/cli -run '^TestReadDirectTLSFixtureBaseline$' -count=1 -v` -> PASS trusted and untrusted: child `SSL_CERT_FILE` trusts the test CA, the origin sees Host `localhost:<port>`, SNI `localhost` and HTTP/2, and an unrelated CA fails `unreachable` before the handler.
- ran: `go test ./internal/cli -run '^TestReadProxySelectionPrecedence$' -count=1` -> intended red at this base: 8 flag rows exit 2 `unknown flag: --proxy|--proxies`; 4 env rows run direct and omit `proxy_url`.
- ran: `go test ./internal/cli -run '^TestReadProxyInvalidSelectionStopsBeforeFetch$' -count=1` -> intended red: 6 flag rows report the pre-feature `unknown flag`; 3 env rows ignore the invalid setting, fetch, and exit 0.
- ran: `go test ./internal/cli -run '^TestReadProxyHelpWinsOverInvalidInput$' -count=1` -> intended red: 2 flag rows exit 2 `unknown flag`; 2 env rows already green (help ignores invalid env).
- ran: `go test ./internal/cli -run '^TestReadProxyMultiEntryUsesOneEndpointForAllRequests$' -count=1` -> red: exit 2, `unknown flag: --proxies`.
- ran: `go test ./internal/cli -run '^TestReadProxyPrivateTargetsNeedAllowPrivate$' -count=1` -> red: exit code 2 `invalid_flag` instead of `blocked_target`/success.
- ran: `go test ./internal/cli -run '^TestReadProxyPrivateInfrastructureForPublicTestNetTarget$' -count=1` -> red: exit 2, `unknown flag: --proxy`.
- ran: `go test ./internal/cli -run '^TestReadProxySocks5hEntryStillSendsNumericDestination$' -count=1` -> red: exit 2, `unknown flag: --proxy`.
- ran: `go test ./internal/cli -run '^TestReadProxyForbiddenHopReachesNeitherProxyNorTarget$' -count=1` -> red: exit 2 `invalid_flag` instead of exit 5 `redirect_blocked`.
- ran: `go test ./internal/cli -run '^TestReadProxyFailureHasNoDirectFallbackOrAlternate$' -count=1` -> red: exit 2 `invalid_flag` instead of exit 4 `unreachable` in all three rows.
- ran: `go test ./internal/cli -run '^TestReadProxyTLSPreservesHostnameCertificateAndHTTP2$' -count=1 -v` -> red: exit 2, `unknown flag: --proxy` in both TLS rows; no external traffic.
- ran: `go test ./internal/cli -run '^TestSocks5Fixture.*Probe$' -count=1 -overlay /tmp/0422-read-socks-cases.writer/overlay.json` -> PASS: the fixture records a numeric IPv4 CONNECT, and the reject/stall modes fail a real SOCKS client without touching the origin.
- ran: `go test ./internal/cli -count=1 -overlay /tmp/0422-read-socks-cases.writer/scratch/overlay.json` and `go test ./internal/read -count=1 -overlay /tmp/0422-read-socks-cases.writer/scratch/overlay.json` -> PASS all package tests against a throwaway minimal proxy implementation kept only in `/tmp`; the repository's production files were not changed. `go test -race ./internal/cli -run '^TestRead(Proxy|DirectResult|DirectTLS)' -count=1 -overlay /tmp/0422-read-socks-cases.writer/scratch/overlay.json` -> PASS.
- ran: `go test ./internal/cli -count=1` -> exit 1 with exactly the 10 intended `TestReadProxy*` top-level failures and no other cli failure.
- ran: `go test ./... -count=1` -> exit 1; only `internal/cli` fails with those 10 intended cases; every other package is `ok`, including `internal/read`.
- ran: `go build ./...` -> ok; `gofmt -l .` -> clean.
- ran: `task check` -> exit 201: build, vet and formatter stages pass; the test stage fails with exactly the 10 intended proxy cases, as designed for this tests-mode baseline.
