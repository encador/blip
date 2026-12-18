---
agent: writer
mode: tests
files:
  - internal/read/fetch_test.go
  - internal/cli/read_test.go
---

## Why

Freeze the M29 Task 2 offline behavioral contract before implementation. Same-origin Referer must keep the previous path and query but not userinfo or fragment; cross-origin sends none. Named/final payload URLs keep their respective fragments without userinfo; no redirect inherits Basic auth. Safe typed transport messages retain `unreachable`; confirmed gzip corruption is `invalid_response`, without altering routing or decoding.

## Do

Extend the existing behavioral tables/fixtures through Fetch and the public CLI. Measure fixtures against baseline first and record command, observed values/status, and intended reds. Use literal `"invalid_response"` in tests to avoid introducing an API seam. Pin message classes and safe redacted URL, not incidental sentence wording except the existing unknown and ambiguous fallbacks. Keep established controls.

- Credentialed loopback query/escaped source fragment, redirect with its own escaped fragment: same and cross origin; assert on-wire auth/Referer and named/final payload URLs. Baseline same-origin leaks fragment; cross-origin/auth/payload controls green. Existing similar cases can be extended.
- Closed loopback port, synthetic local NXDOMAIN (exercise direct `*net.DNSError` and pooled terminal target DNS if possible via the existing subprocess/local resolver fixture; replace the old ambient DNS refusal case if reused), untrusted loopback TLS cert, cancellation and deadline after the loopback handler has started (ensure each fixture has fresh synchronization; no race with earlier starts), plain short `Content-Length`. Expect `unreachable` and refusal/DNS/TLS/cancellation/timeout/interrupted-transfer messages; baseline generic. Include credentials/query/fragment in a failure and assert no raw detail. Keep the malformed non-Location header or similar unclassified generic control.
- Use existing gzip table/helper and fake SOCKS: valid, fully delivered malformed header long enough for gzip.ErrHeader, independently corrupted checksum, complete HTTP length with gzip trailer missing, identical gzip bytes with larger declared length. Confirm the last rotates through an available alternate, while the first three corruptions do not rotate and become `invalid_response` (baseline generic `unreachable`). Exercise header/checksum direct and in a single-proxy transparent route as well, and complete HTTP length with missing trailer on transparent route as the green ambiguous `unreachable` generic fallback. No encoding or decoder changes. Preserve valid gzip and existing controls.
- CLI exact streams/exits for single gzip corruption (5, empty stdout, one JSON line); mixed proxied failure/success preserves `proxy_url` and `proxy_rotations` with no body keys on failure, and exit 0/empty stderr. Avoid relying on randomized initial pool order (apply corruption equally whichever is initial and assert consistent routing/no rotation). Read help identifies the new exit-5 code.

## Read

- `internal/read/fetch{,_test}.go`, `internal/egress/site.go` (existing signals/fixtures), `internal/cli/{read,read_test,help}.go`
- `AGENTS.md`, `DESIGN.md` §7, `work/0511-read-stress-followups.architect/job.md` Task 2 and common smoke limits

## Done when

Only approved test files changed plus your log; no commits. Ensure `gofmt` is clean. Run targeted new/updated tests uncached and `task check` before returning, report intended reds and passing controls with statuses. Keep all new traffic loopback-only (local UDP DNS and local TLS/HTTP/SOCKS); no provider or live DNS. Disposable scratch under `/tmp/0518/0519`.

## Stop if

A fixture fails to produce the necessary stimulus on the real pipeline, a failing expectation is unrelated to Task 2, or approved scopes/limits prevent safe verification. Record evidence, do not change source or acceptance.
