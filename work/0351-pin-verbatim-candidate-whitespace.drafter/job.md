---
agent: drafter
files:
  - internal/cli/doctor_test.go
---

## Why

The reviewed candidate keeps exact /config names but still trims parsed CLI values. A whitespace-bearing advertised name uniquely tests that these are not the same normalization rule. This is a representative review composition; expected baseline is green.

## Do

Use one table-driven CLI test against /healthz 204, /config one enabled engine with name ` A` (leading ASCII space, not escaped by shell; pass as a single CLI arg), and healthy /search responses with empty results. Default doctor --probe must succeed and send exactly the verbatim decoded ` A` per-engine value after preflight, then echo that name unchanged. Named `--engines " A"` must exit 2 (trimmed value `A` is not advertised), with no /search, empty stdout, and invalid_flag stderr. Use existing harness/helpers; do not refactor unrelated tests. Measure through the real pipeline.

## Read

`internal/cli/doctor_test.go` harness and cases; source `internal/cli/doctor.go` for context only.

## Done when

The representative pin is green on the committed candidate; only allowlisted test and this job log changed. No commits.

## Stop if

The fixture cannot be produced using the existing boundary.
