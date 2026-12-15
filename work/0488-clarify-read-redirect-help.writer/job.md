---
agent: writer
mode: source
files:
  - internal/cli/help.go
---

## Why

Correct inaccurate user-visible wording from the reviewed interim return. Cross-site hops can succeed; final_url records the result. Invalid/unusable Location, non-HTTP(S), downgrade and sixth hop are redirect_blocked (name refused target when renderable); the private-address refusal is blocked_target, not a generic redirect_blocked. Locationless redirect status is http_error. Referer, URL fields and diagnostics exclude userinfo.

## Do

Edit only the composed read redirect/credential help paragraphs: drop the misleading 'no silent destination change' claim, describe distinct refused-hop classifications and conditional target naming, same-origin Referer with no userinfo, and short URL credential scope/plain HTTP wording. Preserve approved cross-site, per-URL/retry budget, checked destinations, TLS, and final_url facts. Keep all source behavior, other help, and tests unchanged. Run task check. No commits.

## Read

- `internal/cli/help.go` read section, `internal/read/fetch.go` and `internal/cli/read_test.go` help/behavior facts (context only).

## Done when

Concise accurate policy paragraph, no unrelated edits, all checks green.

## Stop if

A correction would require behavior or test changes; report exact conflict.
