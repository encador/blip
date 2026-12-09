---
agent: reviewer
files: []
---

## Why

The only approved source change is `AGENTS.md`: agents and new job drafts
must use `task check` at the repository root rather than copying the Go
chain. Preserve validation triggers (implementation, tests, dependencies,
toolchain, build tooling, runner close and milestone close), exceptions
(questions, planning, unstarted job drafts/revisions, standalone docs-only
edits), and additional task checks. Build, vet, formatter check and uncached
tests run in order, fail fast, reject any vet/formatter output on either
stream, and never rewrite files. All other guidance stays unchanged. No
runtime change and no live managed run.

The runner inspected the unchanged committed `Taskfile.yml`: build, silent
vet and `gofmt -l` under `sh -eu` (the helper captures both streams and
preserves even newline-only output), then `go test ./... -count=1` via the
test task. `task check` passed from the root with Task v3.55.0, with unchanged
worktree status and no Taskfile diff. There are no material test edits or
supporting tests needed for this documentation review.

## Do

Review `b5522aa7affb93e80eb9e42723d4a50e3732ec8c..22ed811b19bed7b74ac0bd3663fe80e3c1a2cf7f` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/0410/pi-reviewer-0411-aib7r_2k/diff.patch` - patch
- `AGENTS.md` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
