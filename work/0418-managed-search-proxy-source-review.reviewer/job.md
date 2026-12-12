---
agent: reviewer
files: []
---

## Why

Source slice of Task 2. Instance up only: --proxies > --proxy > pool env > URL env; validate only the winner, blank env unset and blank flag invalid, help wins. Regular file ≤1 MiB, one trimmed unauthenticated SOCKS5/SOCKS5h URL per line (skip blanks; keep order/spelling), explicit numeric port, no userinfo or other URL components; redacted invalid_flag errors name selector/physical line. No endpoint validation traffic. Pool I/O only on cold creation before progress, settings, pull or HTTP. No input on cold creation keeps the original bytes and status. Cold create uses stock outgoing.proxies all://, a read-only 0644 bind, separate secret and actual SHA-256 label. Only the installed lexical absolute path or single validated URL is persisted and reported. Same/no source reuses without reading the file; a different source on healthy state refuses before HTTP with refresh hint. Managed doctor/search verify actual digest, current defaults and source-bound installed shape, not the original pool file. Down ignores env and rejects the flags; unmanaged behavior unchanged.

Runner measured task check green. Committed binary passed the single bounded normal rootless smoke: ordered 30-entry pool, path-only output, usable probe with seven exact enabled outcomes and four successes (three allowed engine failures), unchanged bare/same-path reuse, offline diagnosis, mismatched path refusal, explicit one-entry refresh, and complete teardown. Review offline only; no live commands or private fixtures. Test patch is reviewed separately.

## Do

Review `780d4d8a8f9c8d0646e989ca9d2057b84e369ac2..73683650e601e9c293330c58dd4a6301bbc948d8` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/0416/pi-reviewer-0418-r5oxfrex/diff.patch` - patch
- `internal/proxyconfig/config.go` - source at review head
- `internal/cli/instance.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/instance/instance.go` - source at review head
- `internal/state/state.go` - source at review head
- `internal/cli/instance_test.go` - frozen test at review head
- `internal/cli/doctor_test.go` - frozen test at review head
- `internal/cli/search_test.go` - frozen test at review head
- `internal/cli/cli_test.go` - frozen test at review head
- `internal/state/state_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
