---
status: done
---
## State
Range: 0238a5d..1a44a1f
Blocked: -
## Work
- read: work/0043-review-t0042.review/job.md
- read: /tmp/0042/diff.patch
- read: internal/egress/site.go
- read: internal/read/fetch.go
- read: internal/egress/egress_test.go (lines 275-385)
- read: internal/read/fetch_test.go (lines 125-165, 255-end)
## Findings
- internal/read/fetch.go:166 - the unparseable-Location branch still sets `Target: location` and puts the raw `location` in `Message`; a Location such as `http://user:pw@127.0.0.9:notaport/x` fails url.Parse and returns the password in Target and Message, contradicting the Error doc ("redacted form (no credentials)") and the fix rule; TestFetchRedactsTargetCredentials only covers a parseable URL.
- internal/read/fetch.go:170,173 - `Redacted()` masks only the password, so a userinfo username survives: Location `http://token@127.0.0.9/x` gives Target `http://token@127.0.0.9/x`; the rule says "credentials stripped" and the test pins only `user:pw`.
## Uncovered
- Hop-count exhaustion with a credentialed Location: the sixth hop `http://user:pw@127.0.0.1/x` (fetch.go:170) must give Target with no `user:pw`; TestFetchFollowsAtMostFiveHops checks only the "6" in Message, not Target.
- Unspecified IPv6 literal: `http://[::]:<port>/x` with allowPrivate=false must return blocked_target with no dial (site.go:146, IsUnspecified); only 0.0.0.0 is pinned.
- Redirect to an unspecified target: named host 127.0.0.1, Location `http://0.0.0.0:<port>/x` must return redirect_blocked with Target `http://0.0.0.0:<port>/x` and no dial (fetch.go:173 via refuseHop); not pinned.
- Non-2xx whose body fails mid-read (404 with a Content-Length the server does not deliver): must return http_error with Status 404, not unreachable (fetch.go:186-188); the behaviour change from the previous order is not pinned.
