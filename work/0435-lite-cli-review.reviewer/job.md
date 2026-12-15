---
agent: reviewer
files: []
---

## Why

CLI/install slice: only search and read remain, global help and version, top-level help exactly header plus two byte-identical per-command sections. Help/version must not dial. Doctor and instance up/down are unknown commands; --url everywhere and search --limit/-n/--urls/--time-range/--query are unknown flags. No aliases or compat diagnostics. Read help is byte-identical to base (measured); actual read transport was reviewed separately. Search joins positional words literally (including - among words); only lone - reads and trims stdin. Missing or blank, >500 runes or stdin >64 KiB exit 2 with no stdout or network. The shared reader is bounded but query and read URL-list parsing stay independent. With valid organic output, print one-line JSON exact query/results schema and quiet stderr; recognized empty exit 3 with non-null []; transport/cancellation exit 4 unreachable; all upstream issues exit 5, including invalid_response with the fixed structural 200 challenge message. Non-200 and redirects report status only. No query/body/Location in errors.

Install remains build+copy to `go env GOBIN` and must never invoke old file or runtime. No runtime, old-state lookup or legacy env resolution in surviving CLI. No new module paths/runtime versions: flock and unused explicit x/sys gone; existing test-only testify falls back to already-required upstream v1.10.0. A local namespace artifact produced verified HTTP2, one request per valid query, no hits for invalid/help/version, exact output and classifications (incl. padded stdin and 500/501 Unicode and 64 KiB boundaries), and zero traps despite obsolete/ambient settings. Disposable install replaced old sentinel byte-for-byte with build, marker absent; real install untouched. `task check` green. `govulncheck` completed and found only the previously tracked reachability of x/net IDNA in read. Review replacement test semantics as well as source; legacy-only deletions are not expected to retain their assertions.

## Do

Review `24f69bb7172611c54e2e4d5eaddee2ec7b539e3b..c8daca6d412cf93b656387ee4e9eb7d69ca467b6` against the settled rules in this job.

Acceptance (context only): `task check; committed CLI exchange and disposable GOBIN sentinel`


## Read

- `/tmp/pi-reviewer-0435-hrot1kyz/diff.patch` - patch
- `internal/cli/cli.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/search.go` - source at review head
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/search_test.go` - source at review head
- `internal/cli/doctor.go` - deleted at review head; use the patch
- `internal/cli/instance.go` - deleted at review head; use the patch
- `Taskfile.yml` - source at review head
- `AGENTS.md` - source at review head
- `go.mod` - source at review head
- `go.sum` - source at review head
- `internal/cli/read_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
