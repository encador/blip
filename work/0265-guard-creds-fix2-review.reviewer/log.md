---
status: done
---
## State
Range: 785bcc646a550ac646f86d6969b632c04d5cc21c..70005335621d0c3b522ca95263b2a4213d584514
Verdict: changes-required (2 findings, both on the isMalformedLocationLine name trim; StripUserinfo hunk judged clean)
Blocked: -
## Work
- read: work/0265-guard-creds-fix2-review.reviewer/job.md
- read: work/0265-guard-creds-fix2-review.reviewer/log.md
- read: /tmp/0265/diff.patch
- read: internal/read/fetch.go (whole file)
- read: internal/read/fetch_test.go (lines 1140-1330: controlByteLocationServer, lowercase and raw-line servers, TestFetchControlByteLocationRefused)
- read: internal/cli/read_test.go (lines 786-826; 1540-1690: TestReadStripsUserinfo*, TestReadPayloadURLNameVerbatim)
- grep: internal/**/*_test.go for StripUserinfo, Location, userinfo, tab, malformed (match list only)
- not opened: DESIGN.md §7. The job lists it, but the addendum forbids opening DESIGN.md; the contract pins are taken from the job's stated measured facts.
- not run: the acceptance command (reviewer has no shell). Build, vet and gofmt were judged by reading the hunks: no unused variables, imports already present, no visible format problems.
- not located: Go's net/url source. The LastIndex('@') authority rule is from memory, not checked against source.
## Findings
- internal/read/fetch.go:365 - TrimSuffix strips only one quoted `\t`, so a Location name with two tabs (`Location\t\t:`) or space-then-tab (`Location \t:`) stays non-"location", isMalformedLocationLine returns false, and Fetch returns unreachable "the request failed" where the pinned "any reason" contract requires redirect_blocked; fetch_test.go:1249-1257 has only the one-tab row.
- internal/read/fetch.go:364-365 - only spaces and one `\t` are trimmed from the %q-quoted name, so a Location name with another control byte (`Location\x7f:`, `Location\x00:`, rendered `\x7f`/`\x00` in the error) falls through to unreachable instead of redirect_blocked; the test's own rule (the name the classifier sees differs from the wire, the refusal must still match) covers this sibling and no row pins it.
## Uncovered
- Credentialed named URL whose query and fragment carry '@': `http://user:pw@127.0.0.1:P/x?to=a@b#f@g` through StripUserinfo (CLI single read). Expected payload url `http://127.0.0.1:P/x?to=a@b#f@g`, with no "user:pw@" in stdout or stderr. The cut stops at the first '/', so the '@' after it must survive; no test has an '@' outside the userinfo.
- Double '@' in userinfo: `http://user:pw@evil@127.0.0.1:P/x`. Expected payload url `http://127.0.0.1:P/x` with neither "pw" nor "evil" in output. The patch's LastIndex('@') rule is pinned by no test.
- Two-hop 302 chain where hop 2's own response carries `Location\t: http://x\x7f/`. Expected redirect_blocked whose message names hop 2's URL (the current u), not the first URL. Current tests put the malformed line on hop 1 only.
- Credentialed non-ASCII path, single successful read: `http://user:pw@127.0.0.1:P/Café-Menu`. Expected payload url is the verbatim path with "user:pw@" removed. Expected final_url equals the same string, since finalURLName's comment says final_url reports the URL as named. fetch.go:260 renders final_url through strippedURLName (url.String), which re-escapes to /Caf%C3%A9-Menu, so url and final_url differ. The tests check final_url only for an ASCII path.
- Lowercase header name with the tab-in-name row: `location\t: http://x\x7f/` on a single hop. Expected redirect_blocked naming the referring URL. Current rows use the capital name for tab-name-del and lowercase only for value-side bytes.
