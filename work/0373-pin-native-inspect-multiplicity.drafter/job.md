---
agent: drafter
files:
  - internal/instance/instance_test.go
  - internal/runtime/nerdctl_test.go
---

## Why

Live rootless 2.4.2: `image inspect --mode=native --format '{{.Image.Target.Digest}}' repo:latest` returned two identical canonical lines after registering repo@digest and after the next unchanged registry pull. Retagging to A with B alias still present returns only repeated A, never B. Identical per-name results are not ambiguous; distinct or malformed results are. Exact alias check is separate and requires one exact Name row.

## Do

Use the existing M16 PATH fixture: extend healthy reuse table with measured duplicate identical digest lines (red on this candidate, require one refresh, no mutation or rewrites); extend refresh failure rows with two different valid digest lines (already green, pull_failed unchanged). Optionally add measured same-target duplicate directly to second phase of moved-tag test only if it stays a distinct baseline, otherwise no duplication. In the runtime PATH test file pin exact alias validation via public ImageBackend VerifyAlias: no matching Name despite same digest elsewhere, duplicate exact Name, malformed JSON, matching Name empty Digest (green); an exact unambiguous matching row is green. Keep previous pins intact. No production or commits.

## Read

- M16 fixture and relevant cases in allowed test files, optional image runtime boundary; `work/0372-review-refresh-fix.reviewer/log.md` uncovered exact-row parser cases.

## Done when

Baseline build/vet/format clean, only measured duplicate output missing behavior red, other scopes green. Record focused evidence.

## Stop if

The required runtime wire cannot be produced by the fixture.
