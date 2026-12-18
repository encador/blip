---
agent: reviewer
files: []
---

## Why

Red freeze, tests-only. For `skill install` and `skill remove`, exit 0 requires two shared-then-Claude status-first plain lines with exact resolved paths (Go-quoted to make special bytes legible) and no stderr. Include skip reason when Claude isn't detected, without invoking Claude; repeat install/remove stays nondestructive. Resolved failures exit 2 with empty stdout, a `skill <op> failed` heading and two ordered plain outcomes including distinct `conflict`/`filesystem error` labels and reasons and any partial success/skip. Unresolved HOME has a text operation/reason diagnostic only. Embedded controls in paths and dynamic reasons must be escaped; actual filesystem paths/ownership/no rollback preserved. JSON usage, help, and guide stay unchanged. Review behavioral accuracy, retained filesystem/sentinel checks, meaningful escaping cases, and needless assertion complexity. The baseline binary measured all fixture classes through real operations; regular file at the `blip` directory gives deterministic filesystem error, while regular file at `.agents` yields an embedded path from lstat. The runner's offline `task check` reached tests after clean build/vet/format, with precisely seven operational test groups red for legacy JSON in place of text; other tests passed. A targeted uncached run of skill help/guide/invalid invocations passed. Review only; don't edit/tests or invoke network.

## Do

Review `a82bbc602c28b9dbc9e9c735eb59bfdb1cc9f197..2a39bebd17041be680384358911db4dcdf79875a` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0545-mewutpva/diff.patch` - patch
- `internal/cli/cli_test.go` - source at review head
- `internal/cli/skill.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
