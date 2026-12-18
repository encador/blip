---
agent: reviewer
files: []
---

## Why

Final source correction review. HTML full_chars is the uncapped assemble join/terminator count; the previous implementation was correct but unnecessarily traversed chunks twice and allocated a second slice. Reuse assemble's existing total; preserve HTML render and cap exactly. Raw pass-through returns original decoded bytes when fitting, otherwise old preview and marks whitespace losses as truncation, with whole-body final LF exception preserved. Section counts all matched ordered deduplicated chunks before allocation; views and errors without a body omit full_chars. This patch must not alter section behavior or tests. Read help and skill guide should remove the ambiguous unconditional array/stderr claims and distinguish after validation one stdout-array success, one failure empty stdout and single JSON stderr with the specific exit, and multi-URL ordered array with inline per-entry errors and exits 0/7. Explain exact default rerun on unchanged body at full_chars and extra section metadata budget. No skill-operation or transport changes. Runner offline task check passed build/vet/format and all uncached tests (including exact raw, Unicode HTML rerun, roomy/marker-only section, mixed schema, existing exits and help/guide). Review only this return and material interaction with its prior implementation.

## Do

Review `80c369e02facaece56344abdb8ac26bcdd8b35f7..ebb267263f6e5c1529970e62bd8220949dfb649f` against the settled rules in this job.

Acceptance (context only): `GOPROXY=off GOSUMDB=off task check`


## Read

- `/tmp/pi-reviewer-0539-8ytvpu9h/diff.patch` - patch
- `internal/cli/help.go` - source at review head
- `internal/cli/skill.go` - source at review head
- `internal/read/extract.go` - source at review head
- `internal/read/slug.go` - source at review head
- `internal/read/views.go` - source at review head
- `internal/cli/read.go` - source at review head
- `internal/read/extract_test.go` - frozen test at review head
- `internal/cli/read_test.go` - frozen test at review head
- `internal/cli/cli_test.go` - frozen test at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
