---
agent: reviewer
files: []
---

## Why

Focused test freeze for read's preserved authority semantics: a valid Unicode URL must work through a pool with an alternate just as it does through an explicit single proxy, retaining verified TLS/HTTP2, wire A-label Host/SNI, checked numeric SOCKS target, correct payload, first route and zero rotations. Do not change site validation or handle other issues here. Runner used isolated built CLI: `https://café.example/x` with DNS exposing only xn--caf-dma.example had exit 4/no proxy or DNS contact in pool, exit 0 with checked CONNECT and one h2 GET as explicit single. With this test patch, runner `task check` builds/vets/formats, all tests pass except the intended pool IDN subtest (single-proxy control passes). Review test robustness, isolation and whether fixture complexity has a simpler equivalent that reliably reproduces the behavior (full-width localhost was not a valid H2 control). No runtime or application diff in this return.

## Do

Review `084b22d69acfcbb7f2142ee87df5845e4c2a1929..59e6456a596f33828e40fb22d264ca39ab8115a4` against the settled rules in this job.

Acceptance (context only): `task check (only new pooled IDN subcase red)`


## Read

- `/tmp/pi-reviewer-0457-glkmp0dv/diff.patch` - patch
- `internal/read/fetch_test.go` - source at review head
- `internal/read/fetch.go` - source at review head
- `internal/egress/site.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
