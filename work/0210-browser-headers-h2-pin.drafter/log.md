---
status: done
---
## State
Base: 431d244a2f7c5015311c23609211ee1597c9bdc6
Done: the case list (one case: h2 negotiated through the real seams, pinned browser set over h2) is transcribed into internal/read/fetch_test.go:1024 TestFetchNegotiatesHTTP2, measured green through the real pipeline, every fixture fact matched by measured output, project gate green, only internal/read/fetch_test.go changed. The commit is the runner's (the drafter role takes no git action); the tree is ready for subject `0210 browser-headers-h2-pin: pin the h2 read wire` with body `Log: work/0210-browser-headers-h2-pin.drafter/log.md`.
Blocked: -
## Work
- read: work/0210-browser-headers-h2-pin.drafter/job.md
- read: work/0210-browser-headers-h2-pin.drafter/log.md
- read: work/0209-browser-headers.reviewer/log.md (Uncovered item 2: "HTTP/2 on the read wire")
- read: internal/read/fetch_test.go (probe/headersOf/assertReadHeaders idioms, the TLS-root pool idiom in TestFetchRefusesHTTPSDowngrade, imports)
- read: internal/read/fetch.go (NewFetcherWithTLSRoot, newFetcher → egress.NewSiteWithTLSRoot, Fetch loop)
- read: internal/egress/site.go (newSiteClient ForceAttemptHTTP2 at line 104, the TLSClientConfig seam)
- read: internal/egress/egress.go (Rule/SiteRule, NewBrowserRequest header table line 140 - read to locate the drift mutant)
- read: work/0207-browser-headers-tests.drafter/log.md, work/0205-fence-pipe-rows.drafter/log.md (log convention only)
- changed: internal/read/fetch_test.go - appended the `// Cases pinned by review 0209 (browser-shaped read requests, DESIGN §7).` block and TestFetchNegotiatesHTTP2 only (file 1020 → 1066 lines); no existing test or helper touched, probe reused unmodified via a wrapping handler that records r.Proto/r.ProtoMajor
- ran: `go build ./...` in /tmp/0210/tree (tracked tree copied, .git and work/ excluded) -> BUILD_OK, baseline for the scratch measurements
- ran: `go test ./internal/read/ -run TestDiagH2 -v` (scratch-only diag_test.go in /tmp/0210/tree) -> fetched https://127.0.0.1:41193 status=200 body="ok" err=<nil>; observed headers over h2: [Accept-Encoding=gzip Accept-Language=en-US,en;q=0.9 Accept=text/html,... Sec-Fetch-Dest=document Sec-Fetch-Mode=navigate Sec-Fetch-Site=none Sec-Fetch-User=?1 Upgrade-Insecure-Requests=1 User-Agent=Mozilla/5.0 (X11; Linux aarch64) ... Chrome/158.0.0.0 Safari/537.36] — exactly the pinned set plus Go's own Accept-Encoding, so assertReadHeaders' no-extra-header loop holds over h2 unmodified
- ran: `go test ./internal/read/ -run TestFetchNegotiatesHTTP2 -count=1 -v` (scratch copy, patch applied) -> PASS
- ran: same scratch copy with `ForceAttemptHTTP2: true,` deleted from internal/egress/site.go (scratch only, never in the tree) -> `the server saw "HTTP/1.1", want HTTP/2: the read transport must negotiate h2 over TLS` / FAIL - the guard is live, and this is the only case whose subject it is
- ran: fresh copy of the final tracked tree (/tmp/0210/final), ForceAttemptHTTP2 removed again -> `go test ./internal/read/ -count=1` FAILs on exactly TestFetchNegotiatesHTTP2 (`the server saw "HTTP/1.1" (ProtoMajor 1), want HTTP/2`), everything else in the package ok - the pin is the only red, not a side effect
- ran: copy with the `Accept-Language` row deleted from egress.NewBrowserRequest (/tmp/0210/final-drift) -> `h2 request: Accept-Language = "", want "en-US,en;q=0.9": a read request carries the pinned browser header set, not blip's UA` - the header half of the case is live over h2, not vacuous
- ran: `go test ./internal/read/ -run TestFetchNegotiatesHTTP2 -count=1 -v` (tracked tree) -> PASS
- ran: `go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1` (tracked tree) -> build ok, vet ok, gofmt printed nothing; cli 0.085s, config 0.002s, egress 0.004s, instance 14.125s, read 0.102s, runtime 0.062s, search 1.546s, state 0.002s, all ok
- ran: `find . -path ./.git -prune -o -path ./work -prune -o -type f -newer work/0210-browser-headers-h2-pin.drafter/job.md -print` -> ./internal/read/fetch_test.go only; `grep -n "ForceAttemptHTTP2: true" internal/egress/site.go` -> 104 (the impl is untouched)
## Measured fixture
- server: `httptest.NewUnstartedServer` with `EnableHTTP2 = true`, `StartTLS()` — negotiation happens over ALPN on the TLS handshake, no h2c, no hand-built dialer; the fetch goes through `read.NewFetcherWithTLSRoot(pool, true, srv.URL+"/x")` with the pool built from `srv.Certificate()`, i.e. the same seam TestFetchRefusesHTTPSDowngrade / TestFetchAllowsHTTPSUpgrade already use
- measured on the real wire: `r.Proto` = HTTP/2.0 (`ProtoMajor` 2), status 200, body "ok", one request; header set as listed above
- the case's premise is confirmed by measurement, not assumed: with `ForceAttemptHTTP2` removed the same fixture negotiates HTTP/1.1, so the h2 negotiation in the test is the `ForceAttemptHTTP2` effect and not an httptest default
## Assertions pinned
- the fetch succeeds: err nil, `res.Status` == 200, `res.Body` == "ok" (the body as served)
- the server observed h2: recorded `r.ProtoMajor` == 2, failure message carrying both `r.Proto` and `ProtoMajor` (review 0209's case line: `r.ProtoMajor == 2`)
- the pinned browser set over h2: `assertReadHeaders(t, "h2 request", headersOf(t, p, 0), "")` — the file's existing helper, unchanged, with no Referer on the first hop, so the eight pinned headers, the empty Referer and the no-extra-header loop are asserted over h2 exactly as over h1
- no assertion outside the case line: no hit count, no final_url, no Content-Type, no gzip (the reviewer's other uncovered case is not this job's)
## Frozen suite
- Green: every package, including the new TestFetchNegotiatesHTTP2 (internal/read 0.102s); go build, go vet, gofmt clean (`gofmt -l .` printed nothing)
- No intended reds: the patch under test (`ForceAttemptHTTP2: true`, commit 602aea9) is already in the tree, so this case is a pin of landed behaviour, and the failure-mode run above shows which line would go red without it
## Notes
- The case list here is a single case, and it is the reviewer's second uncovered item only; the reviewer's items 1, 3, 4, 5 stay uncovered by design (the job discards them).
- No stop condition met: h2 is negotiable through the public seams (NewFetcherWithTLSRoot + httptest TLS/h2), and removing ForceAttemptHTTP2 changes the observed protocol on the read wire, so the effect is observable and the pin is worth its line.
