---
status: done
---
## State
Done: both pinned cases green; `go build ./...`, `go vet ./...`, `gofmt -l .`
empty and `go test ./... -count=1` fully green.
Blocked: -
## Work
- read: internal/read/fetch.go (job) - `newFetcher` validation error, `Fetch` result construction, `targetName`.
- read: internal/read/fetch_test.go (job) - the two failing cases and the green neighbours they must not disturb (`TestNewFetcherRejectsBadURL`, `TestFetchFollowsSameHostRedirect`, `TestFetchUnreachableMessageHasNoUserInfo`, `TestFetchTargetKeepsQueryDropsFragment`, `TestFetchUnreachableKeepsQueryDropsFragment`).
- changed: internal/read/fetch.go - `newFetcher` error now names the 1-based argument index and the fixed reason only, never `raw` or the wrapped `parseHTTPURL` text (which carried scheme/input fragments); `err` is still used by the branch so no unused variable.
- changed: internal/read/fetch.go - `FetchResult.FinalURL` now uses new `finalURLName`, a copy of the final `url.URL` with `User` set to nil and `String()` applied, so query and fragment survive while userinfo is dropped; `targetName` is untouched, so error targets still drop the fragment and canonicalise the path.
- ran: `go build ./... && go vet ./... && test -z "$(gofmt -l .)"` -> GOFMT_OK (build and vet silent).
- ran: `go test ./internal/read/ -run 'TestNewFetcherRejectsBadURL|TestFetchFinalURLStripsUserinfo' -count=1 -v` -> PASS for all three matched cases (`TestNewFetcherRejectsBadURL`, `TestNewFetcherRejectsBadURLCleanly`, `TestFetchFinalURLStripsUserinfo`), `ok github.com/encador/blip/internal/read`.
- ran: `go test ./... -count=1` -> all packages ok, no failures.
