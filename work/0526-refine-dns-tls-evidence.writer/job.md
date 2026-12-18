---
agent: writer
mode: source
files:
  - internal/read/fetch.go
---

## Why

Close two confirmed Task 2 diagnostic defects pinned in reviewed test freeze `a4a2769`: synthetic NXDOMAIN on a named SOCKS endpoint, with numeric loopback target, wrongly attributes the error to target DNS; direct net/http turns a plaintext HTTP answer received in the TLS handshake into `http.ErrSchemeMismatch` and the current classifier misses its TLS evidence. The runner reproduced both on the built candidate; offline gate red only for these pins.

## Do

In `internal/read/fetch.go` only: make the fixed DNS message neutral about whether the resolver was handling the target or a proxy (e.g. `DNS resolution failed`), retaining `targetName` for the requested URL. Treat `http.ErrSchemeMismatch` via `errors.Is` as TLS failure in the existing classifier. Use no new parsing/raw detail, preserve generic fallback and all route/guard/decode logic. Keep this a two-finding fix; no edits to frozen tests. Run targeted affected tests and `task check`; optional use existing runner scratch offline wrapper (`timeout --foreground 90s unshare -Urnm bash /tmp/0518/offline-gate.sh`) for full gate; it uses only loopback/local DNS, creates fresh readiness state, and prevents module downloads. No live traffic, installs or host changes. Record checks, no commits.

## Read

- `internal/read/{fetch,fetch_test}.go`, `internal/egress/site.go`, `AGENTS.md`
- `work/0511-read-stress-followups.architect/job.md` Task 2; `/tmp/0518/review-0523-repro.out` for both repros; `/tmp/0518/offline-gate.sh` if using offline wrapper

## Done when

Only `internal/read/fetch.go` and your log changed, and both red pins are now green with all existing controls unchanged.

## Stop if

Either fix needs more than the approved typed evidence or cannot be verified in scope; record the evidence.
