# 0005 — review: task 2 diff (0004 config-precedence)

agent: reviewer
files: (none — read-only; your log only)

## Why

Independent read of the task 2 commit for architect job 0001 (M1): instance
URL resolution (flag > env > state) and its CLI wiring.

## Do

Read the patch, then — only where a hunk needs its surroundings — the files
and tests named below. Return `## Findings` (at most eight, one defect each,
`file:line` in the new file, defect and consequence, no rating) and
`## Uncovered` (up to five composed cases the named tests do not exercise:
input, action, expected outcome). Nothing else in your report.

## Do not

- Do not treat the still-stubbed commands (`not_implemented` after
  resolution) as defects: later milestones replace them by design, and
  their wording is unpinned.

## Read

- `/tmp/0004/diff.patch` — the whole change (range b2a358f..8d0a5c6)
- `internal/config/config_test.go`, `internal/state/state_test.go`,
  `internal/cli/config_test.go` — the frozen cases, your acceptance
  reference
- `internal/config/config.go`, `internal/state/state.go`,
  `internal/cli/cli.go` — the files the patch touches, for surrounding
  context

## Write

- your log only, with `Range: b2a358f..8d0a5c6`

## Done when

- `## Findings` and `## Uncovered` are written, each cited to the patch's
  lines

## Stop if

- the patch is unreadable, or a hunk cannot be judged from the patch plus
  the named files — name what is missing in a finding instead
