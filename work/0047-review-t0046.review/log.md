---
status: done
---
## State
Range: f6c7ee1..1db6e90
Blocked: -
## Work
- read: work/0047-review-t0046.review/job.md
- read: /tmp/0046/diff.patch
- read: internal/read/fetch_test.go
- read: internal/read/fetch.go
## Findings
- internal/read/fetch.go newFetcher (unchanged by the patch, ~line 97) - `fmt.Errorf("read: named URL %q: %w", raw, err)` echoes raw caller input and url.Parse's quoted text, so `NewFetcher(true, "ftp://user:pw@example.org/x")` returns an error containing `user:pw`; the patch's own Fetch comment ("no URL text is echoed") and the caller-input clause of the rule are not applied here, and TestNewFetcherRejectsBadURL only asserts err != nil.
## Uncovered
- Hop limit with a credentialed Location: /c0../c4 redirect to /c1..../c5 (hops = 5), /c5 answers 302 with `Location: http://user:pw@127.0.0.1/x`; hops becomes 6 in the hop-limit branch of Fetch (line ~177). Expect redirect_blocked, Target `http://127.0.0.1/x`, Message without `pw`. TestFetchHopLimitRedactsCredentialedTarget never follows its credentialed Location (it sits on /c6, past the limit), so this is unpinned.
- Non-http in-site Location with credentials: Location `ftp://user:pw@127.0.0.1/x` on a named 127.0.0.1 site. Expect redirect_blocked, Target `ftp://127.0.0.1/x`, Message without `pw` (refuseHop non-http branch). Unpinned.
- Credentialed initial named URL, no redirect: NewFetcher(true, "http://user:pw@127.0.0.1:1/x") then Fetch of the same URL. Expect unreachable, Message `fetching http://127.0.0.1:1/x: the request failed`, no `pw`. The first-request branch is never exercised with userinfo.
- Successful in-site hop with userinfo: Location `http://user:pw@127.0.0.1:P/ok` on the named site. Fetch succeeds, but FinalURL is set from u.String() (return in Fetch, ~line 206), so it still carries `user:pw@`. No pin covers FinalURL for a credentialed hop; the single rule is applied only to error text.
- Query and fragment on a named URL that fails: Fetch("http://127.0.0.1:1/x?token=abc#frag") is unreachable. Expect Message `fetching http://127.0.0.1:1/x?token=abc: the request failed` (query kept, fragment dropped). No test pins a query in a non-redirect Message.
