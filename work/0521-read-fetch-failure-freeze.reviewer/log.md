---
status: done
---
## State
Range: 05bc39158f7cba139df9c1a587102117e1cf5479..7e3d792d2445166c179bfd407036426c9fe689f2
Blocked: -
## Work
- read: /tmp/pi-reviewer-0521-ah8m1clh/diff.patch
- read: work/0521-read-fetch-failure-freeze.reviewer/job.md
- read: internal/read/fetch.go (full)
- read: internal/cli/read.go (full)
- read: internal/egress/site.go (full)
- read: internal/cli/help.go (full)
- read: internal/cli/cli_test.go (full; no hunk in the patch; helper and help-check context only)
- read: internal/read/fetch_test.go (lines 3591-3660 and 3711-3770 only; the rest is judged from the patch hunks)
- read: internal/cli/read_test.go (lines 90-110, 2981-3020, 3102-3110 only: readBodyPage, newReadSOCKS, readProxyPool)
- limitation: egress.NewBrowserRequest (not in the read list) decides whether the URL userinfo reaches the first hop's Authorization; the Basic-auth pins in TestReadRedirectPayloadURLsAndReferer assume it does. Not opened.
- limitation: readGzipResponse (fetch_test.go:2858), probe, testSOCKS.connects/accepts, readPort, runReadProxy, wantReadSingleError, wantReadKeys, readSuccessKeys were not opened. The wire-shortfall and truncation pins assume readGzipResponse writes the declared-length mismatch and closes the connection; unverified.
- limitation: no command was run. Red set and task check exit 201 are taken from the job; my reasoning over current fetch.go, read.go and help.go agrees with the listed reds (same-origin Referer keeps fragment via strippedURLName; generic messages; pool corruption returns unreachable; exit map default 4; help lacks invalid_response).
## Findings
- none
## Uncovered
- material: redirect credential and Referer pins run only with --no-proxy direct. Input: pool of two SOCKS endpoints, URL with user:secret@ whose first hop redirects same-origin to /hop, then that hop redirects cross-origin. Expected: hop 1 Authorization Basic, hop 2 no Authorization, Referer only on the same-origin hop. The pooled path (doHop's manual SetBasicAuth and NewClientConn) carries this contract and no test reaches it.
- material: Location carrying its own userinfo on a same-origin hop (help text: it authenticates that hop only and survives retries). Input: /start 302 to http://user2:pw2@host/hop on the same origin, then a further same-origin hop. Expected: the userinfo's Basic auth on the /hop request only, no userinfo in the next Referer or final_url. No test pins this.
- optional: three-hop chain A (same origin) to B (cross origin) to A-origin. Expected: the Referer on the last hop is empty, since the previous URL B is cross-origin; the same-origin rule is checked against the previous hop only.
- optional: TLS or deadline failure on a two-entry pool after rotation exhaustion. Input: both endpoints fail TLS verification or stall past the deadline. Expected: unreachable, a message in the frozen class naming the redacted target, and the route metadata of the last endpoint. The frozen message classes are pinned only on the direct route.
- optional: unknown non-network, non-gzip body-read error on direct route. Expected: exact generic unreachable message. The generic fallback is pinned only for the transparent gzip EOF.
