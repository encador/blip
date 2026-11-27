---
agent: worker
files:
  - internal/read/fetch.go
---

# 0048 — fix review 0047 findings (safe error rendering, fix-forward)

## Why

Review 0047 of the re-split task 0046 found two paths the single
rendering rule does not reach yet. The architect pinned them in 83b673a,
where exactly those two cases fail against the current implementation.
Everything else is green and stays untouched. This job closes the two.

## Do

**`internal/read/fetch.go`:**

- `NewFetcher`'s validation error never echoes the raw input: it names
  which named URL failed (its 1-based index in the argument list) and
  the reason ("not a usable http(s) URL"), nothing else. Pinned by
  `TestNewFetcherRejectsBadURLCleanly`.
- `FetchResult.FinalURL` on a followed hop reports the URL with the
  userinfo stripped and everything else intact — query **and fragment**
  (the fragment is informational and never transmitted; error targets
  still drop it, `final_url` keeps it). Pinned by
  `TestFetchFinalURLStripsUserinfo`.

The frozen cases you must turn green (the only ones currently failing):

`internal/read/fetch_test.go`: `TestNewFetcherRejectsBadURLCleanly`,
`TestFetchFinalURLStripsUserinfo`.

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- No other behaviour: every green case is frozen as it stands — notably
  `TestNewFetcherRejectsBadURL` (still green with a message that names
  neither input), `TestFetchFollowsSameHostRedirect`,
  `TestFetchUnreachableMessageHasNoUserInfo`,
  `TestFetchTargetKeepsQueryDropsFragment` (error targets keep dropping
  fragments — only `final_url` keeps them); nothing beyond your role
  file.

## Read

- `internal/read/fetch.go` — `newFetcher`'s validation error and the
  FetchResult construction.
- `internal/read/fetch_test.go` — the two failing cases and the green
  neighbours named above.

## Write

- `internal/read/fetch.go`. Scratch in `/tmp/0048/`. Your own log beside
  this job.

## Done when

- The two named cases are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green.

## Stop if

- A green case must change to make a failing one pass — report it, do
  not trade pins.
- Anything this job does not decide (it is meant to have decided
  everything; if it has not, that is a stop, not an invention).
