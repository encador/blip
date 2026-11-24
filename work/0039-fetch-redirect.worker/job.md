---
agent: worker
files:
  - internal/egress/site.go
  - internal/read/fetch.go
  - go.mod
  - go.sum
---

# 0039 — fetch, redirect policy, egress extension (M3 task 1)

## Why

Job 0038 (M3, read core) split the milestone into three tasks; this is
the first. The frozen tests for this task are committed (f407a22) and all
fail against the stubs you are replacing: `internal/egress/site.go` and
`internal/read/fetch.go` exist only as compile-time stubs. Your run ends
when the 18 cases named below are green and the rest of the suite is
untouched.

## Do

Replace both stub files wholesale.

**`internal/egress/site.go`** — the read site rule and private-address
guard:

- `SiteRule(hosts ...string) Rule`: for each host — if it parses as an IP
  literal (`net.ParseIP`), allow it by exact host; otherwise derive the
  registrable domain with `golang.org/x/net/publicsuffix`
  (`EffectiveTLDPlusOne`, on the IDNA-normalised host, reusing
  `normaliseHost`); a host whose eTLD+1 cannot be derived (unknown
  suffix, single label) falls back to exact-host only. The rule allows a
  host if it is an exact member or its own eTLD+1 matches a derived
  domain. Extend `Rule` with an unexported field for the derived domains;
  `Rule.Allows` keeps its exact-host behaviour unchanged when that field
  is empty, so `search`'s existing rules are untouched.
- The private-address guard inside the site dialer, **post-resolution**
  (a hostname may resolve privately): use the `net.Dialer.Control` hook,
  parse the resolved address, refuse loopback, private (RFC 1918 +
  IPv6 ULA) and link-local (unicast and multicast) targets unless
  `allowPrivate`. The refusal error wraps the exported `ErrPrivate`
  sentinel. The transport keeps `Proxy: nil`.
- `NewSiteWithTimeout(dial, total, allowPrivate, hosts...)` and
  `NewSiteWithTLSRoot(dial, total, rootCAs, allowPrivate, hosts...)`
  (nil rootCAs = system roots; the TLS-root variant is a documented test
  seam) build the client: site rule + guard + dial timeout `dial`; the
  client's own `Timeout` stays 0 — the chain budget is the caller's
  context, not the client's.

**`internal/read/fetch.go`** — the fetch engine:

- Constants: dial 5 s, whole chain per URL 30 s, body cap 5 MiB
  (`5<<20`). Package, error codes (`Code*`), `Error`, `FetchResult`,
  `Fetcher` keep the stub's exported shapes exactly — the frozen tests
  import them.
- `NewFetcher(allowPrivate, namedURLs...)` parses every named URL; each
  must be http or https with a non-empty host or the constructor errors.
  It collects the named hosts and builds one client via
  `egress.NewSiteWithTimeout` (or `NewSiteWithTLSRoot` in
  `NewFetcherWithTLSRoot`). One `Fetcher` per `read` call.
- `Fetch(ctx, rawURL)`: one context budget of 30 s for the whole chain
  (`context.WithTimeout`); redirects are followed manually — the
  client's `CheckRedirect` returns `http.ErrUseLastResponse` (see
  `internal/search/search.go` for the precedent) — and each hop is
  policy-checked **before** it is requested:
  - resolve the `Location` against the current URL (it may be relative);
  - scheme must stay http(s), and `https`→`http` is refused;
  - the hop host must be inside the call's site rule (exact IP literal or
    eTLD+1 of a named host) — `redirect_blocked` naming the absolute
    target;
  - at most 5 hops followed; the 6th is `redirect_blocked` whose message
    names the hop count;
  - `Referer` is set to the referring URL only when the hop is
    same-origin (scheme + host + port) with it;
  - every request via `egress.NewRequest` (carries
    `User-Agent: blip/<version>`).
- Read the final body with a 5 MiB + 1 limit reader: over the cap →
  `too_large`. Final 2xx → `FetchResult{FinalURL, Status,
  ContentType, Body}`. Final non-2xx → `http_error` with `Status`.
- Dial errors wrapping `egress.ErrPrivate` → `blocked_target`; any other
  transport error, TLS failure, timeout or unparseable initial URL →
  `unreachable`.

The frozen cases you must turn green (all currently failing):

`internal/egress/egress_test.go`: `TestSiteRuleDomainMatch`,
`TestSiteRuleIPLiteralExact`, `TestSiteRuleUnknownSuffixFallsBackToExact`,
`TestSiteClientRefusesLoopbackWithoutAllow`,
`TestSiteClientRefusesPrivateByNamePostResolution`,
`TestSiteClientAllowsPrivateWhenAllowed`.

`internal/read/fetch_test.go`: `TestFetchFollowsSameHostRedirect`,
`TestFetchSendsRefererOnSameOriginHop`, `TestFetchRefusesCrossSiteHop`,
`TestFetchRefusesHTTPSDowngrade`, `TestFetchAllowsHTTPSUpgrade`,
`TestFetchFollowsAtMostFiveHops`, `TestFetchTooLarge`,
`TestFetchHTTPError`, `TestFetchUnreachable`, `TestFetchPrivateGuard`,
`TestNewFetcherRejectsBadURL`.

Run the suite yourself as your development loop; the architect runs the
acceptance independently.

## Do not

- No other file: `internal/egress/egress.go`'s existing constructors and
  exact-rule semantics are frozen (search depends on them); extraction,
  views and CLI wiring are later tasks; nothing beyond your role file.

## Read

- `internal/egress/site.go` and `internal/read/fetch.go` — the stubs you
  replace, and their doc comments (the exported contract).
- `internal/egress/egress.go` — `Rule`, `Allows`, `normaliseHost`,
  `NewWithTimeout` (the dialer shape to mirror), `NewRequest`.
- `internal/search/search.go` — `Do`'s manual-redirect precedent
  (`CheckRedirect` + `http.ErrUseLastResponse`).
- The two test files named above — the exact behaviour each case pins.

## Write

- `internal/egress/site.go`, `internal/read/fetch.go` (wholesale stub
  replacement), `go.mod`/`go.sum` only if a dependency is genuinely
  missing. Scratch in `/tmp/0039/`. Your own log beside this job.

## Done when

- The 18 cases above are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green (the rest of
  the suite is green today and must stay so).
- No `stub (job 0039)` marker and no `not_implemented` error value remain
  in either file you replaced.

## Stop if

- A frozen test cannot pass without changing another package's behaviour
  or another frozen test — report it in your log, do not fix around it.
- `golang.org/x/net/publicsuffix` cannot deliver the eTLD+1 derivation
  the rule needs.
- Anything this job does not decide (the job is meant to have decided
  everything; if it has not, that is a stop, not an invention).
