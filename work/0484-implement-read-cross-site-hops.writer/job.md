---
agent: writer
mode: source
files:
  - internal/read/fetch.go
  - internal/egress/egress.go
  - internal/egress/site.go
  - internal/cli/help.go
  - internal/cli/read.go
---

## Why

M26 Task 2 source only, after reviewed frozen tests. Retire exactly read's site restriction, and implement request-scoped Basic auth from URL userinfo. Keep upfront validation of all named URLs, 30s chain/5s connect, flat five redirects per URL across routes, only same-origin Referer, HTTPS upgrade allowed/downgrade rejected, normal TLS and address checks, error/result rendering, and all retry/proxy/search behavior.

## Do

- In newFetcher/Fetch/refuseHop, remove read's named-site restriction. Delete unused egress Rule, SiteRule and site-only host/domain helpers (usage search confirmed no other consumers); read passes an explicit permissive authority callback, leaving shared guard and search's fixed host/port authority predicate untouched. Keep manual redirect and pooled retry loops, refusing malformed/unusable/non-HTTP(S), downgrade, and sixth targets before a request, unchanged locationless status handling.
- Resolve Location using a copy of the previous URL with only User unset so a relative reference cannot inherit credentials; explicit Location userinfo authenticates on that hop only and retries preserve it. Retain existing Go client and ClientConn Basic-auth handling. Keep original named URL for fetch (positional or stdin), stripped rendering for extraction/payload; diagnostics and same-origin Referer remain userinfo-free, all other spelling/rendering unchanged.
- Update composed read help: cross-site HTTP(S), one five-hop limit per URL across retries, validated destinations unless --allow-private, no TLS downgrade/verification bypass, same-origin Referer only, meaning/redaction of final_url, URL credentials on own request only and unencrypted on plain HTTP. Comply with pinned substantive help facts without repeating the same fact or brittle wording; keep view/search help and other output unchanged.
- Run task check; frozen tests must pass unchanged. No test edits or commits.

## Read

- Approved source files; frozen `internal/{read/fetch_test,cli/read_test,egress/egress_test}.go`; `internal/search/search.go` authority context. `AGENTS.md`.

## Done when

Scoped implementation passes task check and log records checks and design. Runner owns isolated candidate acceptance and testing.

## Stop if

Frozen behavior cannot pass within scope; report exact evidence rather than changing tests or widening scope.
