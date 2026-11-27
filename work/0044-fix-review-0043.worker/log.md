---
status: done
---
## State
Done: the refused-hop, hop-count and unparseable-`Location` refusals now name
targets without userinfo (username excluded too), and a malformed `Location`
is `redirect_blocked` with an empty `Target` and a message naming only the
referring URL. The two named cases pass; every neighbouring pin still passes.
Blocked: -
## Work
- read: work/0044-fix-review-0043.worker/job.md
- read: internal/read/fetch.go - the refused-hop construction and the
  unparseable-Location branch.
- read: internal/read/fetch_test.go - the two failing cases and the
  neighbouring pins.
- read: work/0043-review-t0042.review/job.md, work/0043-review-t0042.review/log.md
  - the findings this job closes; forced by the Why's reference to review 0043.
- read: internal/egress/site.go - to see the client's redirect configuration
  and the transport; needed because the failing test reported `unreachable`,
  not the branch's code.
- read: $(go env GOROOT)/src/net/http/client.go (checkRedirect/do loop,
  stripPassword) - forced by the same: found that Client.do parses `Location`
  itself before consulting `CheckRedirect`, so a malformed `Location` never
  reaches Fetch's `perr` branch and surfaces as a generic `*url.Error`.
- read: /tmp/0044/main.go (scratch, written then run) - reproduced the
  client-level `failed to parse Location header "..."` error.
- changed: internal/read/fetch.go - added `targetName` (scheme://host:port/path,
  userinfo dropped entirely; `Redacted()` keeps the username) and used it for
  the refused-hop `Target`/messages and the hop-count `Target`; added
  `badLocationRefusal` (redirect_blocked, empty Target, message naming the
  referring URL) used by the `perr` branch and by a new `isBadLocationError`
  check on the `client.Do` error, which is where the malformed Location
  actually surfaces; kept `client.Do` and all other taxonomy/error paths
  unchanged, and left the (now defensive) `perr` branch in place.
- ran: go test ./internal/read/ -run 'TestFetchRedactsUserInfoEntirely|TestFetchUnparseableLocationHidesRawTarget' -count=1 -v -> before the change both FAIL (Target carried `token@`; unparseable Location reported `unreachable`); after the change both PASS.
- ran: gofmt -l . -> empty
- ran: go build ./... -> ok
- ran: go vet ./... -> ok
- ran: go test ./internal/read/ -count=1 -v -> all 22 cases PASS
- ran: go test ./... -count=1 -> all packages ok (cli, config, egress, read, search, state), exit 0
