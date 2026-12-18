---
agent: reviewer
files: []
---

## Why

Test-freeze review before any source work. A live command context canceled while `read -` or `search -` waits on an open empty stdin pipe must return before EOF, exit 2, write empty stdout and exactly one JSON line with `error.code: invalid_flag` and a short message naming interrupted stdin. Neither command should get to fetch/search. Existing finite, empty, caps (1 MiB read; 64 KiB search), and query validation must survive uninterrupted collection. No source changes, or process signal/standard logger assertions in library tests. Process coverage for both signals, stalled network and malformed 304 streams is separate.

Before changes the full gate passed; all four held-pipe/signal launches remained blocked at the 2 s kill backstop. With the freeze, runner `git diff --check` passed; `task check` builds, vets and formats cleanly and fails only in the two held-pipe subtests at the 2 s wait, not at an assertion after EOF. All other tests, including existing offline finite-stdin validation rows, pass. Scrutinize the timing/cleanup and assertions; the finite-stdin setup changes must remove artificial pre-cancellation only where it preempts parsing, preserve row coverage, and ensure none calls a live provider (missing winning pools or loopback fake SOCKS without forwarded ports). Existing post-input cancellation setup stays unchanged. No need to run live commands.

## Do

Review `e4306ac2f2da1d026d9d9f4678997555be60275c..c70f1aab7d9c9c256733a4da9b94514e54237334` against the settled rules in this job.

Acceptance (context only): `task check (freeze: only the two held-pipe tests should fail before source work)`


## Read

- `/tmp/pi-reviewer-0514-91b67g0w/diff.patch` - patch
- `internal/cli/read_test.go` - source at review head
- `internal/cli/search_test.go` - source at review head
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/cli.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/cli/search.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
