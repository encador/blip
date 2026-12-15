---
status: done
---
## State
Range: 6ff362bd02931609e9d84855c78c5b8fb0b78e0e..083c9a60714f15f14d05c92f6bf83a95be3db625
Blocked: -
## Work
- read: /tmp/pi-reviewer-0477-8z1101tz/diff.patch, internal/cli/read_test.go, internal/egress/egress_test.go, internal/cli/read.go, internal/cli/help.go, internal/egress/site.go, internal/search/search_test.go
- limitation: internal/cli/read_test.go help-content hunks - runHelpFactCases and the exact wantAny/regexps matching live outside the read list; semantics inferred from the other rows in this file
- limitation: internal/egress/egress_test.go deletions of Rule/SiteRule host-normalization cases - remaining users of egress.Rule/SiteRule once read's site restriction is retired are outside the read list, so a lost retained control cannot be ruled out
- limitation: fetch slice (internal/read tests), runtime TLS/DNS and recording-proxy composition are outside the read list; coverage below is judged against the named tests only
## Findings
- internal/cli/read_test.go:2620 - the redirects row's "per URL" wantAny group is already matched by help.go:98's "per-URL rune budget", so the freeze never pins a five-hop cap per URL
- internal/cli/read_test.go:2652 - the credentials row's last wantAny group accepts "final_url"/"Referer" already required by other rows, so help omitting that credentials are redacted or dropped on later hops still passes
- internal/egress/egress_test.go:165 - "the refusal must name the refused host" is satisfied by net/http's url.Error printing the redirect URL, so an ErrOutsideRule diagnostic that stops naming the refused host is not caught
- internal/cli/read_test.go:3146 - replacing the pooled blocked http://192.0.2.9 redirect with ftp:// removes the only pool-side pin that a blocked http(s) redirect is terminal; a cross-site hop refused by the guard that rotates to the second endpoint is now unchecked
## Uncovered
- material: public-class http://192.0.2.1:PORT redirecting to http://127.0.0.2:PORT/done, run read --proxy <socks fixture> without --allow-private; expect a terminal blocked_target/redirect_blocked before any CONNECT to 127.0.0.2 and zero target hits, pinning the local-address check on every hop (only opted-in hops are exercised today)
- material: origin redirecting to http://u:p@127.0.0.1:PORT/done then /end, run read --allow-private; expect Basic auth only on /done, none on /end, and final_url plus every diagnostic credential-free, pinning Location credentials on their own hop and userinfo redaction in failure messages
- material: named http://user:sekret@ORIGIN/start redirecting to a different host, run the read CLI; expect that host sees an empty Referer, pinning the same-origin Referer rule beyond the relative-hop case (a leak exposes the named URL to another site)
- material: six-hop chain with a 503 on hop 3 through a two-endpoint pool, run read --proxies pool <origin>; expect redirect_blocked at the sixth hop with proxy_rotations reported and at most five successful redirects across the retry, since only a help regexp pins the flat cap today
- material: HTTPS origin with a trusted test certificate redirecting to http://..., run read --allow-private <https origin>; expect redirect_blocked naming the target and zero plain-HTTP requests, pinning no-downgrade (named redirect cases are all http-to-http)
