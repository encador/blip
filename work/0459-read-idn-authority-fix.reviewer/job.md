---
agent: reviewer
files: []
---

## Why

Review only the IDN compatibility fix. The one-exchange pooled read dial address must preserve net/http canonicalAddr's ASCII behavior and non-ASCII idna.Lookup.ToASCII plus original-host fallback on conversion error; run this per hop without mutating the URL, manual Referer/authority, TLS validation, route policy, ports, chosen endpoint, single exchange, or direct and no-alternate paths. Runner confirmed prior candidate built CLI pool exit 4 with no DNS/CONNECT/GET vs explicit proxy exit 0, A-label SNI/Host, numeric CONNECT and h2 GET with Unicode input; subsequently the new pool pin was the only red. Runner now measured `task check` exit 0 with both Unicode subcases and all other freezes green. No tests changed in this return. Remaining artifact acceptance will spot-check Unicode redirect and wrong-name certificate.

## Do

Review `6da89be8ccfa00ccc41cf343573d7e1c1941399a..60f623a056f1b8bc16a0d5bbc05d50408922af27` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0459-9sp38a10/diff.patch` - patch
- `internal/read/fetch.go` - source at review head
- `internal/egress/site.go` - source at review head
- `internal/read/fetch_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
