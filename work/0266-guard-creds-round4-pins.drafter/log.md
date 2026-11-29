---
status: done
---
## State
Base: ef9f560a63faf577b9d59bb696716de01e3a2045
Done: all three cases written and measured through the real pipeline; case 1's two rows red today for the intended classifier reason; cases 2 and 3 measured green today; gate (build, vet, gofmt) clean, suite red only on the two new rows.
Blocked: -
## Work
- read: work/0266-guard-creds-round4-pins.drafter/job.md
- read: work/0266-guard-creds-round4-pins.drafter/log.md
- read: work/0265-guard-creds-fix2-review.reviewer/log.md
- read: internal/read/fetch_test.go (whole file, incl. TestFetchControlByteLocationRefused and its rawHeaderLineServer idiom)
- read: internal/cli/read_test.go (lines 1-62 readPage/decodeReadArray; 1540-1679 TestReadStripsUserinfo* / TestReadPayloadURLNameVerbatim)
- read: internal/read/fetch.go (lines 230-396: targetName, finalURLName, strippedURLName, StripUserinfo, isBadLocationError, isMalformedLocationLine)
- read: internal/cli/read.go (lines 100-284: the named := read.StripUserinfo(raw) call site, readOne, readError, readExitCode)
- not opened: DESIGN.md and DECISIONS.md - both are project docs outside the job's Read list, and the case lines are the contract.
- changed: internal/read/fetch_test.go - two raw-line rows added to the control-byte table (`del-name-del`: `location\x7f: http://attacker.invalid\x7f/x`; `space-tab-name-del`: `Location \t: http://attacker.invalid\x7f/x`, real tab) plus a comment naming their measured shapes; no existing row touched; both reuse rawHeaderLineServer and the table's shared assertions (code, message names the referring URL, no raw echo in Target or Message).
- changed: internal/cli/read_test.go - added TestReadStripsUserinfoKeepsAtOutsideAuthority (case 2: `http://user:pw@<loopback>/Café-Menu?to=a@b#f@g`; payload url = named with exactly `user:pw@` cut, query and fragment intact, no `user:pw@` on stdout/stderr) and TestReadStripsUserinfoCutsAtLastAt (case 3: `http://user:pw@evil@<loopback>/x`; payload url = `http://<loopback>/x`, neither `pw` nor `evil` on stdout/stderr), joining the readPage/decodeReadArray idiom and the sibling strip tests' assertion style.
- ran: `go build -o /tmp/0266/blip .` then /tmp/0266/measure.py (real CLI binary against loopback servers, scratch in /tmp/0266) -> case 2 raw `http://user:pw@127.0.0.1:33107/Café-Menu?to=a@b#f@g`: exit 0, payload url `http://127.0.0.1:33107/Café-Menu?to=a@b#f@g`, stderr empty; case 3 raw `http://user:pw@evil@127.0.0.1:33107/x`: exit 0, payload url `http://127.0.0.1:33107/x`, stderr empty; row del-name-del: exit 4, `{"error":{"code":"unreachable","message":"fetching http://127.0.0.1:46467/a: the request failed"}}`; row space-tab-name-del: exit 4, same unreachable shape on its own URL.
- ran: /tmp/0266/errprobe (stdlib-only net/http probe in /tmp, to see the exact text the classifier matches) -> del-name-del wire line quotes as `malformed MIME header line: "location\x7f: http://attacker.invalid\x7f/x"`; space-tab-name-del quotes as `malformed MIME header line: "Location \t: http://attacker.invalid\x7f/x"`.
- ran: `go test ./internal/read -run TestFetchControlByteLocationRefused -v -count=1` -> del-name-del FAIL (code "unreachable", want "redirect_blocked"), space-tab-name-del FAIL (code "unreachable", want "redirect_blocked"), all eight pre-existing rows plus other-header-del PASS.
- ran: `go test ./internal/cli -run TestReadStripsUserinfo -v -count=1` -> TestReadStripsUserinfoFromPayload, TestReadStripsUserinfoKeepsPathVerbatim, TestReadStripsUserinfoKeepsAtOutsideAuthority, TestReadStripsUserinfoCutsAtLastAt all PASS.
- ran: `go build ./... && go vet ./... && gofmt -l .` -> clean (no output).
- ran: `go test ./... -count=1` -> every package ok except internal/read, whose only failures are the two new subtests (del-name-del, space-tab-name-del) on the intended code mismatch.
## Measured status per case
- Case 1a `location\x7f:` (lowercase name, DEL in name and value): RED today, `unreachable`, intended reason. The %q-quoted line is `location\x7f: ...`; the classifier cuts the name at ":" and compares `location\x7f` (the literal 4-character escape) against "location" - the second control byte is never unescaped. Fix direction (unquote the %q line) is exactly this gap.
- Case 1b `Location \t:` (space then real tab before the colon): RED today, `unreachable`, intended reason. The quoted line is `Location \t: ...`; the name after the cut is `Location \t` (space, backslash, t), TrimRight(" ") does nothing because the last char is `t`, then TrimSuffix(`\t`) leaves a trailing space, so the compared name is `"Location "` and never equals "location".
- Case 2 (`@` in query and fragment): GREEN today - payload url is the named URL with exactly `user:pw@` removed, `?to=a@b#f@g` intact, exit 0, no credential on either stream. StripUserinfo's authority cut ends at the first `/`, so the query and fragment `@`s are outside the cut. Not asserted, but measured beside it: final_url is `http://127.0.0.1:PORT/Caf%C3%A9-Menu?to=a@b#f@g` (final_url still renders through url.String), which the case line does not pin.
- Case 3 (double `@` in userinfo): GREEN today - payload url is `http://<loopback>/x`, exit 0, neither `pw` nor `evil` on stdout or stderr; the textual cut already uses strings.LastIndex over the raw authority, matching net/url's last-`@` delimiter.
