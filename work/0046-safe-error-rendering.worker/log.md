---
status: done
---
## State
Done: `internal/read/fetch.go` now renders every named error URL through one helper (`targetName`: `scheme://host[:port]/path[?query]`, no userinfo, no fragment, canonical `/` for a path-less target). Hostless/opaque `Location` values are refused as `redirect_blocked` with an empty `Target` and the referring URL in the message. The four frozen cases are green; all previously green fetch cases remain green; `go build ./...`, `go vet ./...`, `gofmt -l .` (empty) and `go test ./... -count=1` pass.
Blocked: -
## Work
- read: `work/0046-safe-error-rendering.worker/job.md` - the task.
- read: `internal/read/fetch.go` - all error constructions before editing.
- read: `internal/read/fetch_test.go` (whole file) - the four failing cases, the named green neighbours, and the shared helpers, to pin exact expected `Target`/`Message` shapes.
- read: `internal/egress/egress.go` (beyond `## Read`) - needed to confirm `NewRequest`'s error text and whether it could carry URL/transport detail before replacing its raw `err.Error()` message.
- changed: `internal/read/fetch.go` - `targetName` now keeps the query, drops userinfo and fragment, and canonicalises an empty path to `/` (covers `TestFetchHostOnlyLocationCanonical`, `TestFetchTargetKeepsQueryDropsFragment`); it returns `""` for a hostless URL so raw input is never a fallback.
- changed: `internal/read/fetch.go` - the redirect branch refuses `perr != nil || next.Hostname() == ""` through `badLocationRefusal`, giving `redirect_blocked`, empty `Target`, and a message naming only the rendered referring URL (covers `TestFetchOpaqueLocationRefusedCleanly`; the malformed-Location path already did this).
- changed: `internal/read/fetch.go` - every remaining URL-naming message uses `targetName` instead of `u.Redacted()`/raw `%v`: private-address `blocked_target`, transport `unreachable`, request-build `unreachable`, body-read `unreachable`, `http_error`, `too_large`, and the hop-limit message now also names the rendered target (covers `TestFetchUnreachableMessageHasNoUserInfo`; no raw `*url.Error` text anywhere).
- changed: `internal/read/fetch.go` - the initial unparseable-input `unreachable` message no longer echoes `%q` of the raw caller URL (a malformed URL can carry credentials; no rendered target exists, so no URL text is emitted).
- changed: `internal/read/fetch.go` - doc comments on `Error.Target` and `badLocationRefusal` updated to state the rendered/empty-target rule; `badLocationRefusal`'s wording now covers hostless as well as unparseable targets (still no raw Location text).
- ran: `gofmt -l . && go build ./... && go vet ./... && go test ./internal/read/ -count=1 -run 'TestFetch' -v` -> all 23 `TestFetch*` cases PASS (including the four named failing cases and all named green neighbours); no gofmt/build/vet output.
- ran: `echo "gofmt:[$(gofmt -l .)]" && go build ./... && echo "build:ok" && go vet ./... && echo "vet:ok" && go test ./... -count=1` -> `gofmt:[]`, `build:ok`, `vet:ok`, every package `ok` (cli, config, egress, read, search, state), no failures.
