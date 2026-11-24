---
status: done
---
## State
Done: all three stubs in `internal/egress/egress.go` implemented; `golang.org/x/net` (idna, with its `x/text` dependency) added to `go.mod`/`go.sum`; `go build ./...` clean and `go test ./...` green, including all six frozen cases in `internal/egress/egress_test.go`.
Blocked: -
## Work
- read: `work/0010-egress-client.worker/job.md` (the job), `internal/egress/egress.go` (stubs and exact signatures), `internal/egress/egress_test.go` (frozen acceptance), `go.mod`.
- read: `internal/build/build.go` - outside `## Read`, needed for the `User-Agent` source; `build.Version` is a `var` defaulting to `"dev"`, so the UA is `"blip/"+build.Version`.
- changed: `internal/egress/egress.go` - implemented `Rule.Allows` (both sides through `idna.Lookup.ToASCII`, trailing dot stripped, lowercased, then compared; empty host never matches), `New` (explicit `&http.Transport{Proxy: nil, DialContext: ...}` whose dialer splits host/port with `net.SplitHostPort`, refuses out-of-rule hosts with an error before any `DialContext` call, and dials a plain `&net.Dialer{}` - no timeouts set, per the job), and `NewRequest` (`http.NewRequestWithContext` plus `User-Agent: blip/<version>`).
- changed: `go.mod` - `golang.org/x/net v0.63.0` required directly, `golang.org/x/text v0.44.0` as its indirect dependency; `go mod tidy` also flipped the pre-existing `pflag` require into the same `require` block without changing its version.
- changed: `go.sum` - checksums added by `go get`/`go mod tidy` for `x/net` and `x/text`.
- Note on a judgement inside the job's instruction: `normaliseHost` falls back to plain lowercasing when `idna.Lookup.ToASCII` rejects a name (e.g. underscore hosts), so such names still compare case-insensitively instead of never matching. This is not a second destination or retry; it only affects host-string comparison.
- ran: `go get golang.org/x/net` -> added `golang.org/x/net v0.63.0` (marked indirect at that point).
- ran: `go build ./...` -> FAILED: missing go.sum entries for `golang.org/x/text/{secure/bidirule,unicode/bidi,unicode/norm}` (the idna package's dependencies), plus `go test ./...` failed `internal/egress [setup failed]` for the same reason.
- ran: `go get golang.org/x/net/idna@v0.63.0` -> pulled `golang.org/x/text v0.44.0`; `go build ./...` -> BUILD_OK.
- ran: `go mod tidy` -> `go.mod` now lists `x/net` as a direct require and `x/text` as indirect; `go build ./...` -> BUILD_OK.
- ran: `go test ./...` -> `ok github.com/encador/blip/internal/{cli,config,egress,state}`, `[no test files]` for root and `internal/build`; no failures.
- ran: `go test -v ./internal/egress/` -> PASS: TestInRuleHostSucceeds, TestOutOfRuleHostRejectedBeforeConnect, TestRuleMatchesIDNAForms, TestRuleCaseInsensitive, TestProxyEnvironmentIgnored, TestUserAgentIsBlipVersion (6/6, ~0.005s).
- No test, fixture or file outside `internal/egress/`, `go.mod`, `go.sum` was touched; no git commands run.
