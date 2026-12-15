---
status: done
---
## State
Base: ce72e52a092bea046ed6fcaab17f0b9d457a89e0
Done: Tightened the three affected read help rows (redirects, final_url, credentials/plain HTTP) and the misleading egress wrapper-URL assertions/fixture; measured baseline unchanged: tightened help rows red for missing facts, egress authority checks green, no unrelated reds.
Blocked: -
## Work
- read: work/0478-tighten-redirect-freeze-assertions.writer/job.md, work/0478-tighten-redirect-freeze-assertions.writer/log.md
- read: internal/cli/read_test.go, internal/egress/egress_test.go (allowed test paths)
- read: internal/cli/cli_test.go (matching helpFactCase/runHelpFactCases helper), internal/cli/help.go, internal/egress/site.go (current contracts, as directed)
- read: work/0477-review-redirect-cli-egress-freeze.reviewer/job.md and log.md (beyond Read: confirmed false-positive findings referenced by Why), work/0475-freeze-read-redirect-policy.writer/job.md and log.md (beyond Read: frozen help facts and intended baseline)
- read: internal/read/fetch_test.go (beyond Read: grep only, reuse loopback 127.0.0.2 fixture idiom), Taskfile.yml (beyond Read: confirm task check stages)
- changed: internal/cli/read_test.go - tightened redirects row to require five-hop limit tied to per-URL and retries (drop "silent"), final_url row to tie final_url to resulting URL and userinfo-free reporting, credentials/plain HTTP row to tie Basic auth/userinfo to own request only, not passed onward, and unencrypted on plain HTTP, using sentence-bounded semantic regexps.
- changed: internal/egress/egress_test.go - asserted policy reasons through the unwrapped *url.Error reason rather than the wrapper-printed URL in out-of-rule checks; replaced the redirect refusal fixture's out-of-rule.invalid target with a loopback 127.0.0.2 recording server, retaining ErrOutsideRule, host/port predicate and zero-hit boundary checks.
- ran: go test ./internal/cli -run '^TestReadHelpContent$' -v (before edits) -> exit 1; red rows redirects (cross-site + old retry regexp), redirect_safety_rules, final_url, credentials_and_plain_HTTP; 11/15 subtests passed.
- ran: go test ./internal/egress -run '^(TestOutOfRuleHostRejectedBeforeConnect|TestRedirectHopOutsideRuleRefused|TestAuthorityPredicateMatchesHostAndPort)$' -v (before edits) -> exit 0, 3/3 passed.
- ran: syntax/behaviour probe of tightened regexps against representative intended help prose and partial/unrelated snippets -> intended same-sentence semantic phrasings matched; unrelated per-URL/redirect/final_url/credential snippets did not.
- ran: go test ./internal/cli -run '^TestReadHelpContent$' -v (after edits) -> exit 1; same four rows red only for the missing facts under the tightened patterns; 11/15 subtests passed (no unrelated reds).
- ran: go test ./internal/egress -run '^(TestOutOfRuleHostRejectedBeforeConnect|TestRedirectHopOutsideRuleRefused|TestAuthorityPredicateMatchesHostAndPort)$' -v (after edits) -> exit 0, 3/3 passed.
- ran: task check -> exit 201; build passed, vet/format passed, tests red only at the same known freeze baseline (internal/cli named credentials/help rows/cross-site proxy, internal/read redirect and credential-isolation rows); internal/egress and internal/search passed; no unrelated reds.
- ran: go vet ./... -> exit 0; gofmt -l internal/cli/read_test.go internal/egress/egress_test.go -> no output.
