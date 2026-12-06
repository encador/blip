---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Freeze M13 managed `instance.Up` behavior before implementation. Use existing test idioms, runtime.Fake, isolated state and real IPv4 loopback HTTP. The existing test file is the only test path allowed.

## Do

- Green: matching running record, direct 204: exact URL line, one GET /healthz, no mutation or state rewrite, and identical settings at 0600 retain bytes, aged mtime and mode.
- Red: same published port with each recorded URL variant (foreign host, HTTPS, path, query, fragment): exit 5 state_mismatch for URL disagreement, empty stdout, zero HTTP, no runtime/settings mutation, same state bytes. Existing wrong-port/malformed-URL controls green.
- Green: stopped record without published port and with noncanonical URL: pull → stop → remove → create → start and save/print new canonical URL after direct 204.
- Red: transient 302 to 200 /landing followed by direct 204, separately running and cold: exactly two GET /healthz, zero landing, exact URL line. Running must not mutate; cold has no state at direct 204 request and saves after success.
- Red: cold persistent 302 to 200 /landing: observable request and bounded caller deadline (not private timing knobs); no landing despite retries, exit 4 start_failed, empty stdout, stop then remove, no state record.
- Red: equal embedded bytes aged at 0600, cold and stale settings label recreate: 0644 at create and after success, same bytes and mtime (no replacement); observe old settings at stop/remove and pull-first order on recreate. Green: already-0644 equal bytes stay unchanged and existing differing-byte and write-failure controls stay green.

## Read

`internal/instance/instance_test.go` (existing cases/helpers), `internal/runtime/fake.go` (public fake behavior), `work/0334-managed-instance-correctness.architect/job.md` Task 1.

## Done when

Tests are gofmt-clean and each new subcase was run against the old implementation and matches its specified baseline for the intended reason. List test names, commands and measured outcomes in your own log; do not commit. Use /tmp/0335 for any scratch.

## Stop if

A required assertion cannot be implemented through public boundary observations or the single allowed test file.
