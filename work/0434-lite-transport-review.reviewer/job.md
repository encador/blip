---
agent: reviewer
files: []
---

## Why

Shared transport/read slice. Share Chrome headers, Go-controlled compression and HTTP/2, explicit dial authority predicates and checked IPs; no ambient proxies. The read Fetcher derives its site rule once for dial and hop checks. Preserve eTLD+1/exact host boundaries, manual redirects (same-origin Referer, credential stripping, no downgrades), existing 5 s connect/30 s chain and per-URL behavior, default private refusal and allow-private bypass, TLS verification, and existing SOCKS/metadata/precedence. The read CLI change only removes --url and leaves other flags/behavior alone. Launching search uses new direct transport with a 1 s DNS/TCP budget, false (no private bypass), system TLS roots and an exact Lite dial host/port predicate; search enforces HTTPS and uses a single ClientConn separately. Review the shared mechanics, including whether removing the unused transport total timeout changes any actual budgets.

Measured `task check`, existing read header/redirect/view/partial failure/SOCKS and migrated address/rule tests green; local artifact read via verified TLS/HTTP2 followed same-origin redirect with Referer only on the second hop and no ambient proxy. Real search HTTPS/H2 and refusal for a name mapped to a loopback trap, untrusted certificate and trusted wrong-name certificate passed without HTTP/other trap connections. Source does not alter the known tracked IDNA advisory. Assess regressions in this slice; unrelated parser and retired surface reviewed separately.

## Do

Review `24f69bb7172611c54e2e4d5eaddee2ec7b539e3b..c8daca6d412cf93b656387ee4e9eb7d69ca467b6` against the settled rules in this job.

Acceptance (context only): `task check; controlled TLS and read regressions`


## Read

- `/tmp/pi-reviewer-0434-i_ka5xse/diff.patch` - patch
- `internal/egress/egress.go` - source at review head
- `internal/egress/site.go` - source at review head
- `internal/egress/egress_test.go` - source at review head
- `internal/read/fetch.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/read/fetch_test.go` - frozen test at review head
- `internal/search/search_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
