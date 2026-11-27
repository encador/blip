---
agent: reviewer
milestone: M4 — read views (job 0063, task 3 review)
files: []
---

# 0086 — review task 3 (the view flags at the CLI)

## Why

Task 3 of M4 (architect job 0063) landed in commit `c38949c` (worker
0085). The frozen cases in `internal/cli/read_test.go` are the
contract; the M3 CLI pins around them are the boundary that stays
green.

## Do

Read the patch at `/tmp/0085/diff.patch` (range `c8bcf46..c38949c`,
file `internal/cli/read.go`). Judge:

- The four flags: `--outline`, `--section` (repeatable
  `pflag.StringArray`), `--for`, `--links`; placement after
  positionals keeps working (the pflag contract).
- Mutual exclusion: any two changed view flags → exit 2
  `invalid_flag` naming both; `--for ""` refused the same way.
- `readView` → `read.ExtractView`: nothing else in the call shape
  moves — array-always, single-URL stderr object, per-URL entries,
  exit 7 when none produced content, `no_section`/`no_match` → 3.
- The `--help` usage text still text, listing the flags and the
  exclusion.
- Coverage: any in-scope case the frozen tests leave uncovered —
  name each; a failing in-scope case rejects the run. Weigh
  constructibility; the library's behaviour is pinned in
  `internal/read` and out of scope here.
- No behaviour beyond the flags changed; the M3 pins (help text,
  URL validation, multi-URL, stdin) are the boundary.

Findings are advisory; report them with evidence. Do not fix anything;
do not edit files.

## Read

- `/tmp/0085/diff.patch` — the patch under review.
- `internal/cli/read.go`, `internal/cli/cli.go` in full.
- `internal/cli/read_test.go` — the frozen cases and the M3 pins (the
  contract).

## Done when

- A report in the own log at `work/0086-review-t0085.review/log.md`:
  findings with evidence, uncovered in-scope cases named, an explicit
  verdict on whether the frozen cases are satisfied with the boundary
  untouched.
