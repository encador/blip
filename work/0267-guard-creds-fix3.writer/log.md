---
status: done
---
## State
Base: 721f3afa4dffb82a4f5540b68d37a2fe3958453e
Done: both frozen rows (del-name-del, space-tab-name-del) green, every pre-existing frozen case still green, and the full acceptance gate ran green end to end. Only internal/read/fetch.go changed beside this log; no test file touched, nothing committed.
Blocked: -
## Work
- read: work/0267-guard-creds-fix3.writer/job.md
- read: work/0267-guard-creds-fix3.writer/log.md
- read: work/0266-guard-creds-round4-pins.drafter/log.md - the two frozen rows' measured wire and %q shapes
- read: work/0265-guard-creds-fix2-review.reviewer/log.md - the two findings the categorical fix must close
- read: internal/read/fetch_test.go - the frozen TestFetchControlByteLocationRefused table and its raw-line fixtures (read-only)
- read: internal/read/fetch.go - isMalformedLocationLine and the surrounding classifier
- read (beyond the job's Read list, to resolve the trim wording against the DEL row): work/0266-guard-creds-round4-pins.drafter/job.md, work/0255-guard-creds.runner/job.md, work/0264-guard-creds-fix2.writer/job.md and log.md - round 3 had trimmed spaces then a literal `\t`; round 4 asks for the categorical unquote and names DEL/NUL in the name as part of the class.
- read (beyond the list, to confirm the measured error shape): $(go env GOROOT)/src/net/textproto/reader.go (readMIMEHeader, canonicalMIMEHeaderKey, validHeaderFieldByte) - an invalid name byte makes readMIMEHeader quote the whole line with %q, and the quote runs to the end of the error.
- ran: `go run /tmp/0267/rawprobe.go` (scratch) -> del-name-del error is `malformed MIME header line: "location\x7f: http://attacker.invalid\x7f/x"`, space-tab-name-del is `malformed MIME header line: "Location \t: http://attacker.invalid\x7f/x"`, confirming Unquote restores real control bytes.
- ran: `go run /tmp/0267/probe.go` (scratch) -> with the literal job trim `" \t"`, del-name-del is still a non-match (`name = "location\x7f"`), while trimming trailing spaces plus control bytes matches both rows. This is the one place the fix goes beyond the job's literal "spaces and real tabs": trimming only those two leaves the frozen DEL row red, so the trim covers trailing control bytes as well, which is the class the job names (tab, DEL, NUL, two tabs, space-then-tab).
- changed: internal/read/fetch.go - isMalformedLocationLine now recovers the %q-quoted raw line with strconv.Unquote (failed unquote is not a match), cuts it at the first colon, trims trailing spaces and control bytes from the name, and compares EqualFold against "location"; the hand-trimming of escape shapes is gone.
- ran: `go test ./internal/read -run TestFetchControlByteLocationRefused -count=1 -v` -> PASS, all 12 subtests including del-name-del, space-tab-name-del and other-header-del (the malformed non-Location discriminator stays unreachable).
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` -> green: build and vet clean, gofmt printed nothing, every package ok (cli 0.116s, read 0.977s; three packages have no test files).
