---
status: done
---
## State
Base: 25f17a0b3f4e5db34918683aea59846c8f52f255
Done: Source compiles; all frozen managed-smoke cases pass (10/10 subcases, repeated); full project gate passes with no formatter hits.
Blocked: -
## Work
- read: work/0385-managed-smoke-cleanup.architect/job.md (task 1 requirements)
- read: /tmp/0386/prototype (preserved Python source of truth)
- read: cmd/managed-smoke/main_linux_test.go (frozen executable-boundary cases)
- read: /tmp/0386/ref/main_linux.go, /tmp/0386/ref/go.mod - outside `## Read`: prior reference implementation for the same fixture; used only as a starting point, then corrected against the prototype and job (CNI id, subnet pool, bare route handling, signal registration order, pull-flag matching)
- read: /tmp/0386/freeze.log - outside `## Read`: baseline proof that the frozen suite fails before the source exists
- changed: cmd/managed-smoke/main_linux.go - ported the prototype to a Linux-only Go stdlib command; signals registered before scratch and only recording the first delivery; setup failure paths distinguish no creation, ambiguous create (namespace check/remove only), and created; teardown continues independently and retains scratch on failure; external calls are 25s-bounded in their own process groups; scenario group stopped before cleanup; CNI uses sha256("bridge"), the full 8192-entry 10.224.0.0/11 pool, and accepts bare IPv4 host routes; shim keeps the existing operation allowlist, refuses overrides, and logs only the ref plus exact `--pull` marker
- changed: work/0388-managed-smoke-go.writer/log.md - this log
- ran: cp /tmp/0386/ref/main_linux.go cmd/managed-smoke/main_linux.go -> seeded then edited
- ran: gofmt -l cmd/managed-smoke/main_linux.go; go build ./... && go vet ./... -> no output, clean
- ran: go test ./cmd/managed-smoke -count=1 -v -> PASS, 10/10 subcases in 6.9s (setup failures, SIGTERM/SIGINT cleanup listing, SIGTERM scenario child, cleanup failure with/without interrupt, exit 23, timeout 124 with child, shim)
- ran: go test ./cmd/managed-smoke -count=3 -> ok, 20.7s; later -count=2 -> ok, 13.9s
- ran: go build ./... && go vet ./... && gofmt -l . && go test ./... -count=1 -> PASS, no gofmt paths; managed-smoke 7.1s, internal/instance 46.6s, other packages ok
- ran: git status --short -> read-only mistaken invocation during initial orientation; no add/commit/checkout/stash/diff and no repository state changed; it showed only the pre-existing 0386 log edit and this job directory
- measured: external setup/cleanup bound 25s, group SIGKILL at bound, 3s pipe WaitDelay; scenario timeout 1-900s (default 240s), SIGTERM then 5s grace then SIGKILL; timeout case returned 124 in 5.18s
- measured: cleanup success with interrupt returns 130/143; cleanup failure returns 1; setup failure returns 1; scenario status passthrough (23) and timeout 124
- measured: CNI id sha256("bridge") = 17f29b073143d8cd97b5bbe492bdeffec1c5fee55cc1fe2112c8b9335f8b6121, matching the prototype; subnet search covers 10.224.0.0/11
- unresolved: no live rootless/registry run was performed or authorized for this job; the real CNI/runtime behaviour is fixture-validated only. No in-scope test or gate failure remains.
