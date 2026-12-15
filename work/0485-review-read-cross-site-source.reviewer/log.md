---
status: done
---
## State
Range: 788eb3da2b1d429de53ca15565146219d52f906b..07f01d9ac5ff96e17ab33ebfe460a394b04362d0
Blocked: -
## Work
- read: work/0485-review-read-cross-site-source.reviewer/job.md
- read: /tmp/pi-reviewer-0485-pdjmkjkt/diff.patch
- read: internal/read/fetch.go
- read: internal/egress/egress.go
- read: internal/egress/site.go
- read: internal/cli/help.go
- read: internal/cli/read.go
- read: internal/search/search.go
- read: internal/read/fetch_test.go
- read: internal/cli/read_test.go
- read: internal/egress/egress_test.go
- read: internal/search/search_test.go
- read: work/0485-review-read-cross-site-source.reviewer/log.md
## Findings
- none
## Uncovered
- material: input `read --allow-private http://127.0.0.1:P/start` whose 302 Location is `http://user:pw@127.0.0.2:P/cred`, then `/after` relative; action follow the chain; expect Basic auth only on `/cred`, no Authorization on `/start` or `/after`, no cross-site Referer, and stripped `final_url`; a regression that drops or forwards explicit Location userinfo on a cross-site hop breaks the new credential contract (frozen tests pin only same-origin explicit-Location credentials and credential-free cross-site hops).
- material: input a proxied public-class named URL `http://192.0.2.1:P/start` redirecting to `http://user:secret@127.0.0.1:P/private` without `--allow-private`; action `read --proxy ...`; expect exit 2 `blocked_target`, message naming `http://127.0.0.1:P/private` with no `secret`, no CONNECT to the private hop and 0 rotations; a regression echoing raw userinfo in the guard diagnostic or rotating on the refusal breaks both redirect-hop redaction and "blocked_target without rotation" (guard-on-redirect and redaction tests are separate today).
- material: input `http://user:pw@127.0.0.1:P/start` (credentialed named URL, `--allow-private`) redirecting to `http://127.0.0.2:P/mid` then back to `http://127.0.0.1:P/back`; action follow the chain; expect no Authorization on `/mid` or `/back`, a Referer only on same-origin hops and a stripped `final_url`; a regression that re-applies the named credentials when the chain returns to the named origin breaks "not inherited even on same origin".
- material: input CLI multi-URL `read --allow-private http://user:sekret@127.0.0.1:P/start http://127.0.0.2:P/plain` where `/start` redirects cross-site to `http://127.0.0.2:P/done`; expect two entries in order, `url` the verbatim stripped named spelling, `final_url` the stripped cross-site target, no credentials in stdout/stderr and no Authorization/Referer on the cross-site request; a regression in the raw/named split of `readOne` would leak credentials or misreport the reached URL on the newly allowed path.
- optional: input a two-proxy pool whose first endpoint answers 503 on a cross-site hop reached via an explicit credentialed Location, with a relative hop after it; expect the retry on the alternate to resend Basic auth for that hop only, 1 rotation, no Authorization on the relative hop and a stripped `final_url`; composes "preserved on retries" with cross-site following and no inheritance.
