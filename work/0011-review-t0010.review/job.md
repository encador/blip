# 0011 — review: task 3 diff (0010 egress-client)

agent: reviewer
files: (none — read-only; your log only)

## Why

Independent read of the task 3 commit for architect job 0001 (M1): the
egress client — rule-scoped dialer, proxy-ignoring transport, blip
User-Agent.

## Do

Read the patch, then — only where a hunk needs its surroundings — the files
and tests named below. Return `## Findings` and `## Uncovered` per your
format. Nothing else in your report.

## Do not

- Do not flag missing timeouts, retries, redirect policy or multi-rule
  support: per-path budgets and redirect rules are later milestones
  composing this client, by design.

## Read

- `/tmp/0010/diff.patch` — the whole change (range 281bc87..912494c)
- `internal/egress/egress_test.go` — the frozen cases, your acceptance
  reference
- `internal/egress/egress.go`, `go.mod`, `go.sum` — the files the patch
  touches, for surrounding context

## Write

- your log only, with `Range: 281bc87..912494c`

## Done when

- `## Findings` and `## Uncovered` are written, each cited to the patch's
  lines

## Stop if

- the patch is unreadable, or a hunk cannot be judged from the patch plus
  the named files — name what is missing in a finding instead
