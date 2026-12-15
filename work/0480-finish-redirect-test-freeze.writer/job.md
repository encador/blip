---
agent: writer
mode: tests
files:
  - internal/cli/read_test.go
  - internal/egress/egress_test.go
---

## Why

Test freeze only: finish bounded corrections discovered in review. Help must state the five-hop limit per URL across retries and URL credentials for their own request, not passed to later hops, unencrypted on plain HTTP. `final_url` is the resulting URL without userinfo. Do not require wording about silent changes. Shared guard's authority fixtures should not require a second configured loopback IP.

## Do

- Keep changes small. For the affected help facts use short contextual phrase fragments or compact regexes instead of synonym enumerations (no regex longer than ~120 chars). Agree on simple concepts/wording: 'five redirects per URL' (or 5), 'across … retries' tied to cap, credentials apply to their own request and are not forwarded to later hops, credentials/final_url report rules. Use the existing helper. Show missing-phrase examples are rejected without forcing arbitrary punctuation or exact sentence snapshots. Existing safety fact rows stay.
- Use two ordinary httptest servers on distinct ports in TestRedirectHopOutsideRuleRefused; the explicit caller predicate must accept the first and refuse the second based on port, with ErrOutsideRule and no target GET. Keep the separate initial host-refusal coverage. Preserve any relevant inner policy reason check (not an outer URL-only match).
- Run task check; expected same red parents/children, green egress (and search). Preserve measured report. No other edits or commits.

## Read

- Allowed files' affected tests; `internal/cli/cli_test.go` helpers, `internal/cli/help.go`, `internal/egress/site.go` context.

## Done when

Focused red freeze and green unchanged controls; portable egress fixture and simple help facts.

## Stop if

A required behavior is not testable within scope.
