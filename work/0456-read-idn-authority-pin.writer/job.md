---
agent: writer
mode: tests
files:
  - internal/read/fetch_test.go
---

## Why

0455 identified and runner confirmed a regression in preserved read authority semantics on cbdbd78: with isolated DNS exposing only `xn--caf-dma.example` and trusted cert for it, `https://café.example/x` passes through a single proxy (numeric CONNECT, HTTP/2, ASCII Host/SNI) but pool with alternate fails unreachable before contacting either proxy. The original M25 pins are green; pin IDN compatibility before the fix.

## Do

Use only the listed test file and existing trusted TLS/subprocess and SOCKS fixtures. Prefer a small local Unicode-host spelling that maps to `localhost`, e.g. `ｌocalhost` via the same IDNA mapping, if measured through normal Go Client.Do and the real SOCKS fetch path; avoid external DNS and platform config changes. An equivalent synthetic A-label-only resolver fixture is fine if simpler. Verify successful single-proxy baseline and expected same success through pool: checked numeric target, HTTPS/normal TLS, expected Host/SNI, request/payload, no alternate contacts or rotation. Assert red is specifically pooled authority normalization. Do not edit source or soften the existing contract. Write only the listed test and your log; no commit. Use scratch under `/tmp/0450/`.

## Read

- `internal/read/fetch_test.go` (especially trusted HTTP/2 fixture), `internal/read/fetch.go`, `work/0449-pool-failover-contract.architect/job.md` Task 1 read authority requirement.

## Done when

Focused control green and pool case independently red for the normalized-authority regression; report `task check` outcome and measured fixture behavior.

## Stop if

A reliable local fixture cannot be made in the test scope; describe measured limits.
