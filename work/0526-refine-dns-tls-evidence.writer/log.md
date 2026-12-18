---
status: done
---
## State
Base: b2e5c6c1a6c6acd8f7aaa040b0f79f81f5fa90c9
Done: neutral DNS failure message and TLS classification of http.ErrSchemeMismatch in internal/read/fetch.go; both pinned reds pass with existing controls unchanged, offline `task check` passed.
Blocked: -
## Work
- read: work/0526-refine-dns-tls-evidence.writer/job.md
- read: work/0526-refine-dns-tls-evidence.writer/log.md (own log)
- read: internal/read/fetch.go
- read: internal/read/fetch_test.go
- read: internal/egress/site.go
- read: AGENTS.md
- read: work/0511-read-stress-followups.architect/job.md (Task 2)
- read: /tmp/0518/review-0523-repro.out
- read: /tmp/0518/offline-gate.sh
- read: grepped repo for old DNS wording and scheme-mismatch references (beyond Read: confirm no other code or frozen test depended on the old target-DNS wording)
- changed: internal/read/fetch.go - neutral `DNS resolution failed` message retaining targetName; classify `http.ErrSchemeMismatch` via `errors.Is` as TLS failure
- ran: `timeout --foreground 120s go test ./internal/read -run 'TestFetch(FailureMessageClasses|RouteTerminalRefusals)$' -count=1 -v` -> PASS, both red pins (plaintext HTTP to TLS ClientHello; single proxy hostname resolution failure) and all existing rows green
- ran: `timeout --foreground 100s unshare -Urnm bash /tmp/0518/offline-gate.sh` -> PASS, full `task check` (build, vet, format, uncached tests) green
