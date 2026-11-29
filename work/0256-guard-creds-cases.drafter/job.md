---
agent: drafter
files:
  - internal/egress/egress_test.go
  - internal/read/fetch_test.go
  - internal/cli/read_test.go
---

## Why

Task 5 of architect job 0221 (runner 0255): three measured leaks in the
read trust boundary. The SSRF guard's refused set is
loopback/RFC1918/link-local only, so it dials CGNAT (100.64.0.1, the
Alibaba metadata endpoint 100.100.100.200), benchmarking (198.18.0.1),
192.0.0.1, 240/4 and multicast — all reach the dial today (measured:
`unreachable`, "the request failed"). A credentialed URL redirected
same-origin sends `Referer: http://user:sekret@…` to the target
(measured live on the target's request log; `final_url` already
strips userinfo, the payload's `url` echoes it). DEL/NUL in a redirect
`Location` is classified `unreachable` (4) while a tab is
`redirect_blocked` (5) — the transport rejects the malformed header
line before blip's own Location parsing, and the classifier misses the
transport's error shape (measured raw shapes below).

## Do

Write the frozen cases below into the three test files, joining the
existing idioms (client-level Do + errors.Is ErrPrivate in
internal/egress/egress_test.go; mustFetcher/fetchErr/probe/
assertReadHeaders in internal/read/fetch_test.go; runCLI/
decodeReadArray/decodeErr/deadURL in internal/cli/read_test.go).
Measure every fixture through the real pipeline first and pin what the
pipeline actually produces — never assume. Every new case must fail
today for its intended reason except the green-today guards noted
below. Report each case's measured status in your log.

Runner-measured facts you can rely on (all measured 2026-11-29 through
the real pipeline on this branch):

- Guard today: 100.64.0.1, 100.100.100.200, 198.18.0.1, 192.0.0.1,
  240.0.0.1, 255.255.255.255, 224.0.1.1, 239.1.2.3 → all dial (read
  class `unreachable`, message "the request failed"); 127.0.0.1,
  10.0.0.1, 192.168.1.1 and `[::ffff:127.0.0.1]` → `blocked_target`
  today (the unmapped-IPv4 rule already works).
- Location control bytes, raw client error shapes (never surfaced, the
  classifier matches the text):
  - tab: `Get "…": failed to parse Location header "ht\ttp://…": …
    net/url: invalid control character in URL` → already matched →
    `redirect_blocked` today.
  - DEL (0x7f) and NUL (0x00): `Get "…": net/http: HTTP/1.x transport
    connection broken: malformed MIME header line: "Location: …"` →
    not matched → `unreachable` today.
- Referer leak: named `http://user:sekret@host:port/start` with a
  same-origin 302 → the hop target's request log shows
  `Referer: http://user:sekret@host:port/start`.

Cases:

1. egress_test.go — the refused set, exact: for each of
   100.64.0.1, 100.100.100.200, 198.18.0.1, 192.0.0.1, 240.0.0.1,
   255.255.255.255, 224.0.1.1, 239.1.2.3 (and the regressions
   127.0.0.1, 10.0.0.1, 192.168.1.1): a site client without
   allowPrivate whose named host is the literal → client.Do fails
   with errors.Is ErrPrivate. Red today for the eight new addresses,
   green for the three regressions.
2. egress_test.go — unmapped first: `[::ffff:127.0.0.1]` refused
   (green today, guard pin).
3. egress_test.go — the set is exact, not wider: a global-unicast
   address outside the pinned blocks (e.g. TEST-NET-1 192.0.2.1) under
   a short context → the Do error is a transport failure, NOT
   errors.Is ErrPrivate. Green-today guard: pins that the fix does
   not over-refuse.
4. egress_test.go — `--allow-private` permits exactly the pinned set:
   the same CGNAT literal (100.64.0.1) with allowPrivate → the Do
   error is a transport failure, NOT ErrPrivate (the dial is
   attempted). Red today only in combination with case 1's
   without-allow side; pin both sides in one test if you like.
5. fetch_test.go — the read-level twins: NewFetcher(false,
   "http://100.64.0.1/") and "http://100.100.100.200/" →
   *read.Error Code blocked_target; with allowPrivate → the code is
   NOT blocked_target (transport failure, unreachable).
6. cli/read_test.go — exit code: `read http://100.64.0.1/` (no
   --allow-private) → exit 2, stderr error object code
   `blocked_target` (today exit 4 `unreachable`).
7. fetch_test.go — credentials: a same-origin 302 from a userinfo URL
   (e.g. http://user:sekret@host/start → /hop2, same server): the hop
   target's observed Referer equals the userinfo-stripped URL
   (http://host:port/start), contains no "sekret"; FinalURL stripped
   (the existing TestFetchFinalURLStripsUserinfo stays green). Red
   today (Referer carries the credentials).
8. cli/read_test.go — the payload's `url` strips userinfo: a
   successful single-URL read of a userinfo URL (--allow-private,
   loopback server) → the stdout entry's `url` and `final_url` both
   carry no userinfo; stdout and stderr contain no "sekret". A
   failing userinfo URL beside a live one (multi-URL) → the failure
   entry's `url` stripped too. Red today (the payload echoes the
   credentials).
9. fetch_test.go — control-byte Locations: DEL (0x7f) and NUL (0x00)
   inside a redirect Location → *read.Error Code redirect_blocked
   (today unreachable), the message names the referring URL, and
   neither Target nor Message echoes the raw header (no control byte,
   no host from the header). Pin the tab case beside them as the
   unchanged shape (green today).

Existing pins that must stay green (regression guards, no edits):
TestFetchSendsRefererOnSameOriginHop (Referer of a credential-free
URL is the URL itself), TestFetchRedactsTargetCredentials,
TestFetchUnparseableLocationHidesRawTarget,
TestFetchMalformedLocationAfterHop, TestReadBlockedTargetRefused,
TestRedirectHopOutsideRuleRefused, TestFetchRefusesCrossSiteHop,
TestSiteClientRefusesLoopbackWithoutAllow,
TestSiteClientAllowsPrivateWhenAllowed. Do not touch any source file;
tests only.

## Read

- work/0221-m9-bounded-truths.architect/job.md - task 5, the contract
- work/0255-guard-creds.runner/job.md - the runner job
- internal/egress/site.go - the guard today (isPrivateIP)
- internal/read/fetch.go - Referer build, isBadLocationError
- internal/cli/read.go - the payload url and failure entry today
- DESIGN.md §7/§11.3 refused set, §7 credentials

## Done when

- the three test files carry the frozen cases, each fixture measured
  through the real pipeline
- every new case red today for its intended reason except the
  green-today guards (cases 2, 3, the regression rows of 1, and the
  tab row of 9)
- `go build ./... && go vet ./... && gofmt -l .` clean (the suite runs
  red by design; only the intended cases may fail)
- your log records each case's measured status

## Stop if

- a fixture cannot be produced through the real pipeline, or the
  measured facts contradict a case's assumption (report the
  measurement)
