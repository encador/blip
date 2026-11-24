---
status: done
---
## State
Done: `usableHTTPURL` in `internal/cli/cli.go` now checks `u.Hostname() != ""` instead of `u.Host != ""`, so `http://:8080` (port, no host) and `https:///q` (path, no host) are rejected as `invalid_flag` exit 2. `go build ./...` clean, `go test ./...` green, and the frozen case `TestPortOnlyURLFlagIsInvalidFlag` passes; no other case regressed.
Blocked: -
## Work
- read: `work/0008-fix-port-only-url.worker/job.md` — the task itself.
- read: `internal/cli/cli.go` — located `usableHTTPURL` (the host check at the end of the function) and the `Run` gate at `fs.Changed("url") && !usableHTTPURL(*url)`.
- read: `internal/cli/config_test.go` — the frozen case `TestPortOnlyURLFlagIsInvalidFlag` (line 150) plus its neighbours (`TestURLFlagWithoutHostIsInvalidFlag`, `TestEmptyURLFlagIsInvalidFlag`, `TestBadURLFlagBeatsEnv`, `TestPathOnlyHTTPSURLFlagIsInvalidFlag`, `TestMalformedBracketHostURLFlagIsInvalidFlag`) to see what the same predicate must keep rejecting.
- changed: `internal/cli/cli.go` — `usableHTTPURL` returns `u.Hostname() != ""` instead of `u.Host != ""`. `u.Host` is `":8080"` for `http://:8080`, which is non-empty, so the port-only URL previously passed validation and fell through to `notImplemented`. `u.Hostname()` parses the host out of `Host` and is empty when only a port is present, which is exactly the intended contract. Nothing else was touched (the surrounding doc comment still reads correctly: the function requires a non-empty host).
- ran: `go test ./internal/cli/ -run 'TestPortOnlyURLFlagIsInvalidFlag'` -> FAIL before the change, `config_test.go:158: error code "not_implemented", want "invalid_flag"` — confirms the reported bug and that the case really was failing for the stated reason.
- ran: `go build ./...` -> clean (echoed BUILD_OK), after the change.
- ran: `go test ./...` -> `ok github.com/encador/blip/internal/cli 0.002s`, `ok .../internal/config (cached)`, `ok .../internal/state (cached)`, two `[no test files]` packages; no failures.
- ran: `go test ./internal/cli/ -run 'TestPortOnlyURLFlagIsInvalidFlag|TestURLFlagWithoutHost|TestPathOnly|TestEmptyURLFlag' -v` -> all four PASS, including the frozen case; the port-only, host-less, path-only and empty-flag behaviours all still classify as `invalid_flag`.
