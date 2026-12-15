---
agent: writer
mode: tests
files:
  - internal/read/fetch_test.go
  - internal/egress/egress_test.go
  - internal/cli/read_test.go
---

## Why

M26 Task 2 test freeze. Only read's site allowlist is retired; direct and SOCKS must accept cross-site HTTP(S) within one five-hop limit per URL. Still validate all named URLs before requests; every destination goes through existing address guard unless opted in; no HTTPS downgrade, and no TLS/search changes. Named/Location userinfo is Basic auth for its own request and any retry of that same hop; relative locations without userinfo do not inherit it. Referer only on same-origin hops with userinfo removed; output/diagnostic redaction and the rest of URL rendering stay unchanged.

## Do

- Measure fixtures through real CLI/fetch paths; use local listeners and existing test idioms. Freeze CLI named credentials (positional and stdin), no auth at the relative step, exact redacted URL/Referer and stream expectations. Existing redaction and malformed multi-URL checks stay. Update help facts for cross-site, five per URL across retries, safety rules, final_url and unencrypted plain HTTP auth, not exact prose.
- Replace old site-specific fetch assertions (including other redaction cases that used cross-site refusal: keep the rendering/absence assertion via a still-forbidden hop) with affirmative cross-site tests and genuine refusals. Pin flat five/six across different hosts and an intermediate qualifying retry without replay/count reset; pin explicit Location credentials and same-hop retry, including the pooled path. Reuse existing fixtures and tests where possible. Existing TLS/upgrade/locationless/time/retry controls stay. No privileged lab inside package tests; independent required TLS/DNS/guard composition runs separately.
- Retire site-rule-only egress tests; keep the actual guarded transport boundary checks with explicit authority predicates and ErrOutsideRule (host/port) and keep private/rotation checks. Search's existing redirect suite stays untouched; verify it.
- Baseline: desired cross-site behavior and credential isolation/help should fail for that reason; non-changing controls pass. Run task check, report exact failing rows and observed reasons. No source changes or commits.

## Read

- Allowed test paths and relevant caller/callee code in `internal/{read,egress,cli}`. `internal/search/search_test.go` existing redirect coverage. `AGENTS.md`.

## Done when

Scoped package-boundary test diff, independently repeatable intended reds and green controls, measured fixture/outcome notes in your log. Do not make unnecessary harnesses or refactor unrelated tests.

## Stop if

A required case cannot be measured without exceeding test scope; log what does and does not have evidence.
