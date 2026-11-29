---
status: done
---
## State
Base: 30bb4632642d30605851843dc3b49226a2e80c81
Done: both cases written and measured red today for their intended reason; build, vet and gofmt clean; the suite fails only in the two intended cases.
Blocked: -
## Work
- read: work/0263-guard-creds-round3-pins.drafter/job.md
- read: work/0263-guard-creds-round3-pins.drafter/log.md
- read: work/0262-guard-creds-fix-review.reviewer/log.md
- read: internal/read/fetch.go (full: isMalformedLocationLine:341, StripUserinfo:286-300, strippedURLName/finalURLName)
- read: internal/read/fetch_test.go:1100-1295 (rawHeaderLineServer, TestFetchControlByteLocationRefused table)
- read: internal/cli/read_test.go:1-90 (readPage/decodeReadArray) and 1529-1649 (TestReadPayloadURLNameVerbatim, TestReadStripsUserinfoFromPayload)
- read: internal/cli/read.go:100-160 (StripUserinfo feeds the fetch and the payload url)
- changed: internal/read/fetch_test.go - added the raw-line table row `{"tab-name-del", "", false, "", "Location\t: http://attacker.invalid\x7f/x", ""}` (wantCode empty -> redirect_blocked) and a comment clause saying the real tab is %q-quoted as `\t`, so the classifier must match that form; no existing row touched.
- changed: internal/cli/read_test.go - added TestReadStripsUserinfoKeepsPathVerbatim after TestReadStripsUserinfoFromPayload: credentialed named URL `<loopback>/Café-Menu` under --allow-private, asserts exit 0, one entry, no `user:pw@` on stdout or stderr, and `url` == the named URL with exactly `user:pw@` removed (`…/Café-Menu`); final_url deliberately not asserted (review 0262 classified its canonical rendering as pre-existing and separately pinned).
- ran: `go test ./internal/read/ -run TestFetchControlByteLocationRefused -count=1 -v` -> all 9 prior subtests PASS; tab-name-del FAIL `code "unreachable", want "redirect_blocked"` (intended red; the fixture's real tab on the wire re-quotes as `\t`, so TrimRight(" \t") misses).
- ran: `go test ./internal/cli/ -run TestReadStripsUserinfoKeepsPathVerbatim -count=1 -v` -> FAIL `url http://127.0.0.1:PORT/Caf%C3%A9-Menu, want … "http://127.0.0.1:PORT/Café-Menu"` (intended red: StripUserinfo re-renders through url.String(); exit 0 and the credential checks passed, so the fixture is served and only the encoding differs).
- ran: `go build ./... && go vet ./...` -> clean; `gofmt -l .` -> no output.
- ran: `go test ./... -count=1` -> FAIL only in internal/cli (TestReadStripsUserinfoKeepsPathVerbatim) and internal/read (TestFetchControlByteLocationRefused/tab-name-del); every other package ok.
