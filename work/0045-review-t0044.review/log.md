---
status: done
---
## State
Range: ba06e98..790e13b
Blocked: -
## Work
- read: work/0045-review-t0044.review/job.md
- read: /tmp/0044/diff.patch
- read: internal/read/fetch.go
- read: internal/read/fetch_test.go
## Findings
- internal/read/fetch.go:160 - blocked_target for a followed hop still renders `u.Redacted()`, which keeps the username; hop `http://token@localhost:P/x` with allowPrivate=false gives Message "target http://token@localhost:P/x is a private address". Contradicts review 0043's "userinfo never survives in Target/Message" and the TestFetchRedactsUserInfoEntirely rule; the fix-rule list names only three refusal paths, so triage whether blocked_target is in scope.
- internal/read/fetch.go:163 - unreachable Message uses `u.Redacted()` plus `%v` of the client's *url.Error; net/http's url.Error keeps the username (stripPassword drops only the password, from my knowledge of the stdlib, not verified here). Hop `http://token@127.0.0.1:<closed>/x` puts "token@" in Message. Same contract as line 160.
- internal/read/fetch.go:157 - isBadLocationError matches the stdlib text "failed to parse Location header "; if that text changes, the error falls through to line 163 and `%v` embeds the raw Location (`%q`), reintroducing the raw-header leak the fix rules forbid. Latent: no current misclassification, since other net/http parse errors lack the prefix.
## Uncovered
- Two-hop chain: /a 302 -> /b (same site, allowed); /b answers 302 with Location "http://[bad". Expect redirect_blocked, empty Target, Message naming http://host/b (the current referrer), not /a and not the header. No test pins a malformed Location after a hop.
- Hop from a named http host to `http://token@127.0.0.1:<closed port>/x` (in-site, dial refused). Expect unreachable with no "token@" in Message. TestFetchUnreachable has no userinfo; this is the line 163 case.
- Cross-site hop Location `http://user:pw@127.0.0.9` (no path). targetName (fetch.go, targetName) yields `http://127.0.0.9` with no `/path`, against the stated `scheme://host[:port]/path` form. Unpinned.
- Location `http:user:pw@127.0.0.9/x` (opaque, parses) from a named http host. refuseHop yields "hop to http:// is outside the named sites" with Target "http://": targetName emits a host-less target. Unpinned.
- Cross-site hop Location `http://127.0.0.9/x?token=abc#frag`. Expect Target "http://127.0.0.9/x" with query and fragment absent. No test pins that a query-borne secret stays out of Target.
