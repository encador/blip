---
agent: reviewer
files: []
---

## Why

Test-freeze review only; no product implementation in this return. In a 2-endpoint pool, valid gzip is advertised and decoded without rotation; gzip missing four trailer bytes with matching Content-Length yields the existing search invalid_response / read unreachable body diagnostic without rotation. The same bytes with Content-Length four greater rotate exactly the failed GET and return the alternate answer/spelling; decoded caps and uncompressed short body keep their outcomes. A terminal status must be acted on without consuming its failing body (keep last status on exhaustion). Read /first then /second then /later must hit first [/first,/second] then alternate [/second,/later], rotations [0,1,0], without constraining reuse. Trusted HTTP/2 pre-header failure must surface without same-route replay, preserving ALPN, authority and normal TLS verification. CLI mapped alias with padded first IPv4 spelling collapses to one listener attempt per URL, rotations zero, original trimmed spelling and multi-failure exit 7 with empty stderr; different ports stay distinct. Local-only fixtures; judge behavioral observable outcomes, scope, robustness and material case gaps.

Runner measured baseline: build/vet/format clean via `task check`, only decoder-only gzip in both commands (both incorrectly fetched alternate), H1 (first paths [/first,/second,/second,/later], alternate empty), H2 (two streams on first endpoint), and mapped alias (3 accepts vs 2) fail; all other packages/tests by skip filter, plus valid/short gzip subcases separately, pass. No source seam. Need not disapprove the expected red stage.

## Do

Review `0b2b89af50174cff32fe68a27e58765bfbc3b3ca..16c0aab9d35a9def278f7b2c79caff001047bc3f` against the settled rules in this job.

Acceptance (context only): `task check (baseline freeze: the five new regression groups alone are red)`


## Read

- `/tmp/pi-reviewer-0453-be1_4scc/diff.patch` - patch
- `internal/egress/egress_test.go` - source at review head
- `internal/search/search_test.go` - source at review head
- `internal/read/fetch_test.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/egress/egress.go` - source at review head
- `internal/search/search.go` - source at review head
- `internal/read/fetch.go` - source at review head
- `internal/proxyconfig/config.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
