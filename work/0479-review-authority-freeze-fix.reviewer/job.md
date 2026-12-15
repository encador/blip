---
agent: reviewer
files: []
---

## Why

Test-freeze correction, egress only. Preserve caller-supplied host/port predicate, ErrOutsideRule and the private guard independently of retiring read's site rule. Prior test accidentally matched only net/http's outer URL error; revised local recorder should require an actual policy reason and no target GET. `task check` runs through build/vet/format and reaches the same 29 intended unrelated red parents/children, with egress and search green; exact retained egress suite passes independently. Review fixture and boundary assertions.

## Do

Review `ce72e52a092bea046ed6fcaab17f0b9d457a89e0..49d5c971bf42d8aec932dce8fc2706c70d157e63` against the settled rules in this job.

Acceptance (context only): `task check (known red freeze); egress tests pass`


## Read

- `/tmp/pi-reviewer-0479-arws2wse/diff.patch` - patch
- `internal/egress/egress_test.go` - source at review head
- `internal/egress/site.go` - source at review head


## Done when

Defects, material coverage gaps, optional coverage ideas, and any review limitations are logged.
