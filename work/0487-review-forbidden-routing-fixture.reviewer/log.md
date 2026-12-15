---
status: done
---
## State
Range: 8f8b1eb93999b380fcba3f9263789a0d4ad0b4bc..5a95f5dc13026871ae11d7907e208778e9f6779f
Blocked: -
## Work
- read: work/0487-review-forbidden-routing-fixture.reviewer/job.md
- read: /tmp/pi-reviewer-0487-gjzqy6je/diff.patch
- read: internal/cli/read_test.go (fixture hunk, helpers newReadSOCKS/runReadProxy/readProxyPool, TestReadProxyPoolUsesOneEndpoint, TestReadProxyForbiddenRedirect, wantReadFailureEntry)
- read: internal/read/fetch.go
- read: /usr/lib/golang/src/net/http/client.go (CheckRedirect/ErrUseLastResponse returns the 302 before any ftp request)
- read: /usr/lib/golang/src/net/http/server.go (http.Redirect leaves an absolute ftp Location intact)
- read: work/0487-review-forbidden-routing-fixture.reviewer/log.md
## Findings
- none
## Uncovered
- material: In TestReadPoolEntryRoutingFields, append a fourth URL (/plain) after /blocked in the same three-URL pool run; expect a fourth entry with content, the same proxy_url as the refused entry and proxy_rotations 0. The refusal is currently last, so a regression that changes the pool index or endpoint after a terminal refusal without reporting it on that entry is unobserved.
- optional: In the same run, assert arr[2]["error"]["message"] contains "ftp://192.0.2.9/x" and that arr[2] has no content/final_url; expect the forbidden target named in the message and only failure-shaped keys, pinning the array-path diagnostic for the new fixture (TestReadProxyForbiddenRedirect pins only the single-URL envelope).
- optional: In the same run, inspect first.connects()/second.connects() and the origin's hit count; expect CONNECTs addressed only to the origin and no 192.0.2.9 target, so a dial to the refused destination before policy refusal on the pool path becomes visible.
