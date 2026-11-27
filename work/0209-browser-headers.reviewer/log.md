---
status: done
---
## State
Range: 7a20a54058eb4b1669ff9cf1b1ea2fc053b0e876..602aea971f0f985fafa5fc93c337c94b52223661
Blocked: -
## Work
- read: /tmp/0209/diff.patch
- read: work/0209-browser-headers.reviewer/job.md
- read: work/0209-browser-headers.reviewer/log.md
- read: internal/egress/egress.go
- read: internal/egress/site.go
- read: internal/read/fetch.go
- read: internal/egress/egress_test.go
- read: internal/read/fetch_test.go
- not opened: DESIGN.md, DECISIONS.md, work/0173-m8-defects.architect/job.md (addendum reviewer boundary; the job's Read list names them). The pinned header values were judged against the job's "Do" section, which restates them.
## Findings
- none
## Uncovered
- Gzip response on a read: httptest.NewServer serving `Content-Encoding: gzip` with a gzipped "ok" body; Fetch via NewFetcher(true, url). Expected: Body == "ok" (Go's transport decodes the gzip it advertised, since Accept-Encoding is not set by hand). No test checks that the advertised gzip is decoded; assertReadHeaders allows Accept-Encoding without asserting it.
- HTTP/2 on the read wire: httptest.NewUnstartedServer(probe) with EnableHTTP2=true, StartTLS; Fetch via NewFetcherWithTLSRoot(pool, true, url). Expected: success, probe sees r.ProtoMajor == 2, pinned set intact, body "ok". No test negotiates h2 (httptest.NewTLSServer offers http/1.1 only), so the ForceAttemptHTTP2 effect is unexercised.
- Private guard on the h2 path: same TLS h2 server as above, NewFetcherWithTLSRoot(pool, false, https://127.0.0.1:port/x). Expected: code blocked_target, server hits 0. The guard is only exercised over plain http in the named tests.
- Three same-origin hops: /a → /b → /c on one mux, /c serves "ok". Expected: all three requests carry the pinned set; Referer on /b is /a and on /c is /b. Tests check at most two hops.
- Same-origin hop then cross-origin hop: 127.0.0.1:p1/a → 127.0.0.1:p1/b (same origin) → 127.0.0.1:p2/c (same host, other port, allowed by the host rule). Expected: hop at p2 carries the pinned set and no Referer (the reset after a cross-origin decision). Existing cross-origin test has Referer empty on hop 1 anyway, so the reset is not exercised.
