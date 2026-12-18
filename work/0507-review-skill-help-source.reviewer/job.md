---
agent: reviewer
files: []
---

## Why

Source review before built-artifact acceptance. Runner independently measured `task check` fully green after the return, including existing search/read suite and frozen skill/help/lifecycle cases. No artifact acceptance result yet. Prioritize whether the patch satisfies the user-facing reference/guide limits, paths/ownership/symlink handling and messages, parser boundaries, and true terminal/no-color behavior. Review the five-file patch only; tests are supporting evidence and large test files need only relevant sections.

Settled rules: identical root bare/--help/unknown --help, compact usage/three commands/existing global flags and two help pointers only (no appended references/guide); search/read details retain syntax, flags, output, error/partial/exit, proxy/target, quote and read bound. Skill index bare/--help, leaf --help never operates. Help and guide text/exit 0 outside home/proxy/network dependencies. Unknown skill leaf unknown_command; malformed flag or extra leaf arg invalid_flag (even with help), standard help boolean; global behavior unchanged. Guide must have usable search→choose→bounded read examples, site/literal-quote rules, outline then section, links separately, per-URL content budget not JSON size, truncated, final_url, stdout payload/stderr errors, status preserved rather than piping, check every error even on exit 0, and command-help pointers.

Install/remove both resolved (absolute HOME) wrapper paths in shared-then-Claude order; identical portable wrapper name/trigger/exact full-output instruction; install Claude only if executable on PATH (do not run; even ErrDot counts for lookup only), otherwise skip without inspection with exact `claude not found on PATH`, reason only on skip. Remove both regardless of PATH; exact bytes and regular-only ownership; protect both path-level symlinks, nonregular/files with foreign or partial content, unrelated files and dirs. Parent regular file is IO; create dirs only on install; exclusive create prevents clobber. Ordinary single-process filesystem handling; no locks, rollback, crash recovery, or scope expansion to arbitrary ancestor symlinks. After path resolution mixed error output names both paths and their actual outcomes and uses skill_io over conflict. Help warns partial effects and safe retry. Cyan SGR36/reset only on menu labels with Linux terminal stdout and empty/unset NO_COLOR, no color in all other modes/output. No changes to search/read runtime or dependencies.

## Do

Review `cf8a96ff1352b75ef250c8ee46a9eb406ccb4ed3..8b94fbf315b19f9688646465e5037131c81fccb7` against the settled rules in this job.

Acceptance (context only): `task check and isolated built CLI smoke`


## Read

- `/tmp/pi-reviewer-0507-ezf2w_n_/diff.patch` - patch
- `internal/cli/cli.go` - source at review head
- `internal/cli/help.go` - source at review head
- `internal/cli/skill.go` - source at review head
- `internal/cli/terminal_linux.go` - source at review head
- `internal/cli/terminal_other.go` - source at review head
- `internal/cli/cli_test.go` - frozen test at review head
- `internal/cli/search_test.go` - frozen test at review head
- `internal/cli/read_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
