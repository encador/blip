---
agent: reviewer
files: []
---

## Why

`read` is direct unless an explicit command-local input wins: `--proxies FILE` > `--proxy URL` > `BLIP_READ_PROXIES` > `BLIP_READ_PROXY`. Only the winner is validated by the existing shared loader. Help wins over invalid configuration; search/managed/ambient proxy input is ignored. A pool draws one entry uniformly, once per invocation; all targets and redirects share that endpoint, no alternate or direct fallback. Proxied stdout entries, successful or failed, name that endpoint with `proxy_url`; direct output omits it and single failures retain the stderr-only envelope.

Explicit infrastructure may be private. Dial only locally resolved checked numeric destination addresses through that endpoint; no target DNS at the proxy, even for socks5h. Preserve the existing site and redirect rules, private guard/taxonomy, headers, TLS verification and HTTP/2. All SOCKS work for a dial shares the 5s connect budget and initiating request context within the 30s per-URL chain. Current Go net/http detaches its dial context from the request: the local cancellation test passes with the wrapper and fails when omitting it. The loopback fixtures record numeric CONNECTs, including TEST-NET mapped locally, use rooted localhost to calibrate direct routing, and use a child for isolated TLS trust. `task check` and focused race tests passed; the one bounded public-page acceptance on this candidate passed nonempty content and original pool membership. No public tests or managed lifecycle are authorized in this review. GO-2026-7051 in existing host normalization is tracked and dependencies and unrelated egress are out of scope.

## Do

Review `e558918bc8c6fa385fb2073b0d8e44a1c22abcb3..5773c2ffbe29b4202ce4291f0e9b07cb2e25006d` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0423-rlpksrpq/diff.patch` - patch
- `internal/cli/help.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/egress/site.go` - source at review head
- `internal/read/fetch.go` - source at review head
- `internal/read/model.go` - source at review head
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/read/fetch_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
