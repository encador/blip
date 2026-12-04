---
agent: drafter
files:
  - internal/cli/search_test.go
  - internal/cli/instance_test.go
---

## Why

Review 0291 of the composed help surface left one failing case and three
uncovered-but-correct spellings. You transcribe them into the existing
test files' idioms. All four are already measured against the real
pipeline (runner 0288, binary at /tmp/0288/blip if you want to re-run;
use the `runCLI` helper like the neighbouring tests).

## Do

1. RED pin, instance_test.go — `blip instance --url garbage up --help`
   and `blip instance --url garbage down --help`: **intended** exit 0,
   the instance section on stdout, stderr empty. Measured today: exit 2
   `invalid_flag` with the URL message — the pre-parse branch validates
   the pre-word `--url` before up/down's own flagset sees `--help`, the
   one spot where help does not win over a bad `--url`. Write the
   intended behaviour; both subtests fail at freeze for that reason.
   A comment noting the mirror `blip --url garbage instance up --help`
   already exits 0 (measured) makes the inconsistency visible.

2. GREEN pin, search_test.go — `blip search --help --version` → exit 2
   `invalid_flag`, stdout empty: a parse error beats `--help` within a
   command's flagset (uniform with any unknown flag; `--help` wins only
   over a bad `--url`). One representative; do not pin permutations
   (`instance down --image x --help` is the same rule).

3. GREEN pin, instance_test.go — `blip instance up --url garbage
   --help` → exit 0, the instance section, stderr empty (the post-word
   bad URL does not hide up's help).

4. GREEN pin, search_test.go — `blip frobnicate --url=garbage --help`
   → exit 0, the complete document, stderr empty (post-word bad URL
   after an unknown word).

Join the surrounding idioms: `runHelp` where exit 0 and text are
expected (it is in cli_test.go, same package — the instance tests
already call it via job 0289's cases), `decodeErr` for error objects.
Table-driven where the spellings share a shape. Keep every existing
pin green.

Freeze run: `go test ./internal/cli/ -count=1` — the two instance
pre-word subtests red for the intended reason, pins 2–4 green, nothing
else regressed. Record the run in your log.

## Read

- work/0291-help-surface-review.reviewer/log.md — the findings and
  uncovered cases, with the runner's triage baked into the job above
- internal/cli/instance_test.go, search_test.go — the 0289 cases to
  join

## Done when

- the four pins are in, the freeze run shows only the two intended
  red subtests
- your log records the measurements and the freeze run

## Stop if

- a measured behaviour disagrees with the intended behaviour written
  above (report which pin and what you measured)
