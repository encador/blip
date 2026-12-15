---
agent: reviewer
files: []
---

## Why

Review CLI, input resolver, help and the material test patch. The precedence is true --no-proxy > --proxies FILE > --proxy URL > BLIP_PROXIES > BLIP_PROXY > host route. False leaves normal precedence. True skips lower inputs and pool reads but the ordinary flag parser still rejects syntax errors. Blank env is unset; a blank or invalid winning flag is an error (2 invalid_flag), source and bad pool line as applicable but not sensitive path/endpoint. Keep existing validation (regular pool <=1 MiB, trimmed nonblank valid unauthenticated SOCKS5 endpoints, whole winning pool validated before uniform selection); all four retired names ignored. Help is local with invalid inputs, one shared definition of each env input, both command sections state flags/precedence and are verbatim in composed help. Read retains selected proxy_url on success and multi-URL failed entries, no proxy_url for direct; search does not disclose its routed endpoint or change its payload.

Measured `task check` and race tests green in a loopback-only namespace. Frozen CLI tests were red only on old flag/env/help behavior. Built candidate was additionally exercised in a private TLS/HTTP2/SOCKS lab: 13 search precedence success cases with exact route counters (incl. --no-proxy with both flags and both envs, false, and next invocation restoring env), invalid winner and invalid-input help made no local connections, accepted any one entry for the multi-pool test, no proxy disclosure. Read retained same-origin TLS redirect/Referer and proxied versus direct metadata. Search wire/transport source is a separate review slice; the named tests intentionally use a canceled search context for validation, not wire coverage.

## Do

Review `ee95200c15c9e9006589497bfe80ffae76224010..fe3e3174c6c37ddc7acd83d8266aa3d45edb4983` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0440-i5qr9vd0/diff.patch` - patch
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/cli/search.go` - source at review head
- `internal/cli/search_test.go` - source at review head
- `internal/proxyconfig/config.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
