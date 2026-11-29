---
agent: writer
files:
  - internal/egress/site.go
  - internal/read/fetch.go
  - internal/cli/read.go
---

## Why

Task 5 of architect job 0221 (runner 0255). The frozen cases are in the
tree (commit 4ad19f7) and red for their intended reasons: the SSRF
guard's refused set is loopback/RFC1918/link-local only so it dials
CGNAT, benchmarking, 192.0.0.0/24, 240/4 and multicast; a credentialed
URL redirected same-origin leaks `Referer: http://user:sekret@…` and
the payload's `url` echoes userinfo; DEL/NUL in a redirect `Location`
is classified `unreachable` because the classifier misses the
transport's malformed-MIME error shape.

## Do

Make the frozen cases green, changing only the three files above.

1. internal/egress/site.go — `isPrivateIP` refuses the exact pinned
   set (DESIGN §11.3): everything that is not global unicast
   (unspecified, loopback, all multicast, link-local unicast and
   multicast) plus the IANA special-purpose blocks — RFC 1918/ULA
   (`IsPrivate`), CGNAT 100.64.0.0/10, benchmarking 198.18.0.0/15,
   192.0.0.0/24, 192.88.99.0/24, and 240.0.0.0/4 (broadcast included).
   IPv4-mapped addresses are unmapped first (the call site already
   does `ip.Unmap()`). The set is exact, not wider: global-unicast
   addresses outside the blocks (TEST-NET 192.0.2.1) stay dialled.
   `--allow-private` keeps skipping the guard entirely. The comment
   block on `isPrivateIP` must name the full pinned set (acceptance
   grep) and no bare `IsPrivate()`-only check may remain.
2. internal/read/fetch.go — `Referer` on a same-origin hop is built
   from the URL with `User` nil (today `u.String()` leaks it; note
   `finalURLName` already strips userinfo — reuse that shape or a
   sibling; the credential-free pins like
   TestFetchSendsRefererOnSameOriginHop must stay byte-identical).
   Extend the bad-Location classifier to the transport's control-byte
   shape: a client error whose text contains
   `malformed MIME header line: "Location: ` joins the existing
   `failed to parse Location header ` prefix match; both are
   classified `redirect_blocked` via the existing `badLocationRefusal`
   (Target empty, message names the referring URL, raw header never
   echoed). Measured raw shapes (never surfaced, matched by text
   only): DEL/NUL → `net/http: HTTP/1.x transport connection broken:
   malformed MIME header line: "Location: …"`; tab → `failed to parse
   Location header "…": … net/url: invalid control character in URL`.
3. internal/read/fetch.go + internal/cli/read.go — the payload's
   `url` is the named URL with userinfo stripped. Add an exported
   helper in internal/read/fetch.go (suggested name `StripUserinfo`,
   shape: parse, nil the `User`, re-render; unparseable input returns
   it unchanged — the CLI layer already refuses unusable URLs) and
   apply it once in runRead's loop (internal/cli/read.go) so the same
   stripped name feeds `readOne` (and through it `Fetch` and
   `ExtractView`) and the multi-URL failure entry's `url`.
   `NewFetcher`'s site rule is unaffected (it keys on the host). The
   runner decision behind this file list: the payload `url` and the
   failure-entry `url` are assigned in cli/read.go, outside the
   contract's site.go/fetch.go pair, so the one-line application joins
   the scope here; internal/read/extract.go stays untouched.

The acceptance gate, run exactly as written, must be green end to
end:

    go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1

Run it before you report done; your log records the run. Do not
modify any test file; if a frozen case's expectation seems wrong,
stop and report it (never relax a case).

## Read

- work/0221-m9-bounded-truths.architect/job.md - task 5, the contract
- work/0255-guard-creds.runner/job.md - the runner job
- internal/egress/egress_test.go, internal/read/fetch_test.go,
  internal/cli/read_test.go - the frozen cases (read-only)
- internal/egress/site.go - the guard today
- internal/read/fetch.go - Referer build, isBadLocationError,
  finalURLName
- internal/cli/read.go - runRead's loop, the payload assignment sites
- DESIGN.md §7 credentials, §7/§11.3 refused set

## Done when

- the acceptance gate above is green, every frozen case with it
- the only changed files are the three named above plus your log
- your log records the gate run

## Stop if

- a frozen case cannot be made green without touching a file outside
  the scope, or a case's expectation contradicts the contract (report
  the measurement, do not relax the case)
