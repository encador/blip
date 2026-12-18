---
agent: reviewer
files: []
---

## Why

Implementation review for M29 Task 2. Same-origin Referer is the previous URL without userinfo/fragment, retaining path/query; cross-origin none. URL payload fields keep respective fragments without userinfo; no Basic auth inheritance, no hop/address/replay changes. `unreachable` (4) uses fixed safe classes for DNS, refusal, TLS, cancellation, timeout, interrupted response transfer when the existing errors/evidence support them; generic otherwise. No parsing errors for new cases or emitting raw detail. Identified gzip corruption is `invalid_response` (5), including typed bad header/checksum on all routes and incomplete stream only where existing framed pool distinguishes it from a wire interruption. Ambiguous transparent gzip EOF uses old generic fallback. Preserve all decoding, Accept-Encoding, status, guard, and rotation logic. Single error envelope and multi-URL routing fields unchanged; help names exit-5 cause. Compare with actual edge shapes from Go where relevant; distinguish safe fallback from missed affirmative evidence. Runner `task check` exit 0 under disposable local DNS and loopback-only netns (uncached cli 5.615s, egress 0.009s, read 1.265s, search 0.988s); independent candidate smoke follows review. Scope excludes later task help revisions and search.

## Do

Review `c1f2a6f79d5ab73431010af5eb0eea17b38367a1..088168f0d01d2f2d946a402822481a30d1a66b1e` against the settled rules in this job.

Acceptance (context only): `task check (exit 0; runner loopback-only namespace with local NXDOMAIN DNS)`


## Read

- `/tmp/pi-reviewer-0523-r0_t4n6e/diff.patch` - patch
- `internal/read/fetch.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/egress/site.go` - source at review head
- `internal/egress/egress.go` - source at review head
- `internal/read/fetch_test.go` - frozen test at review head
- `internal/cli/read_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
