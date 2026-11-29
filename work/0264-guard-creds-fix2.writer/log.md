---
status: done
---
## State
Base: cd56eb13045dee9cbf77d3b7dcc3fb090e53a4cc
Done: both frozen pins green; the acceptance gate ran green end to end; only internal/read/fetch.go changed beside this log; no test file touched, nothing committed.
Blocked: -
## Work
- read: work/0264-guard-creds-fix2.writer/job.md
- read: work/0264-guard-creds-fix2.writer/log.md
- read: work/0263-guard-creds-round3-pins.drafter/log.md (the two intended reds and their measured shapes)
- read: work/0262-guard-creds-fix-review.reviewer/log.md (findings: %q-quoted tab, url.String() re-escaping)
- read: internal/read/fetch.go (full: isMalformedLocationLine, StripUserinfo, strippedURLName/finalURLName)
- read: internal/read/fetch_test.go:1190-1330 (rawHeaderLineServer, TestFetchControlByteLocationRefused table incl. tab-name-del)
- read: internal/cli/read_test.go:1560-1690 (TestReadPayloadURLNameVerbatim, TestReadStripsUserinfoFromPayload, TestReadStripsUserinfoKeepsPathVerbatim)
- read: internal/cli/read.go:100-160 (read.StripUserinfo feeds the fetch, extraction and payload url)
- read: DESIGN.md:255-285 (payload url = named URL with userinfo stripped) and 400-425 (redirect refusal, control bytes included)
- read (stdlib, beyond the list to confirm the measured shape): /usr/lib/golang/src/net/textproto/reader.go:500-585 - the malformed-line error is fmt.Sprintf("malformed MIME header line: %q", kv), so a real tab in the name is the two characters `\t` and DEL is `\x7f`
- changed: internal/read/fetch.go - isMalformedLocationLine now trims trailing spaces then one literal `\t` before EqualFold("location"), so the noCanon tab-name row classifies as redirect_blocked (X-Where, Location-Policy and X-Via still cut at the first colon and stay unreachable)
- changed: internal/read/fetch.go - StripUserinfo cuts the userinfo substring out of the raw text (authority after "://" up to the first '/', '?', '#', userinfo ending at the last '@') when parse succeeds and u.User != nil, so a non-ASCII path stays byte-identical; unparseable and userinfo-free input still return raw unchanged, and the exported shape is unchanged
- ran: `go test ./internal/read/ -run TestFetchControlByteLocationRefused -count=1 -v` -> PASS, all 10 subtests including tab-name-del
- ran: `go test ./internal/cli/ -run 'TestReadStripsUserinfoKeepsPathVerbatim|TestReadStripsUserinfoFromPayload|TestReadPayloadURLNameVerbatim' -count=1 -v` -> PASS, all three (the keeps-path pin and both prior credential pins)
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> green: build and vet clean, gofmt printed nothing, every package ok (cli 0.169s, read 0.979s, all others ok; three packages have no test files)
