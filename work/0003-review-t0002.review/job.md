# 0003 — review: task 1 diff (0002 cli-skeleton)

agent: reviewer
files: (none — read-only; your log only)

## Why

Independent read of the task 1 commit for architect job 0001 (M1): the blip
CLI skeleton — dispatch, global flags, build info, encoding selection, error
rendering.

## Do

Read the patch, then — only where a hunk needs its surroundings — the files
and tests named below. Return `## Findings` (at most eight, one defect each,
`file:line` in the new file, defect and consequence, no rating) and
`## Uncovered` (up to five composed cases the named tests do not exercise:
input, action, expected outcome). Nothing else in your report.

## Do not

- Do not treat the transitional stubs (the five `not_implemented` commands)
  as defects to fix or cases to compose: later tasks replace them by
  design, and their exact wording and codes are unpinned.

## Read

- `/tmp/0002/diff.patch` — the whole change (range fb7e958..b4f4107)
- `internal/cli/cli_test.go` — the frozen cases, your acceptance reference
- `internal/cli/cli.go`, `main.go`, `internal/build/build.go`,
  `go.mod`, `go.sum` — the files the patch touches, for surrounding context

## Write

- your log only, with `Range: fb7e958..b4f4107`

## Done when

- `## Findings` and `## Uncovered` are written, each cited to the patch's
  lines

## Stop if

- the patch is unreadable, or a hunk cannot be judged from the patch plus
  the named files — name what is missing in a finding instead
