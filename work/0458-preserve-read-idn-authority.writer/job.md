---
agent: writer
mode: source
files:
  - internal/read/fetch.go
---

## Why

The new with-alternate read hop dials raw Unicode unlike ordinary net/http, breaking a previously accepted address. Built `cbdbd78` in a no-route namespace: Unicode IDN URL failed pool exit 4 with no DNS/CONNECT/GET, same explicit single endpoint passed with checked numeric CONNECT and trusted h2 A-label Host/SNI. Frozen TestFetchPoolPreservesIDNAAuthority is red only on pool with alternate.

## Do

Only `internal/read/fetch.go`. Restore net/http canonical dial-address authority semantics for each ClientConn hop: preserve ASCII and use `idna.Lookup.ToASCII` for non-ASCII hostname with the same fallback on conversion error. Preserve request URL and Host/Referer, ports, TLS verification and SNI, route policy, the single exchange, and no-alternate path. Do not modify site validation, add a compatibility path that replays, alter tests or dependencies, or commit. Update only your log besides source; set its result status.

## Read

- `internal/read/fetch.go` doHop/effectivePort, `internal/read/fetch_test.go` focused IDN pin and H2 retry fixture, Go `net/http/transport.go` canonicalAddr/idnaASCIIFromURL and `net/http/request.go` idnaASCII.

## Done when

IDN pooled control passes exactly like the single-proxy case and `task check` is green; report actual checks.

## Stop if

Required compatibility would require changing scope or preserved routing/TLS semantics.
