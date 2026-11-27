---
status: done
---
## State
Done: `TestReadPositionalURLTrimmed` green; the two neighbour cases still green; `go build ./...`, `go vet ./...`, `gofmt -l .` (empty output) and `go test ./... -count=1` all clean.
Blocked: -
## Work
- read: `internal/cli/read.go` - the positional/stdin URL assembly in `readNamedURLs`; the positional loop returned `args` verbatim while the stdin branch applied `strings.TrimSpace` per line, which is the asymmetry the case pins.
- read: `internal/cli/read_test.go` - `TestReadPositionalURLTrimmed` (padded positional must resolve and report the trimmed `url`), plus the two neighbours that must stay green (`TestReadBadNamedURLRefused`, `TestReadMalformedInMultiFailsWholeCall`).
- read: `internal/read/fetch.go` (beyond `## Read`, to check what a trimmed positional reaches) - `NewFetcher` -> `newFetcher` -> `parseHTTPURL` rejects any non-http(s) input, which is what makes `"not a url"` stay an `invalid_flag` (exit 2) after trimming.
- changed: `internal/cli/read.go` - the positional branch of `readNamedURLs` now applies `strings.TrimSpace` to each argument into a fresh slice, so a shell-padded positional reaches `read.NewFetcher` in its trimmed form, the same form stdin lines already took; the comment records that trimming does not rescue a malformed URL.
- ran: `go test ./internal/cli/ -run 'TestReadPositionalURLTrimmed|TestReadBadNamedURLRefused|TestReadMalformedInMultiFailsWholeCall' -count=1` before the change -> FAIL, `read_test.go:411: read: exit code 2, want 0`.
- ran: same command after the change, `-v` -> PASS on all three (`TestReadBadNamedURLRefused`, `TestReadMalformedInMultiFailsWholeCall`, `TestReadPositionalURLTrimmed`).
- ran: `go build ./...` -> OK (no output).
- ran: `go vet ./...` -> OK (no output).
- ran: `gofmt -l .` -> no files listed (count 0).
- ran: `go test ./... -count=1` -> ok for `internal/cli`, `internal/config`, `internal/egress`, `internal/read`, `internal/search`, `internal/state`; `no test files` for the root, `internal/build`, `internal/testutil`.

Note on scope: the change trims only; it does not drop positionals that trim to empty (stdin drops blank lines as part of splitting). An all-whitespace positional therefore still reaches `NewFetcher` as `""` and is refused as `invalid_flag` (exit 2) exactly as before - no pinned case covers it, and dropping it would be behaviour the job did not ask for.
