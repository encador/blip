---
status: done
---
## State
Base: e2878206704a138568f9fc2cf7b50c63c06bbf2f
Done: one raw-line row added to the control-byte table in internal/read/fetch_test.go (`backslash-t-name-del`, name `Location\<literal t>`, DEL in the value) -> `read.CodeUnreachable`; measured green today for the intended reason.
Blocked: -
## Work
- read: work/0269-guard-creds-final-pin.drafter/job.md
- read: work/0269-guard-creds-final-pin.drafter/log.md
- read: work/0268-guard-creds-fix3-review.reviewer/log.md
- read: internal/read/fetch_test.go (1160-1340: the control-byte table, rawHeaderLineServer, the row assertions; 100-125: fetchErr/mustFetcher)
- read: internal/read/fetch.go (330-420: isBadLocationError, mimeErrorPrefix, isMalformedLocationLine)
- changed: internal/read/fetch_test.go - added the `backslash-t-name-del` row (rawLine `"Location\\t: http://attacker.invalid\x7f/x"`, wantCode `read.CodeUnreachable`) after `other-header-del`, and one comment clause recording that the `\t` pair is literal backslash+t, so the unquoted name stays non-Location. No source file, no existing row, no assertion touched.
- ran: `go test ./internal/read/ -run TestFetchControlByteLocationRefused -count=1 -v` before the edit -> 12/12 rows PASS (baseline).
- ran: `go test ./internal/read/ -run 'TestFetchControlByteLocationRefused/backslash-t-name-del' -count=1 -v` -> PASS.
- ran: the same subtest with a temporary `t.Logf` of the fetch error (removed again; file restored from /tmp/0269-guard-creds-final-pin backup, `grep MEASURED` empty) -> MEASURED `code="unreachable" target="" message="fetching http://127.0.0.1:39149/a: the request failed"`; the message names the referring URL and has the transport-failure shape, Target is empty (no raw echo).
- ran: scratch probe in /tmp/0269-guard-creds-final-pin (own raw server + `http.Get`, not the repo tree) to see the transport error the classifier is fed -> `malformed MIME header line: "Location\\t: http://attacker.invalid\x7f/x"`, identical shape to the `X-Where` line. Unquote restores `Location\t` as backslash+t; TrimRightFunc does not trim `t`, so the name is not Location and the response stays the transport failure. This is the discriminator: an escape-matching classifier would read the pair as a tab, trim to `Location`, and wrongly refuse.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean (no vet output, no gofmt hits).
- ran: `go test ./... -count=1` -> all packages ok (cli, config, egress, instance, read, runtime, search, state); no failures, so no not-yet-existing behaviour to record.
## Notes
- Tree left with internal/read/fetch_test.go modified, uncommitted; no git operations beyond reading the current branch/HEAD.
- The job's Do section says "measured green today" and the row is green: the suite is green, this is a guard row, not a pin of missing behaviour. The `Stop if` conditions were not hit.
