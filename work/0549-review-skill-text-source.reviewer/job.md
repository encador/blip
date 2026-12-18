---
agent: reviewer
files: []
---

## Why

Interim source return, confirm output-only scope and safety. Success exits 0 with two status-first text lines, exact Go-quoted paths, shared then Claude, skip reason `claude not found on PATH`, and empty stderr. Resolved operational errors exit 2 with empty stdout and `skill <op> failed` heading on stderr, then the same ordered outcome lines, with distinct `conflict` and `filesystem error` labels/reasons and all other outcomes/partial changes reported. Unresolved HOME has a single operation/reason text line. Both streams must escape nonprintables/invalid UTF-8 in dynamically reported path and reason values, preserve legible printable Unicode, and never allow forged extra lines; captured and TTY output identical with no new mode. Syntax/dispatch errors retain JSON; help, guide, ownership, wrapper bytes, Claude detection/skip without execution, and no rollback are unchanged. The runner's offline gate passed build/vet/format, and all tests except `TestSkillFailureEscapesDynamicFilesystemDiagnostic` at `cli_test.go:978`: `requireAbsent` expects `os.IsNotExist`, but Lstat on a descendant of the retained regular-file `.agents` fixture returns ENOTDIR. The asserted reporting had passed before this postcondition. The test assertion will be corrected separately, not by altering runtime behavior. Verify both normal/partial behavior and escaping coverage across every dynamic source; identify any material findings. Review only, no network or edits.

## Do

Review `064115a6e7c6a56cee673d603fc402789781c151..6185af12b25cf4146dddf4015dae9f15751c2584` against the settled rules in this job.

Acceptance (context only): `task check`


## Read

- `/tmp/pi-reviewer-0549-8ml_iroo/diff.patch` - patch
- `internal/cli/skill.go` - source at review head
- `internal/cli/cli.go` - source at review head
- `internal/cli/cli_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
