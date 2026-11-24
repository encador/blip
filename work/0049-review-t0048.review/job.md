---
agent: reviewer
files: []
---

# 0049 — review of fix-forward 0048 (safe error rendering)

## Why

Architect job 0038: worker 0048 closed the two findings of review 0047
(the constructor's error echoed raw input; `final_url` carried
userinfo). The patch below is the whole fix diff; you review it against
the frozen contract.

## Do

Review the patch for contract violations and defects: behaviour that
contradicts the frozen tests or the fix rules below, and any regression
in the neighbouring pins — especially the new `finalURLName` helper's
split from `targetName` (fragments kept in one, dropped in the other).

## Uncovered

Report as `## Uncovered` any case the patch's behaviour implies but no
frozen test pins — name the behaviour and the place in the patch.

## Do not

- Nothing beyond your role file.

## Read

- `/tmp/0048/diff.patch` — the whole fix diff (range bdcb53b..6f20e39:
  `internal/read/fetch.go`).
- The tests the patch must satisfy: `internal/read/fetch_test.go` —
  `TestNewFetcherRejectsBadURLCleanly`, `TestFetchFinalURLStripsUserinfo`,
  `TestNewFetcherRejectsBadURL`, `TestFetchFollowsSameHostRedirect`,
  `TestFetchTargetKeepsQueryDropsFragment`,
  `TestFetchUnreachableKeepsQueryDropsFragment`,
  `TestFetchUnreachableNamedURLRendered`.
- `internal/read/fetch.go` (for context around the hunks).

The acceptance the architect ran (you do not run it): `go build ./...`,
`go vet ./...`, `gofmt -l .`, `go test ./... -count=1` — fully green.

Fix rules the patch implements: `newFetcher`'s validation error names
the 1-based index of the failing named URL and the reason, never raw
input or parser text; `FinalURL` renders via a helper that clears
userinfo and keeps path, query and fragment; error targets still render
via `targetName` (no userinfo, no fragment, query kept). No other
behaviour may change.

## Write

- Your own log beside this job; nothing else.

## Done when

- Every finding names a file, a line range in the patch and the contract
  or test it contradicts; every uncovered behaviour is a named case.

## Stop if

- The patch does not apply cleanly to the named range.
