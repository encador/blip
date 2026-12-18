---
agent: writer
mode: tests
files:
  - internal/read/fetch_test.go
  - internal/cli/read_test.go
---

## Why

Freeze the M29 Task 2 offline behavior with the smallest public boundary coverage. All fixture classes were measured through real Fetch/CLI in discarded writer job 0519, and the runner reproduced its intended reds. Reuse the measurements, not the duplication. Write a fresh focused diff (aim ~250 added lines; justify additional scaffolding with evidence).

## Do

- CLI only for redirect combo: adapt existing `TestReadStripsUserinfoFromPayload` or add one table (same-origin with relative Location, cross-origin using second loopback port; same handler/assertions). Credentialed source query and escaped fragment, Location with independent escaped fragment. Pin `url`/`final_url`, first-hop Basic auth, no inherited Basic auth, exact Referer path/query vs none. Do not duplicate this matrix in Fetch.
- Fetch: extend `TestFetchGzipBodyOutcomes` to cover direct, single SOCKS and two-entry SOCKS cases with common fixture/assertions. Valid control, bad header, bad checksum on all routes; existing complete framed truncated trailer goes `invalid_response`, identical wire shortfall still rotates, and ambiguous transparent missing trailer keeps exact generic `unreachable`. Alternate untouched for confirmed corruption, even though available. Use `"invalid_response"` literal (no API scaffold). For message markers operate on diagnostic beyond target, so fixture path cannot satisfy the assertion. CLI: pin one corruption on direct (exit 5, empty stdout, one stderr JSON object), one mixed pool result (exit 0, empty stderr, routing metadata, failure entry has no body keys; both fake proxy endpoints behave equivalently so random order is fine). Add `invalid_response` to the existing help exit-5 test, not another test for that same line.
- Fetch diagnostics: extend existing unreachable credential/query/fragment assertions for refused connection. Use local TLS with untrusted cert, plain short Content-Length (httptest handler that sets length and writes fewer bytes suffices or reuse raw fixture), cancellation and deadline in a single table using independently synchronized loopback handlers after request start. Pin relevant class and safe redacted target, not incidental sentence wording. Existing malformed unrelated header test stays green as unclassified fallback. Reuse the existing local DNS subprocess `TestFetchIDNChild` and `newTestDNSServer` (allow empty endpoint selection for direct as needed; do not copy the child body), replace ambient lookup in `TestFetchRouteTerminalRefusals` with controlled NXDOMAIN case and check messages direct and pooled (pooled never attempts SOCKS). No public DNS added.
- Before finishing use narrow uncached tests and record exact measured baseline failures and green controls for your fixtures; use previous 0519 evidence where setup matches. Format check. No code changes or commits by you. Only loopback HTTP/TLS/SOCKS/local DNS. Scratch `/tmp/0518/0520`.

## Read

- `work/0511-read-stress-followups.architect/job.md` Task 2 and common smoke limits, `work/0519-read-fetch-failure-pins.writer/log.md` baseline measurements
- `internal/read/{fetch,fetch_test}.go`, `internal/cli/{read,read_test,help,cli_test}.go`, `internal/egress/site.go` for existing fixture/contract context

## Done when

The two approved test files pin the case list, measured intended reds on current source and green controls, with minimal new harness and no duplicated scans at two boundaries. Only allowlisted files and your log changed.

## Stop if

An approved fixture cannot be produced through the public pipeline or needs scope expansion; record what prevented it.
