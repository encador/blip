---
agent: reviewer
files: []
---

# 0041 — review of task 0040 (fetch, redirect policy, egress extension)

## Why

Architect job 0038, task 1: worker 0040 implemented the read site rule,
the private-address guard and the fetch engine. The patch below is the
whole task diff; you review it against the frozen contract.

## Do

Review the patch for contract violations and defects: behaviour that
contradicts the frozen tests or the task rules (site-rule derivation,
guard semantics, hop policy, taxonomy mapping), and anything that would
break the rest of the suite (`search` shares `egress`).

## Uncovered

Report as `## Uncovered` any case the patch's behaviour implies but no
frozen test pins — name the behaviour and the place in the patch.

## Do not

- Nothing beyond your role file.

## Read

- `/tmp/0040/diff.patch` — the whole task diff (range e209a98..4fba7a5:
  `internal/egress/egress.go`, `internal/egress/site.go`,
  `internal/read/fetch.go`).
- The tests the patch must satisfy: `internal/egress/egress_test.go`
  (the six site cases at the end of the file),
  `internal/read/fetch_test.go`.
- The source files the patch touches (for context around the hunks).

The acceptance the architect ran (you do not run it): `go build ./...`,
`go vet ./...`, `gofmt -l .`, `go test ./... -count=1` — fully green.

Task rules the patch implements: site rule = exact IP-literal hosts plus
eTLD+1 of named name-hosts (exact-host fallback when underivable);
private-address guard post-resolution in the dialer, refusal wraps
`egress.ErrPrivate`; manual redirect following, policy-checked before
each request (same-site only, http→https only, ≤5 hops, 6th refused with
hop count in message, Referer same-origin only, relative Locations
resolved); body cap 5 MiB+1 → `too_large`; non-2xx final → `http_error`;
`ErrPrivate` dial refusal → `blocked_target`; any other transport failure
→ `unreachable`; dial 5 s, whole chain 30 s per URL; `Proxy: nil`;
existing `Rule` literals (all keyed) must keep today's exact-match
behaviour — `search` depends on it.

## Write

- Your own log beside this job; nothing else.

## Done when

- Every finding names a file, a line range in the patch and the contract
  or test it contradicts; every uncovered behaviour is a named case.

## Stop if

- The patch does not apply cleanly to the named range.
