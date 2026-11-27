---
status: done
---
## State
Base: 63603dc48e59a86607fef123586375858015cfed
Done: cases 1 and 2 frozen in internal/read/fetch_test.go (full pinned browser set on the first hop and on both redirect-hop kinds, Referer rule unchanged), case 3 narrowed/kept green in internal/egress/egress_test.go (NewRequest pin: blip UA and no accept headers), case 4 untouched and green, case 5 confirmed by the whole-suite run; suite frozen with exactly the two read cases red for the intended reason; gate otherwise clean; committed on task/0206-browser-headers.
Blocked: -
## Work
- read: work/0207-browser-headers-tests.drafter/job.md
- read: work/0207-browser-headers-tests.drafter/log.md
- read: work/0206-browser-headers.runner/job.md
- read: work/0173-m8-defects.architect/job.md (task 5 section, cases 1-5 and the pinned header set)
- read: DESIGN.md §7 No-robots/UA paragraph (335-375), §11 fingerprint note (660-690)
- read: DECISIONS.md 2026-11-27 rows 4 (header shaping) and 7 (headers-only fingerprint)
- read: internal/egress/egress.go (Rule, New, NewWithTimeout, NewRequest)
- read: internal/egress/site.go (SiteRule, NewSiteWithTimeout — no ForceAttemptHTTP2 in the tree today)
- read: internal/egress/egress_test.go (recorder idiom, TestUserAgentIsBlipVersion, dial-rule pins)
- read: internal/read/fetch.go (fetch loop, egress.NewRequest call, Referer handling, sameOrigin)
- read: internal/read/fetch_test.go (probe recorder, the two UA/Referer cases and every other pin)
- read: internal/search/search_test.go (77, 1088: the instance-facing blip/dev pins, case 5)
- read: internal/instance/instance_test.go (586: healthz/readiness blip/<version> pin, case 5)
- read: work/0205-fence-pipe-rows.drafter/{job.md,log.md} (log convention)
- changed: internal/read/fetch_test.go - probe records every hit's header set (sync.Mutex slice) instead of the last UA; uaOf removed; pinnedReadHeaders + assertReadHeaders added; TestFetchFollowsSameHostRedirect's blip-UA pin replaced by the full set on both hops; TestFetchSendsRefererOnSameOriginHop asserts the full set on first and same-origin hop. No other test edited.
- changed: internal/egress/egress_test.go - recorder also snapshots r.Header; TestUserAgentIsBlipVersion keeps the blip UA pin and now also pins that no accept/accept-language/sec-fetch/upgrade header rides on a NewRequest request; comment names NewRequest as the instance-facing builder. No assertion weakened, no dial-rule test touched.
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 (before any edit) -> clean, every package ok (egress 0.006s, read 0.088s, search 1.564s, instance 14.100s) - baseline
- ran: /tmp/0207-browser-headers-tests.drafter/probe (tracked tree copied, scratch _test.go) go test ./internal/read -run TestMeasure -v -> measured wire headers today. First hop: Host in r.Host ("127.0.0.1:<port>"), Proto HTTP/1.1, Accept-Encoding ["gzip"], User-Agent ["blip/dev"]. Same-origin hop (/from -> /to): + Referer ["http://127.0.0.1:<port>/from"]. Cross-port hop: no Referer. egress.NewRequest direct: Accept-Encoding ["gzip"], User-Agent ["blip/dev"]. Nothing else. This sizes the "beyond Go's own" allowance: Accept-Encoding only, Host never in http.Header.
- ran: go vet ./internal/read/ && gofmt -l internal/read/ && go test ./internal/read -run 'TestFetchFollowsSameHostRedirect|TestFetchSendsRefererOnSameOriginHop' -v -> both FAIL, both on the first pinned header: `first hop: User-Agent = "blip/dev", want "Mozilla/5.0 (X11; Linux aarch64) ... Chrome/158.0.0.0 Safari/537.36": a read request carries the pinned browser header set, not blip's UA` - intended reason
- ran: scratch simulation in the /tmp copy (browser set injected in fetch.go after egress.NewRequest, tests copied verbatim) go test ./internal/read ./internal/egress -count=1 -> ok/ok: the whole pinned set, the Referer rules, the no-extra-header loop and the hit counts are all satisfiable by a wire-level implementation, and the egress pins stay green. So the remaining assertions are not accidental reds.
- ran: same copy with one extra `X-Extra: 1` header -> `first hop: unexpected header X-Extra = "1" beyond the pinned browser set` - the no-extra-header loop is live, not vacuous
- ran: go vet ./internal/egress/ && gofmt -l internal/egress/ && go test ./internal/egress -run TestUserAgentIsBlipVersion -v -> PASS (green today; the narrowed pin is a keep-green, not a red)
- ran: go test ./internal/read -count=1 -v | grep FAIL -> exactly TestFetchFollowsSameHostRedirect and TestFetchSendsRefererOnSameOriginHop
- ran: git add internal/egress/egress_test.go internal/read/fetch_test.go work/0207-browser-headers-tests.drafter && git commit -> 61788ddd171386200acc48f3cfe345f744932543 (subject as the job requires, body `Log: work/0207-browser-headers-tests.drafter/log.md`)
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> build/vet clean, gofmt printed nothing; egress, search (blip/dev pins), instance (healthz blip/<version>), cli, config, runtime, state all ok; read FAIL with the two intended reds
## Measured fixture
- Three fixtures, all through the real pipeline (`httptest` servers, `read.NewFetcher(...).Fetch`, `egress.New(...).Do(egress.NewRequest(...))`), measured before pinning: (a) one first hop, (b) a same-origin hop (/from -> /to on one server), (c) a cross-port hop (server 1 -> server 2, i.e. a different origin).
- Today's measured request header sets (to be replaced by the browser set): (a) `Accept-Encoding: gzip`, `User-Agent: blip/dev`; (b) same on the first hop, and on the hop `Accept-Encoding: gzip`, `Referer: <server>/from`, `User-Agent: blip/dev`; (c) `Accept-Encoding: gzip`, `User-Agent: blip/dev` on both, no Referer on the cross-origin hop. Host is `r.Host` (`127.0.0.1:<port>`), never in `http.Header`; Proto HTTP/1.1 (plain httptest servers; nothing in the tree sets ForceAttemptHTTP2 today, and no case here pins h2 - the case list is headers only).
- `egress.NewRequest` through `egress.New(...).Do`: the same two headers - so case 3's pin is measurable at the egress boundary and is green now.
## Assertions pinned
- case 1 (first hop): all eight pinned headers at their exact values - User-Agent = the DESIGN-pinned Chrome UA, Accept, Accept-Language, Sec-Fetch-Dest/Mode/Site/User, Upgrade-Insecure-Requests; plus no header beyond that set, Go's own Accept-Encoding and the hop's Referer, i.e. `assertReadHeaders(t, "first hop", headersOf(t, first, 0), "")` in both read cases.
- case 2 (redirect hop): the identical full set on the cross-port hop (`headersOf(t, second, 0)`) and on the same-origin hop (`headersOf(t, p, 1)`), plus Referer present as `<server>/from` on the same-origin hop and absent on the cross-port hop (the existing explicit Referer assertion is kept).
- case 3 (egress): `User-Agent` = `blip/`+build.Version on a `NewRequest` request (existing pin, unchanged) and, added for the case's "no accept headers" clause, none of Accept, Accept-Language, Sec-Fetch-*, Upgrade-Insecure-Requests on it. Green today.
- case 4 (dial rule): untouched - TestOutOfRuleHostRejectedBeforeConnect, TestRedirectHopOutsideRuleRefused, TestEmptyRuleRefusesEverything and the site-client/private-guard pins run unchanged and green.
- case 5 (readiness poll): no case added here; internal/instance/instance_test.go:586 (`healthz User-Agent "blip/"+build.Version`) and the search pins at search_test.go:77/1088 (`blip/dev`) are green in the whole-suite run, which is the case's stated verification.
## Frozen suite
- Intended reds (2, both in internal/read): TestFetchFollowsSameHostRedirect and TestFetchSendsRefererOnSameOriginHop, each failing on the first pinned header because blip's UA is still sent (`User-Agent = "blip/dev"`). Both go green once the source carries the browser set (verified by injection in the /tmp copy).
- Everything else green: internal/egress (incl. the narrowed NewRequest pin and every dial-rule pin), cli, config, instance, runtime, search, state; go build, go vet and gofmt clean.
## Notes
- h2 (`ForceAttemptHTTP2`) is in the architect's task text but not in this job's case list; it is not pinnable through a plain httptest server, so it is left to the writer and not asserted here.
- The egress "no accept headers" half of case 3 was not previously asserted anywhere; it is added (green) rather than left implicit, because the case line names it as part of the pin.
