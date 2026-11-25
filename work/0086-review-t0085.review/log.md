---
status: done
---
## State
Range: c8bcf46..c38949c
Blocked: -
Verdict: the frozen view cases in internal/cli/read_test.go are satisfied by the patch as far as the CLI layer shows; the M3 pins (help, URL validation, multi-URL, stdin) are untouched. internal/read was not opened (out of scope), so ExtractView's behaviour is unverified here.
## Work
- read: work/0086-review-t0085.review/job.md
- read: /tmp/0085/diff.patch
- read: internal/cli/read.go
- read: internal/cli/cli.go
- read: internal/cli/read_test.go
## Findings
- internal/cli/read.go:166 - `--section ""` is not refused (only `--for ""` is), so Sections [""] reaches read.ExtractView unchecked; the stated rationale ("names nothing to select") applies equally. Outcome (likely exit 3 no_section) depends on internal/read, not seen here; no test covers it.
## Uncovered
- `read <loopback page> --outline` (view flag after the positional): expect exit 0, outline payload, content "". Frozen cases always put flags before the URL.
- `read --outline --links <dead loopback>` without --allow-private: expect exit 2 invalid_flag naming both flags, not blocked_target; stdout empty. Shows the exclusion check precedes the fetch.
- `read --help --outline --links`: expect the usage text (with "Read flags:") on stdout, exit 0, stderr empty. Help must win over the exclusion.
- `read --allow-private --links <dead loopback>` (single URL): expect exit 4, stdout empty, stderr {"error":{"code":"unreachable"}}. No frozen case runs a view flag against a failing single URL.
- `read --section service <loopback page>` without --allow-private: expect exit 2 blocked_target, stdout empty. A view flag must not bypass the egress guard.
