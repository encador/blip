---
status: done
---
## State
Base: ef04b1c06b04e1f12274e5754282dff271a3567b
Done: Collapsed the duplicate final_url redaction phrase assertions into one requirement; focused baseline test stays red on missing help.
Blocked: -
## Work
- read: work/0482-deduplicate-final-url-help-pin.writer/job.md, internal/cli/read_test.go, internal/cli/cli_test.go, work/0482-deduplicate-final-url-help-pin.writer/log.md
- read: work/0481-review-finished-redirect-freeze.reviewer/job.md and log.md (beyond Read: confirmed the reviewer finding that both synonymous final_url redaction phrasings were required)
- read: PLAN.md, DESIGN.md, internal/cli/help.go via grep only (beyond Read: checked whether final_url help wording was already fixed; no source edited)
- changed: internal/cli/read_test.go - merged the two synonymous userinfo-absence regexps in TestReadHelpContent's final_url case into one alternation assertion, preserving the resulting-URL requirement and leaving want final_url intact
- ran: go test ./internal/cli -run 'TestReadHelpContent/final_url' -v (before edit) -> FAIL as expected on baseline: help missing "final_url", both result and redaction regexps missing
- ran: python regex check on sample phrasings -> both "final_url is the resulting URL without userinfo." and "final_url reports the resulting URL with userinfo removed." match both assertions; unrelated flag text matches neither
- ran: go test ./internal/cli -run 'TestReadHelpContent/final_url' -v (after edit) -> FAIL as expected on baseline: help missing "final_url" and both regexps missing
- ran: gofmt -l internal/cli/read_test.go -> no output
