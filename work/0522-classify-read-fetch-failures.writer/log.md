---
status: done
---
## State
Base: c1f2a6f79d5ab73431010af5eb0eea17b38367a1
Done: M29 Task 2 implemented in the three approved source files; targeted tests and `task check` pass, including `task check` inside a disposable offline network namespace.
Blocked: -
## Work
- read: work/0522-classify-read-fetch-failures.writer/{job,log}.md; work/0511-read-stress-followups.architect/job.md; DESIGN.md; AGENTS.md; internal/read/{fetch,fetch_test}.go; internal/egress/site.go; internal/cli/{read,help,read_test}.go
- read: internal/cli/cli_test.go (beyond Read: checked `helpExitEntry` parsing for the frozen exit-5 help assertion); go.mod and `$GOROOT/src/{compress/gzip,compress/flate,crypto/tls,net/http}` (beyond Read: confirmed typed gzip/TLS/net errors, transparent `resp.Uncompressed` gzip behavior and stdlib error shapes); scratch probes in `/tmp/0518/0522` (mid-body cancel/deadline error chains wrap `context.Canceled`/`context.DeadlineExceeded`)
- changed: internal/read/fetch.go - added `CodeInvalidResponse`; added `refererName` dropping userinfo, `Fragment` and `RawFragment` while keeping path/query spelling for same-origin `Referer`; added fixed safe request/body failure classifiers (cancel, deadline, timeout, DNS/`ErrTargetDNS`, `ECONNREFUSED`, typed TLS, interruption; gzip header/checksum/`flate.CorruptInputError` and non-interrupted framed incomplete gzip -> `invalid_response`; transparent `resp.Uncompressed` EOF-shaped errors keep generic unreachable; two generic fallbacks retained); left URL payload/final_url/target rendering, `doHop`, hop limit, auth, guard, replay and rotation decisions unchanged
- changed: internal/cli/read.go - mapped `invalid_response` to read exit 5 (`exitReadUpstream`)
- changed: internal/cli/help.go - documented `invalid_response` in read's exit-5 causes and corrected the Referer sentence to omit userinfo and fragment while keeping path/query
- ran: baseline `go test ./internal/read -run 'TestFetch(FailureMessageClasses|GzipBodyOutcomes|RouteTerminalRefusals)' -count=1` -> intended reds: TLS/cancel/deadline/DNS generic messages, short body generic message, gzip header/checksum and framed missing-trailer `unreachable`
- ran: baseline `go test ./internal/cli -run 'Test(ReadRedirectPayloadURLsAndReferer|ReadSingleGzipCorruptionExitFive|ReadMixedProxiedGzipFailurePreservesRouting|ReadHelpExitFiveNamesItsDesignCauses|ReadHelpContent)$' -count=1` -> intended reds: same-origin Referer leaked `#frag%20one`, gzip corruption exit 4/`unreachable`, mixed proxied entry `unreachable`, exit-5 help lacked `invalid_response`
- ran: `gofmt -l internal/read/fetch.go internal/cli/read.go internal/cli/help.go` -> no output
- ran: `go test ./internal/read -run 'TestFetch(FailureMessageClasses|GzipBodyOutcomes|RouteTerminalRefusals|StripsUserinfoFromSameOriginReferer|FinalURL|PoolPreservesIDNAAuthority|ControlByteLocationRefused|Unreachable.*)' -count=1 -v` -> all pass
- ran: `go test ./internal/cli -run 'Test(ReadRedirectPayloadURLsAndReferer|ReadSingleGzipCorruptionExitFive|ReadMixedProxiedGzipFailurePreservesRouting|ReadHelpExitFiveNamesItsDesignCauses|ReadHelpContent|ReadHelpRemovesRankingAndDescribesViews|ReadHelpIsItsOwnSection)$' -count=1` -> all pass
- ran: `task check` -> pass (build, vet, formatter check, all tests)
- ran: `unshare -Urn sh -c 'ip link set lo up && task check'` -> pass (same gate under disposable offline loopback-only network context; no host resolver/config changes)
- limitation: no live CLI/provider traffic, installs or host network config attempted; implementation relies on the existing typed error evidence and existing rotation decisions as specified.
