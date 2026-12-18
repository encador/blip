---
agent: reviewer
files: []
---

## Why

Source review after a reviewed test freeze. `read -` and `search -` must stop waiting for a held-open empty stdin pipe on command-context cancellation (including SIGINT/SIGTERM at process entry) without EOF, bytes, request, or output on stdout. Exit 2 with exactly one `invalid_flag` JSON line naming interrupted stdin. Keep the bounded read at 1 MiB / 64 KiB plus the overflow sentinel byte. Uninterrupted EOF/finite lists, ordinary I/O and validation diagnostics, parsing, routes and cancellation after collection remain unchanged. Keep cancellation at the shared bounded read; one buffered completion is acceptable in this one-shot process, without taking ownership of the descriptor or requiring pre-existing poll support. A result already delivered stays on the prior validation/request path. Check completion/cancellation ordering and worker send ownership.

At process entry only, silence the Go standard logger; the structured CLI stderr writer must still emit errors normally. Network stall after accepted read must remain exit 4 (`unreachable`), empty stdout, one JSON stderr line. Persistent loopback HTTP/1.1 304 with an illegal `redir` body must produce exit 5 with one `http_error` JSON line for 304; as first of two URLs with a success later, exit 0, normal ordered stdout array, empty stderr. Pre-fix process control reproduced all four waits and the unsolicited Go line in both HTTP cases (same socket write for headers/body, connection left open, success delayed 150 ms in mixed case). Frozen tests produced only the two expected held-pipe reds before source implementation. Runner checked `git diff --check` and green `task check` after source changes (CLI 5.610 s), including unchanged caps/finite/validation, both held-pipe cases and existing request-cancellation tests. Final process smokes are separate and offline, not requested from review.

## Do

Review `35185408c90b57fb4a31e36d9b56aff2df801005..79433419aeae2b2c32c342f065d9168f6b710bde` against the settled rules in this job.

Acceptance (context only): `task check plus offline runner and independent tester process checks`


## Read

- `/tmp/0512/pi-reviewer-0516-2byt0y2q/diff.patch` - patch
- `main.go` - source at review head
- `internal/cli/cli.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/cli/search.go` - source at review head
- `internal/cli/read_test.go` - frozen test at review head
- `internal/cli/search_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
