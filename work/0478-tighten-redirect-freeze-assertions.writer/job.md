---
agent: writer
mode: tests
files:
  - internal/cli/read_test.go
  - internal/egress/egress_test.go
---

## Why

Correct confirmed test-only false positives before source. Help must actually connect the five-hop limit to each URL and retries; connect URL credentials to their own request, not passed onward, unencrypted on plain HTTP; final_url must identify the resulting URL and userinfo-free reporting. Help need not say 'silent'. Shared dialer applies its explicit authority predicate after address splitting; the policy reason is not net/http's formatted URL wrapper. Runtime guard and other composition gaps are already assigned to the closed lab.

## Do

Tighten only the affected help fact rows (semantic, not exact snapshots; avoid words satisfied by unrelated paragraphs). In egress fix/remove the misleading test that would pass from the wrapper URL alone, retaining ErrOutsideRule and the existing caller authority boundary checks. Use a loopback recording refusal if changing the fixture; no external DNS. Verify same baseline: tightened help rows red for missing facts, authority checks green, no unrelated reds. Report measured checks. No source changes, no commits.

## Read

- Allowed files' redirect/help cases and matching helper in `internal/cli/cli_test.go`.
- `internal/cli/help.go`, `internal/egress/site.go` for current contracts only.

## Done when

Only approved assertion fixes, with measured baseline and log.

## Stop if

Scope would need to expand.
