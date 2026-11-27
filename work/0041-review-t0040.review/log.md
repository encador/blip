---
status: done
---
## State
Range: e209a98..4fba7a5
Blocked: -
## Work
- read: work/0041-review-t0040.review/job.md
- read: /tmp/0040/diff.patch
- read: internal/egress/egress.go
- read: internal/egress/site.go
- read: internal/read/fetch.go
- read: internal/egress/egress_test.go
- read: internal/read/fetch_test.go
## Findings
- internal/egress/site.go:142 - isPrivateIP does not refuse unspecified addresses (0.0.0.0/8, ::); Linux connects a dial to 0.0.0.0 as the local host, so with allowPrivate=false a named "0.0.0.0" (exact IP-literal allow, site.go:34-36) reaches loopback services. Task rule "private-address guard" is not met for this address; no frozen test covers it.
- internal/egress/site.go:71-79 - NewSiteWithTimeout accepts `total` and drops it, though its doc says it has NewWithTimeout's shape, where total is the client Timeout (egress.go, NewWithTimeout). Direct egress callers get no whole-request bound; only Fetch's context enforces 30 s. Not pinned by a frozen test.
- internal/read/fetch.go:189-194 - too_large is checked before the non-2xx check, so a non-2xx final response with a body over 5 MiB returns too_large, not http_error. Task rule: "non-2xx final → http_error".
- internal/read/fetch.go:159 - the dialer's rule refusal (site.go:107-109, "outside the rule") is not ErrPrivate, so it maps to unreachable. Fetch does no policy check on its initial URL, so an unnamed URL gets unreachable, not a policy refusal. Task rule: unreachable is for "any other transport failure".
- internal/read/fetch.go:167,171,174 - Target carries the raw or unredacted URL (including any userinfo), while Message uses Redacted() in the same function. Target is part of the error output, so credentials in a Location reach the output. No frozen test pins Target redaction.
## Uncovered
- Body of exactly 5<<20 bytes on a 200 (fetch.go:189 `>` check): must succeed with len 5242880; only 5<<20+1 is pinned.
- Relative Location "//127.0.0.2:P/x" on a 127.0.0.1 named host (fetch.go:164 u.Parse): must resolve to http://127.0.0.2:P/x, return redirect_blocked with that Target, and never dial 127.0.0.2; only absolute Locations are pinned.
- 302 with no Location header (fetch.go:163 `location != ""`): must fall through to the body path and return http_error with Status 302, no hop counted; not pinned.
- Fetch on a URL whose host is not among the NewFetcher named URLs (fetch.go:133-159): expected outcome is unpinned; the patch returns unreachable after the dialer refuses it.
- Hop Location "http://user:pw@127.0.0.9/x" refused by the rule (fetch.go:174): Target includes "user:pw" while Message is redacted; no test checks Target redaction.
