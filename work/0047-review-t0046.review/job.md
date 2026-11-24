---
agent: reviewer
files: []
---

# 0047 — review of re-split task 0046 (uniform safe error rendering)

## Why

Architect job 0038, task 1 re-split after three rounds of the same
finding: worker 0046 implemented one rendering rule for every error
path. The patch below is the whole task diff; you review it against the
frozen contract. This is the round that should be exhaustive: the task
exists precisely because path-by-path fixes kept missing paths.

## Do

Review the patch for contract violations and defects: any error message
construction that bypasses the single rendering rule, any path where
raw text (transport errors, `Location` headers, opaque URLs, caller
input) can still reach `Target` or `Message`, and any regression in the
green pins.

## Uncovered

Report as `## Uncovered` any case the patch's behaviour implies but no
frozen test pins — name the behaviour and the place in the patch.

## Do not

- Nothing beyond your role file.

## Read

- `/tmp/0046/diff.patch` — the whole task diff (range f6c7ee1..1db6e90:
  `internal/read/fetch.go`).
- The tests the patch must satisfy: `internal/read/fetch_test.go` —
  all 23 `TestFetch*` cases, especially the safe-rendering pins:
  `TestFetchUnreachableMessageHasNoUserInfo`,
  `TestFetchHostOnlyLocationCanonical`,
  `TestFetchOpaqueLocationRefusedCleanly`,
  `TestFetchTargetKeepsQueryDropsFragment`,
  `TestFetchMalformedLocationAfterHop`,
  `TestFetchUnparseableLocationHidesRawTarget`,
  `TestFetchRedactsUserInfoEntirely`,
  `TestFetchRedactsTargetCredentials`,
  `TestFetchHopLimitRedactsCredentialedTarget`,
  `TestFetchPrivateGuard`, `TestFetchUnreachable`,
  `TestFetchHTTPError`, `TestFetchTooLarge`.
- `internal/read/fetch.go` (for context around the hunks).

The acceptance the architect ran (you do not run it): `go build ./...`,
`go vet ./...`, `gofmt -l .`, `go test ./... -count=1` — fully green.

Render rules the patch implements: the target form is
`scheme://host[:port]/path[?query]` with no userinfo and no fragment
(query kept so a refused target stays fetchable; fragment never
transmitted); an empty path canonicalises to `/`; a hostless or
unparseable target is not named at all — `redirect_blocked`, empty
`Target`, message naming the referring URL; every URL-naming message
renders through the one helper, and no message embeds raw
transport-error or `Location` text; a mis-classified malformed
`Location` may degrade to `unreachable` but never to a raw-text leak.

## Write

- Your own log beside this job; nothing else.

## Done when

- Every finding names a file, a line range in the patch and the contract
  or test it contradicts; every uncovered behaviour is a named case.

## Stop if

- The patch does not apply cleanly to the named range.
