---
agent: writer
mode: tests
files:
  - internal/egress/egress_test.go
  - internal/search/search_test.go
  - internal/read/fetch_test.go
  - internal/cli/read_test.go
---

## Why

Freeze M25 Task 1 at the real local HTTP/TLS/SOCKS and CLI boundaries. The M24 baseline confuses gzip decoder EOF with a short HTTP transfer, retries a pre-header read on the same endpoint, and counts mapped loopback aliases twice. The interrupted 0451 dispatch left no test changes.

## Do

Use only the four listed test files, existing boundary fixtures, and synthetic local services. For search and read: valid gzip control, identical gzip missing four trailer bytes with matching vs four-too-large Content-Length; pin gzip advertisement, body-read taxonomy and no rotation for decoder-only failure, exactly one alternate GET with winning payload/spelling for wire shortfall. Preserve plain short body and decoded size cap cases, including a compressed size-cap control. With terminal statuses and failing bodies, exercise success through the alternate and distinct last status when exhausted; make status-before-body observable. For read, pin /first, /second (close before headers on first endpoint even on a fresh tunnel; trap same-endpoint replay), then /later through winner; paths/payloads, endpoints and rotations [0,1,0], no successful tunnel counts. Demonstrate baseline replay. Use a trusted HTTP/2 fixture for a before-header failure, preferably REFUSED_STREAM with a same-route trap, and a healthy HTTP/2 alternate with normal hostname verification. Keep existing redirect-hop/refusal/no-fallback/cancellation green. At CLI boundary, pad first IPv4 loopback spelling and add mapped alias at same port; two read URLs each report first trimmed spelling, 0 rotations, one listener accept each, exit 7 and empty stderr. Show different ports are distinct, independent of order. Remove or update obsolete equality-only helper test if necessary; tests must pin public behavior, not helper internals. Do not modify source, commit, use a live service or use a real user's pool. Write any scratch under `/tmp/0450/` and update only your worker log besides the allowed tests.

## Read

- `work/0449-pool-failover-contract.architect/job.md`, Task 1, especially its fixture table.
- Scoped test files and corresponding Go implementation; `internal/proxyconfig/config.go` for selection/spelling and existing search HTTP/2 and CLI TLS fixture idioms.

## Done when

Run `task check` against the baseline; measure fixture assumptions and show independent intended failures for decoder-only gzip, read replay, and alias dedup, with relevant controls and existing tests green. Log commands, counts, outcomes and fixture limits.

## Stop if

A required case cannot be produced at the existing boundaries or requires a change outside the test allowlist. Report the narrow issue and evidence; leave source untouched.
