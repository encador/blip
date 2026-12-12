---
agent: writer
mode: tests
files:
  - internal/cli/read_test.go
  - internal/read/fetch_test.go
---

## Why

Pin the independent `read` route contract at the CLI boundary before source changes. A local SOCKS5 listener that records numeric CONNECT destinations and tunnels only to controlled localhost origins is warranted: output alone cannot prove routing, policy, or absence of fallback.

## Do

Use table-driven existing test idioms and `runCLI`. Cover direct result omission and ambient/search env ignored; `--proxies` > `--proxy` > `BLIP_READ_PROXIES` > `BLIP_READ_PROXY` with valid winners/unusable losers, both singleton forms and a singleton file, blank env, invalid selected input redaction/no fetch, and help winning over invalid inputs. Multi-entry selection accepts either member; require one endpoint across different origin ports plus an allowed cross-port redirect, success and error entries with the same `proxy_url`. Verify single failure stderr only and `unreachable`. Default private literal and localhost targets must hit neither SOCKS CONNECT nor target, `--allow-private` succeeds; private SOCKS infrastructure must work without that switch for a public-class test-net destination mapped by the fixture to loopback (no external traffic). A forbidden hop must hit neither SOCKS nor target. A failing or stalling proxy and reachable origin pin no direct fallback; a multi-entry pool with failing endpoints should show no alternate; bound handler and test cleanup. Verify SOCKS numeric address type, HTTPS original hostname/Host, certificate verification, and HTTP/2 in a trusted/untrusted TLS local fixture. For TLS either isolate system roots in a CLI test subprocess, or use an external read package test using the planned `read.NewFetcherWithProxy(rootCAs *x509.CertPool, allowPrivate bool, proxyURL string, namedURLs ...string)` constructor (nil roots = system), whichever avoids unnecessary machinery. Do not rely on newly named source symbols for freeze if avoidable: old behavior should run and fail at assertions. Do not change production files, dependencies, managed state, or branches. No external traffic or pool access. Do not commit.

## Read

`internal/cli/read_test.go`, `internal/cli/cli_test.go` (CLI helpers), `internal/read/fetch_test.go` (TLS/browser tests), `internal/proxyconfig/config.go` (loader), `AGENTS.md` (pipeline caveats).

## Done when

Calibrate any extraction/fixture assumptions through the current CLI and measure targeted baseline: green for existing direct behavior, red for absent proxy behavior. Write exact commands/results and file reads in log, and note any omitted pins. Prefer clear local helper(s) over a general-purpose server or duplicate fixture.

## Stop if

A required controlled fixture cannot be produced under the scope. Report measured reason; do not contact external services or edit production.
