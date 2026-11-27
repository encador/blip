---
agent: reviewer
files: []
---

# 0043 — review of fix-forward 0042 (task 1 findings)

## Why

Architect job 0038, task 1 fix-forward: worker 0042 closed the three
in-scope findings of review 0041 (guard gap for unspecified addresses,
status-before-body order, redacted `Target`). The patch below is the
whole fix diff; you review it against the frozen contract.

## Do

Review the patch for contract violations and defects: behaviour that
contradicts the frozen tests or the fix rules below, and any regression
it opens in the neighbouring pins.

## Uncovered

Report as `## Uncovered` any case the patch's behaviour implies but no
frozen test pins — name the behaviour and the place in the patch.

## Do not

- Nothing beyond your role file.

## Read

- `/tmp/0042/diff.patch` — the whole fix diff (range 0238a5d..1a44a1f:
  `internal/egress/site.go`, `internal/read/fetch.go`).
- The tests the patch must satisfy: `internal/egress/egress_test.go`
  (`TestSiteClientRefusesUnspecifiedWithoutAllow` and the guard cases
  around it), `internal/read/fetch_test.go`
  (`TestFetchHTTPErrorWinsOverTooLarge`, `TestFetchRedactsTargetCredentials`,
  and the neighbouring pins `TestFetchRefusesCrossSiteHop`,
  `TestFetchRefusesProtocolRelativeHop`, `TestFetchTooLarge`,
  `TestFetchExactlyAtBodyCap`).
- The source files the patch touches (for context around the hunks).

The acceptance the architect ran (you do not run it): `go build ./...`,
`go vet ./...`, `gofmt -l .`, `go test ./... -count=1` — fully green.

Fix rules the patch implements: the private-address guard refuses
unspecified (0.0.0.0, ::) like loopback/private/link-local, wrapping
`ErrPrivate`, unless `allowPrivate`; a non-2xx final response is
`http_error` with its `Status` before any body is read (the 5 MiB cap
never applies to it); a refused hop's `Target` is the redacted form of
the resolved target URL (credentials stripped, host still named);
`NewSiteWithTimeout`'s doc comment now states the decided behaviour
(client `Timeout` 0, chain budget is the caller's context, `total`
signature-only). No other behaviour may change.

## Write

- Your own log beside this job; nothing else.

## Done when

- Every finding names a file, a line range in the patch and the contract
  or test it contradicts; every uncovered behaviour is a named case.

## Stop if

- The patch does not apply cleanly to the named range.
