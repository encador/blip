---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

M15 replaces the managed defaults; freeze the exact seven-engine provisioning contract before changing YAML.

## Do

Update `testEmbeddedSettings` and the existing exact keep-list assertion to pin `google cse`, `google cse images`, `github`, `stackoverflow`, `mdn`, `duckduckgo`, `brave`, in that order in the fixture (keep-list assertion need not impose order). Use the exact DESIGN §10 YAML (including non-engine lines already present), with only the two top-level per-engine `disabled: false` overrides for `duckduckgo` and `brave`. Exact byte equality already pins these via provisioning. Preserve the no-stock-catch-all, depth guards, settings mode, digest and recreation assertions, and do not touch search-help tests. Expected baseline: keep-list and all tests whose byte/digest expectations change are red for those reasons only; depth guards and unrelated checks remain green.

## Read

- `internal/instance/instance_test.go`, `internal/instance/settings.yml`, `DESIGN.md` §10.

## Done when

Only the scoped test file is changed and formatted; measure and record baseline reds and greens (with commands). Do not commit.

## Stop if

The cases cannot be expressed through existing assertions within scope.
