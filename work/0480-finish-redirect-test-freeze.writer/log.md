---
status: done
---
## State
Base: f05b9a697e1e786e7cec97a3b44f4e8cca56737b
Done: Tightened redirect, final_url and credentials/plain-HTTP help facts to compact contextual phrases/regexes without silent wording, kept safety rows, and made the egress redirect authority fixture use two ordinary httptest servers on distinct ports.
Blocked: -
## Work
- read: work/0480-finish-redirect-test-freeze.writer/job.md
- read: work/0480-finish-redirect-test-freeze.writer/log.md
- read: internal/cli/read_test.go
- read: internal/egress/egress_test.go
- read: internal/cli/cli_test.go (existing helpFactCase helper)
- read: internal/cli/help.go (affected help wording context)
- read: internal/egress/site.go (authority predicate/policy error context)
- changed: internal/cli/read_test.go - tightened redirects/final_url/credentials help facts to short contextual fragments and compact regexes, removed the silent-wording requirement, and left existing safety rows intact
- changed: internal/egress/egress_test.go - replaced the second-loopback-IP listener in TestRedirectHopOutsideRuleRefused with two ordinary httptest servers, port-based caller predicate, inner ErrOutsideRule/host check, and zero-target-GET assertion; initial host-refusal coverage unchanged
- ran: go test ./internal/cli ./internal/egress ./internal/search (baseline, targeted/full) -> cli red on TestReadNamedCredentialsPositionalAndStdin (positional, stdin), TestReadHelpContent (redirects, redirect_safety_rules, final_url, credentials_and_plain_HTTP), TestReadProxyFollowsCrossSiteRedirect; egress and search green
- ran: gofmt -l internal/cli/read_test.go internal/egress/egress_test.go -> no output
- ran: go test ./internal/cli -run 'TestReadHelpContent|TestReadNamedCredentialsPositionalAndStdin|TestReadProxyFollowsCrossSiteRedirect' -count=1 -v -> same red parents/children; tightened rows reject missing phrasing for five redirects per URL across retries, final_url resulting URL without userinfo, and credentials own request/not forwarded/plain HTTP
- ran: go test ./internal/egress -count=1 -> ok
- ran: go test ./internal/search -count=1 -> ok
- ran: task check -> build ok; tests fail only on the unchanged expected red families in internal/cli (TestReadNamedCredentialsPositionalAndStdin children, TestReadHelpContent four children, TestReadProxyFollowsCrossSiteRedirect) and internal/read cross-site/credential/hop freeze tests, with internal/egress and internal/search ok (exit 201)
