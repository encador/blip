---
agent: reviewer
files: []
---

# 0045 — review of fix-forward 0044 (task 1, second round)

## Why

Architect job 0038, task 1: worker 0044 closed the two findings of
review 0043 (userinfo never survives in `Target`/`Message`; a malformed
`Location` is refused without echoing raw text). The patch below is the
whole fix diff; you review it against the frozen contract.

## Do

Review the patch for contract violations and defects: behaviour that
contradicts the frozen tests or the fix rules below, and any regression
it opens in the neighbouring pins — especially the new
`isBadLocationError` string-scoped routing, which reclassifies a
`net/http` parse failure as `redirect_blocked`.

## Uncovered

Report as `## Uncovered` any case the patch's behaviour implies but no
frozen test pins — name the behaviour and the place in the patch.

## Do not

- Nothing beyond your role file.

## Read

- `/tmp/0044/diff.patch` — the whole fix diff (range ba06e98..790e13b:
  `internal/read/fetch.go`).
- The tests the patch must satisfy: `internal/read/fetch_test.go` —
  `TestFetchRedactsUserInfoEntirely`,
  `TestFetchUnparseableLocationHidesRawTarget`,
  `TestFetchRedactsTargetCredentials`,
  `TestFetchHopLimitRedactsCredentialedTarget`,
  `TestFetchRefusesCrossSiteHop`, `TestFetchUnreachable`,
  `TestFetchHTTPErrorWithTruncatedBody`.
- `internal/read/fetch.go` (for context around the hunks).

The acceptance the architect ran (you do not run it): `go build ./...`,
`go vet ./...`, `gofmt -l .`, `go test ./... -count=1` — fully green.

Fix rules the patch implements: every refusal path (refused hop,
hop-count exhaustion, malformed `Location`) names a target as
`scheme://host[:port]/path` with **all** userinfo removed, and the hop
count stays in the message; a malformed `Location` — whether the
fetcher's own parse fails or `net/http` fails it before
`CheckRedirect` — is `redirect_blocked` with an empty `Target` and a
message naming only the referring URL, never raw header text. No other
behaviour may change: unreachable remains the mapping for genuine
transport failures (`TestFetchUnreachable`, 
`TestFetchHTTPErrorWithTruncatedBody` must stay green).

## Write

- Your own log beside this job; nothing else.

## Done when

- Every finding names a file, a line range in the patch and the contract
  or test it contradicts; every uncovered behaviour is a named case.

## Stop if

- The patch does not apply cleanly to the named range.
