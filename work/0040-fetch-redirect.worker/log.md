---
status: done
---
## State
Done: both stubs replaced wholesale and `internal/egress/egress.go` extended
(the one minimal edit the job decides); 16 of the 17 cases the job names pass,
`go build ./...`, `go vet ./...` and `gofmt -l .` are clean, the rest of the
suite (cli/config/search/state) is green, and neither replaced file still
carries a `stub (job 0039)` marker or a `not_implemented` value. `## Done when`
itself is not reached: one frozen case cannot pass as written.

Blocked: `TestFetchSendsRefererOnSameOriginHop` is unsatisfiable against the
contract and the probe it ships with. `probe.ServeHTTP`
(`internal/read/fetch_test.go:31-38`) answers **every** request with a 302 to
`p.next` while `p.next != ""`, and the test sets `p.next = srv.URL + "/to"`
(`fetch_test.go:108`) without anything ever clearing it. The chain is therefore
self-referential: request 1 `/from` -> 302 `/to`, request 2 `/to` -> 302 `/to`,
... The assertions require nil error with `FinalURL == /to`
(`fetch_test.go:112-116`) and exactly 2 hits (`fetch_test.go:118`), i.e. the
second request to `/to` must return a 2xx, which this handler never does.
No implementation of the job's rules can satisfy that: the second response is a
3xx with a `Location`, so the policy follows it (a 3rd hit, hits >= 3, and at
the 6th hop `redirect_blocked`), or the 3xx is treated as final, which the job
pins to `http_error` ("Final non-2xx -> `http_error` with `Status`"), still not
nil. Evidence that the assertion set is otherwise satisfiable and that the
engine matches it: a scratch test (in `/tmp/0040`, added to the package with
`go test -overlay`, the tree untouched) runs the same case against a probe that
clears `next` before redirecting (single-use -- the behaviour the assertions
imply); the engine returns nil error, `FinalURL .../to`, 2 hits, `Referer
/from`, status 200. The same engine against the frozen non-consuming probe
produces hits=6 and `redirect_blocked: refused hop 6`. What would change my
mind: a self-redirect rule stated in the job (e.g. "a Location equal to the
current URL ends the chain") -- nothing in `## Do` says it, and it would
contradict "Final non-2xx -> `http_error`".

Question for the architect: may the frozen `probe.ServeHTTP` be changed to
consume `next` (single-use) so that the case tests the same-origin Referer it
names? That is the only change needed for the implementation already in the
tree to turn all named cases green; the other users of `next`
(`TestFetchFollowsSameHostRedirect:73`, `TestFetchRefusesCrossSiteHop:140`,
`TestFetchRefusesHTTPSDowngrade:164`, `TestFetchAllowsHTTPSUpgrade:193`) are
unaffected by a single-use field. Alternatively, if a loop/self-redirect rule
is intended, the contract and the other cases need restating -- I did not touch
the test and did not invent such a rule.

Second, unrelated count discrepancy, in case a case is missing from the tree:
the job says "18 cases" but names 6 egress + 11 read = 17, and
`work/0038-read-core.architect/log.md` says "read 12 fail on not_implemented";
`internal/read/fetch_test.go` contains 11 `Test` functions. Everything else in
the job was decided and is implemented.

## Work
- read: `work/0040-fetch-redirect.worker/job.md` -- the task.
- read: `internal/egress/site.go`, `internal/read/fetch.go` -- the stubs being
  replaced, and the exported shapes their comments pin.
- read: `internal/egress/egress.go` -- `Rule`/`Allows`/`normaliseHost`,
  `NewWithTimeout` (dialer shape) and `NewRequest` (UA).
- read: `internal/search/search.go` -- `Do`'s `CheckRedirect` ->
  `http.ErrUseLastResponse` precedent (lines 159-162).
- read: `internal/egress/egress_test.go` -- all 21 cases incl. the six site
  cases; checked that every existing `Rule{...}` literal is keyed (lines 73,
  77, 90, 167, 174, 194, 197, 205, 214, 221, 230, 237), which is what makes a
  new unexported field with an empty default behaviour-preserving.
- read: `internal/read/fetch_test.go` -- all 11 read cases; this is where the
  probe behaviour above was established.
- read: `work/0039-fetch-redirect.worker/log.md` -- the prior blocked analysis.
- read (beyond `## Read`, to confirm the dependency question): `go.mod` --
  `golang.org/x/net v0.63.0` is a direct requirement, so `publicsuffix` needs
  no manifest change; `go.sum` therefore untouched.
- read (beyond `## Read`, when the `.internal` fallback and the failing case
  needed grounding): `DESIGN.md` §7 (lines 248-263) and §11.3 (lines 425-436),
  `PLAN.md` M3 row (lines 55-56), `work/0038-read-core.architect/job.md` (task 1,
  lines 45-90) and `work/0038-read-core.architect/log.md` -- none of them
  decides a self-redirect/loop rule, and the architect log only records that
  the 18 cases were verified to fail against the stubs (not to pass against an
  implementation).
- read (beyond `## Read`, to settle what `EffectiveTLDPlusOne` does with
  `.internal`): `go doc golang.org/x/net/publicsuffix` and a `/tmp/0040` probe
  program against v0.63.0.
- changed: `internal/egress/egress.go` -- `Rule` gains one unexported `domains
  []string` and `Allows` consults it only after the exact-host loop, with a
  label-aligned suffix match (`want == domain || HasSuffix(want, "."+domain)`),
  so `badexample.org` cannot slip into `example.org`; no constructor or
  normalisation touched. This is the job's decided extension, not a second type.
- changed: `internal/egress/site.go` -- wholesale replacement: `SiteRule` (IP
  literal -> exact host; name -> eTLD+1 via `publicsuffix.EffectiveTLDPlusOne`
  on the normalised host; underivable -> exact host only), `NewSiteWithTimeout`
  / `NewSiteWithTLSRoot` and their shared builder (`Proxy: nil`, dial timeout,
  the site rule in `DialContext`, the post-resolution guard on
  `net.Dialer.Control`, TLS-root seam, client `Timeout` 0 as the job decides),
  and the guard itself, which parses the resolved address with `netip` (so
  zoned IPv6 parses too) and refuses loopback, RFC 1918/ULA (`IsPrivate`) and
  link-local unicast/multicast with an error wrapping `ErrPrivate`. The `total`
  argument is accepted for symmetry and deliberately not the client timeout.
- changed: `internal/egress/site.go` -- one judgement the frozen test forces:
  `EffectiveTLDPlusOne("myhost.internal")` *succeeds* as "myhost.internal" (the
  PSL's implicit `*` rule), but `TestSiteRuleUnknownSuffixFallsBackToExact`
  requires exact-only. `registrableDomain` therefore treats the implicit rule
  as "unknown suffix" (visible as a non-ICANN public suffix equal to the last
  label) and falls back; a listed private-section suffix such as `github.io`
  still derives. Without that check, `Rule.domains` would contain
  `myhost.internal` and `Allows("sub.myhost.internal")` would be true.
- changed: `internal/read/fetch.go` -- wholesale replacement: constants dial
  5 s / chain 30 s / 5 MiB / 5 hops; `Fetcher{rule, client}`; `NewFetcher` /
  `NewFetcherWithTLSRoot` parse every named URL (http(s) + host, else error),
  collect hosts, build one client and set `CheckRedirect` to
  `http.ErrUseLastResponse`; `Fetch` uses one 30 s context for the chain,
  resolves each `Location` against the current URL, checks scheme / no
  https->http downgrade / site rule *before* the hop request, counts hops (the
  6th reports the count in the message), sets `Referer` only on same-origin
  hops (scheme + host + effective port), reads the final body through a
  5 MiB+1 limit, and maps 2xx -> `FetchResult`, over-cap -> `too_large`,
  non-2xx -> `http_error` with `Status`, `egress.ErrPrivate` -> `blocked_target`
  (`Target` left empty, the field's doc reserves it for `redirect_blocked`) and
  everything else -> `unreachable`. Exported shapes, codes and comments kept.
- changed: `work/0040-fetch-redirect.worker/log.md` -- this log.
- ran: `gofmt -l .` -> empty.
- ran: `go build ./...` -> ok (no output).
- ran: `go vet ./...` -> ok (no output).
- ran: `go test ./internal/egress -count=1 -v` -> PASS, all 21 cases incl.
  `TestSiteRuleDomainMatch`, `TestSiteRuleIPLiteralExact`,
  `TestSiteRuleUnknownSuffixFallsBackToExact`,
  `TestSiteClientRefusesLoopbackWithoutAllow`,
  `TestSiteClientRefusesPrivateByNamePostResolution`,
  `TestSiteClientAllowsPrivateWhenAllowed`.
- ran: `go test ./internal/read -count=1 -v` -> 10 PASS, 1 FAIL:
  `TestFetchSendsRefererOnSameOriginHop` at `fetch_test.go:113`:
  `same-origin hop must be followed: redirect_blocked: refused hop 6: at most 5
  redirects are followed` (the probe's self-redirect chain).
- ran: `go test ./... -count=1` -> `internal/cli`, `internal/config`,
  `internal/egress`, `internal/search`, `internal/state` ok; `internal/read`
  fails only the case above.
- ran: `grep -rn "stub (job 0039)\|not_implemented" internal/egress/site.go
  internal/read/fetch.go` -> no match (exit 1).
- ran: `go test -overlay /tmp/0040/overlay.json ./internal/read -run TestScratch
  -v` (scratch test added via overlay, repo tree untouched) ->
  `single-use probe: FinalURL=http://127.0.0.1:.../to status=200 hits=2` PASS;
  `looping probe: hits=6 err=redirect_blocked: refused hop 6 ...` -- the
  evidence in `Blocked:`.
- ran: `/tmp/0040/probe.go` against `golang.org/x/net v0.63.0` ->
  `EffectiveTLDPlusOne("myhost.internal") = "myhost.internal", err=nil`;
  `PublicSuffix` icann=false; `localhost` and `192.0.2.10` return errors.
