---
agent: writer
mode: tests
files:
  - internal/read/fetch_test.go
---

## Why

Pin a batched Task 2 correction at the Fetch boundary. On candidate 088168f (and current records-only child), runner reproduced: a numeric loopback target via `socks5://missing-proxy.invalid:1080` using synthetic NXDOMAIN yields exit 4 `unreachable` but wrong `target DNS name could not be resolved`; a loopback listener returning an HTTP status line to TLS ClientHello yields exit 4 but unknown `the request failed` although net/http uses `ErrSchemeMismatch`. Both need fixed safe class messages. Existing cert TLS, direct and pooled target DNS and generic fallback expectations stay.

## Do

Add the two focused behavior pins to the existing diagnostic tables, reuse existing controls/helpers. DNS: reuse local resolver child (one fake proxy hostname with an NXDOMAIN result, numeric loopback target, no public DNS), assert `unreachable`, DNS class beyond target with no untrue target attribution (or phrase naming target DNS), and single proxy routing/zero rotations. TLS: disposable raw loopback listener receives ClientHello then sends an ordinary HTTP response so direct net/http maps the sentinel; `unreachable` with TLS class and no raw scheme-mismatch error text. Bound listener and tests, no unnecessary duplicated setup. Preserve existing tests. Record targeted measured reds and green controls. Scratch only under `/tmp/0518/0524`; no commits.

## Read

- `internal/read/{fetch,fetch_test}.go`, `internal/egress/site.go`, `AGENTS.md`
- `work/0511-read-stress-followups.architect/job.md` Task 2; `/tmp/0518/review-0523-repro.out` and `/tmp/0518/review-repro.py` for observed artifact repro

## Done when

Only `internal/read/fetch_test.go` and your log changed; targeted reds fail for the reasons above and unrelated controls pass. `gofmt` clean.

## Stop if

Fixture cannot produce described classes without host/network configuration changes; record evidence.
