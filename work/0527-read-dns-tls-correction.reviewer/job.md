---
agent: reviewer
files: []
---

## Why

Review only the batched source correction. `*net.DNSError` may belong to the direct target or to a SOCKS endpoint; `egress.ErrTargetDNS` covers local target DNS in SOCKS. Use a fixed neutral DNS failure message with the redacted requested URL, unchanged `unreachable`, no proxy/target misattribution or raw resolver details. Plain HTTP reply to direct TLS ClientHello gives standard `http.ErrSchemeMismatch` (verified `errors.Is` under fixture); classify with the existing TLS diagnostic via the sentinel. No other fetch behavior, routing, decoding, or tests changed in this return. The preceding freeze produced exactly these two reds; runner offline `task check` is now exit 0 (cli 5.612s, egress 0.005s, read 1.268s, search 1.003s) with both pins passing. Review interactions with the existing classifier precedence and unchanged terminal/rotation decisions; independent candidate smoke still to run.

## Do

Review `b2e5c6c1a6c6acd8f7aaa040b0f79f81f5fa90c9..f2c65e4e43e727b73210357c2181576b0783790f` against the settled rules in this job.

Acceptance (context only): `task check (runner offline gate exit 0; both pinned regressions fixed)`


## Read

- `/tmp/pi-reviewer-0527-iqgu9wpq/diff.patch` - patch
- `internal/read/fetch.go` - source at review head
- `internal/egress/site.go` - source at review head
- `internal/read/fetch_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
