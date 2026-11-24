# 0013 — review: fix-forward diff (0012 per-label-idna)

agent: reviewer
files: (none — read-only; your log only)

## Why

Independent read of the fix-forward commit (architect job 0001): host
normalisation in the egress rule is now per label. The previously failing
frozen case passes; this review checks the fix introduces no new defect.

## Do

Read the patch, then — only where a hunk needs its surroundings — the files
and tests named below. Return `## Findings` and `## Uncovered` per your
format. Nothing else in your report.

## Read

- `/tmp/0012/diff.patch` — the whole change (range 49d95df..d2615a6)
- `internal/egress/egress_test.go` — the frozen cases, your acceptance
  reference
- `internal/egress/egress.go` — the file the patch touches, for surrounding
  context

## Write

- your log only, with `Range: 49d95df..d2615a6`

## Done when

- `## Findings` and `## Uncovered` are written, each cited to the patch's
  lines

## Stop if

- the patch is unreadable, or a hunk cannot be judged from the patch plus
  the named files — name what is missing in a finding instead
