---
status: done
---
## State
Range: bdcb53b..6f20e39
Blocked: -
## Work
- read: /tmp/0048/diff.patch
- read: internal/read/fetch.go
- read: internal/read/fetch_test.go
## Findings
- internal/read/fetch.go:96 - the constructor error drops the reason: the fix rule requires "the index and the reason", but the message is one generic phrase, so "scheme is not http or https" and "no host" (parseHTTPURL's reasons, which carry no raw input) are no longer distinguishable; no frozen test pins a reason.
- internal/read/fetch.go:96 - the `%w` wrap of the parse error is removed, so the constructor error no longer unwraps to its cause; the fix rules only forbid echoing input, and "no other behaviour may change" is not met here. No test pins either way.
## Uncovered
- NewFetcher(true, "http://user:pw@127.0.0.1:notaport/x"): url.Parse fails (fetch.go:92-96 path); the error must be "named URL 1 ..." with no "pw" and no parser text. Only the ftp scheme branch is pinned (TestNewFetcherRejectsBadURLCleanly).
- NewFetcher(true, <valid URL>, "ftp://user:pw@example.org/x"): the error must name "named URL 2" (1-based, not 0-based). No test pins an index above 1.
- Fetch(ctx, "http://user:pw@127.0.0.1:<port>/x#f") against a server that answers 200 with no redirect: FinalURL (fetch.go:208, finalURLName on the unredirected u) must be "http://127.0.0.1:<port>/x#f". Only the hop path is pinned (TestFetchFinalURLStripsUserinfo).
- A followed hop to "http://user:pw@127.0.0.1:<port>" (no path): finalURLName (fetch.go:254-262) renders no trailing slash, while targetName renders "/". The two helpers diverge on path-less URLs and no test pins FinalURL for that case.
- A followed hop to "http://user:pw@127.0.0.1:<port>/b?q=1#access_token=s3cret": FinalURL keeps "#access_token=s3cret" (finalURLName), while the same URL as a refused target drops the fragment (targetName). No test pins a secret-looking fragment in FinalURL; this is the split the job asked about.
