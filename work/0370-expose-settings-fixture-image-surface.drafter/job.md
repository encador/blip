---
agent: drafter
files:
  - internal/instance/instance_test.go
---

## Why

Remove a production reflection workaround: the one default settings-order test uses a decorator that only embeds runtime.Backend. Make its optional runtime.ImageBackend delegation explicit, preserving all assertions.

## Do

In `TestUpDefaultSettingsMismatchRecreatesAfterOneRefresh` only, wrap its existing `*testObserveBackend` in an inline struct embedding that pointer and `runtime.ImageBackend`, populated with the PATH backend's checked `runtime.ImageBackend` assertion. Do not name individual interface methods; the production fix replaces one method. Other legacy wrappers and assertions stay untouched. Test-only, no commits.

## Read

- The settings mismatch test and `testObserveBackend` in the allowed fixture file; `work/0369-finish-refresh-review-fix.writer/log.md` for the measured gap.

## Done when

Focused settings-order test stays green on current HEAD and has explicit delegated image capability. Report focused command/result.

## Stop if

It cannot stay a test-only change or would weaken the fixture's settings ordering pin.
