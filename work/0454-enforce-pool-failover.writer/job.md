---
agent: writer
mode: source
files:
  - internal/egress/site.go
  - internal/search/search.go
  - internal/read/fetch.go
  - internal/proxyconfig/config.go
---

## Why

Implement the reviewed M25 Task 1 freeze: `task check` was red only on decoder-only gzip (search + read), H1/H2 same-route read replay, and mapped IPv4 loopback alias. This is local HTTP client behavior, not a retry-policy redesign.

## Do

Only the exact listed four implementation files. In egress's shared body reading and search do/doRoute and read Fetch, while an alternate exists explicitly request gzip to obtain the framed stream, then retain bounded successful decoding and attribute interruptions at the framed body boundary before gzip (layer provenance, not merged error equality; unknown errors are terminal). Use existing HTTP/gzip support, no whole encoded buffer. Status (and read redirect) decision precedes any body consumption, cap decoded bytes, preserve diagnostics, cancellation/expiry, and no-alternate behavior. Keep search's completed undecodable-by-parser page rotation separate. In read's per-hop attempt with an alternate, use the same single-exchange net/http ClientConn mechanism as search (H1 and H2) with the guarded read SOCKS dialer, read's target-address iteration, and verified TLS + correct request authority. Close dedicated connection when its body is closed or on pre-response failure; check redirect handling, malformed Location, hop count, locality/no rotation, Referer, userinfo/authority behavior, and sticky route. Preserve normal http.Client.Do with no alternate. No cache and no config beyond what supports this contract. In proxyconfig endpointKey, unmap mapped IPv6 only for dedup key: don't resolve or change original trimmed reporting or dial spelling, same/different ports unchanged. Preserve existing attempt and time budgets.

## Read

- `work/0449-pool-failover-contract.architect/job.md` Task 1, full contract including acceptance case table.
- Scoped files, `internal/egress/egress.go`, the frozen tests `internal/{egress/egress,search/search,read/fetch,cli/read}_test.go`; Go `net/http` ClientConn/gzip APIs as needed.

## Done when

`task check` green with frozen tests unchanged. Report design and checks, and gofmt your source files. Only edit scoped source and own log, no git commit. Scratch under `/tmp/0450/`; no live services.

## Stop if

Required behavior cannot be delivered with the listed files or would require changing scoped acceptance; report precise evidence without expanding scope.
