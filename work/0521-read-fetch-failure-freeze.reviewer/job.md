---
agent: reviewer
files: []
---

## Why

Test freeze review, no source behavior implemented yet. Verify fixtures and pins at public Fetch or CLI boundaries. Same-origin Referer uses previous URL minus credentials/fragment, keeps path/query; cross-origin sends none. Named/final URL fields keep respective escaped fragments, no userinfo; Basic auth never inherits. `unreachable` stays exit 4, with fixed/redacted identifiable refusal, DNS, TLS, cancellation, timeout or interruption; generic fallback for unknown and transparent ambiguous gzip EOF. Local DNS via existing child fixture only. Bad gzip header/checksum on direct, single SOCKS, or pool and complete HTTP framing with truncated gzip on pool are `invalid_response`; wire shortfall still rotates and valid gzip still decodes. Single CLI failure exit 5/empty stdout/one JSON stderr line, mixed array retains routing and no content keys on failure; help names new exit-5 cause. Assess unchanged controls, synchronization and independence from random proxy order. Runner `task check` exit 201, build/vet/format passed; intended reds only (same-origin leaks fragment, these message classes generic, corruption `unreachable`, help missing code); cross-origin, generic and transparent fallback, valid gzip, rotation and other controls passed.

## Do

Review `05bc39158f7cba139df9c1a587102117e1cf5479..7e3d792d2445166c179bfd407036426c9fe689f2` against the settled rules in this job.

Acceptance (context only): `task check (build/vet/format green; contract reds only before source)`


## Read

- `/tmp/pi-reviewer-0521-ah8m1clh/diff.patch` - patch
- `internal/read/fetch_test.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/read/fetch.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/egress/site.go` - source at review head
- `internal/cli/cli_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
