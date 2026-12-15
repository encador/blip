---
status: done
---
## State
Base: 788eb3da2b1d429de53ca15565146219d52f906b
Done: Implemented cross-site read hops, Location userinfo isolation, URL-credential fetching with stripped extraction/payload, removed read's site rule and egress Rule/SiteRule helpers, and updated read help; task check passes build/vet/format and internal/read, internal/egress, internal/search, but one frozen CLI test fails.
Blocked: internal/cli/read_test.go:3747-3782 TestReadPoolEntryRoutingFields still redirects its `/blocked` origin to public `http://192.0.2.9:80/elsewhere` and expects `redirect_blocked`. With the named-site restriction retired as required, that is a valid cross-site HTTP hop: read attempts it through the SOCKS pool fixture (port 80 unmapped), so the entry fails `unreachable` (`fetching http://192.0.2.9:80/elsewhere: the request failed`) instead of `redirect_blocked`. This conflicts with the job's cross-site requirement and frozen cross-site success tests; it cannot pass in source scope without editing frozen tests or refusing valid cross-site HTTP redirects.
## Work
- read: work/0484-implement-read-cross-site-hops.writer/job.md
- read: work/0484-implement-read-cross-site-hops.writer/log.md
- read: internal/read/fetch.go
- read: internal/egress/egress.go
- read: internal/egress/site.go
- read: internal/cli/help.go
- read: internal/cli/read.go
- read: internal/read/fetch_test.go
- read: internal/cli/read_test.go
- read: internal/egress/egress_test.go
- read: internal/search/search.go
- read: internal/cli/cli_test.go (beyond Read: helpFactCase/runHelpFactCases semantics)
- read: AGENTS.md
- read: Taskfile.yml (beyond Read: confirm task check stages)
- read: stdlib net/url/url.go and net/http/client.go (beyond Read: verify relative-reference userinfo inheritance and URL Basic auth)
- read: work/0475-freeze-read-redirect-policy.writer/log.md, work/0476-review-redirect-fetch-freeze.reviewer/log.md, work/0477-review-redirect-cli-egress-freeze.reviewer/log.md, work/0478-tighten-redirect-freeze-assertions.writer/log.md, work/0480-finish-redirect-test-freeze.writer/job.md and log.md, work/0481-review-finished-redirect-freeze.reviewer/log.md, work/0482-deduplicate-final-url-help-pin.writer/log.md, work/0483-review-final-url-help-pin.reviewer/log.md (beyond Read: confirm the stale frozen expectation and freeze history)
- changed: internal/read/fetch.go - removed read's named-site rule from Fetcher/newFetcher/refuseHop, passed an explicit permissive authority callback, resolved Location against a userinfo-free copy of the previous URL, and updated comments
- changed: internal/egress/egress.go - deleted unused Rule, normaliseHost and Allows along with their imports
- changed: internal/egress/site.go - deleted SiteRule and registrableDomain and the publicsuffix import; updated the file header comment
- changed: internal/cli/read.go - fetch the original named URL while using the stripped rendering for extraction and payload, and updated readOne/comments
- changed: internal/cli/help.go - replaced the read redirect paragraph with cross-site HTTP(S), flat five-redirect per-URL limit across retries, safety, Referer, final_url and credential facts
- ran: task check -> build/vet/gofmt passed; internal/read, internal/egress, internal/search ok; internal/cli failed only TestReadPoolEntryRoutingFields (exit 1)
- ran: go test ./internal/cli -run '^TestReadPoolEntryRoutingFields$' -count=1 -v -> FAIL read_test.go:3782 third entry error unreachable want redirect_blocked (exit 1)
- ran: go test ./internal/read ./internal/egress ./internal/search ./internal/cli -count=1 -> read/egress/search ok; cli same single failure (exit 1)
