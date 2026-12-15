---
agent: reviewer
files: []
---

## Why

M26 Task 2 test-freeze review, CLI and egress slice. Read will follow cross-site HTTP(S) within one flat five-hop cap per URL across retries, no HTTPS downgrade, local address check on every destination unless opted in, Referer only same-origin and credential-free. Named URL userinfo (positional and stdin) applies to that GET only; on later hops only explicitly supplied Location credentials apply. Plain HTTP credentials are unencrypted. `url`, `final_url`, and diagnostics redact userinfo without changing other rendering; final_url is the resulting URL. All URLs are validated before fetching. Retire only read's site restriction; keep shared authority enforcement/terminal refusal and search's fixed authority/no-follow rules. Runner baseline `task check` exit 201 after build/vet/format; CLI reads fail as expected for stripped named auth, absent cross-site success, and old help. Egress/search and other groups are green. Review diff's actual boundary assertions, lost controls, and gaps; runtime TLS/DNS and recording proxy composition separately required. Fetch slice already read in a separate review of the same return.

## Do

Review `6ff362bd02931609e9d84855c78c5b8fb0b78e0e..083c9a60714f15f14d05c92f6bf83a95be3db625` against the settled rules in this job.

Acceptance (context only): `task check (red freeze; known missing behavior)`


## Read

- `/tmp/pi-reviewer-0477-8z1101tz/diff.patch` - patch
- `internal/cli/read_test.go` - source at review head
- `internal/egress/egress_test.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/egress/site.go` - source at review head
- `internal/search/search_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
