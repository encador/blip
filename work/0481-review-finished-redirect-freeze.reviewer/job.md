---
agent: reviewer
files: []
---

## Why

Review focused test-freeze correction only. Help must state cross-site redirects, app-wide behavior still limited to five redirects per URL across retries, URL credentials own request/not later hops/plain HTTP unencrypted, and resulting sanitized final_url. Confirm compact fact assertions require the right facts without requiring duplicate or unnatural wording. Egress replacement fixture must run on stock httptest loopback and refuse a later hop on the same host/different port with ErrOutsideRule. Runner `task check` confirmed the same 29 intended red parent/child rows (older read site allowlist/credential scope/help); egress/search green, diff clean.

## Do

Review `f05b9a697e1e786e7cec97a3b44f4e8cca56737b..8d7cf80ebaeedf463b1ee3aaf385db9cad5345a0` against the settled rules in this job.

Acceptance (context only): `task check (known red freeze); egress and search green`


## Read

- `/tmp/pi-reviewer-0481-bnvb_9nw/diff.patch` - patch
- `internal/cli/read_test.go` - source at review head
- `internal/egress/egress_test.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/cli_test.go` - source at review head
- `internal/egress/site.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
