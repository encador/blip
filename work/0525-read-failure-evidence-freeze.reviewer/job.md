---
agent: reviewer
files: []
---

## Why

Focused regression-test freeze for Task 2 diagnostics. Existing transport errors stay `unreachable` with fixed safe classes; no raw detail, incorrect host attribution, or guessed cause. Confirmed on the prior exact built binary: a numeric loopback target via a single named SOCKS endpoint with synthetic local NXDOMAIN said `target DNS name could not be resolved`; it should report DNS failure without claiming target resolution. A bounded raw loopback endpoint reading TLS ClientHello then replying with a valid HTTP response causes `net/http.ErrSchemeMismatch` and currently gives `the request failed`; it should report TLS. Both retain safe redacted target and no routing changes. Runner `task check` in a local-DNS/loopback-only namespace exit 201 only on these two intended reds; build/vet/format and all other controls passed. Review whether fixture, diagnosis and assertions isolate these confirmed problems; preserve existing controls.

## Do

Review `6dca8b2bfc4200ca81e6f5887c0b867f17ccfe08..a4a2769835f811c221bebfeee54e8ba6c1852c1f` against the settled rules in this job.

Acceptance (context only): `task check (two intended reds only)`


## Read

- `/tmp/pi-reviewer-0525-bcuzuqml/diff.patch` - patch
- `internal/read/fetch_test.go` - source at review head
- `internal/read/fetch.go` - source at review head
- `internal/egress/site.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
