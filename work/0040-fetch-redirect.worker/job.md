---
agent: worker
files:
  - internal/egress/egress.go
  - internal/egress/site.go
  - internal/read/fetch.go
  - go.mod
  - go.sum
---

# 0040 — fetch, redirect policy, egress extension (M3 task 1, replaces 0039)

## Why

Job 0039 (same task) blocked before writing any source: its `## Do`
required extending `egress.Rule` and `Rule.Allows`, which are declared in
`internal/egress/egress.go`, while its `files:` omitted that file. This
job is the same contract with the write scope corrected; the parent
architect job 0038 already named `internal/egress/egress.go` among task
1's files. The decision 0039 asked for: **extend `Rule` in
`egress.go`** — add the unexported domain field there and let `Allows`
consult it; do not introduce a second rule type.

The frozen tests are committed (f407a22) and fail against the stubs
(`internal/egress/site.go`, `internal/read/fetch.go`). Your run ends
when the 18 cases named below are green and the rest of the suite is
untouched. Job 0039's log confirmed the rest of the contract is
implementable as written and that `golang.org/x/net v0.63.0` (already a
direct requirement) provides `publicsuffix.EffectiveTLDPlusOne` with no
manifest change.

## Do

Replace both stub files wholesale; make one minimal, behaviour-preserving
edit to `egress.go`.

**`internal/egress/egress.go`** — the only change this file gets:

- `Rule` gains an unexported field holding derived registrable domains;
  `Allows` consults it only after the exact-host loop finds no match, so
  every existing `Rule{Hosts: ...}` literal (all keyed) keeps today's
  behaviour and `internal/search` is unaffected.
- `New`, `NewWithTimeout`, `NewRequest`, `normaliseHost` and the existing
  exact-match semantics are otherwise untouched.

**`internal/egress/site.go`** — the read site rule and private-address
guard (replacing the stub wholesale):

- `SiteRule(hosts ...string) Rule`: for each host — if it parses as an IP
  literal (`net.ParseIP`), allow it by exact host; otherwise derive the
  registrable domain with `publicsuffix.EffectiveTLDPlusOne` on the
  `normaliseHost`-normalised host; a host whose eTLD+1 cannot be derived
  (unknown suffix, single label) falls back to exact-host only. The rule
  allows a host if it is an exact member or its own eTLD+1 matches a
  derived domain. `SiteRule` is the only constructor that fills the new
  `Rule` field.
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

**`internal/read/fetch.go`** — the fetch engine (replacing the stub
wholesale):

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

- `egress.go`'s existing constructors, `normaliseHost` and the exact-rule
  semantics of `Allows` for existing keyed `Rule` literals are frozen
  behaviour — the new domain field with its empty default must not change
  any of it; extraction, views and CLI wiring are later tasks; nothing
  beyond your role file.

## Read

- `internal/egress/site.go` and `internal/read/fetch.go` — the stubs you
  replace, and their doc comments (the exported contract).
- `internal/egress/egress.go` — `Rule`, `Allows`, `normaliseHost`,
  `NewWithTimeout` (the dialer shape to mirror), `NewRequest`.
- `internal/search/search.go` — `Do`'s manual-redirect precedent
  (`CheckRedirect` + `http.ErrUseLastResponse`).
- The two test files named above — the exact behaviour each case pins.
- `work/0039-fetch-redirect.worker/log.md` — the analysis of the input
  this contract replaces (no code was written there).

## Write

- `internal/egress/egress.go` (the one minimal edit above),
  `internal/egress/site.go`, `internal/read/fetch.go` (wholesale stub
  replacements), `go.mod`/`go.sum` only if a dependency is genuinely
  missing. Scratch in `/tmp/0040/`. Your own log beside this job.

## Done when

- The 18 cases above are green, `go build ./...`, `go vet ./...`,
  `gofmt -l .` empty, `go test ./... -count=1` fully green (the rest of
  the suite is green today and must stay so).
- No `stub (job 0039)` marker and no `not_implemented` error value remain
  in either file you replaced.

## Stop if

- A frozen test cannot pass without changing another package's behaviour
  or another frozen test — report it in your log, do not fix around it.
- Extending `Rule`/`Allows` as decided above proves impossible without
  behavioural change to existing rules.
- Anything this job does not decide (the job is meant to have decided
  everything; if it has not, that is a stop, not an invention).
