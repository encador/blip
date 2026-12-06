---
agent: writer
files:
  - internal/instance/instance.go
  - internal/runtime/runtime.go
  - internal/runtime/nerdctl.go
  - internal/runtime/fake.go
---

## Why

0369's source fix passed all contract checks except the now-corrected settings-wrapper fixture. Keep the verified scoped patch and repeat only the unverified settings result. The whole gate is runner-owned.

## Do

Reapply the complete verified patch `/tmp/0361/fix-0369.patch` to the four named source files using the same mechanical apply method as 0369. Do not rewrite, add changes or commit. Test the focused `TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh` (required) and log the outcome; runner reruns the exact full project gate and isolated real acceptance, not you.

## Read

- `/tmp/0361/fix-0369.patch` and `work/0369-finish-refresh-review-fix.writer/log.md` for verified source and gate evidence.
- `work/0370-expose-settings-fixture-image-surface.drafter/log.md` for corrected fixture.

## Done when

Only the saved scoped source patch is installed and corrected focused settings test passes.

## Stop if

The patch conflicts or the focused setting case still fails; log exact evidence.
