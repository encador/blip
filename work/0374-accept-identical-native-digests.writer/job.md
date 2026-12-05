---
agent: writer
files:
  - internal/runtime/nerdctl.go
---

## Why

Real rootless nerdctl 2.4.2 repeats the same canonical target digest on separate lines after `repo@digest` alias exists. The unchanged second refresh currently exits 4 `pull_failed` because the two valid identical lines are treated as one string. Real retag to another target with the old alias intact reports only the newly selected target on each line.

## Do

In `nerdctlBackend.ResolveDigest` reduce native output to one digest only if all nonblank rows agree exactly after trimming. Distinct values fail closed (preserve stderr on command failure and actionable resolution error); empty or malformed still fail validation in caller. Keep native lookup argv and exact full-Name alias `VerifyAlias` untouched; duplicate exact Name rows there remain ambiguous. No source outside scope, tests or commits.

## Read

- `internal/runtime/nerdctl.go` ResolveDigest and VerifyAlias.
- Frozen `TestUpDefaultHealthyReusesAfterOneRefresh/duplicate_identical_target_lines` (requires one pull, exact reuse and no file rewrites), `TestUpDefaultRefreshFailureKeepsInstance/local_target_two_different_digests`, and `TestNerdctlVerifyAlias`.

## Done when

Focused changed and guard cases green; runner runs exact full gate and real lifecycle acceptance against committed artifact.

## Stop if

The real measured inspect behavior cannot be modeled without relaxing a safety check.
