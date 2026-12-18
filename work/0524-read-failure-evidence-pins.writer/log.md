---
status: done
---
## State
Base: 6dca8b2bfc4200ca81e6f5887c0b867f17ccfe08
Done: Added the two targeted Fetch-boundary pins in internal/read/fetch_test.go (single-proxy hostname NXDOMAIN and plaintext HTTP answer to TLS ClientHello); measured both intended reds and all existing controls green; gofmt clean.
Blocked: -
## Work
- read: work/0524-read-failure-evidence-pins.writer/{job,log}.md; internal/read/{fetch,fetch_test}.go; internal/egress/site.go; AGENTS.md; work/0511-read-stress-followups.architect/job.md (Task 2); /tmp/0518/review-0523-repro.out; /tmp/0518/review-repro.py
- read: work/0522-classify-read-fetch-failures.writer/{job,log}.md and work/0523-read-fetch-failure-source.reviewer/{job,log}.md (beyond Read: confirmed the existing failure-class contract and the reported DNS misattribution); /tmp/0518/0520/fetch_test.go.diff and work/0521-read-fetch-failure-freeze.reviewer/log.md (beyond Read: matched the existing diagnostic-table and child-fixture idioms); DESIGN.md (grep: §7 error-class contract); GOROOT net/http/client.go, net/lookup.go and net/ipsock.go (beyond Read: measured ErrSchemeMismatch mapping and numeric-literal resolver path)
- changed: internal/read/fetch_test.go - added schemeMismatchServer (bounded raw loopback listener reading the TLS ClientHello record then answering HTTP), the TLS scheme-mismatch row in TestFetchFailureMessageClasses, and the single-proxy hostname-resolution-failure subtest in TestFetchRouteTerminalRefusals with route metadata and unsafe-attribution assertions
- changed: work/0524-read-failure-evidence-pins.writer/log.md - this log
- ran: gofmt -w internal/read/fetch_test.go && gofmt -l internal/read/fetch_test.go -> no output
- ran: go test ./internal/read -run 'TestFetch(FailureMessageClasses|RouteTerminalRefusals)$' -count=1 -v -> intended reds: TLS row "fetching : the request failed" names no tls marker; DNS proxy row fails with wrong "target DNS name could not be resolved" after status/route assertions passed; existing rows in both tables (cert TLS, short, cancel, deadline; private, refused redirect, direct/pooled target DNS, oversized) pass
- ran: go run /tmp/0518/0524/verify_tls.go -> record type 22 size 1567, net/http error is *url.Error "http: server gave HTTP response to HTTPS client", errors.Is(err, http.ErrSchemeMismatch)=true
- ran: go test ./internal/read -count=1 -v -> only TestFetchFailureMessageClasses/plaintext_HTTP_answer_to_TLS_ClientHello and TestFetchRouteTerminalRefusals/single_proxy_hostname_resolution_failure fail; all other internal/read tests including generic fallback and gzip controls pass
- ran: go test ./internal/cli -count=1 -> ok
- ran: go build ./... && go vet ./internal/read && gofmt -l internal/read/fetch_test.go -> OK
- limitation: did not run task check because task build writes ./bin/blip outside the job's allowed paths and the frozen tests include the intended reds; ran go build ./..., go vet and gofmt directly.
