---
agent: writer
mode: tests
files:
  - internal/cli/cli_test.go
  - internal/cli/read_test.go
  - internal/cli/search_test.go
---

## Why

Freeze the shared public proxy-input contract while preserving the existing read regressions. Runner separately exercises search on actual TLS/SOCKS wire with a private lab.

## Do

Migrate existing read routing/help tests and CLI isolation to BLIP_PROXIES and BLIP_PROXY. Extend the read local SOCKS table and add bounded search CLI cases. Precedence for both: true --no-proxy > --proxies FILE > --proxy URL > BLIP_PROXIES > BLIP_PROXY > host route. False leaves normal validation. True skips invalid lower values and missing pools without dialing a trap but not malformed flag syntax. Explicitly ignore all four retired names; blank env is unset. Pin no setting, each input, same/cross-source conflicts (including single flag vs pool env and pool flag vs single env), per-call override, and no-proxy with invalid lower pool/URL and valid trap; reuse read fixture for actual connections/metadata. Search CLI can use canceled context for valid selections (4 unreachable) vs invalid winners (2 invalid_flag), so the baseline cannot dial DuckDuckGo. Both commands: blank winning flags, missing/non-regular/oversized/empty pool, bad line reports line number, no input/path disclosure, help with invalid inputs. Assert no egress where possible with existing local counters. Preserve composed help's two byte-identical sections; both mention flags and precedence, shared env names defined once in composed help. Don't force arbitrary wording or layout for the shared definition; distinguish one definition from use of env names in each precedence description. Do not edit source.

No real pool access, remote HTTP, or git. Only synthetic loopback fixtures. Do not copy the checkout or use any repo backup; targeted Go package checks directly in `unshare -Urn sh -ec 'ip link set lo up; go test ...'` and any scratch must be self-created synthetic under /tmp/0439. Runner will run the freeze independently.

## Read

`internal/cli/{cli_test,read_test,search_test,read,search,help}.go`; `internal/proxyconfig/config.go` if needed to understand redacted diagnostics. Requirements are fully listed above.

## Done when

Gofmt named tests. Existing no-change tests green; expected red baseline names missing search flags, missing --no-proxy, or ignored shared env/help on the old app, not broken fixtures. Log targeted commands and measured fixture behavior. Do not change expectations to make baseline green.

## Stop if

A fixture cannot produce the required controlled case or a necessary change is outside the three test paths. No additional features, live runs or network setup beyond disposable loopback.
