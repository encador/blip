---
agent: reviewer
files: []
---

## Why

M26 Task 2 source return, interim. Read accepts cross-site HTTP(S), with one five-redirect cap per URL across attempts/no replay; local resolution and preconnect address guard (blocked_target without rotation; --allow-private waives only guard), TLS/HTTPS/no-downgrade and existing statuses, retries, chain/connect budgets intact. Userinfo for own named or explicit Location request/retries only, not inherited even on same origin; Referer only same-origin and sanitized; URL fields and diagnostics redact userinfo while preserving existing rendering. Shared explicit caller authority guard and search (fixed host/port and no follow) unchanged. Runner project gate red only on TestReadPoolEntryRoutingFields, an obsolete fixture expecting old site refusal on a valid 192.0.2.9 HTTP target with no proxy mapping (now unreachable); separate tests-mode correction will preserve failure metadata intent on a truly forbidden hop. In source help, 'no silent destination change ever happens' is known stale, and redirect_blocked classification/naming must distinguish malformed and guarded destinations. Review especially for other material deltas; closed TLS/DNS/direct/pool artifact composition is planned independently, not a substitute for diff review.

## Do

Review `788eb3da2b1d429de53ca15565146219d52f906b..07f01d9ac5ff96e17ab33ebfe460a394b04362d0` against the settled rules in this job.

Acceptance (context only): `task check (one known stale old-site fixture on interim return)`


## Read

- `/tmp/pi-reviewer-0485-pdjmkjkt/diff.patch` - patch
- `internal/read/fetch.go` - source at review head
- `internal/egress/egress.go` - source at review head
- `internal/egress/site.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/search/search.go` - source at review head
- `internal/read/fetch_test.go` - frozen test at review head
- `internal/cli/read_test.go` - frozen test at review head
- `internal/egress/egress_test.go` - frozen test at review head
- `internal/search/search_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
