---
agent: reviewer
files: []
---

## Why

Review a tests-only correction to the escaped filesystem diagnostic case. Install/remove preserve a blocking regular file at `.agents`; shared wrappers cannot be created at a descendant. Linux Lstat on the descendant returns ENOTDIR, not `os.IsNotExist`. The old test failed at that check despite correct text and real preservation. The replacement checks `.agents` with Lstat for regular-file (non-symlink) type and unchanged bytes after both operations; escaped exact paths and embedded reason, exit 2 with empty stdout, both destination outcomes and Claude-side filesystem/sentinel assertions must stay intact. No source change. Runner offline `task check` previously failed only this assertion and now passes build, vet, formatting and every uncached test. Judge whether the new assertion expresses rather than relaxes the approved outcome. Review only, no edits or network.

## Do

Review `0d06a5ae31db9ee1cdbe45f820f8bf1d2e6d4664..22f89e71cc1df666c8ff8222d81a94de738ad6df` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0551-pm7nqxy2/diff.patch` - patch
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/skill.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
