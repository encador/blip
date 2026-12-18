---
agent: reviewer
files: []
---

## Why

Tests-only correction of two pre-existing assertions for intentional exact-text Task 3 behavior. Fitting default pass-through output is exact decoded UTF-8 with all original whitespace and no added terminator. The large Markdown fixture is 1,356,890 exact runes at cap 1,500,000 including two final LFs; old join collapsed them to one (1,356,889). Keep the existing ordered 12,000-heading/outline/cap controls. The CLI plain fixture already lacks a final LF and must now keep its exact 29-rune text, not append LF; retain needs_js: false and metadata checks. Only those two expectations and related comments/messages are allowed. The offline gate before correction had only those two failures; the runner independently reran task check after this correction and it passed all stages. Verify no relaxation of unrelated behavior.

## Do

Review `9cf0ddbade270f99914384ec745b97ffc9744c3b..137bd533d7af2ae6fe27e092471036aeb9e55bea` against the settled rules in this job.

Acceptance (context only): `GOPROXY=off GOSUMDB=off task check`


## Read

- `/tmp/pi-reviewer-0537-z8sltb5q/diff.patch` - patch
- `internal/read/extract_test.go` - source at review head
- `internal/cli/read_test.go` - source at review head
- `internal/read/views.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
