---
agent: reviewer
files: []
---

## Why

Review the separately retained tests-only refinement. Runner's `task check` at this return builds/vets/formats, fails only intended TestRootHelpCompactIndex and seven TestSkill tests on composed root/missing skill dispatch; all other tests green. Candidate source still unchanged. Check that the net ~230-line reduction preserves coverage and that new Claude-side partial mutation cases, stage-local guide error check, and path/status associations detect the missing behavior without brittle arbitrary prose. Triage remaining material coverage separately from optional variations; full artifact acceptance will measure actual output and PTY later.

Settled rules: same bare/--help/unknown --help compact root (three command labels search/read/skill, just existing globals, command help and skill show pointers), retained exact behavior references for search/read. Offline plain help at root/commands/skill leaves, same skill menu bare/--help, no filesystem operation on help; guide plain Markdown teaching search→choose→bounded read with quote/site restrictions, views, cap per URL not JSON size, truncated/final_url, streams, preserve exit status, inspect each result's error even on exit 0. Invalid flags/extra arguments use invalid_flag and unknown skill subcommand unknown_command; do not require wording of skill hint. Install/remove help explains partial success and safe retry as facts. Wrapper requires valid Agent Skills metadata, trigger for web search and reading and exact full-output/no-filter instruction. Install checks shared then Claude if executable exists (never execute); remove checks both; only exact regular wrappers are owned, identical install unchanged. Foreign/edited/partial/nonregular and forbidden symlinks are conflicts, parent regular file is IO, no cross-path rollback; both full paths reported with status (skip only on install without Claude, exact reason), IO wins if mixed. ANSI is outside Go test scope; representative off-path and both-side failure cases suffice rather than a full cross-product.

## Do

Review `7dc18af3d20280a4c428757acb28ac947c22df70..19a211e0f942793d10da05cd43253056221bba8a` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0505-qdyrqnws/diff.patch` - patch
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/cli/search_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
